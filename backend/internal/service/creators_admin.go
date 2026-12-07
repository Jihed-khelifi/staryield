package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// The admin's reads of the creator program (docs/creator-program.md §4): the
// list and its metrics come from a handful of aggregate queries for the whole
// page (never one query per row).

// CreatorListInput selects creators for the list.
type CreatorListInput struct {
	Query    string
	Status   string
	Platform string
	Founding *bool
	Limit    int
}

func (s *CreatorService) recordTarget(ctx context.Context, action, targetType, targetID string, meta map[string]any) {
	recordAudit(ctx, s.d.Audit, s.d.Clock, s.d.Cfg.IPHashSecret, action, targetType, targetID, meta)
}

// nextMilestone is the first threshold of a set that was not awarded, with the
// distance from the approved net sales (nil when all were awarded).
func nextMilestone(set []domain.CreatorMilestone, awarded map[int64]bool, approvedNet int64) *NextMilestoneView {
	for _, m := range set { // ascending
		if !awarded[m.ThresholdCents] {
			return &NextMilestoneView{ThresholdCents: m.ThresholdCents, BonusCents: m.BonusCents,
				RemainingCents: max(m.ThresholdCents-approvedNet, 0), FeaturesCreator: m.FeaturesCreator}
		}
	}
	return nil
}

// creatorRows builds the list rows of creators from the page's batched numbers.
func (s *CreatorService) creatorRows(ctx context.Context, cs []domain.Creator) ([]AdminCreatorRow, error) {
	ids := make([]uuid.UUID, len(cs))
	for i, c := range cs {
		ids[i] = c.ID
	}
	metrics, err := s.d.Repo.Metrics(ctx, ids)
	if err != nil {
		return nil, err
	}
	awards, err := s.d.Repo.AwardsOfMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	flagged, err := s.d.Repo.OpenFlagCreators(ctx, ids)
	if err != nil {
		return nil, err
	}
	terms, err := s.d.Repo.CurrentTerms(ctx, ids)
	if err != nil {
		return nil, err
	}
	setIDs := []uuid.UUID{}
	for _, t := range terms {
		setIDs = append(setIDs, t.MilestoneSetID)
	}
	sets, err := s.d.Repo.MilestoneSetsByID(ctx, setIDs)
	if err != nil {
		return nil, err
	}
	rows := make([]AdminCreatorRow, len(cs))
	for i := range cs {
		rows[i] = s.creatorRow(&cs[i], metrics[cs[i].ID], awards[cs[i].ID], flagged[cs[i].ID], sets[terms[cs[i].ID].MilestoneSetID].Milestones)
	}
	return rows, nil
}

func (s *CreatorService) creatorRow(c *domain.Creator, m repository.CreatorMetrics, awards []domain.CreatorMilestoneAward, flagged bool,
	set []domain.CreatorMilestone) AdminCreatorRow {
	done := map[int64]bool{}
	var last *time.Time
	for i := range awards {
		done[awards[i].ThresholdCents] = true
		if last == nil || awards[i].AwardedAt.After(*last) {
			t := awards[i].AwardedAt
			last = &t
		}
	}
	next := nextMilestone(set, done, m.ApprovedNetCents)
	return AdminCreatorRow{ID: c.ID, DisplayName: c.DisplayName, Slug: c.Slug, Email: c.Email, Platforms: platformsOf(c), Status: c.Status,
		Founding: c.Founding, Featured: c.FeaturedAt != nil, Flagged: flagged, Clicks: m.Clicks, Signups: m.Signups, PayingCustomers: m.PayingCustomers,
		NetSalesCents: m.NetSalesCents, Commission: CommissionTotals{Pending: m.PendingCents, Approved: m.ApprovedCents, Paid: m.PaidCents},
		NextMilestone: next, MilestonesDone: len(set) > 0 && next == nil, LastAwardAt: last, TaxStatus: c.TaxStatus, TaxKind: c.TaxKind,
		InvitedAt: c.InvitedAt, CreatedAt: c.CreatedAt}
}

func platformsOf(c *domain.Creator) []domain.CreatorPlatform {
	if c.Platforms == nil {
		return []domain.CreatorPlatform{}
	}
	return c.Platforms
}

