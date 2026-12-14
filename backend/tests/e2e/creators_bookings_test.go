package e2e

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/realtime"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// designate makes the advisor bookable: a commission at or above the program
// minimum and a place in the program's partner list.
func (w *creatorWorld) designate(psychic *client) uuid.UUID {
	w.e.t.Helper()
	id := psychic.user.ID
	if err := w.e.app.DB.Exec("UPDATE psychics SET advisor_commission_percent = 60, listed = true WHERE user_id = ?", id).Error; err != nil {
		w.e.t.Fatal(err)
	}
	w.setProgram(func(in *service.CreatorProgramInput) { in.PartnerAdvisorIDs = []uuid.UUID{id} })
	return id
}

func (w *creatorWorld) notifications(userID uuid.UUID, kind string) int64 {
	var n int64
	for i := 0; i < 40 && n == 0; i++ { // the dispatcher writes in small batches
		w.e.app.DB.Raw("SELECT count(*) FROM notifications WHERE user_id = ? AND kind = ?", userID, kind).Scan(&n)
		if n == 0 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	return n
}

func TestCreatorPartnerReadingBookingLifecycle(t *testing.T) {
	w := newCreatorWorld(t)
	w.e.ensurePacks()
	psychic := w.e.createPsychic(40)
	advisor := w.designate(psychic)
	acct, cr := w.invite() // 60 partner minutes
	_ = cr

	// Options: RFC 3339 UTC instants grouped by the Italy date.
	var opts service.BookingOptions
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &opts)
	if opts.Timezone != "Europe/Rome" || opts.MinutesLeft != 60 || len(opts.Advisors) != 1 || opts.Advisors[0].ID != advisor ||
		len(opts.Durations) != 4 || opts.Durations[0] != 15 || opts.Durations[3] != 60 || len(opts.Days) < 10 {
		t.Fatalf("options: %+v", opts)
	}
	for _, d := range opts.Days {
		for _, s := range d.Slots {
			at, err := time.Parse(time.RFC3339, s)
			if err != nil || at.Location() != time.UTC || s[len(s)-1] != 'Z' || at.In(rome).Format("2006-01-02") != d.Date {
				t.Fatalf("slot %q on %s", s, d.Date)
			}
			if at.Before(w.e.clock.Now().Add(12 * time.Hour)) {
				t.Fatalf("slot %q inside the minimum notice", s)
			}
		}
	}
	slot, _ := time.Parse(time.RFC3339, opts.Days[1].Slots[2])
	var one service.BookingOptions
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options?psychic_id="+advisor.String(), nil, &one)
	if len(one.Advisors) != 1 {
		t.Fatalf("narrowed options: %+v", one.Advisors)
	}
	if r := acct.call(http.MethodGet, "/api/v1/me/creator/booking-options?psychic_id="+uuid.NewString(), nil); r.status != http.StatusConflict || r.errCode(t) != "advisor_unavailable" {
		t.Fatalf("unknown advisor: %d", r.status)
	}

	// Create: validation, replay, overlap, not enough minutes.
	key := uniq("bk-")
	in := map[string]any{"psychic_id": advisor, "starts_at": slot.Format(time.RFC3339), "duration_minutes": 30, "note": "Career question", "idempotency_key": key}
	var b service.CreatorBookingView
	acct.must(http.StatusCreated, http.MethodPost, "/api/v1/me/creator/bookings", in, &b)
	if b.Status != "booked" || b.DurationMinutes != 30 || !b.StartsAt.Equal(slot) || b.CanStart || b.Advisor.ID != advisor {
		t.Fatalf("booking: %+v", b)
	}
	var replay service.CreatorBookingView
	acct.must(http.StatusCreated, http.MethodPost, "/api/v1/me/creator/bookings", in, &replay)
	if replay.ID != b.ID {
		t.Fatal("a replayed key must answer the same booking")
	}
	if w.notifications(advisor, "creator_booking.created") != 1 {
		t.Fatal("the advisor is notified once")
	}
	bad := map[string]any{"psychic_id": advisor, "starts_at": slot.Add(7 * time.Minute).Format(time.RFC3339), "duration_minutes": 30, "idempotency_key": uniq("bk-")}
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings", bad); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("an off-grid time: %d", r.status)
	}
	bad["starts_at"], bad["duration_minutes"] = slot.Format(time.RFC3339), 20
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings", bad); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("a bad duration: %d", r.status)
	}
	bad["duration_minutes"] = 15
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings", bad); r.status != http.StatusConflict || r.errCode(t) != "slot_taken" {
		t.Fatalf("the same slot twice (creator): %d", r.status)
	}
	other, _ := w.invite()
	if r := other.call(http.MethodPost, "/api/v1/me/creator/bookings", bad); r.status != http.StatusConflict || r.errCode(t) != "slot_taken" {
		t.Fatalf("the same slot (another creator): %d", r.status)
	}
	var after service.BookingOptions
	other.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &after)
	if len(after.Advisors) != 1 || after.Advisors[0].MaxMinutes[slot.Add(-30*time.Minute).Format(time.RFC3339)] != 30 {
		t.Fatal("the preceding start should only offer durations that fit before the booking")
	}
	for _, d := range after.Days {
		for _, s := range d.Slots {
			if s == slot.Format(time.RFC3339) {
				t.Fatal("a taken slot is still offered")
			}
		}
	}
	big := map[string]any{"psychic_id": advisor, "starts_at": opts.Days[3].Slots[0], "duration_minutes": 60, "idempotency_key": uniq("bk-")}
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings", big); r.status != http.StatusConflict || r.errCode(t) != "not_enough_minutes" {
		t.Fatalf("30 booked + 60 asked of 60: %d", r.status)
	}
	var cur service.BookingOptions
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &cur)
	if cur.MinutesLeft != 30 || len(cur.Durations) != 2 {
		t.Fatalf("minutes reserved by the booking: %+v", cur)
	}

	// Cancel releases the minutes and the slot; a stranger cannot touch it.
	if r := other.call(http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/cancel", map[string]any{}); r.status != http.StatusNotFound {
		t.Fatalf("a stranger cancels: %d", r.status)
	}
	acct.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/cancel", map[string]any{"reason": "Changed plans"}, &b)
	if b.Status != "cancelled" || w.notifications(advisor, "creator_booking.cancelled") != 1 {
		t.Fatalf("cancelled: %+v", b)
	}
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &cur)
	if cur.MinutesLeft != 60 {
		t.Fatalf("minutes released: %+v", cur)
	}
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/cancel", map[string]any{}); r.status != http.StatusConflict {
		t.Fatalf("cancelling twice: %d", r.status)
	}

	// Book again: starting is only possible in the window around the start.
	in["idempotency_key"] = uniq("bk-")
	acct.must(http.StatusCreated, http.MethodPost, "/api/v1/me/creator/bookings", in, &b)
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/start", nil); r.status != http.StatusConflict {
		t.Fatalf("too early: %d", r.status)
	}
	w.e.clock.Set(slot.Add(-5 * time.Minute))
	acct.refresh()
	psychic.refresh()
	pws := psychic.goOnline()
	cws := acct.connect("")
	var started struct {
		SessionID uuid.UUID `json:"session_id"`
	}
	acct.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/start", nil, &started)
	var again struct {
		SessionID uuid.UUID `json:"session_id"`
	}
	acct.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/start", nil, &again)
	if started.SessionID == uuid.Nil || again.SessionID != started.SessionID {
		t.Fatalf("starting twice must reuse the live session: %v %v", started, again)
	}
	pws.waitFor(realtime.EventSessionRequested, 5*time.Second)
	cws.mustAck(realtime.FrameSessionJoin, map[string]any{"session_id": started.SessionID})
	psychic.must(http.StatusOK, http.MethodPost, "/api/v1/chat/sessions/"+started.SessionID.String()+"/accept", nil, nil)
	pws.mustAck(realtime.FrameSessionJoin, map[string]any{"session_id": started.SessionID})
	cws.waitFor(realtime.EventSessionStarted, 5*time.Second)
	pws.waitFor(realtime.EventSessionStarted, 5*time.Second)

	var sess service.SessionView
	psychic.must(http.StatusOK, http.MethodGet, "/api/v1/chat/sessions/"+started.SessionID.String(), nil, &sess)
	if sess.Partner == nil || sess.Partner.BookingID != b.ID || sess.Partner.MinutesTotal != 30 || sess.Partner.MinutesLeft != 29 {
		t.Fatalf("the advisor sees the partner reading: %+v", sess.Partner)
	}
	var used, granted int
	w.e.app.DB.Raw("SELECT reading_minutes_used, reading_minutes_granted FROM creators WHERE id = ?", cr.ID).Row().Scan(&used, &granted)
	if used != 1 || granted != 60 {
		t.Fatalf("the first minute is counted: used %d granted %d", used, granted)
	}
	var wallet struct{ Balance, Free int64 }
	w.e.app.DB.Raw("SELECT balance, free_minutes AS free FROM wallets WHERE user_id = ?", acct.user.ID).Scan(&wallet)
	if wallet.Balance != 0 {
		t.Fatalf("the creator's wallet is untouched: %+v", wallet)
	}
	var sold int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE creator_id = ? AND kind = 'commission'", cr.ID).Scan(&sold)
	if sold != 0 {
		t.Fatalf("a partner reading is never a sale: %d", sold)
	}

	// The advisor ends the reading: the booking completes.
	psychic.must(http.StatusOK, http.MethodPost, "/api/v1/chat/sessions/"+started.SessionID.String()+"/end", nil, nil)
	var list struct {
		Items []service.CreatorBookingView `json:"items"`
	}
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/bookings", nil, &list)
	var completed bool
	for _, v := range list.Items {
		completed = completed || v.ID == b.ID && v.Status == "completed" && v.SessionID != nil
	}
	if !completed {
		t.Fatalf("bookings: %+v", list.Items)
	}
}

