package service

import (
	"time"
	_ "time/tzdata" // the program's dates are Europe/Rome, whatever the host has installed

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// The next payout as far as it can be told without the payout provider: the
// approved, unpaid balance, the program's thresholds and what would hold it
// back. Phase 2 sends payouts with the same checks.

// italyZone is where the program's dates are counted (payout day, reminders).
var italyZone = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		return time.UTC
	}
	return loc
}()

// nextPayoutDate is the next payout day on or after now, in Italy time.
func nextPayoutDate(now time.Time, payoutDay int) time.Time {
	n := now.In(italyZone)
	y, m, _ := n.Date()
	d := time.Date(y, m, payoutDay, 0, 0, 0, 0, italyZone)
	if n.After(d.AddDate(0, 0, 1)) || n.Equal(d.AddDate(0, 0, 1)) {
		d = time.Date(y, m+1, payoutDay, 0, 0, 0, 0, italyZone)
	}
	return d
}

// payoutAccountCooldown is how long payouts are held after different bank
// details replaced earlier ones: time for the creator (who is told by e-mail)
// to notice a change they did not make.
const payoutAccountCooldown = 72 * time.Hour

// accountRecentlyChanged reports whether a payout at now would still be inside
// the cooldown that follows a replacement of the bank details.
func accountRecentlyChanged(a *domain.CreatorPayoutAccount, now time.Time) bool {
	return a != nil && a.DetailsChangedAt != nil && now.Before(a.DetailsChangedAt.Add(payoutAccountCooldown))
}

// payoutInputs are the facts a preview is built from.
type payoutInputs struct {
	creator   *domain.Creator
	account   *domain.CreatorPayoutAccount
	balance   int64
	flagged   bool
	program   CreatorProgram
	currency  string
	now       time.Time
	available bool
}

// payoutPreview builds the preview with its checks (ordered as the contract lists the blockers).
func payoutPreview(in payoutInputs) PayoutPreview {
	p := in.program
	country, target, method := "US", in.currency, ""
	if in.account != nil {
		country, target, method = in.account.Country, in.account.Currency, in.account.Method
	}
	minimum := p.MinPayoutIntlCents
	if country == "US" {
		minimum = p.MinPayoutUSCents
	}
	taxOK := !p.RequireTaxForm || in.creator.TaxStatus == domain.TaxApproved || in.creator.TaxStatus == domain.TaxExternal
	checks := []PayoutCheck{
		{Key: BlockerBelowMinimum, OK: in.balance >= minimum},
		{Key: BlockerTaxFormMissing, OK: taxOK || in.creator.TaxStatus == domain.TaxSubmitted},
		{Key: BlockerTaxFormInReview, OK: in.creator.TaxStatus != domain.TaxSubmitted || !p.RequireTaxForm},
		{Key: BlockerBankMissing, OK: in.account != nil},
		{Key: BlockerRecipientMissing, OK: !(in.account != nil && in.account.Method == "international_wire" && p.PayoutProvider == PayoutProviderMercury &&
			in.account.ProviderRecipientID == "")},
		{Key: BlockerAccountRecentlyChanged, OK: !accountRecentlyChanged(in.account, in.now)},
		{Key: BlockerOpenFlags, OK: !in.flagged},
		{Key: BlockerInvited, OK: in.creator.Status != domain.CreatorInvited},
		{Key: BlockerProviderDown, OK: in.available},
	}
	blockers := []PayoutBlocker{}
	for _, c := range checks {
		if !c.OK {
			blockers = append(blockers, c.Key)
		}
	}
	return PayoutPreview{Date: nextPayoutDate(in.now, p.PayoutDay).Format("2006-01-02"), AmountCents: max(in.balance, 0), Currency: in.currency,
		TargetCurrency: target, Method: method, Provider: p.PayoutProvider, MinimumCents: minimum, Blockers: blockers, Checks: checks}
}

// PortalNextPayout is a creator's view of the next payout.
type PortalNextPayout struct {
	Date                 string   `json:"date"`
	AmountCents          int64    `json:"amount_cents"`
	Currency             string   `json:"currency"`
	TargetCurrency       string   `json:"target_currency"`
	EstimatedTargetCents *int64   `json:"estimated_target_cents,omitempty"`
	Method               *string  `json:"method"`
	MinimumCents         int64    `json:"minimum_cents"`
	Status               string   `json:"status"`
	HoldReasons          []string `json:"hold_reasons"`
}

// Portal payout statuses and hold reasons.
const (
	PortalPayoutScheduled    = "scheduled"
	PortalPayoutBelowMinimum = "below_minimum"
	PortalPayoutOnHold       = "on_hold"
)

// portalNextPayout turns a preview into what the creator sees: holds they can
// act on (tax form, bank details) or wait for (review); below the minimum the
// balance rolls over. A provider that is down is not the creator's business.
func portalNextPayout(pv PayoutPreview) PortalNextPayout {
	holds := []string{}
	add := func(r string) {
		for _, h := range holds {
			if h == r {
				return
			}
		}
		holds = append(holds, r)
	}
	below := false
	for _, b := range pv.Blockers {
		switch b {
		case BlockerTaxFormMissing:
			add("tax_form")
		case BlockerTaxFormInReview, BlockerOpenFlags, BlockerInvited:
			add("review")
		case BlockerBankMissing, BlockerRecipientMissing:
			add("bank_details")
		case BlockerAccountRecentlyChanged:
			add("account_recently_changed")
		case BlockerBelowMinimum:
			below = true
		}
	}
	out := PortalNextPayout{Date: pv.Date, AmountCents: pv.AmountCents, Currency: pv.Currency, TargetCurrency: pv.TargetCurrency,
		MinimumCents: pv.MinimumCents, Status: PortalPayoutScheduled, HoldReasons: holds}
	if pv.Method != "" {
		m := pv.Method
		out.Method = &m
	}
	switch {
	case len(holds) > 0:
		out.Status = PortalPayoutOnHold
	case below:
		out.Status = PortalPayoutBelowMinimum
	}
	return out
}
