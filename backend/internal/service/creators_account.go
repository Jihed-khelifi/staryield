package service

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/bankdetails"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// Payout accounts (docs/creator-program.md §5): the bank details are
// validated by internal/bankdetails, sealed with the Sealer (AD = creator id)
// and only a hint is ever returned to the portal.

// PayoutAccountView is the portal's (masked) view of a payout account.
type PayoutAccountView struct {
	Country       string    `json:"country"`
	Currency      string    `json:"currency"`
	Method        string    `json:"method"`
	AccountHolder string    `json:"account_holder"`
	Hint          string    `json:"hint"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// PayoutAccountDetails is the admin's decrypted view (step-up, reason, audited).
type PayoutAccountDetails struct {
	PayoutAccountView
	ProviderRecipientLinked bool                `json:"provider_recipient_linked"`
	Details                 bankdetails.Details `json:"details"`
}

var providerRecipientPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{3,120}$`)

func (s *CreatorService) accountView(a *domain.CreatorPayoutAccount, holder string) *PayoutAccountView {
	return &PayoutAccountView{Country: a.Country, Currency: a.Currency, Method: a.Method, AccountHolder: holder, Hint: a.Hint, UpdatedAt: a.UpdatedAt}
}

// openDetails decrypts an account's details.
func (s *CreatorService) openDetails(a *domain.CreatorPayoutAccount) (bankdetails.Details, error) {
	var d bankdetails.Details
	if s.d.Sealer == nil {
		return d, errors.New("creators: no sealer")
	}
	plain, err := s.d.Sealer.Open(a.DetailsEnc, a.CreatorID.String())
	if err != nil {
		return d, err
	}
	return d, json.Unmarshal([]byte(plain), &d)
}

// MyPayoutAccount answers GET /me/creator/payout-account (nil: none saved).
func (s *CreatorService) MyPayoutAccount(ctx context.Context, userID uuid.UUID) (*PayoutAccountView, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	a, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	d, err := s.openDetails(a)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return s.accountView(a, d.AccountHolder), nil
}

// PayoutAccountInput is the body of PUT /me/creator/payout-account: the bank
// details and the password of the signed-in user (every save re-checks it).
type PayoutAccountInput struct {
	bankdetails.Input
	Password string `json:"password"`
}

// SavePayoutAccount answers PUT /me/creator/payout-account. Every save
// re-checks the password. Replacing the account with a different one drops the
// linked provider recipient (it belonged to the old bank), tells the creator
// by e-mail and notification, and holds payouts for payoutAccountCooldown.
func (s *CreatorService) SavePayoutAccount(ctx context.Context, userID uuid.UUID, in PayoutAccountInput) (*PayoutAccountView, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	if c.Status != domain.CreatorActive && c.Status != domain.CreatorPaused {
		return nil, apperror.InvalidState("Your partner account is not active.")
	}
	if err := reauthPassword(ctx, s.d.Users, s.d.Hasher, userID, in.Password); err != nil {
		return nil, err
	}
	details, fields := bankdetails.Validate(in.Input)
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	if s.d.Sealer == nil {
		return nil, apperror.Unavailable(errors.New("creators: no sealer"))
	}
	raw, err := json.Marshal(details)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	sealed, err := s.d.Sealer.Seal(string(raw), c.ID.String())
	if err != nil {
		return nil, apperror.Internal(err)
	}
	now := s.d.Clock.Now()
	acc := &domain.CreatorPayoutAccount{CreatorID: c.ID, Country: details.Country, Currency: details.Currency, Method: details.Method,
		DetailsEnc: sealed, Hint: details.Hint(), CreatedAt: now, UpdatedAt: now}
	var changed bool
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		changed = false
		// Saves of one creator are serialised, so "replaced" is decided on the row that is replaced.
		if _, err := s.d.Repo.CreatorByIDForUpdate(ctx, c.ID); err != nil {
			return err
		}
		old, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			// the first account: nothing is replaced
		case err != nil:
			return err
		default:
			if prev, derr := s.openDetails(old); derr == nil && bankdetails.SameAccount(prev, details) {
				acc.ProviderRecipientID, acc.VerifiedAt, acc.DetailsChangedAt = old.ProviderRecipientID, old.VerifiedAt, old.DetailsChangedAt
			} else {
				changed, acc.DetailsChangedAt = true, &now // details that cannot be compared count as different
			}
		}
		return s.d.Repo.UpsertPayoutAccount(ctx, acc)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.payout_account_saved", c.ID, map[string]any{"country": details.Country, "currency": details.Currency, "method": details.Method,
		"changed": changed})
	if changed {
		s.announceAccountChange(ctx, c, details)
	}
	s.publishUpdated(ctx, c.UserID, "payout")
	return s.accountView(acc, details.AccountHolder), nil
}

// PayoutAccountForAdmin answers GET /admin/creators/:id/payout-account: the
// decrypted details, with a reason; every view is audited.
func (s *CreatorService) PayoutAccountForAdmin(ctx context.Context, id uuid.UUID, reason string) (*PayoutAccountDetails, error) {
	reason, err := validReason(reason, creatorAdjustReasonMax)
	if err != nil {
		return nil, err
	}
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	a, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
	if err != nil {
		return nil, mapRepoErr(err, "Payout account")
	}
	// The view is audited first: when the audit row cannot be written nothing is decrypted or returned.
	if err := s.recordStrict(ctx, "creator.payout_account_viewed", c.ID, map[string]any{"reason": reason}); err != nil {
		return nil, err
	}
	d, err := s.openDetails(a)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &PayoutAccountDetails{PayoutAccountView: *s.accountView(a, d.AccountHolder), ProviderRecipientLinked: a.ProviderRecipientID != "", Details: d}, nil
}

// LinkProviderRecipient answers PUT /admin/creators/:id/payout-account/provider:
// the recipient set up in the provider's dashboard (international wires).
func (s *CreatorService) LinkProviderRecipient(ctx context.Context, id uuid.UUID, recipientID string) (*AdminCreator, error) {
	if !providerRecipientPattern.MatchString(recipientID) {
		return nil, apperror.Validation(map[string]string{"provider_recipient_id": "Paste the recipient id from the payout provider (letters, digits, - and _)."})
	}
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.d.Repo.SetProviderRecipient(ctx, c.ID, recipientID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.InvalidState("This creator has not saved bank details yet.")
		}
		return nil, apperror.Internal(err)
	}
	s.record(ctx, "creator.provider_recipient_linked", c.ID, map[string]any{"provider_recipient_id": recipientID})
	s.publishUpdated(ctx, c.UserID, "payout")
	return s.Detail(ctx, c.ID)
}
