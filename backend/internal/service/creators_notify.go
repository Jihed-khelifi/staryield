package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/bankdetails"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/mail"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// E-mails and notifications of the creator program. The invitation goes
// straight to the outbox (the invitee may have no account); the milestone is a
// notification (in-app, push and e-mail) to the creator's account.

// NotifyCreatorMilestone is the notification kind of a reached milestone.
const NotifyCreatorMilestone = "creator.milestone_reached"

// creatorPortalLink is where creator notifications lead (an app path; the mail
// builder and the web app add the locale).
const creatorPortalLink = "/partners"

// Notification kinds of phase 2.
const (
	NotifyCreatorPayoutSent    = "creator.payout_sent"
	NotifyCreatorMonthlyReport = "creator.monthly_report"
	NotifyCreatorTaxReminder   = "creator.tax_form_reminder"
	NotifyCreatorTaxRejected   = "creator.tax_form_rejected"
	NotifyCreatorAccountChange = "creator.payout_account_changed"
	NotifyBookingCreated       = "creator_booking.created"
	NotifyBookingCancelled     = "creator_booking.cancelled"
)

func init() {
	// In-app, push and account e-mail (the program's "milestone" switch gates the whole notification).
	channelPolicies[NotifyCreatorMilestone] = ChannelPolicy{Email: true, Category: domain.EmailAccount, Push: true}
	channelPolicies[NotifyCreatorPayoutSent] = ChannelPolicy{Email: true, Category: domain.EmailAccount, Push: true}
	channelPolicies[NotifyCreatorTaxReminder] = ChannelPolicy{Email: true, Category: domain.EmailAccount, Push: true}
	channelPolicies[NotifyCreatorTaxRejected] = ChannelPolicy{Email: true, Category: domain.EmailAccount, Push: true}
	channelPolicies[NotifyCreatorAccountChange] = ChannelPolicy{Email: true, Category: domain.EmailAccount, Push: true}
	channelPolicies[NotifyCreatorMonthlyReport] = ChannelPolicy{Email: true, Category: domain.EmailNotification}
	channelPolicies[NotifyBookingCreated] = ChannelPolicy{Email: true, Category: domain.EmailNotification, Push: true}
	channelPolicies[NotifyBookingCancelled] = ChannelPolicy{Email: true, Category: domain.EmailNotification, Push: true}
}

// sendInvite e-mails the invitation (when the program's welcome e-mail is on).
func (s *CreatorService) sendInvite(ctx context.Context, c *domain.Creator, locale, token string, hasAccount bool, program CreatorProgram) {
	if s.d.Mail == nil || !program.Emails.Welcome {
		return
	}
	terms, err := s.d.Repo.TermsAt(ctx, c.ID, s.d.Clock.Now())
	if err != nil {
		warnErr(ctx, "creators: load the terms for the invitation", err)
		return
	}
	base := s.d.Cfg.FrontendURL
	content := mail.CreatorInvite(locale, mail.CreatorInviteMail{FirstName: firstWord(c.DisplayName), Founding: c.Founding,
		Percent: formatPercent(terms.CommissionBps), WindowDays: terms.WindowDays, CreditMinutes: terms.CreditMinutes, ExistingAccount: hasAccount,
		AcceptURL: s.inviteURL(locale, token), AgreementURL: trimSlash(base) + "/" + locale + "/creator-agreement", Contact: program.ContactEmail,
		ExpiresDays: int(s.d.Cfg.InviteTTL / (24 * time.Hour))})
	err = s.d.Mail.Enqueue(ctx, EmailRequest{To: c.Email, Locale: locale, Category: domain.EmailAccount, Template: "creator.invite",
		Content: content, DedupeKey: "creator.invite:" + c.ID.String() + ":" + security.HashToken(token)[:16]})
	warnErr(ctx, "creators: enqueue the invitation", err)
}

func firstWord(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		return truncateString(f[0], 40)
	}
	return ""
}

func trimSlash(u string) string { return strings.TrimRight(u, "/") }

// formatPercent shows basis points as a percentage ("20%", "12.5%").
func formatPercent(bps int) string {
	if bps%100 == 0 {
		return fmt.Sprintf("%d%%", bps/100)
	}
	return fmt.Sprintf("%.2f%%", float64(bps)/100)
}

// announceMilestone tells the creator they reached a threshold.
func (s *CreatorService) announceMilestone(ctx context.Context, c *domain.Creator, a domain.CreatorMilestoneAward) {
	if c.UserID == nil || !s.program(ctx).Emails.Milestone {
		return
	}
	cur := s.currency()
	s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorMilestone, Data: map[string]any{"threshold": formatWholeMoney(a.ThresholdCents, cur),
		"threshold_cents": a.ThresholdCents, "bonus": formatWholeMoney(a.BonusCents, cur), "bonus_cents": a.BonusCents}, Link: creatorPortalLink}, *c.UserID)
}

// announceAccountChange tells the creator their payout details were replaced:
// a security notice, so it is not gated by the program's e-mail switches. It
// names the new method, country, currency and the 4-character hint (never the
// full number), and where to turn if the creator did not do it.
func (s *CreatorService) announceAccountChange(ctx context.Context, c *domain.Creator, d bankdetails.Details) {
	if c.UserID == nil {
		return
	}
	s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorAccountChange, Link: creatorPortalLink, Data: map[string]any{
		"method": d.Method, "country": d.Country, "currency": d.Currency, "hint": d.Hint(), "hold_hours": int(payoutAccountCooldown / time.Hour),
		"contact": s.program(ctx).ContactEmail}}, *c.UserID)
}
