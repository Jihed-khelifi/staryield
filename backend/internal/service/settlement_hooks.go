package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/logger"
)

// revisions 6.0 (docs/platform-extensions.md §26.0): hooks shared by the
// features that react to money moving. They are wired in app.go:
//
//   - Invoicer (§26.6) issues an invoice when a purchase succeeds (before the
//     receipt goes out, so the receipt can attach it) and a credit note when a
//     refund is booked.
//   - Purchase observers run after commit whenever a purchase reaches a final
//     state: the free-trial hold resumes held readings (§26.1) and the
//     purchase stream relays the new state (§26.5).
//   - The purchase gate refuses new purchases (payment disputes, §26.5).
//   - Payment policies (§26.5) are read by billing through a function.

// InvoiceRef identifies an issued invoice or credit note.
type InvoiceRef struct {
	ID     uuid.UUID `json:"id"`
	Number string    `json:"number"`
}

// Invoicer issues Staryield invoices and credit notes. Both calls are
// idempotent: issuing twice returns the document issued the first time.
type Invoicer interface {
	IssueForPurchase(ctx context.Context, purchaseID uuid.UUID) (*InvoiceRef, error)
	IssueCreditNote(ctx context.Context, refundTransactionID uuid.UUID) (*InvoiceRef, error)
}

// PurchaseObserver is called after commit, with a detached context, every
// time a purchase reaches a final state (succeeded, failed or refunded).
// Observers must be quick, must not fail the caller and log their own errors.
type PurchaseObserver func(ctx context.Context, p *domain.CreditPurchase)

// PurchaseGate may refuse a new credit purchase before anything is created
// (an apperror is returned to the buyer as is).
type PurchaseGate func(ctx context.Context, userID uuid.UUID) error

// WithInvoicer issues an invoice for every succeeded purchase.
func (s *CreditService) WithInvoicer(i Invoicer) *CreditService {
	s.invoicer = i
	return s
}

// OnPurchaseSettled registers an observer of final purchase states.
func (s *CreditService) OnPurchaseSettled(fn PurchaseObserver) {
	s.observers = append(s.observers, fn)
}

// WithPurchaseGate installs the gate checked before every new purchase.
func (s *CreditService) WithPurchaseGate(g PurchaseGate) *CreditService {
	s.gate = g
	return s
}

// purchaseSettled tells the observers (after commit).
func (s *CreditService) purchaseSettled(ctx context.Context, p *domain.CreditPurchase) {
	if p == nil || len(s.observers) == 0 {
		return
	}
	dctx := database.Detach(ctx)
	snap := *p
	for _, fn := range s.observers {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.FromContext(dctx).Error("credits: purchase observer panicked", zap.Any("panic", r),
						zap.String("purchase_id", snap.ID.String()))
				}
			}()
			fn(dctx, &snap)
		}()
	}
}

// issueInvoice issues the invoice of a succeeded purchase; nil when invoices
// are not wired or issuing failed (the backfill job retries).
func (s *CreditService) issueInvoice(ctx context.Context, purchaseID uuid.UUID) *InvoiceRef {
	if s.invoicer == nil {
		return nil
	}
	ref, err := s.invoicer.IssueForPurchase(database.Detach(ctx), purchaseID)
	if err != nil {
		logger.FromContext(ctx).Warn("credits: invoice not issued yet; the backfill job will retry", zap.Error(err),
			zap.String("purchase_id", purchaseID.String()))
		return nil
	}
	return ref
}

// WithInvoicer issues a credit note for every booked refund.
func (s *BillingService) WithInvoicer(i Invoicer) *BillingService {
	s.invoicer = i
	return s
}

// WithPolicies installs the payment policies reader (SiteService.PaymentPolicies).
func (s *BillingService) WithPolicies(fn func(ctx context.Context) PaymentPolicies) *BillingService {
	s.policiesFn = fn
	return s
}

// policies returns the payment policies, or the protective defaults when no
// reader is installed.
func (s *BillingService) policies(ctx context.Context) PaymentPolicies {
	if s.policiesFn == nil {
		return defaultPaymentPolicies(s.clock.Now())
	}
	return s.policiesFn(ctx)
}

// issueCreditNote issues the credit note of a booked refund; nil when
// invoices are not wired or issuing failed (the backfill job retries).
func (s *BillingService) issueCreditNote(ctx context.Context, refundTransactionID uuid.UUID) *InvoiceRef {
	if s.invoicer == nil {
		return nil
	}
	ref, err := s.invoicer.IssueCreditNote(database.Detach(ctx), refundTransactionID)
	if err != nil {
		logger.FromContext(ctx).Warn("billing: credit note not issued yet; the backfill job will retry", zap.Error(err),
			zap.String("refund_transaction_id", refundTransactionID.String()))
		return nil
	}
	return ref
}

// PaymentReversalKind is what happened to a payment after it succeeded.
type PaymentReversalKind string

// Payment reversal kinds.
const (
	// ReversalRefund: a refund was booked.
	ReversalRefund PaymentReversalKind = "refund"
	// ReversalRefundFailed: a booked refund turned out failed (it is taken back out of the totals).
	ReversalRefundFailed PaymentReversalKind = "refund_failed"
	// ReversalDispute: a chargeback took effect.
	ReversalDispute PaymentReversalKind = "dispute"
	// ReversalDisputeWon: a chargeback was won (the money came back).
	ReversalDisputeWon PaymentReversalKind = "dispute_won"
)

// PaymentReversal tells observers that money of a credit purchase went back to
// the customer (or came back to us). EventID names the event for idempotency:
// the refund transaction's id, the dispute's id, or the purchase's id for a
// legacy refund. TransactionID is the original payment (uuid.Nil for a legacy refund).
type PaymentReversal struct {
	PurchaseID    uuid.UUID
	TransactionID uuid.UUID
	EventID       string
	Kind          PaymentReversalKind
	AmountCents   int64
	At            time.Time
}

// PaymentReversalObserver is called after commit, with a detached context.
// Observers must be quick, must not fail the caller and log their own errors.
type PaymentReversalObserver func(ctx context.Context, ev PaymentReversal)

// reversalHub holds the observers of payment reversals. BillingService owns
// it; the legacy CreditService refund fires through its BillingService.
type reversalHub struct{ observers []PaymentReversalObserver }

// OnPaymentReversal registers an observer of refunds and disputes of credit purchases.
func (s *BillingService) OnPaymentReversal(fn PaymentReversalObserver) {
	s.reversals.observers = append(s.reversals.observers, fn)
}

func (h *reversalHub) fire(ctx context.Context, ev PaymentReversal) {
	if h == nil || len(h.observers) == 0 {
		return
	}
	dctx := database.Detach(ctx)
	for _, fn := range h.observers {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.FromContext(dctx).Error("billing: payment reversal observer panicked", zap.Any("panic", r),
						zap.String("purchase_id", ev.PurchaseID.String()))
				}
			}()
			fn(dctx, ev)
		}()
	}
}

// paymentReversed tells the observers of a reversal the credit service booked itself (legacy refund).
func (s *CreditService) paymentReversed(ctx context.Context, ev PaymentReversal) {
	if s.billing != nil {
		s.billing.reversals.fire(ctx, ev)
	}
}