func TestCreatorBookingExpiresToMissed(t *testing.T) {
	w := newCreatorWorld(t)
	psychic := w.e.createPsychic(40)
	advisor := w.designate(psychic)
	acct, cr := w.invite()
	var opts service.BookingOptions
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &opts)
	slot, _ := time.Parse(time.RFC3339, opts.Days[1].Slots[0])
	var b service.CreatorBookingView
	acct.must(http.StatusCreated, http.MethodPost, "/api/v1/me/creator/bookings",
		map[string]any{"psychic_id": advisor, "starts_at": slot.Format(time.RFC3339), "duration_minutes": 45, "idempotency_key": uniq("bk-")}, &b)
	w.e.clock.Set(slot.Add(20 * time.Minute)) // the start window (15 minutes) has passed
	acct.refresh()
	if err := w.e.app.Services.Creators.ExpireBookings(t.Context()); err != nil {
		t.Fatal(err)
	}
	var status string
	w.e.app.DB.Raw("SELECT status FROM creator_bookings WHERE id = ?", b.ID).Scan(&status)
	if status != "missed" {
		t.Fatalf("status %q", status)
	}
	var left service.BookingOptions
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &left)
	if left.MinutesLeft != 60 {
		t.Fatalf("a missed reading frees its minutes: %+v", left)
	}
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/bookings/"+b.ID.String()+"/start", nil); r.status != http.StatusConflict {
		t.Fatalf("starting a missed booking: %d", r.status)
	}
	_ = cr
}

