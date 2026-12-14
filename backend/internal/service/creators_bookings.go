package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// Partner readings (docs/creator-program.md §1 Reading credits, §5, §7): a
// creator books a live chat with a designated advisor in Europe/Rome time;
// starting it requests a sponsored session (ChatService.RequestPartnerSession),
// whose billed minutes count against creators.reading_minutes_used.

const (
	bookingNoteMax     = 500
	bookingReasonMax   = 200
	bookingListLimit   = 100
	bookingExpireBatch = 500
	// bookingTimezone is what the options answer names.
	bookingTimezone = "Europe/Rome"
)

// bookingDurations are the lengths a creator can book, in minutes.
var bookingDurations = []int{15, 30, 45, 60}

// PartnerAdvisor is a designated advisor a creator can book.
type PartnerAdvisor struct {
	// Sparse exceptions to the common calendar. Zero hides a start for this reader.
	MaxMinutes map[string]int `json:"max_minutes,omitempty"`
	ID         uuid.UUID      `json:"id"`
	Slug       string         `json:"slug"`
	Name       string         `json:"name"`
	Headline   string         `json:"headline"`
	ImageURL   string         `json:"image_url"`
	Skills     []string       `json:"skills"`
}

// BookingDay is a day (Italy date) with its free slots as RFC 3339 UTC instants.
type BookingDay struct {
	Date  string   `json:"date"`
	Slots []string `json:"slots"`
}

// BookingOptions is GET /me/creator/booking-options.
type BookingOptions struct {
	Advisors    []PartnerAdvisor `json:"advisors"`
	Days        []BookingDay     `json:"days"`
	Durations   []int            `json:"durations"`
	MinutesLeft int              `json:"minutes_left"`
	Timezone    string           `json:"timezone"`
}

// BookingAdvisorRef names the advisor of a booking.
type BookingAdvisorRef struct {
	ID       uuid.UUID `json:"id"`
	Slug     string    `json:"slug"`
	Name     string    `json:"name"`
	ImageURL string    `json:"image_url"`
}

// CreatorBookingView is a booking as the creator sees it.
type CreatorBookingView struct {
	ID              uuid.UUID         `json:"id"`
	Advisor         BookingAdvisorRef `json:"advisor"`
	StartsAt        time.Time         `json:"starts_at"`
	DurationMinutes int               `json:"duration_minutes"`
	Note            string            `json:"note"`
	Status          string            `json:"status"`
	CanStart        bool              `json:"can_start"`
	SessionID       *uuid.UUID        `json:"session_id,omitempty"`
}

// BookingInput is POST /me/creator/bookings.
type BookingInput struct {
	PsychicID       uuid.UUID `json:"psychic_id"`
	StartsAt        time.Time `json:"starts_at"`
	DurationMinutes int       `json:"duration_minutes"`
	Note            string    `json:"note"`
	IdempotencyKey  string    `json:"idempotency_key"`
}

// ---------------------------------------------------------------------------
// Slots (pure)
// ---------------------------------------------------------------------------

// parseClock reads "HH:MM".
func parseClock(s string) (int, int, bool) {
	h, m, ok := strings.Cut(s, ":")
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if !ok || err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, 0, false
	}
	return hh, mm, true
}

// slotDay is one Italy day of bookable instants.
type slotDay struct {
	date  string
	slots []time.Time
}

// slotGrid lists the bookable start instants: each day from today for
// DaysAhead days, from FirstSlot to LastSlot every StepMinutes (Italy time),
// at least MinNoticeHours from now. A local time that does not exist (the
// spring-forward gap) is skipped; one that exists twice (the autumn
// fall-back hour) is offered once, at its first instant.
func slotGrid(now time.Time, r CreatorBookingRules) []slotDay {
	fh, fm, ok1 := parseClock(r.FirstSlot)
	lh, lm, ok2 := parseClock(r.LastSlot)
	if !ok1 || !ok2 || r.StepMinutes < 5 || r.DaysAhead < 1 {
		return nil
	}
	earliest := now.Add(time.Duration(r.MinNoticeHours) * time.Hour)
	today := now.In(italyZone)
	var out []slotDay
	for d := 0; d <= r.DaysAhead; d++ {
		day := time.Date(today.Year(), today.Month(), today.Day()+d, 0, 0, 0, 0, italyZone)
		first := time.Date(day.Year(), day.Month(), day.Day(), fh, fm, 0, 0, italyZone)
		last := time.Date(day.Year(), day.Month(), day.Day(), lh, lm, 0, 0, italyZone)
		sd := slotDay{date: day.Format("2006-01-02")}
		for minutes := 0; ; minutes += r.StepMinutes {
			wallH, wallM := fh*60+fm+minutes, 0
			if wallH > lh*60+lm {
				break
			}
			wallH, wallM = wallH/60, wallH%60
			t := time.Date(day.Year(), day.Month(), day.Day(), wallH, wallM, 0, 0, italyZone)
			if t.Hour() != wallH || t.Minute() != wallM || t.Before(first) || t.After(last) || t.Before(earliest) {
				continue
			}
			sd.slots = append(sd.slots, t.UTC())
		}
		if len(sd.slots) > 0 {
			out = append(out, sd)
		}
	}
	return out
}