// List returns a page of creators, newest first.
func (s *CreatorService) List(ctx context.Context, in CreatorListInput, cursor string) (Page[AdminCreatorRow], error) {
	cur, err := decodeCursor(cursor)
	if err != nil {
		return Page[AdminCreatorRow]{}, err
	}
	fields := map[string]string{}
	status := domain.CreatorStatus(in.Status)
	if in.Status != "" && !status.Valid() {
		fields["status"] = "Choose invited, active, paused or ended."
	}
	if in.Platform != "" && !domain.ValidCreatorPlatform(in.Platform) {
		fields["platform"] = "Choose a supported platform."
	}
	if len(fields) > 0 {
		return Page[AdminCreatorRow]{}, apperror.Validation(fields)
	}
	limit := clampPage(in.Limit, 50, 100)
	cs, err := s.d.Repo.ListCreators(ctx, repository.CreatorListFilter{Query: truncateString(strings.TrimSpace(in.Query), 100), Status: status,
		Platform: in.Platform, Founding: in.Founding, Cursor: cur, Limit: limit})
	if err != nil {
		return Page[AdminCreatorRow]{}, apperror.Internal(err)
	}
	rows, err := s.creatorRows(ctx, cs)
	if err != nil {
		return Page[AdminCreatorRow]{}, apperror.Internal(err)
	}
	page := Page[AdminCreatorRow]{Items: rows}
	if len(cs) == limit {
		last := cs[len(cs)-1]
		page.NextCursor = repository.EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return page, nil
}

// Summary answers GET /admin/creators/summary.
func (s *CreatorService) Summary(ctx context.Context) (*CreatorSummary, error) {
	row, err := s.d.Repo.Summary(ctx, s.d.Clock.Now().AddDate(0, 0, -30))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	used, err := s.d.Repo.CountFoundingUsed(ctx, false)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	held, err := s.d.Repo.HeldCreators(ctx, 20)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := &CreatorSummary{Active: row.ByStatus[domain.CreatorActive], Invited: row.ByStatus[domain.CreatorInvited],
		Paused: row.ByStatus[domain.CreatorPaused], Ended: row.ByStatus[domain.CreatorEnded], FoundingUsed: used,
		FoundingSpots: s.program(ctx).FoundingSpots, Clicks30d: row.Clicks30d, BotClicks30d: row.BotClicks30d,
		NetSales30dCents: row.NetSales30dCents, PayingCustomers: row.PayingCustomers30d,
		Owed:      CommissionTotals{Pending: row.PendingCents, Approved: row.ApprovedCents, Paid: row.PaidCents},
		OpenFlags: row.OpenFlags, HeldCreators: make([]UserRef, 0, len(held))}
	for _, h := range held {
		out.HeldCreators = append(out.HeldCreators, UserRef{ID: h.ID, Name: h.Name})
	}
	return out, nil
}

// termsViews builds the views of terms versions (newest first as given).
func (s *CreatorService) termsViews(ctx context.Context, ts []domain.CreatorTerms) ([]CreatorTermsView, error) {
	setIDs := make([]uuid.UUID, 0, len(ts))
	byIDs := []uuid.UUID{}
	for _, t := range ts {
		setIDs = append(setIDs, t.MilestoneSetID)
		if t.CreatedBy != nil {
			byIDs = append(byIDs, *t.CreatedBy)
		}
	}
	sets, err := s.d.Repo.MilestoneSetsByID(ctx, setIDs)
	if err != nil {
		return nil, err
	}
	names, err := s.userNames(ctx, byIDs)
	if err != nil {
		return nil, err
	}
	out := make([]CreatorTermsView, len(ts))
	for i, t := range ts {
		row := sets[t.MilestoneSetID]
		ref := CreatorSetRef{ID: t.MilestoneSetID, Name: row.Set.Name, ThresholdsCents: make([]int64, 0, len(row.Milestones))}
		for _, m := range row.Milestones {
			ref.ThresholdsCents = append(ref.ThresholdsCents, m.ThresholdCents)
		}
		v := CreatorTermsView{Version: t.Version, CommissionBps: t.CommissionBps, WindowDays: t.WindowDays, CreditMinutes: t.CreditMinutes,
			MilestoneSet: ref, ValidFrom: t.ValidFrom, Reason: t.Reason}
		if t.CreatedBy != nil {
			if n, ok := names[*t.CreatedBy]; ok {
				v.CreatedBy = &UserRef{ID: *t.CreatedBy, Name: n}
			}
		}
		out[i] = v
	}
	return out, nil
}

// userNames returns display names of accounts (batch).
func (s *CreatorService) userNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return out, nil
	}
	return s.d.Repo.CustomerNames(ctx, ids)
}

