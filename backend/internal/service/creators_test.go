package service

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

func testCreatorService() *CreatorService {
	return &CreatorService{d: CreatorDeps{Cfg: CreatorSettings{CookieSecret: "test-secret-test-secret-test-secret-00"}}}
}

func TestCreatorCookieRoundTrip(t *testing.T) {
	s := testCreatorService()
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	in := CreatorCookie{CreatorID: uuid.New(), LinkID: uuid.New(), IssuedAt: now.Add(-2 * time.Hour)}
	v := s.SignCookie(in)
	got, ok := s.ParseCookie(v, now, 30*24*time.Hour)
	if !ok || got.CreatorID != in.CreatorID || got.LinkID != in.LinkID || !got.IssuedAt.Equal(in.IssuedAt.Truncate(time.Second)) {
		t.Fatalf("round trip: %+v %v", got, ok)
	}
	// Tampering, truncation, another secret, expiry and future dates are refused.
	parts := strings.Split(v, ".")
	forged := strings.Join(append(append([]string{}, parts[0], uuid.NewString()), parts[2:]...), ".")
	other := &CreatorService{d: CreatorDeps{Cfg: CreatorSettings{CookieSecret: "another-secret-another-secret-0000000"}}}
	for name, bad := range map[string]string{"forged creator": forged, "truncated": v[:len(v)-3], "empty": "", "garbage": "x.y.z", "wrong version": "v2." + strings.Join(parts[1:], ".")} {
		if _, ok := s.ParseCookie(bad, now, 30*24*time.Hour); ok {
			t.Errorf("%s must be refused", name)
		}
	}
	if _, ok := other.ParseCookie(v, now, 30*24*time.Hour); ok {
		t.Error("a cookie signed with another secret must be refused")
	}
	if _, ok := s.ParseCookie(v, now.Add(31*24*time.Hour), 30*24*time.Hour); ok {
		t.Error("an expired cookie must be refused")
	}
	if _, ok := s.ParseCookie(v, now.Add(-24*time.Hour), 30*24*time.Hour); ok {
		t.Error("a cookie from the future must be refused")
	}
}

func TestReachedMilestones(t *testing.T) {
	set := []domain.CreatorMilestone{{ThresholdCents: 50000}, {ThresholdCents: 100000}, {ThresholdCents: 250000}, {ThresholdCents: 500000}}
	got := reachedMilestones(set, 260000, map[int64]bool{50000: true})
	if len(got) != 2 || got[0].ThresholdCents != 100000 || got[1].ThresholdCents != 250000 {
		t.Fatalf("reached: %+v", got)
	}
	if got := reachedMilestones(set, 49999, nil); len(got) != 0 {
		t.Fatalf("below the first threshold: %+v", got)
	}
	if got := reachedMilestones(set, 500000, map[int64]bool{50000: true, 100000: true, 250000: true, 500000: true}); len(got) != 0 {
		t.Fatalf("all awarded: %+v", got)
	}
}

func TestNextMilestoneAndPortalState(t *testing.T) {
	set := []domain.CreatorMilestone{{ThresholdCents: 50000, BonusCents: 2500}, {ThresholdCents: 100000, BonusCents: 5000, FeaturesCreator: true}}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	awards := []domain.CreatorMilestoneAward{{ThresholdCents: 50000, BonusCents: 2500, AwardedAt: at}}
	st := portalMilestoneState(set, awards, 60000)
	if st.Next == nil || st.Next.ThresholdCents != 100000 || st.Next.RemainingCents != 40000 || !st.Next.FeaturesCreator {
		t.Fatalf("next: %+v", st.Next)
	}
	if st.Previous == nil || st.Previous.ThresholdCents != 50000 || !st.Previous.AwardedAt.Equal(at) {
		t.Fatalf("previous: %+v", st.Previous)
	}
	if len(st.All) != 2 || st.All[0].AwardedAt == nil || st.All[1].AwardedAt != nil {
		t.Fatalf("all: %+v", st.All)
	}
	done := portalMilestoneState(set, append(awards, domain.CreatorMilestoneAward{ThresholdCents: 100000, AwardedAt: at}), 120000)
	if done.Next != nil {
		t.Fatalf("every milestone awarded: next must be null, got %+v", done.Next)
	}
	views := milestoneViews(set, awards, 60000)
	if views[0].Progress != 1 || views[1].Progress != 0.6 {
		t.Fatalf("progress: %+v", views)
	}
}