// isSlot reports whether t is one of the grid's instants.
func isSlot(grid []slotDay, t time.Time) bool {
	for _, d := range grid {
		for _, s := range d.slots {
			if s.Equal(t) {
				return true
			}
		}
	}
	return false
}

// A cursor advances once per reservation over the chronological grid. BookedBetween
// returns only times and IDs in start order. Never send booking details to the browser.
type busyCalendar []domain.CreatorBooking

func (cal *busyCalendar) available(start time.Time, durations []int) int {
	for len(*cal) > 0 {
		next := (*cal)[0]
		if next.StartsAt.Add(time.Duration(next.DurationMinutes) * time.Minute).After(start) {
			for i := len(durations) - 1; i >= 0; i-- {
				if !start.Add(time.Duration(durations[i]) * time.Minute).After(next.StartsAt) {
					return durations[i]
				}
			}
			return 0
		}
		*cal = (*cal)[1:]
	}
	return durations[len(durations)-1]
}

// Keep one calendar for all readers, with only shorter or unavailable starts
// marked per reader. The creator's own conflicts apply even if their previous
// reader has since been removed from the program.
func (out *BookingOptions) buildCalendar(grid []slotDay, creator uuid.UUID, taken []domain.CreatorBooking) {
	var own busyCalendar
	byID := make(map[uuid.UUID]busyCalendar)
	for _, b := range taken {
		if b.CreatorID == creator {
			own = append(own, b)
		} else {
			byID[b.PsychicID] = append(byID[b.PsychicID], b)
		}
	}
	calendars := make([]busyCalendar, len(out.Advisors))
	limits := make([]int, len(out.Advisors))
	for i, a := range out.Advisors {
		calendars[i] = byID[a.ID]
	}
	longest := out.Durations[len(out.Durations)-1]
	for _, d := range grid {
		day := BookingDay{Date: d.date}
		for _, start := range d.slots {
			capMinutes := own.available(start, out.Durations)
			if capMinutes == 0 {
				continue
			}
			anyFree := false
			for i := range calendars {
				limits[i] = min(capMinutes, calendars[i].available(start, out.Durations))
				anyFree = anyFree || limits[i] > 0
			}
			if !anyFree {
				continue
			}
			iso := start.Format(time.RFC3339)
			day.Slots = append(day.Slots, iso)
			for i, limit := range limits {
				if limit == longest {
					continue
				}
				a := &out.Advisors[i]
				if a.MaxMinutes == nil {
					a.MaxMinutes = make(map[string]int)
				}
				a.MaxMinutes[iso] = limit
			}
		}
		if len(day.Slots) > 0 {
			out.Days = append(out.Days, day)
		}
	}
}

// ---------------------------------------------------------------------------
// Advisors and views
// ---------------------------------------------------------------------------

// partnerAdvisors returns the advisors a creator can book: the program's
// list, active and listed, with a commission at or above the program's minimum.
func (s *CreatorService) partnerAdvisors(ctx context.Context, program CreatorProgram) ([]domain.Psychic, error) {
	if s.d.Psychics == nil || len(program.PartnerAdvisorIDs) == 0 {
		return nil, nil
	}
	ok, err := s.d.Psychics.PartnerEligible(ctx, program.PartnerAdvisorIDs, program.PartnerMinAdvisorCommissionPct)
	if err != nil || len(ok) == 0 {
		return nil, err
	}
	ps, err := s.d.Psychics.GetByUserIDs(ctx, ok)
	if err != nil {
		return nil, err
	}
	out := ps[:0]
	for _, p := range ps {
		if p.Listed {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].SortOrder < out[j].SortOrder || out[i].SortOrder == out[j].SortOrder && out[i].Name < out[j].Name
	})
	return out, nil
}