// Detail answers GET /admin/creators/:id.
func (s *CreatorService) Detail(ctx context.Context, id uuid.UUID) (*AdminCreator, error) {
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.detail(ctx, c)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return d, nil
}

func (s *CreatorService) detail(ctx context.Context, c *domain.Creator) (*AdminCreator, error) {
	row, err := s.creatorRows(ctx, []domain.Creator{*c})
	if err != nil {
		return nil, err
	}
	hist, err := s.d.Repo.TermsHistory(ctx, c.ID)
	if err != nil || len(hist) == 0 {
		return nil, fmt.Errorf("creators: no terms for %s: %w", c.ID, err)
	}
	views, err := s.termsViews(ctx, hist)
	if err != nil {
		return nil, err
	}
	codes, err := s.d.Repo.CodesOf(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return nil, err
	}
	main, err := s.d.Repo.LinkByPost(ctx, c.ID, "")
	if err != nil {
		return nil, err
	}
	posts, err := s.d.Repo.CountPostLinks(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return nil, err
	}
	awards, err := s.d.Repo.AwardsOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	forms, err := s.d.Repo.TaxFormsOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	account, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
	if err != nil && err != repository.ErrNotFound {
		return nil, err
	}
	metrics, err := s.d.Repo.Metrics(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return nil, err
	}
	m := metrics[c.ID]
	d := &AdminCreator{AdminCreatorRow: row[0], Terms: views[0], TermsHistory: views, PostLinks: posts[c.ID],
		Link:           CreatorLinkRef{ID: main.ID, URL: s.creatorURL(c.Slug, ""), ShortURL: s.d.Growth.ShortURL(main.Code), Code: main.Code},
		ReadingMinutes: ReadingMinutes{Granted: c.ReadingMinutesGranted, Used: c.ReadingMinutesUsed}, TaxRemindedAt: c.TaxRemindedAt,
		ApprovedNetSales: m.ApprovedNetCents, PortalURL: s.portalURL(), Codes: []CreatorCodeView{}, TaxForms: []TaxFormSummary{}}
	for _, k := range codes[c.ID] {
		d.Codes = append(d.Codes, CreatorCodeView{ID: k.ID, Code: k.Code, Active: k.Active, BonusMinutes: k.BonusMinutes, CreatedAt: k.CreatedAt,
			DeactivatedAt: k.DeactivatedAt})
	}
	for _, f := range forms {
		d.TaxForms = append(d.TaxForms, TaxFormSummary{ID: f.ID, Kind: f.Kind, Status: f.Status, RejectReason: f.RejectReason, CreatedAt: f.CreatedAt})
	}
	if account != nil {
		d.PayoutAccount = &PayoutAccountSummary{Country: account.Country, Currency: account.Currency, Method: account.Method, Hint: account.Hint,
			ProviderRecipientLinked: account.ProviderRecipientID != "", UpdatedAt: account.UpdatedAt}
	}
	if c.CampaignID != nil {
		if camp, err := s.d.Growth.Campaign(ctx, *c.CampaignID); err == nil {
			d.Campaign = CreatorCampaignRef{ID: camp.ID, Name: camp.Name, Slug: camp.Slug}
		}
	}
	d.Milestones = milestoneViews(s.milestonesOf(ctx, hist[0].MilestoneSetID), awards, m.ApprovedNetCents)
	if c.AgreementAcceptedAt != nil {
		d.Agreement = &CreatorAgreementView{Version: c.AgreementVersion, AcceptedAt: *c.AgreementAcceptedAt}
	}
	if c.Status == domain.CreatorInvited && c.InviteExpiresAt != nil {
		d.Invite = &CreatorInviteState{ExpiresAt: *c.InviteExpiresAt, SentAt: c.InvitedAt}
	}
	if c.UserID != nil {
		if u, err := s.d.Users.GetByID(ctx, *c.UserID); err == nil {
			d.User = &AdminCreatorUser{ID: u.ID, Email: u.Email}
		}
	}
	d.NextPayout = s.preview(ctx, c, account, m.ApprovedCents, d.Flagged)
	return d, nil
}

func (s *CreatorService) milestonesOf(ctx context.Context, setID uuid.UUID) []domain.CreatorMilestone {
	sets, err := s.d.Repo.MilestoneSetsByID(ctx, []uuid.UUID{setID})
	if err != nil {
		warnErr(ctx, "creators: load the milestone set", err)
		return nil
	}
	return sets[setID].Milestones
}

