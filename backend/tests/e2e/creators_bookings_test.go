package e2e

import (
	"net/http"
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
	if err := w.e.app.DB.Exec("UPDATE psychics SET commission_percent = 40, listed = true WHERE user_id = ?", id).Error; err != nil {
		w.e.t.Fatal(err)
	}
	var cur service.CreatorSettingsView
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/settings", nil, &cur)
	in := service.CreatorProgramInput{CreatorProgram: cur.CreatorProgram, Version: &cur.Version}
	in.PartnerAdvisorIDs = []uuid.UUID{id}
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/settings", in, nil)
	w.e.t.Cleanup(func() { // the settings row is shared by the tests of a database
		w.e.app.DB.Exec(`UPDATE site_settings SET value = jsonb_set(value, '{partner_advisor_ids}', '[]'::jsonb), version = version + 1 WHERE key = 'creator_program'`)
	})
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