func TestValidateMilestones(t *testing.T) {
	_, _, f := validateMilestones(MilestoneSetInput{Name: "Standard", Milestones: []MilestoneInput{{ThresholdCents: 100, BonusCents: 10}, {ThresholdCents: 200}}})
	if len(f) != 0 {
		t.Fatalf("valid set: %v", f)
	}
	_, _, f = validateMilestones(MilestoneSetInput{Name: " ", Milestones: []MilestoneInput{{ThresholdCents: 200}, {ThresholdCents: 200, BonusCents: -1}, {ThresholdCents: 0}}})
	for _, k := range []string{"name", "milestones.1.threshold_cents", "milestones.1.bonus_cents", "milestones.2.threshold_cents"} {
		if f[k] == "" {
			t.Errorf("expected an error for %s, got %v", k, f)
		}
	}
	_, _, f = validateMilestones(MilestoneSetInput{Name: "x"})
	if f["milestones"] == "" {
		t.Errorf("an empty set must be refused: %v", f)
	}
	many := make([]MilestoneInput, 11)
	for i := range many {
		many[i] = MilestoneInput{ThresholdCents: int64(i+1) * 100}
	}
	if _, _, f = validateMilestones(MilestoneSetInput{Name: "x", Milestones: many}); f["milestones"] == "" {
		t.Errorf("more than 10 milestones must be refused: %v", f)
	}
}

func TestValidateCreatorProgram(t *testing.T) {
	if f := validateCreatorProgram(defaultCreatorProgram(), nil); len(f) != 0 {
		t.Fatalf("the defaults must be valid: %v", f)
	}
	p := defaultCreatorProgram()
	p.Founding.CommissionBps = 10001
	p.Standard.WindowDays = 0
	p.PayoutDay = 29
	p.PayoutProvider = "paypal"
	p.CookieDays = 400
	p.Booking.StepMinutes = 7
	p.Booking.FirstSlot, p.Booking.LastSlot = "9am", "21:30"
	p.Fraud.CouponHosts = []string{"Bad Host", "ok.example.com"}
	p.ContactEmail = "not an email"
	p.PartnerAdvisorIDs = []uuid.UUID{uuid.Nil}
	f := validateCreatorProgram(p, nil)
	for _, k := range []string{"founding.commission_bps", "standard.window_days", "payout_day", "payout_provider", "cookie_days", "booking.step_minutes",
		"booking.first_slot", "fraud.coupon_hosts.0", "contact_email", "partner_advisor_ids.0"} {
		if f[k] == "" {
			t.Errorf("expected an error for %s, got %v", k, f)
		}
	}
	if f["fraud.coupon_hosts.1"] != "" {
		t.Errorf("a valid host must pass: %v", f)
	}
	p = defaultCreatorProgram()
	p.Booking.FirstSlot, p.Booking.LastSlot = "12:00", "10:00"
	if f := validateCreatorProgram(p, nil); f["booking.last_slot"] == "" {
		t.Errorf("a last slot before the first must be refused: %v", f)
	}
}

func TestNextPayoutDate(t *testing.T) {
	rome, _ := time.LoadLocation("Europe/Rome")
	cases := []struct {
		now  time.Time
		day  int
		want string
	}{
		{time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), 1, "2027-01-01"},
		{time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), 15, "2026-12-15"},
		{time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), 1, "2027-01-01"}, // already Jan 1 in Rome: the payout day itself
		{time.Date(2026, 12, 1, 8, 0, 0, 0, rome), 1, "2026-12-01"},
	}
	for _, c := range cases {
		if got := nextPayoutDate(c.now, c.day).Format("2006-01-02"); got != c.want {
			t.Errorf("nextPayoutDate(%v, %d) = %s, want %s", c.now, c.day, got, c.want)
		}
	}
}

func previewFixture() payoutInputs {
	return payoutInputs{creator: &domain.Creator{Status: domain.CreatorActive, TaxStatus: domain.TaxApproved}, program: defaultCreatorProgram(),
		balance: 10000, currency: "USD", now: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), available: true,
		account: &domain.CreatorPayoutAccount{Country: "US", Currency: "USD", Method: "ach"}}
}