// milestoneViews lists a set's thresholds with the creator's progress (0..1 of
// the way from the previous threshold; awarded ones show 1).
func milestoneViews(set []domain.CreatorMilestone, awards []domain.CreatorMilestoneAward, approvedNet int64) []CreatorMilestoneView {
	at := map[int64]time.Time{}
	for _, a := range awards {
		at[a.ThresholdCents] = a.AwardedAt
	}
	out := make([]CreatorMilestoneView, 0, len(set))
	for _, m := range set {
		v := CreatorMilestoneView{ThresholdCents: m.ThresholdCents, BonusCents: m.BonusCents, FeaturesCreator: m.FeaturesCreator}
		if t, ok := at[m.ThresholdCents]; ok {
			v.AwardedAt, v.Progress = &t, 1
		} else if m.ThresholdCents > 0 {
			v.Progress = min(max(float64(approvedNet)/float64(m.ThresholdCents), 0), 1)
		}
		out = append(out, v)
	}
	return out
}

// providerAvailable reports whether the program's payout provider can send money.
func (s *CreatorService) providerAvailable(provider string) bool {
	if s.d.ProviderAvailable != nil {
		return s.d.ProviderAvailable(provider)
	}
	if s.d.Payouts != nil {
		return s.d.Payouts.Available(provider)
	}
	return provider == PayoutProviderManual
}

func (s *CreatorService) preview(ctx context.Context, c *domain.Creator, account *domain.CreatorPayoutAccount, balance int64, flagged bool) PayoutPreview {
	p := s.program(ctx)
	return payoutPreview(payoutInputs{creator: c, account: account, balance: balance, flagged: flagged, program: p, currency: s.currency(),
		now: s.d.Clock.Now(), available: s.providerAvailable(p.PayoutProvider)})
}

// Report answers GET /admin/creators/:id/report: the growth report scoped to the creator.
func (s *CreatorService) Report(ctx context.Context, id uuid.UUID, r Range, interval string) (*GrowthReport, error) {
	if _, err := s.creator(ctx, id); err != nil {
		return nil, err
	}
	return s.d.Growth.CreatorReport(ctx, id, r, interval)
}

// ---------------------------------------------------------------------------
// Ledger
// ---------------------------------------------------------------------------

// CreatorLedgerQuery filters the ledger list.
type CreatorLedgerQuery struct {
	Type   string
	Status string
	From   *time.Time
	To     *time.Time
	Limit  int
}

// maskRef shortens a provider reference ("pi_3Qabc…8kd").
func maskRef(ref string) string {
	if len(ref) <= 10 {
		return ref
	}
	return ref[:5] + "…" + ref[len(ref)-3:]
}

// adminLines builds ledger lines for the admin (masked refs, customer initials).
func (s *CreatorService) adminLines(ctx context.Context, es []domain.CreatorLedgerEntry) ([]CreatorLedgerLine, error) {
	purchases, custs, lineIDs := []uuid.UUID{}, []uuid.UUID{}, []uuid.UUID{}
	for _, e := range es {
		if e.Status == domain.LineApproved || e.Status == domain.LinePaid {
			lineIDs = append(lineIDs, e.ID)
		}
		if e.PurchaseID != nil {
			purchases = append(purchases, *e.PurchaseID)
		}
		if e.CustomerID != nil {
			custs = append(custs, *e.CustomerID)
		}
	}
	refs, err := s.d.Repo.PurchaseRefs(ctx, purchases)
	if err != nil {
		return nil, err
	}
	names, err := s.d.Repo.CustomerNames(ctx, custs)
	if err != nil {
		return nil, err
	}
	payouts, err := s.payoutRefs(ctx, lineIDs)
	if err != nil {
		return nil, err
	}
	out := make([]CreatorLedgerLine, len(es))
	for i, e := range es {
		l := CreatorLedgerLine{ID: e.ID, Type: e.Type, Status: e.Status, CreatedAt: e.CreatedAt, ApproveAfter: e.ApproveAfter, ApprovedAt: e.ApprovedAt,
			Product: e.Product, GrossCents: e.GrossCents, NetCents: e.NetCents, RateBps: e.RateBps, AmountCents: e.AmountCents, Reason: e.Reason, Manual: e.Manual()}
		if e.PurchaseID != nil {
			l.PaymentRef = maskRef(refs[*e.PurchaseID])
		}
		if e.CustomerID != nil {
			l.Customer = initials(names[*e.CustomerID])
		}
		l.Payout = payouts[e.ID]
		out[i] = l
	}
	return out, nil
}