// minutesLeft is what a creator can still book: granted minus used minus
// the booked readings still to come.
func (s *CreatorService) minutesLeft(ctx context.Context, c *domain.Creator) (int, error) {
	reserved, err := s.d.Repo.ReservedMinutes(ctx, c.ID)
	if err != nil {
		return 0, err
	}
	return max(c.ReadingMinutesGranted-c.ReadingMinutesUsed-reserved, 0), nil
}

// BookingOptions answers GET /me/creator/booking-options. psychicID (optional)
// narrows the slots to one advisor's free ones; without it a slot is listed
// when any designated advisor is free.
func (s *CreatorService) BookingOptions(ctx context.Context, userID uuid.UUID, psychicID *uuid.UUID) (*BookingOptions, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	program := s.program(ctx)
	advisors, err := s.partnerAdvisors(ctx, program)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	left, err := s.minutesLeft(ctx, c)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := &BookingOptions{Advisors: []PartnerAdvisor{}, Days: []BookingDay{}, Durations: []int{}, MinutesLeft: left, Timezone: bookingTimezone}
	ids := []uuid.UUID{}
	for _, p := range advisors {
		if psychicID != nil && p.UserID != *psychicID {
			continue
		}
		out.Advisors = append(out.Advisors, PartnerAdvisor{ID: p.UserID, Slug: p.Slug, Name: p.Name, Headline: p.Headline, ImageURL: p.ImageURL, Skills: []string(p.Skills)})
		ids = append(ids, p.UserID)
	}
	if psychicID != nil && len(ids) == 0 {
		return nil, apperror.AdvisorUnavailable()
	}
	for _, d := range bookingDurations {
		if d <= left {
			out.Durations = append(out.Durations, d)
		}
	}
	if len(ids) == 0 || len(out.Durations) == 0 || c.Status != domain.CreatorActive {
		return out, nil
	}
	now := s.d.Clock.Now()
	grid := slotGrid(now, program.Booking)
	if len(grid) == 0 {
		return out, nil
	}
	taken, err := s.d.Repo.BookedBetween(ctx, c.ID, ids, grid[0].slots[0].Add(-2*time.Hour), grid[len(grid)-1].slots[len(grid[len(grid)-1].slots)-1].Add(time.Duration(bookingDurations[len(bookingDurations)-1])*time.Minute))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out.buildCalendar(grid, c.ID, taken)
	return out, nil
}

// bookingViews builds views for bookings (one advisor query).
func (s *CreatorService) bookingViews(ctx context.Context, bs []domain.CreatorBooking) ([]CreatorBookingView, error) {
	ids := make([]uuid.UUID, 0, len(bs))
	for _, b := range bs {
		ids = append(ids, b.PsychicID)
	}
	byID := map[uuid.UUID]domain.Psychic{}
	if s.d.Psychics != nil && len(ids) > 0 {
		ps, err := s.d.Psychics.GetByUserIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, p := range ps {
			byID[p.UserID] = p
		}
	}
	now := s.d.Clock.Now()
	out := make([]CreatorBookingView, len(bs))
	for i, b := range bs {
		p := byID[b.PsychicID]
		out[i] = CreatorBookingView{ID: b.ID, Advisor: BookingAdvisorRef{ID: b.PsychicID, Slug: p.Slug, Name: p.Name, ImageURL: p.ImageURL}, StartsAt: b.StartsAt,
			DurationMinutes: b.DurationMinutes, Note: b.Note, Status: b.Status, CanStart: b.CanStart(now), SessionID: b.SessionID}
	}
	return out, nil
}

func (s *CreatorService) bookingView(ctx context.Context, b *domain.CreatorBooking) (*CreatorBookingView, error) {
	vs, err := s.bookingViews(ctx, []domain.CreatorBooking{*b})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &vs[0], nil
}

