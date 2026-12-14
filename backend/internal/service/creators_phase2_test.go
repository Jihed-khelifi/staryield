package service

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

func at(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, italyZone)
}

func TestPayoutRunDueWindow(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		day  int
		want bool
	}{
		{"before the day", at(2027, 5, 31, 23, 59), 1, false},
		{"the day", at(2027, 6, 1, 0, 0), 1, true},
		{"catch-up day 2", at(2027, 6, 3, 23, 0), 1, true},
		{"after the catch-up", at(2027, 6, 4, 0, 0), 1, false},
		{"day 15", at(2027, 6, 15, 10, 0), 15, true},
		{"day 31 in a 30-day month counts as the 30th", at(2027, 6, 30, 8, 0), 31, true},
		{"day 30 in February is the 28th", at(2027, 2, 28, 8, 0), 30, true},
		{"day 30 in February, the 27th is early", at(2027, 2, 27, 8, 0), 30, false},
		{"the wall clock is Italy's: 23:30 UTC on the 31st is June 1st in Rome", time.Date(2027, 5, 31, 22, 30, 0, 0, time.UTC), 1, true},
	}
	for _, c := range cases {
		if got := payoutRunDue(c.now, c.day); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestPayoutPeriodIsTheItalyMonth(t *testing.T) {
	if got := payoutPeriod(time.Date(2027, 5, 31, 22, 30, 0, 0, time.UTC)); got != "2027-06" {
		t.Fatalf("22:30 UTC on May 31st is June in Rome: %s", got)
	}
	if got := payoutPeriod(time.Date(2027, 12, 31, 22, 59, 0, 0, time.UTC)); got != "2027-12" {
		t.Fatalf("got %s", got)
	}
	if got := payoutPeriod(time.Date(2027, 12, 31, 23, 0, 0, 0, time.UTC)); got != "2028-01" {
		t.Fatalf("got %s", got)
	}
}

func TestMinimumByCountry(t *testing.T) {
	p := CreatorProgram{MinPayoutUSCents: 2000, MinPayoutIntlCents: 5000}
	if minimumFor(p, &domain.CreatorPayoutAccount{Country: "US"}) != 2000 || minimumFor(p, &domain.CreatorPayoutAccount{Country: "DE"}) != 5000 || minimumFor(p, nil) != 2000 {
		t.Fatal("US creators use the US minimum, everyone else the international one")
	}
	if requiredTaxKind(&domain.CreatorPayoutAccount{Country: "US"}) != TaxKindW9 || requiredTaxKind(&domain.CreatorPayoutAccount{Country: "FR"}) != TaxKindW8BEN || requiredTaxKind(nil) != TaxKindW9 {
		t.Fatal("W-9 for the US, W-8BEN otherwise")
	}
}

func TestProviderPayoutIDDerivation(t *testing.T) {
	p := domain.CreatorPayout{ID: domain.NewID()}
	if providerPayoutID(p) != p.ID {
		t.Fatal("the first attempt uses the payout id")
	}
	p.ProviderRef = "txn:a"
	first := providerPayoutID(p)
	if first == p.ID || first != providerPayoutID(p) {
		t.Fatal("a retry after a recorded failure is a new, stable provider id")
	}
	p.ProviderRef = "txn:b"
	if providerPayoutID(p) == first {
		t.Fatal("a failure of the retry derives yet another id")
	}
}

func TestTaxStateFromForms(t *testing.T) {
	form := func(st string, kind string) domain.CreatorTaxForm {
		return domain.CreatorTaxForm{Status: st, Kind: kind}
	}
	cases := []struct {
		name    string
		forms   []domain.CreatorTaxForm
		current domain.CreatorTaxStatus
		want    domain.CreatorTaxStatus
		kind    string
	}{
		{"no forms keeps the status", nil, domain.TaxExternal, domain.TaxExternal, ""},
		{"approved newest", []domain.CreatorTaxForm{form(domain.TaxFormApproved, "w9")}, domain.TaxMissing, domain.TaxApproved, "w9"},
		{"submitted newest", []domain.CreatorTaxForm{form(domain.TaxFormSubmitted, "w8ben"), form(domain.TaxFormApproved, "w9")}, domain.TaxApproved, domain.TaxSubmitted, "w8ben"},
		{"rejected newest", []domain.CreatorTaxForm{form(domain.TaxFormRejected, "w9")}, domain.TaxSubmitted, domain.TaxRejected, "w9"},
		{"rejected keeps an external decision", []domain.CreatorTaxForm{form(domain.TaxFormRejected, "w9")}, domain.TaxExternal, domain.TaxExternal, ""},
	}
	for _, c := range cases {
		if got, kind := taxStateOf(c.forms, c.current); got != c.want || kind != c.kind {
			t.Errorf("%s: %s/%s", c.name, got, kind)
		}
	}
}

func TestTaxReminderDaysInItalyTime(t *testing.T) {
	for _, c := range []struct {
		now  time.Time
		want bool
	}{
		{at(2027, 6, 19, 23, 59), false},
		{at(2027, 6, 20, 0, 0), true},
		{at(2027, 6, 28, 12, 0), true},
		{at(2027, 6, 29, 0, 0), false},
		{time.Date(2027, 6, 19, 22, 30, 0, 0, time.UTC), true}, // 00:30 on the 20th in Rome (CEST)
		{time.Date(2027, 1, 19, 23, 30, 0, 0, time.UTC), true}, // 00:30 on the 20th in Rome (CET)
		{time.Date(2027, 1, 19, 22, 30, 0, 0, time.UTC), false},
		{at(2027, 3, 28, 12, 0), true}, // the spring-forward day is the 28th
	} {
		day, ok := taxReminderToday(c.now)
		if ok != c.want || ok && (day.Hour() != 0 || day.Location() != italyZone) {
			t.Errorf("%v: %v %v", c.now, ok, day)
		}
	}
}

var rules = CreatorBookingRules{DaysAhead: 1, MinNoticeHours: 0, FirstSlot: "02:00", LastSlot: "04:00", StepMinutes: 30}

func dayOf(t *testing.T, grid []slotDay, date string) slotDay {
	t.Helper()
	for _, d := range grid {
		if d.date == date {
			return d
		}
	}
	t.Fatalf("no slots on %s: %+v", date, grid)
	return slotDay{}
}

func TestSlotGridSkipsTheSpringForwardGap(t *testing.T) {
	// 2027-03-28: 02:00 CET jumps to 03:00 CEST; 02:00 and 02:30 do not exist.
	d := dayOf(t, slotGrid(time.Date(2027, 3, 27, 10, 0, 0, 0, time.UTC), rules), "2027-03-28")
	var got []string
	for _, s := range d.slots {
		got = append(got, s.Format(time.RFC3339))
	}
	want := []string{"2027-03-28T01:00:00Z", "2027-03-28T01:30:00Z", "2027-03-28T02:00:00Z"} // 03:00, 03:30, 04:00 CEST
	if len(got) != len(want) {
		t.Fatalf("slots: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slots: %v", got)
		}
	}
}