// bookSlot books a 30-minute reading at one of the creator's offered slots.
func (w *creatorWorld) bookSlot(acct *client, advisor uuid.UUID, day, slotIdx int) (service.CreatorBookingView, time.Time) {
	w.e.t.Helper()
	var opts service.BookingOptions
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &opts)
	slot, _ := time.Parse(time.RFC3339, opts.Days[day].Slots[slotIdx])
	var b service.CreatorBookingView
	acct.must(http.StatusCreated, http.MethodPost, "/api/v1/me/creator/bookings",
		map[string]any{"psychic_id": advisor, "starts_at": slot.Format(time.RFC3339), "duration_minutes": 30, "idempotency_key": uniq("bk-")}, &b)
	return b, slot
}

func TestCreatorStartBookingAfterCancelAndConcurrently(t *testing.T) {
	w := newCreatorWorld(t)
	w.e.ensurePacks()
	psychic := w.e.createPsychic(40)
	advisor := w.designate(psychic)
	acct, _ := w.invite()
	a, slotA := w.bookSlot(acct, advisor, 1, 0)
	b, _ := w.bookSlot(acct, advisor, 1, 3)
	w.e.clock.Set(slotA.Add(-5 * time.Minute))
	acct.refresh()
	psychic.refresh()
	psychic.goOnline()
	start := func(id uuid.UUID) response {
		return acct.call(http.MethodPost, "/api/v1/me/creator/bookings/"+id.String()+"/start", nil)
	}
	cancel := func(id uuid.UUID) response {
		return acct.call(http.MethodPost, "/api/v1/me/creator/bookings/"+id.String()+"/cancel", map[string]any{})
	}
	sessions := func(id uuid.UUID) (n int64) {
		w.e.app.DB.Raw("SELECT count(*) FROM chat_sessions WHERE creator_booking_id = ?", id).Scan(&n)
		return n
	}

	// Start after cancel: refused, and no session exists.
	if r := cancel(a.ID); r.status != http.StatusOK {
		t.Fatalf("cancel: %d %s", r.status, r.body)
	}
	if r := start(a.ID); r.status != http.StatusConflict || sessions(a.ID) != 0 {
		t.Fatalf("start after cancel: %d %s sessions %d", r.status, r.body, sessions(a.ID))
	}

	// Start and cancel at the same time (b is inside its window only if it starts within 10 minutes: move to it).
	var bSlot time.Time
	w.e.app.DB.Raw("SELECT starts_at FROM creator_bookings WHERE id = ?", b.ID).Scan(&bSlot)
	w.e.clock.Set(bSlot.Add(-5 * time.Minute))
	acct.refresh()
	psychic.refresh()
	psychic.goOnline()
	var wg sync.WaitGroup
	var rs, rc response
	wg.Add(2)
	go func() { defer wg.Done(); rs = start(b.ID) }()
	go func() { defer wg.Done(); rc = cancel(b.ID) }()
	wg.Wait()
	var status string
	w.e.app.DB.Raw("SELECT status FROM creator_bookings WHERE id = ?", b.ID).Scan(&status)
	switch {
	case rc.status == http.StatusOK && status == "cancelled":
		if sessions(b.ID) != 0 || rs.status == http.StatusOK {
			t.Fatalf("cancelled but started: start %d sessions %d", rs.status, sessions(b.ID))
		}
	case rc.status == http.StatusConflict && status == "booked":
		if rs.status != http.StatusOK || sessions(b.ID) != 1 {
			t.Fatalf("started, so cancel is refused: start %d %s sessions %d", rs.status, rs.body, sessions(b.ID))
		}
	default:
		t.Fatalf("start %d, cancel %d, booking %s", rs.status, rc.status, status)
	}
}