// MyBookings answers GET /me/creator/bookings: upcoming first, then the past.
func (s *CreatorService) MyBookings(ctx context.Context, userID uuid.UUID) ([]CreatorBookingView, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	bs, err := s.d.Repo.BookingsOfCreator(ctx, c.ID, bookingListLimit)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	now := s.d.Clock.Now()
	upcoming := func(b domain.CreatorBooking) bool {
		return b.Status == domain.BookingBooked && b.StartsAt.Add(domain.BookingStartAfter).After(now)
	}
	sort.SliceStable(bs, func(i, j int) bool {
		ui, uj := upcoming(bs[i]), upcoming(bs[j])
		switch {
		case ui != uj:
			return ui
		case ui:
			return bs[i].StartsAt.Before(bs[j].StartsAt)
		}
		return bs[i].StartsAt.After(bs[j].StartsAt)
	})
	vs, err := s.bookingViews(ctx, bs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return vs, nil
}

// nextBookingView is the dashboard's next booking (nil: none).
func (s *CreatorService) nextBookingView(ctx context.Context, c *domain.Creator) (*CreatorBookingView, error) {
	b, err := s.d.Repo.NextBooking(ctx, c.ID, s.d.Clock.Now().Add(-domain.BookingStartAfter))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	vs, err := s.bookingViews(ctx, []domain.CreatorBooking{*b})
	if err != nil {
		return nil, err
	}
	return &vs[0], nil
}

// ---------------------------------------------------------------------------
// Writes
// ---------------------------------------------------------------------------

// CreateBooking answers POST /me/creator/bookings (idempotent on the key). The
// creator's row is locked, so concurrent bookings cannot spend the same
// minutes twice; the advisor's slot is protected by an advisory lock and a
// unique index.
func (s *CreatorService) CreateBooking(ctx context.Context, userID uuid.UUID, in BookingInput) (*CreatorBookingView, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	fields := map[string]string{}
	if !ValidIdempotencyKey(in.IdempotencyKey) {
		fields["idempotency_key"] = "Send a unique key of up to 64 characters."
	}
	note := CleanText(in.Note)
	if len([]rune(note)) > bookingNoteMax {
		fields["note"] = "Use up to 500 characters."
	}
	okDuration := false
	for _, d := range bookingDurations {
		okDuration = okDuration || d == in.DurationMinutes
	}
	if !okDuration {
		fields["duration_minutes"] = "Choose 15, 30, 45 or 60 minutes."
	}
	if in.PsychicID == uuid.Nil {
		fields["psychic_id"] = "Choose an advisor."
	}
	if in.StartsAt.IsZero() {
		fields["starts_at"] = "Choose a time."
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	if existing, err := s.d.Repo.BookingByKey(ctx, c.ID, in.IdempotencyKey); err == nil {
		return s.bookingView(ctx, existing)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.Internal(err)
	}
	program := s.program(ctx)
	advisors, err := s.partnerAdvisors(ctx, program)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	listed := false
	for _, p := range advisors {
		listed = listed || p.UserID == in.PsychicID
	}
	if !listed {
		return nil, apperror.AdvisorUnavailable()
	}
	now := s.d.Clock.Now()
	start := in.StartsAt.UTC().Truncate(time.Second)
	if !isSlot(slotGrid(now, program.Booking), start) {
		return nil, apperror.Validation(map[string]string{"starts_at": "Choose one of the available times."})
	}
	booking := &domain.CreatorBooking{ID: domain.NewID(), CreatorID: c.ID, PsychicID: in.PsychicID, StartsAt: start, DurationMinutes: in.DurationMinutes, Note: note,
		Status: domain.BookingBooked, IdempotencyKey: in.IdempotencyKey, CreatedAt: now, UpdatedAt: now}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.d.Repo.CreatorByIDForUpdate(ctx, c.ID)
		if err != nil {
			return err
		}
		if locked.Status != domain.CreatorActive {
			return apperror.InvalidState("Partner readings are available while your partner account is active.")
		}
		left, err := s.minutesLeft(ctx, locked)
		if err != nil {
			return err
		}
		if left < in.DurationMinutes {
			return apperror.NotEnoughMinutes()
		}
		end := start.Add(time.Duration(in.DurationMinutes) * time.Minute)
		advisorBusy, creatorBusy, err := s.d.Repo.BookingOverlaps(ctx, in.PsychicID, c.ID, start, end)
		if err != nil {
			return err
		}
		if advisorBusy || creatorBusy {
			return apperror.SlotTaken()
		}
		return s.d.Repo.InsertBooking(ctx, booking)
	})
	switch {
	case errors.Is(err, repository.ErrSlotTaken):
		return nil, apperror.SlotTaken()
	case errors.Is(err, repository.ErrBookingKeyReplay):
		if existing, gerr := s.d.Repo.BookingByKey(ctx, c.ID, in.IdempotencyKey); gerr == nil {
			return s.bookingView(ctx, existing)
		}
	}
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.booking_created", c.ID, map[string]any{"booking_id": booking.ID, "psychic_id": booking.PsychicID, "starts_at": start, "minutes": booking.DurationMinutes})
	s.notifyAdvisor(NotifyBookingCreated, c, booking, ctx)
	s.publishUpdated(ctx, c.UserID, "booking")
	return s.bookingView(ctx, booking)
}