func TestSlotGridOffersTheRepeatedHourOnce(t *testing.T) {
	// 2027-10-31: 03:00 CEST falls back to 02:00 CET; 02:00-02:59 happens twice.
	d := dayOf(t, slotGrid(time.Date(2027, 10, 30, 10, 0, 0, 0, time.UTC), rules), "2027-10-31")
	if len(d.slots) != 5 {
		t.Fatalf("five wall-clock times, each once: %v", d.slots)
	}
	for i := 1; i < len(d.slots); i++ {
		if !d.slots[i].After(d.slots[i-1]) {
			t.Fatalf("slots are strictly increasing: %v", d.slots)
		}
	}
	for _, s := range d.slots {
		if s.Location() != time.UTC {
			t.Fatalf("slots are UTC instants: %v", s)
		}
	}
}

func TestSlotGridHonoursNoticeAndDays(t *testing.T) {
	r := CreatorBookingRules{DaysAhead: 3, MinNoticeHours: 12, FirstSlot: "10:00", LastSlot: "21:30", StepMinutes: 30}
	now := at(2027, 6, 10, 20, 0)
	grid := slotGrid(now, r)
	if len(grid) != 3 || grid[0].date != "2027-06-11" { // the 10th has no slot 12 hours out
		t.Fatalf("days: %v", len(grid))
	}
	earliest := now.Add(12 * time.Hour)
	for _, d := range grid {
		for _, s := range d.slots {
			if s.Before(earliest) {
				t.Fatalf("%v is inside the minimum notice", s)
			}
			if h := s.In(italyZone); h.Hour() < 10 || h.Hour() > 21 || h.Hour() == 21 && h.Minute() > 30 {
				t.Fatalf("%v is outside the booking hours", h)
			}
		}
	}
	if !isSlot(grid, grid[1].slots[3]) || isSlot(grid, grid[1].slots[3].Add(time.Minute)) {
		t.Fatal("isSlot matches grid instants only")
	}
	if slotGrid(now, CreatorBookingRules{DaysAhead: 3, FirstSlot: "bad", LastSlot: "21:30", StepMinutes: 30}) != nil {
		t.Fatal("bad rules give no grid")
	}
}