// Ledger lists a creator's ledger, newest first.
func (s *CreatorService) Ledger(ctx context.Context, id uuid.UUID, q CreatorLedgerQuery, cursor string) (Page[CreatorLedgerLine], error) {
	cur, err := decodeCursor(cursor)
	if err != nil {
		return Page[CreatorLedgerLine]{}, err
	}
	f := repository.CreatorLedgerFilter{CreatorID: id, From: q.From, To: q.To, Cursor: cur, Limit: clampPage(q.Limit, 50, 100)}
	fields := map[string]string{}
	if q.Type != "" {
		if t := domain.CreatorLedgerType(q.Type); t.Valid() {
			f.Types = []domain.CreatorLedgerType{t}
		} else {
			fields["type"] = "Choose commission, bonus, adjustment or reversal."
		}
	}
	if q.Status != "" {
		if st := domain.CreatorLedgerStatus(q.Status); st.Valid() {
			f.Status = st
		} else {
			fields["status"] = "Choose pending, approved, paid or reversed."
		}
	}
	if len(fields) > 0 {
		return Page[CreatorLedgerLine]{}, apperror.Validation(fields)
	}
	if _, err := s.creator(ctx, id); err != nil {
		return Page[CreatorLedgerLine]{}, err
	}
	es, err := s.d.Repo.LedgerPage(ctx, f)
	if err != nil {
		return Page[CreatorLedgerLine]{}, apperror.Internal(err)
	}
	lines, err := s.adminLines(ctx, es)
	if err != nil {
		return Page[CreatorLedgerLine]{}, apperror.Internal(err)
	}
	page := Page[CreatorLedgerLine]{Items: lines}
	if len(es) == f.Limit {
		last := es[len(es)-1]
		page.NextCursor = repository.EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return page, nil
}

// ---------------------------------------------------------------------------
// Customers and content
// ---------------------------------------------------------------------------

// Customers lists a creator's bound customers by initials only.
func (s *CreatorService) Customers(ctx context.Context, id uuid.UUID, cursor string, limit int) (Page[CreatorCustomer], error) {
	cur, err := decodeCursor(cursor)
	if err != nil {
		return Page[CreatorCustomer]{}, err
	}
	if _, err := s.creator(ctx, id); err != nil {
		return Page[CreatorCustomer]{}, err
	}
	limit = clampPage(limit, 50, 100)
	rows, err := s.d.Repo.CustomersPage(ctx, id, cur, limit)
	if err != nil {
		return Page[CreatorCustomer]{}, apperror.Internal(err)
	}
	page := Page[CreatorCustomer]{Items: make([]CreatorCustomer, 0, len(rows))}
	for _, r := range rows {
		a := r.Attribution
		cc := CreatorCustomer{Initials: initials(r.Name), Source: a.Source, LinkLabel: r.LinkLabel, SignedUpAt: a.AttributedAt, WindowEndsAt: a.WindowEndsAt,
			Purchases: r.Purchases, RefundedPurchases: r.RefundedPurchases, TotalSpentCents: r.TotalSpentCents, Suspect: a.Suspect}
		if domain.ValidCreatorPlatform(r.LinkUTMSource) {
			cc.Platform = r.LinkUTMSource
		}
		page.Items = append(page.Items, cc)
	}
	if len(rows) == limit {
		last := rows[len(rows)-1].Attribution
		page.NextCursor = repository.EncodeCursor(last.CreatedAt, last.CustomerID.String())
	}
	return page, nil
}

// creatorRange resolves a content or dashboard range ("" is the last 30 days).
func (s *CreatorService) contentRange(from, to *time.Time) (time.Time, time.Time) {
	now := s.d.Clock.Now()
	f, t := now.AddDate(0, 0, -30), now.Add(time.Second)
	if from != nil {
		f = *from
	}
	if to != nil {
		t = *to
	}
	return f, t
}

// Content lists a creator's links with what each produced in a range.
func (s *CreatorService) Content(ctx context.Context, id uuid.UUID, from, to *time.Time) ([]CreatorContentRow, error) {
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	f, t := s.contentRange(from, to)
	links, err := s.d.Repo.LinksOf(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	stats, err := s.d.Repo.LinkStats(ctx, id, f, t)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	byLink := map[uuid.UUID]repository.CreatorLinkStats{}
	for _, st := range stats {
		if st.LinkID != nil {
			byLink[*st.LinkID] = st
		}
	}
	out := make([]CreatorContentRow, 0, len(links))
	for _, l := range links {
		st := byLink[l.ID]
		platform := ""
		if domain.ValidCreatorPlatform(l.UTMSource) {
			platform = l.UTMSource
		}
		out = append(out, CreatorContentRow{LinkID: l.ID, Label: l.Label, PostSlug: l.PostSlug, Platform: platform, URL: s.creatorURL(c.Slug, l.PostSlug),
			Clicks: st.Clicks, Signups: st.Signups, Paying: st.Paying, NetSalesCents: st.NetSalesCents, CreatedAt: l.CreatedAt})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Fraud flags
// ---------------------------------------------------------------------------

func (s *CreatorService) flagViews(ctx context.Context, fs []domain.CreatorFlag) ([]CreatorFlagView, error) {
	by := []uuid.UUID{}
	for _, f := range fs {
		if f.ResolvedBy != nil {
			by = append(by, *f.ResolvedBy)
		}
	}
	names, err := s.userNames(ctx, by)
	if err != nil {
		return nil, err
	}
	out := make([]CreatorFlagView, len(fs))
	for i, f := range fs {
		v := CreatorFlagView{ID: f.ID, Kind: f.Kind, Status: f.Status, Details: map[string]any(f.Details), CreatedAt: f.CreatedAt, ResolvedAt: f.ResolvedAt,
			ResolutionNote: f.ResolutionNote}
		if v.Details == nil {
			v.Details = map[string]any{}
		}
		if f.ResolvedBy != nil {
			if n, ok := names[*f.ResolvedBy]; ok {
				v.ResolvedBy = &UserRef{ID: *f.ResolvedBy, Name: n}
			}
		}
		out[i] = v
	}
	return out, nil
}

// Flags lists a creator's fraud flags.
func (s *CreatorService) Flags(ctx context.Context, id uuid.UUID) ([]CreatorFlagView, error) {
	if _, err := s.creator(ctx, id); err != nil {
		return nil, err
	}
	fs, err := s.d.Repo.FlagsOf(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out, err := s.flagViews(ctx, fs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return out, nil
}

// AllFlags lists the flags of every creator (the Fraud warnings page); status "" is every status.
func (s *CreatorService) AllFlags(ctx context.Context, status string) ([]CreatorFlagWithCreator, error) {
	if status != "" && status != domain.FlagOpen && status != domain.FlagCleared && status != domain.FlagConfirmed {
		return nil, apperror.Validation(map[string]string{"status": "Choose open, cleared or confirmed."})
	}
	fs, err := s.d.Repo.ListFlags(ctx, status, 200)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	views, err := s.flagViews(ctx, fs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ids := make([]uuid.UUID, 0, len(fs))
	for _, f := range fs {
		ids = append(ids, f.CreatorID)
	}
	refs, err := s.d.Repo.CreatorRefs(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]CreatorFlagWithCreator, len(fs))
	for i, f := range fs {
		ref := refs[f.CreatorID]
		out[i] = CreatorFlagWithCreator{CreatorFlagView: views[i], Creator: CreatorFlagCreator{ID: ref.ID, Name: ref.Name, Slug: ref.Slug}}
	}
	return out, nil
}

// CreatorFlagResolution is POST /admin/creator-flags/:id/resolve.
type CreatorFlagResolution struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// ResolveFlag clears or confirms an open flag (an open flag holds payouts).
func (s *CreatorService) ResolveFlag(ctx context.Context, flagID uuid.UUID, in CreatorFlagResolution) (*CreatorFlagView, error) {
	fields := map[string]string{}
	if in.Status != domain.FlagCleared && in.Status != domain.FlagConfirmed {
		fields["status"] = "Choose cleared or confirmed."
	}
	note := CleanLine(in.Note)
	if n := utf8.RuneCountInString(note); n < creatorNoteMin || n > creatorAdjustReasonMax {
		fields["note"] = fmt.Sprintf("Give a note of %d to %d characters.", creatorNoteMin, creatorAdjustReasonMax)
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	now := s.d.Clock.Now()
	var f *domain.CreatorFlag
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if f, err = s.d.Repo.FlagForUpdate(ctx, flagID); err != nil {
			return err
		}
		if f.Status != domain.FlagOpen {
			return apperror.InvalidState("This flag was already resolved.")
		}
		f.Status, f.ResolvedBy, f.ResolvedAt, f.ResolutionNote = in.Status, actor(ctx), &now, note
		return s.d.Repo.SaveFlag(ctx, f)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Flag")
	}
	s.record(ctx, "creator.flag_resolved", f.CreatorID, map[string]any{"flag_id": f.ID, "kind": f.Kind, "status": in.Status, "note": note})
	views, err := s.flagViews(ctx, []domain.CreatorFlag{*f})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &views[0], nil
}

// ManualFlag opens a manual hold on a creator's payouts.
func (s *CreatorService) ManualFlag(ctx context.Context, creatorID uuid.UUID, note string) (*CreatorFlagView, error) {
	note = CleanLine(note)
	if n := utf8.RuneCountInString(note); n < creatorNoteMin || n > creatorAdjustReasonMax {
		return nil, apperror.Validation(map[string]string{"note": fmt.Sprintf("Give a note of %d to %d characters.", creatorNoteMin, creatorAdjustReasonMax)})
	}
	if _, err := s.creator(ctx, creatorID); err != nil {
		return nil, err
	}
	now := s.d.Clock.Now()
	id := domain.NewID()
	f := &domain.CreatorFlag{ID: id, CreatorID: creatorID, Kind: domain.FlagManual, Status: domain.FlagOpen, Details: domain.JSONMap{"note": note},
		DedupeKey: "manual:" + id.String(), CreatedAt: now, UpdatedAt: now}
	if _, err := s.d.Repo.InsertFlag(ctx, f); err != nil {
		return nil, apperror.Internal(err)
	}
	s.record(ctx, "creator.flag_opened", creatorID, map[string]any{"kind": domain.FlagManual, "flag_id": f.ID, "note": note})
	views, err := s.flagViews(ctx, []domain.CreatorFlag{*f})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &views[0], nil
}

// ---------------------------------------------------------------------------
// Milestone sets
// ---------------------------------------------------------------------------

// MilestoneInput is one threshold of a set being saved.
type MilestoneInput struct {
	ThresholdCents  int64 `json:"threshold_cents"`
	BonusCents      int64 `json:"bonus_cents"`
	FeaturesCreator bool  `json:"features_creator"`
}

// MilestoneSetInput creates or replaces a milestone set.
type MilestoneSetInput struct {
	Name        string           `json:"name"`
	Milestones  []MilestoneInput `json:"milestones"`
	MakeDefault bool             `json:"make_default"`
}

func milestoneSetView(r repository.MilestoneSetRow) MilestoneSetView {
	v := MilestoneSetView{ID: r.Set.ID, Name: r.Set.Name, IsDefault: r.Set.IsDefault, Creators: r.Creators, Milestones: make([]MilestoneView, 0, len(r.Milestones))}
	for _, m := range r.Milestones {
		v.Milestones = append(v.Milestones, MilestoneView{ID: m.ID, ThresholdCents: m.ThresholdCents, BonusCents: m.BonusCents, FeaturesCreator: m.FeaturesCreator})
	}
	return v
}

// MilestoneSets lists the sets with the creators using each.
func (s *CreatorService) MilestoneSets(ctx context.Context) ([]MilestoneSetView, error) {
	rows, err := s.d.Repo.MilestoneSets(ctx)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]MilestoneSetView, len(rows))
	for i, r := range rows {
		out[i] = milestoneSetView(r)
	}
	return out, nil
}

// validateMilestones checks a set: 1 to 10 milestones, thresholds strictly ascending.
func validateMilestones(in MilestoneSetInput) (string, []domain.CreatorMilestone, map[string]string) {
	fields := map[string]string{}
	name := CleanLine(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		fields["name"] = "Use between 1 and 80 characters."
	}
	if len(in.Milestones) < 1 || len(in.Milestones) > 10 {
		fields["milestones"] = "Add between 1 and 10 milestones."
	}
	ms := make([]domain.CreatorMilestone, 0, len(in.Milestones))
	var prev int64
	for i, m := range in.Milestones {
		path := fmt.Sprintf("milestones.%d", i)
		if m.ThresholdCents <= 0 || m.ThresholdCents > 100_000_000_000 {
			fields[path+".threshold_cents"] = "Enter a threshold above zero."
		} else if m.ThresholdCents <= prev {
			fields[path+".threshold_cents"] = "Thresholds must increase."
		}
		if m.BonusCents < 0 || m.BonusCents > 100_000_000 {
			fields[path+".bonus_cents"] = "Enter a bonus between 0 and 1,000,000.00."
		}
		prev = max(prev, m.ThresholdCents)
		ms = append(ms, domain.CreatorMilestone{ID: domain.NewID(), ThresholdCents: m.ThresholdCents, BonusCents: m.BonusCents, FeaturesCreator: m.FeaturesCreator})
	}
	return name, ms, fields
}

// SaveMilestoneSet creates (id nil) or replaces a set. Thresholds already
// awarded keep their awards, whatever the set says afterwards.
func (s *CreatorService) SaveMilestoneSet(ctx context.Context, id *uuid.UUID, in MilestoneSetInput) (*MilestoneSetView, error) {
	name, ms, fields := validateMilestones(in)
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	now := s.d.Clock.Now()
	set := &domain.CreatorMilestoneSet{Name: name, CreatedAt: now, UpdatedAt: now}
	create := id == nil
	var before *MilestoneSetView
	if create {
		set.ID = domain.NewID()
	} else {
		cur, err := s.d.Repo.MilestoneSet(ctx, *id)
		if err != nil {
			return nil, mapRepoErr(err, "Milestone set")
		}
		set.ID, set.IsDefault = *id, cur.Set.IsDefault
		v := milestoneSetView(*cur)
		before = &v
	}
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		return s.d.Repo.SaveMilestoneSet(ctx, set, ms, in.MakeDefault, create)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Milestone set")
	}
	row, err := s.d.Repo.MilestoneSet(ctx, set.ID)
	if err != nil {
		return nil, mapRepoErr(err, "Milestone set")
	}
	view := milestoneSetView(*row)
	action, meta := "creator_milestone_set.created", map[string]any{"name": view.Name, "milestones": len(view.Milestones)}
	if !create {
		action, meta = "creator_milestone_set.updated", map[string]any{"before": before, "after": view}
	}
	s.recordTarget(ctx, action, "creator_milestone_set", set.ID.String(), meta)
	return &view, nil
}

// DeleteMilestoneSet removes an unused, non-default set (409 in_use otherwise).
func (s *CreatorService) DeleteMilestoneSet(ctx context.Context, id uuid.UUID) error {
	if err := s.d.Repo.DeleteMilestoneSet(ctx, id); err != nil {
		if err == repository.ErrInUse {
			return apperror.InUse()
		}
		return mapRepoErr(err, "Milestone set")
	}
	s.recordTarget(ctx, "creator_milestone_set.deleted", "creator_milestone_set", id.String(), nil)
	return nil
}

// ---------------------------------------------------------------------------
// Settings
// ---------------------------------------------------------------------------

// CreatorSettingsView is GET /admin/creators/settings: the setting plus the numbers beside it.
type CreatorSettingsView struct {
	CreatorProgramSetting
	FoundingSpotsUsed int64  `json:"founding_spots_used"`
	AgreementVersion  string `json:"agreement_version"`
}

// Settings returns the stored program setting for the admin.
func (s *CreatorService) Settings(ctx context.Context) (*CreatorSettingsView, error) {
	st, err := s.d.Site.StoredCreatorProgram(ctx)
	if err != nil {
		return nil, err
	}
	used, err := s.d.Repo.CountFoundingUsed(ctx, false)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &CreatorSettingsView{CreatorProgramSetting: *st, FoundingSpotsUsed: used, AgreementVersion: domain.CreatorAgreementVersion}, nil
}

// UpdateSettings replaces the program setting (stale versions are a 409).
func (s *CreatorService) UpdateSettings(ctx context.Context, in CreatorProgramInput) (*CreatorSettingsView, error) {
	if _, err := s.d.Site.UpdateCreatorProgram(ctx, in); err != nil {
		return nil, err
	}
	return s.Settings(ctx)
}

// payoutRefs finds the payouts of ledger lines (two reads for a whole page).
func (s *CreatorService) payoutRefs(ctx context.Context, lineIDs []uuid.UUID) (map[uuid.UUID]*CreatorLedgerPayoutRef, error) {
	out := map[uuid.UUID]*CreatorLedgerPayoutRef{}
	links, err := s.d.Repo.LinePayouts(ctx, lineIDs)
	if err != nil || len(links) == 0 {
		return out, err
	}
	ids := make([]uuid.UUID, 0, len(links))
	for _, pid := range links {
		ids = append(ids, pid)
	}
	payouts, err := s.d.Repo.PayoutsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	for line, pid := range links {
		if p, ok := payouts[pid]; ok {
			out[line] = &CreatorLedgerPayoutRef{ID: p.ID, Period: p.Period, Status: p.Status}
		}
	}
	return out, nil
}