// notifyAdvisor tells the advisor about a booking (the creator's first name
// and the Italy-time slot only).
func (s *CreatorService) notifyAdvisor(kind string, c *domain.Creator, b *domain.CreatorBooking, ctx context.Context) {
	local := b.StartsAt.In(italyZone)
	s.d.Notifier.Notify(ctx, NotificationSpec{Kind: kind, Link: "/chatroom", Data: map[string]any{"creator": firstWord(c.DisplayName),
		"date": local.Format("2006-01-02"), "time": local.Format("15:04"), "minutes": b.DurationMinutes, "booking_id": b.ID.String()}}, b.PsychicID)
}

// CancelBooking answers POST /me/creator/bookings/:id/cancel (until the start;
// the booked minutes are free again because only booked readings reserve them).
func (s *CreatorService) CancelBooking(ctx context.Context, userID, id uuid.UUID, reason string) (*CreatorBookingView, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	reason = truncateString(CleanLine(reason), bookingReasonMax)
	now := s.d.Clock.Now()
	var b *domain.CreatorBooking
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if b, err = s.d.Repo.BookingForUpdate(ctx, id); err != nil {
			return err
		}
		if b.CreatorID != c.ID {
			return repository.ErrNotFound
		}
		if b.Status != domain.BookingBooked || !now.Before(b.StartsAt) {
			return apperror.InvalidState("Only a booking that has not started can be cancelled.")
		}
		if attempts, err := s.d.Repo.BookingAttempts(ctx, id); err != nil {
			return err
		} else if len(attempts) > 0 {
			return apperror.InvalidState("Only a booking that has not started can be cancelled.")
		}
		b.Status = domain.BookingCancelled
		return s.d.Repo.UpdateBooking(ctx, id, map[string]any{"status": domain.BookingCancelled, "cancelled_by": userID, "cancel_reason": reason})
	})
	if err != nil {
		return nil, mapRepoErr(err, "Booking")
	}
	s.record(ctx, "creator.booking_cancelled", c.ID, map[string]any{"booking_id": id})
	s.notifyAdvisor(NotifyBookingCancelled, c, b, ctx)
	s.publishUpdated(ctx, c.UserID, "booking")
	return s.bookingView(ctx, b)
}

// StartBooking answers POST /me/creator/bookings/:id/start: from 10 minutes
// before to 15 minutes after the start it requests the partner live chat.
// The booking row is locked for the whole decision (Cancel takes the same
// lock), so a start and a cancel, or two starts, cannot interleave. An attempt
// that is still live is returned again; one that ended unanswered (declined,
// expired) may be tried again inside the window; once an earlier attempt
// billed minutes the reading was held and no further attempt is made.
func (s *CreatorService) StartBooking(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if s.d.Chat == nil {
		return uuid.Nil, apperror.Unavailable(errors.New("creators: no chat service"))
	}
	now := s.d.Clock.Now()
	var sessionID uuid.UUID
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		b, err := s.d.Repo.BookingForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if b.CreatorID != c.ID {
			return repository.ErrNotFound
		}
		if !b.CanStart(now) {
			return apperror.InvalidState("This reading can be started from 10 minutes before it begins until 15 minutes after.")
		}
		if c.Status != domain.CreatorActive {
			return apperror.InvalidState("Partner readings are available while your partner account is active.")
		}
		attempts, err := s.d.Repo.BookingAttempts(ctx, id)
		if err != nil {
			return err
		}
		switch live, held := bookingAttemptState(attempts); {
		case live != uuid.Nil:
			sessionID = live
			return nil
		case held:
			return apperror.InvalidState("This reading already took place or is in progress. Book a new one.")
		}
		view, err := s.d.Chat.RequestPartnerSession(ctx, userID, b.PsychicID, b.ID, fmt.Sprintf("partner-%s-%d", b.ID, len(attempts)))
		if err != nil {
			return err
		}
		sessionID = view.ID
		return s.d.Repo.UpdateBooking(ctx, id, map[string]any{"session_id": view.ID})
	})
	if err != nil {
		return uuid.Nil, mapRepoErr(err, "Booking")
	}
	s.publishUpdated(ctx, c.UserID, "booking")
	return sessionID, nil
}