func TestPayoutPreviewBlockers(t *testing.T) {
	if pv := payoutPreview(previewFixture()); len(pv.Blockers) != 0 || pv.AmountCents != 10000 || pv.MinimumCents != 2000 || len(pv.Checks) != 9 {
		t.Fatalf("ready creator: %+v", pv)
	}
	in := previewFixture()
	in.balance = 1500
	in.creator.TaxStatus = domain.TaxMissing
	in.account = nil
	in.flagged = true
	in.available = false
	pv := payoutPreview(in)
	want := []PayoutBlocker{BlockerBelowMinimum, BlockerTaxFormMissing, BlockerBankMissing, BlockerOpenFlags, BlockerProviderDown}
	if len(pv.Blockers) != len(want) {
		t.Fatalf("blockers: %v", pv.Blockers)
	}
	for i := range want {
		if pv.Blockers[i] != want[i] {
			t.Fatalf("blockers: %v, want %v", pv.Blockers, want)
		}
	}
	in = previewFixture()
	in.creator.TaxStatus = domain.TaxSubmitted
	if pv := payoutPreview(in); len(pv.Blockers) != 1 || pv.Blockers[0] != BlockerTaxFormInReview {
		t.Fatalf("a form in review: %v", pv.Blockers)
	}
	// Different bank details hold payouts for exactly payoutAccountCooldown.
	in = previewFixture()
	changed := in.now.Add(-payoutAccountCooldown + time.Minute)
	in.account.DetailsChangedAt = &changed
	if pv := payoutPreview(in); len(pv.Blockers) != 1 || pv.Blockers[0] != BlockerAccountRecentlyChanged {
		t.Fatalf("inside the cooldown: %v", pv.Blockers)
	}
	changed = in.now.Add(-payoutAccountCooldown)
	if pv := payoutPreview(in); len(pv.Blockers) != 0 {
		t.Fatalf("the cooldown is over: %v", pv.Blockers)
	}
	if h := portalNextPayout(PayoutPreview{Blockers: []PayoutBlocker{BlockerAccountRecentlyChanged}}); h.Status != PortalPayoutOnHold ||
		len(h.HoldReasons) != 1 || h.HoldReasons[0] != "account_recently_changed" {
		t.Fatalf("portal hold: %+v", h)
	}
	in = previewFixture()
	in.creator.Status = domain.CreatorInvited
	if pv := payoutPreview(in); len(pv.Blockers) != 1 || pv.Blockers[0] != BlockerInvited {
		t.Fatalf("an invited creator: %v", pv.Blockers)
	}
	in = previewFixture()
	in.account = &domain.CreatorPayoutAccount{Country: "FR", Currency: "EUR", Method: "international_wire"}
	in.program.PayoutProvider = PayoutProviderMercury
	pv = payoutPreview(in)
	if pv.MinimumCents != 5000 || len(pv.Blockers) != 1 || pv.Blockers[0] != BlockerRecipientMissing || pv.TargetCurrency != "EUR" {
		t.Fatalf("an international wire without a recipient: %+v", pv)
	}
}

func TestPortalNextPayout(t *testing.T) {
	cases := []struct {
		blockers []PayoutBlocker
		status   string
		holds    []string
	}{
		{nil, PortalPayoutScheduled, nil},
		{[]PayoutBlocker{BlockerBelowMinimum}, PortalPayoutBelowMinimum, nil},
		{[]PayoutBlocker{BlockerTaxFormMissing, BlockerBankMissing}, PortalPayoutOnHold, []string{"tax_form", "bank_details"}},
		{[]PayoutBlocker{BlockerOpenFlags, BlockerTaxFormInReview}, PortalPayoutOnHold, []string{"review"}},
		{[]PayoutBlocker{BlockerProviderDown}, PortalPayoutScheduled, nil},
		{[]PayoutBlocker{BlockerBelowMinimum, BlockerBankMissing}, PortalPayoutOnHold, []string{"bank_details"}},
	}
	for _, c := range cases {
		got := portalNextPayout(PayoutPreview{Blockers: c.blockers, Method: "ach"})
		if got.Status != c.status || strings.Join(got.HoldReasons, ",") != strings.Join(c.holds, ",") {
			t.Errorf("%v: status %s holds %v, want %s %v", c.blockers, got.Status, got.HoldReasons, c.status, c.holds)
		}
		if got.HoldReasons == nil {
			t.Errorf("%v: hold_reasons must be [] not null", c.blockers)
		}
	}
}

func TestClawbackMath(t *testing.T) {
	// A refund of half a 10.00 payment claws back half of the 2.00 commission;
	// the last partial refund takes exactly what is left.
	line := &domain.CreatorLedgerEntry{AmountCents: 200, NetCents: 1000, GrossCents: 1000}
	if got := domain.ProportionalCents(line.AmountCents, 500, 1000); got != 100 {
		t.Fatalf("half refund: %d", got)
	}
	if got := domain.ProportionalCents(line.AmountCents, 1000, 1000); got != 200 {
		t.Fatalf("full refund: %d", got)
	}
}

func TestEmailHintAndMailbox(t *testing.T) {
	if got := emailHint("maya.stone@example.com"); got != "m***@example.com" {
		t.Fatalf("hint: %q", got)
	}
	if emailHint("nonsense") != "" {
		t.Fatal("a malformed address has no hint")
	}
	if !SameMailOwner("Maya.Stone+x@gmail.com", "mayastone@gmail.com") {
		t.Fatal("plus-addressing and dots on gmail are the same mailbox")
	}
	if !SameMailOwner("a@studio.example", "b@studio.example") {
		t.Fatal("a shared non-public domain is the creator's own company")
	}
	if SameMailOwner("a@gmail.com", "b@gmail.com") {
		t.Fatal("different mailboxes on a public provider")
	}
}

func TestInitials(t *testing.T) {
	for in, want := range map[string]string{"Maya Rose Stone": "m. r.", "Émile": "é.", "": "", "  jo  ": "j."} {
		if got := initials(in); got != want {
			t.Errorf("initials(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMaskRef(t *testing.T) {
	if got := maskRef("pi_3QabcdefghXYZ8kd"); got != "pi_3Q…8kd" {
		t.Fatalf("mask: %q", got)
	}
	if maskRef("short") != "short" {
		t.Fatal("short refs stay as they are")
	}
}