func TestCreatorStartBookingRefusedOnceAnAttemptBilled(t *testing.T) {
	w := newCreatorWorld(t)
	w.e.ensurePacks()
	psychic := w.e.createPsychic(40)
	advisor := w.designate(psychic)
	acct, _ := w.invite()
	b, slot := w.bookSlot(acct, advisor, 1, 0)
	w.e.clock.Set(slot.Add(-5 * time.Minute))
	acct.refresh()
	psychic.refresh()
	psychic.goOnline()
	path := "/api/v1/me/creator/bookings/" + b.ID.String() + "/start"
	var first, again struct {
		SessionID uuid.UUID `json:"session_id"`
	}
	acct.must(http.StatusOK, http.MethodPost, path, nil, &first)
	acct.must(http.StatusOK, http.MethodPost, path, nil, &again)
	var n int64
	w.e.app.DB.Raw("SELECT count(*) FROM chat_sessions WHERE creator_booking_id = ?", b.ID).Scan(&n)
	if first.SessionID == uuid.Nil || again.SessionID != first.SessionID || n != 1 {
		t.Fatalf("a live attempt is returned again, never duplicated: %v %v sessions %d", first, again, n)
	}
	// The attempt ended after billing minutes (the booking is not completed yet): no new attempt.
	w.e.app.DB.Exec("UPDATE chat_sessions SET status = 'ended', billed_minutes = 1 WHERE id = ?", first.SessionID)
	if r := acct.call(http.MethodPost, path, nil); r.status != http.StatusConflict {
		t.Fatalf("a billed attempt is final: %d %s", r.status, r.body)
	}
	w.e.app.DB.Raw("SELECT count(*) FROM chat_sessions WHERE creator_booking_id = ?", b.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("no second session: %d", n)
	}
	// An attempt that ended unanswered (nothing billed) may be tried again.
	w.e.app.DB.Exec("UPDATE chat_sessions SET status = 'expired', billed_minutes = 0 WHERE id = ?", first.SessionID)
	var retry struct {
		SessionID uuid.UUID `json:"session_id"`
	}
	acct.must(http.StatusOK, http.MethodPost, path, nil, &retry)
	if retry.SessionID == uuid.Nil || retry.SessionID == first.SessionID {
		t.Fatalf("retry after an unanswered attempt: %v", retry)
	}
}