func TestFreeSlotsRemoveOverlaps(t *testing.T) {
	start := time.Date(2027, 6, 11, 8, 0, 0, 0, time.UTC)
	grid := []slotDay{{date: "2027-06-11", slots: []time.Time{start, start.Add(30 * time.Minute), start.Add(time.Hour), start.Add(90 * time.Minute)}}}
	taken := []domain.CreatorBooking{{StartsAt: start.Add(30 * time.Minute), DurationMinutes: 30}}
	creator := uuid.New()
	out := BookingOptions{Advisors: []PartnerAdvisor{{}}, Durations: []int{15, 30, 45, 60}}
	out.buildCalendar(grid, creator, taken)
	days := out.Days
	if len(days) != 1 || len(days[0].Slots) != 3 {
		t.Fatalf("only the booked slot disappears: %+v", days)
	}
	// With a 60-minute shortest reading the slot before also collides.
	out = BookingOptions{Advisors: []PartnerAdvisor{{}}, Durations: []int{60}}
	out.buildCalendar(grid, creator, taken)
	days = out.Days
	if len(days[0].Slots) != 2 {
		t.Fatalf("a long reading at 08:00 would run into the booking: %+v", days)
	}
}

func TestFarmingGroupsAndSpikeRule(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	c1, c2, c3 := uuid.New(), uuid.New(), uuid.New()
	groups := groupFarming([]repository.FarmingRow{
		{CreatorID: a, Kind: "ip", Key: "h1", CustomerID: c1}, {CreatorID: a, Kind: "ip", Key: "h1", CustomerID: c2},
		{CreatorID: a, Kind: "browser", Key: "b1", CustomerID: c1}, {CreatorID: b, Kind: "ip", Key: "h1", CustomerID: c3},
	})
	if len(groups) != 3 || len(groups[0].customers) != 2 || groups[0].creatorID != a || groups[2].creatorID != b {
		t.Fatalf("groups: %+v", groups)
	}
	for _, c := range []struct {
		name string
		row  repository.SpikeRow
		want bool
	}{
		{"over the percent", repository.SpikeRow{GrossCents: 1000, ReversedCents: 201, Reversed: 3}, true},
		{"exactly the percent", repository.SpikeRow{GrossCents: 1000, ReversedCents: 200, Reversed: 3}, false},
		{"too few payments", repository.SpikeRow{GrossCents: 1000, ReversedCents: 900, Reversed: 2}, false},
		{"no sales", repository.SpikeRow{}, false},
	} {
		if got := spikeExceeded(c.row, 20, 3); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestBookingCalendarReaderAndCreatorLimits(t *testing.T) {
	a, b, creator := uuid.New(), uuid.New(), uuid.New()
	start := time.Date(2027, 6, 11, 8, 0, 0, 0, time.UTC)
	slots := []time.Time{start, start.Add(30 * time.Minute), start.Add(time.Hour), start.Add(90 * time.Minute)}
	out := BookingOptions{Advisors: []PartnerAdvisor{{ID: a}, {ID: b}}, Durations: []int{15, 30, 45, 60}}
	out.buildCalendar([]slotDay{{date: "2027-06-11", slots: slots}}, creator, []domain.CreatorBooking{
		{PsychicID: a, StartsAt: slots[1], DurationMinutes: 30},
		{PsychicID: uuid.New(), CreatorID: creator, StartsAt: slots[3], DurationMinutes: 30},
	})
	if len(out.Days) != 1 || len(out.Days[0].Slots) != 3 {
		t.Fatalf("creator overlap: %+v", out.Days)
	}
	first, second := out.Advisors[0].MaxMinutes, out.Advisors[1].MaxMinutes
	iso := func(i int) string { return slots[i].Format(time.RFC3339) }
	if len(first) != 3 || first[iso(0)] != 30 || first[iso(1)] != 0 || first[iso(2)] != 30 || len(second) != 1 || second[iso(2)] != 30 {
		t.Fatalf("unexpected calendar restrictions: %v %v", first, second)
	}
}