// bookingAttemptState reads a booking's earlier sessions: the one still being
// set up or running (uuid.Nil: none), and whether any billed or sponsored
// minutes, which means the reading was held.
func bookingAttemptState(attempts []domain.Session) (live uuid.UUID, held bool) {
	for _, a := range attempts {
		if liveSession(a.Status) && live == uuid.Nil {
			live = a.ID
		}
		held = held || a.BilledMinutes > 0 || a.SponsoredMinutes > 0
	}
	return live, held
}

// liveSession reports whether a session is still being set up or running.
func liveSession(st domain.SessionStatus) bool {
	switch st {
	case domain.SessionRequested, domain.SessionAccepted, domain.SessionActive, domain.SessionDisconnected, domain.SessionHeld:
		return true
	}
	return false
}

// ExpireBookings is a maintenance step: a booking whose start window passed
// without a reading becomes missed (its minutes are free again).
func (s *CreatorService) ExpireBookings(ctx context.Context) error {
	cutoff := s.d.Clock.Now().Add(-domain.BookingStartAfter)
	for batch := 0; batch < creatorMaxBatches; batch++ {
		expired, err := s.d.Repo.ExpireBookings(ctx, cutoff, bookingExpireBatch)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0, len(expired))
		for _, e := range expired {
			ids = append(ids, e.CreatorID)
		}
		if len(ids) > 0 {
			users, err := s.d.Repo.CreatorUserIDs(ctx, ids)
			if err != nil {
				return err
			}
			published := map[uuid.UUID]bool{}
			for _, uid := range users {
				if !published[uid] {
					published[uid] = true
					u := uid
					s.publishUpdated(ctx, &u, "booking")
				}
			}
		}
		if len(expired) < bookingExpireBatch {
			return nil
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Hooks into live chat
// ---------------------------------------------------------------------------

// PartnerReadings returns the hooks ChatService runs for partner sessions.
func (s *CreatorService) PartnerReadings() PartnerReadings {
	return PartnerReadings{Minute: s.partnerMinute, View: s.partnerView}
}

// partnerMinute counts one started minute of a partner reading: false once the
// booked duration is used or the creator has no partner minutes left. Runs in
// the billing transaction.
func (s *CreatorService) partnerMinute(ctx context.Context, sess *domain.Session) (bool, error) {
	b, err := s.d.Repo.BookingByID(ctx, *sess.CreatorBookingID)
	if err != nil {
		return false, err
	}
	if sess.BilledMinutes >= b.DurationMinutes {
		return false, nil
	}
	return s.d.Repo.SpendPartnerMinute(ctx, b.CreatorID)
}

// partnerView describes a partner reading for the advisor.
func (s *CreatorService) partnerView(ctx context.Context, sess *domain.Session) *PartnerSessionView {
	b, err := s.d.Repo.BookingByID(ctx, *sess.CreatorBookingID)
	if err != nil {
		warnErr(ctx, "creators: load the booking of a session", err)
		return nil
	}
	left := b.DurationMinutes - sess.BilledMinutes
	if c, err := s.d.Repo.CreatorByID(ctx, b.CreatorID); err == nil {
		left = min(left, c.ReadingMinutesGranted-c.ReadingMinutesUsed)
	}
	return &PartnerSessionView{MinutesLeft: max(left, 0), MinutesTotal: b.DurationMinutes, BookingID: b.ID}
}

// OnSessionSettled completes the booking of a settled partner reading.
func (s *CreatorService) OnSessionSettled(ctx context.Context, sess domain.Session) {
	if sess.CreatorBookingID == nil {
		return
	}
	b, err := s.d.Repo.BookingByID(ctx, *sess.CreatorBookingID)
	if err != nil {
		warnErr(ctx, "creators: load the booking of a settled session", err)
		return
	}
	if b.Status == domain.BookingCompleted {
		return
	}
	if sess.BilledMinutes == 0 && sess.SponsoredMinutes == 0 {
		return // never started talking: the booking stays bookable inside its window
	}
	if err := s.d.Repo.UpdateBooking(ctx, b.ID, map[string]any{"status": domain.BookingCompleted, "session_id": sess.ID}); err != nil {
		warnErr(ctx, "creators: complete the booking", err)
		return
	}
	if c, err := s.d.Repo.CreatorByID(ctx, b.CreatorID); err == nil {
		s.publishUpdated(ctx, c.UserID, "booking")
	}
}
