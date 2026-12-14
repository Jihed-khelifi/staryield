package service

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// ParticipantView identifies one side of a conversation.
type ParticipantView struct {
	ID        uuid.UUID `json:"id"`
	Role      string    `json:"role"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Slug      string    `json:"slug,omitempty"`
	Status    string    `json:"status,omitempty"`
}

// SessionView is a live chat session as seen by one viewer. Monetary fields
// are redacted per role: clients never see psychic earnings and psychics
// never see what the client was charged.
type SessionView struct {
	ID             uuid.UUID       `json:"id"`
	ConversationID uuid.UUID       `json:"conversation_id"`
	Status         string          `json:"status"`
	EndReason      string          `json:"end_reason,omitempty"`
	Client         ParticipantView `json:"client"`
	Psychic        ParticipantView `json:"psychic"`
	RatePerMinute  int64           `json:"rate_per_minute"`
	// ListRatePerMinute is the advisor's rate; it differs from
	// RatePerMinute when a member discount applies (DiscountPct).
	ListRatePerMinute int64      `json:"list_rate_per_minute"`
	DiscountPct       float64    `json:"discount_pct,omitempty"`
	RequestedAt       time.Time  `json:"requested_at"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	AcceptedAt        *time.Time `json:"accepted_at,omitempty"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	DisconnectedAt    *time.Time `json:"disconnected_at,omitempty"`
	DisconnectedParty string     `json:"disconnected_party,omitempty"`
	GraceExpiresAt    *time.Time `json:"grace_expires_at,omitempty"`
	EndedAt           *time.Time `json:"ended_at,omitempty"`
	SettledAt         *time.Time `json:"settled_at,omitempty"`
	NextBillingAt     *time.Time `json:"next_billing_at,omitempty"`
	ActiveSeconds     int64      `json:"active_seconds"`
	BilledMinutes     int        `json:"billed_minutes"`
	PauseOnHold       bool       `json:"pause_on_hold,omitempty"`
	FreeMinutesUsed   int        `json:"free_minutes_used"`
	CreditsCharged    *int64     `json:"credits_charged,omitempty"`
	PsychicEarnings   *int64     `json:"psychic_earnings,omitempty"`
	// PsychicEarningsCents is PsychicEarnings in money (advisor only).
	PsychicEarningsCents *int64    `json:"psychic_earnings_cents,omitempty"`
	Currency             string    `json:"currency,omitempty"`
	Reconnects           int       `json:"reconnects"`
	ServerTime           time.Time `json:"server_time"`
	// revisions 3.0: site settings. A sponsored chat was requested while
	// free mode was active: the platform pays, the wallet is untouched.
	// SponsoredCredits is what the client would have paid (the advisor
	// sees the list-rate equivalent instead).
	Sponsored        bool  `json:"sponsored"`
	SponsoredMinutes int   `json:"sponsored_minutes"`
	SponsoredCredits int64 `json:"sponsored_credits"`
	// Hold is the open hold while the reading is held, else the reading's
	// latest expired or revealed hold (the client's reveal UI after a reload;
	// revisions 6.0, §26.1).
	Hold *HoldView `json:"hold,omitempty"`
	// Partner is set for the advisor of a partner reading (creator program).
	Partner *PartnerSessionView `json:"partner,omitempty"`
}

// SessionSummary is the end-of-session recap (sequence step 18). For the
// client it also says whether the reading can still be rated.
type SessionSummary struct {
	Session         SessionView `json:"session"`
	DurationSeconds int64       `json:"duration_seconds"`
	Messages        int64       `json:"messages"`
	CanReview       bool        `json:"can_review"`
	Review          *ReviewView `json:"review,omitempty"`
}

// MessageView is a chat message. Seq orders messages within their
// conversation without gaps (1, 2, 3, …); clients sort by it and fetch any
// missing range through the "since" endpoint.
type MessageView struct {
	ID             uuid.UUID `json:"id"`
	ConversationID uuid.UUID `json:"conversation_id"`
	// SessionID is absent for an off-session message (revisions 3.3).
	SessionID *uuid.UUID `json:"session_id,omitempty"`
	// OffSession is true when the message was written outside a live chat
	// (no session, not a system notice).
	OffSession  bool             `json:"off_session"`
	Seq         int64            `json:"seq"`
	SenderID    *uuid.UUID       `json:"sender_id,omitempty"`
	Kind        string           `json:"kind"`
	Body        string           `json:"body"`
	ClientMsgID string           `json:"client_msg_id,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	Saved       bool             `json:"saved,omitempty"`
	Attachments []AttachmentView `json:"attachments,omitempty"`
	// ReplyTo quotes the message this one answers (revisions 4.0, §23.2),
	// derived at read time with one batched query per page.
	ReplyTo *ReplyView `json:"reply_to,omitempty"`
	// LikedBy lists who liked the message (at most the two participants,
	// omitted when nobody did; §23.3).
	LikedBy []uuid.UUID `json:"liked_by,omitempty"`
	// revisions 6.0 (§26.1): the free-trial hold. Held marks a message the
	// client cannot read yet (advisor and admin views); Locked is the client's
	// view of it (body, attachments, reply_to and liked_by are left out,
	// BodyLength says how long the text was). HoldID names the hold of a held
	// or locked message. redactMessages is the only place that turns one into
	// the other.
	Held       bool       `json:"held,omitempty"`
	Locked     bool       `json:"locked,omitempty"`
	HoldID     *uuid.UUID `json:"hold_id,omitempty"`
	BodyLength int        `json:"body_length,omitempty"`
	// replyToID is the stored target, resolved into ReplyTo by decorate;
	// bodyLen is the character count of the stored body.
	replyToID *uuid.UUID
	bodyLen   int
}

// CounterpartView is the other side of a conversation as seen by the
// viewer. Alias is the advisor's private nickname for the client (§23.4): it
// is only ever set on the advisor's own inbox rows, never on a view the
// client or another advisor receives, and is never merged into Name.
type CounterpartView struct {
	ParticipantView
	Alias string `json:"alias,omitempty"`
}

// ConversationView is an inbox row. Unread counts every message kind the
// viewer did not send after ReadSeq (system notices included).
type ConversationView struct {
	ID             uuid.UUID       `json:"id"`
	Counterpart    CounterpartView `json:"counterpart"`
	LastMessage    *MessageView    `json:"last_message,omitempty"`
	LastMessageAt  *time.Time      `json:"last_message_at,omitempty"`
	LastActivityAt time.Time       `json:"last_activity_at"`
	LastSeq        int64           `json:"last_seq"`
	ReadSeq        int64           `json:"read_seq"`
	// PeerReadSeq is how far the other participant has read ("Seen"
	// receipts survive a reload; live updates arrive as message.read).
	PeerReadSeq int64        `json:"peer_read_seq"`
	Unread      int64        `json:"unread"`
	OpenSession *SessionView `json:"open_session,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
}

// InboxPage is one page of the inbox, newest activity first.
type InboxPage struct {
	Items      []ConversationView `json:"items"`
	NextCursor string             `json:"next_cursor,omitempty"`
	HasMore    bool               `json:"has_more"`
}

// MessagePage is one page of history in chronological order. Older pages
// are fetched with before_seq=NextBeforeSeq (or the opaque NextCursor).
type MessagePage struct {
	Items         []MessageView `json:"items"`
	HasMore       bool          `json:"has_more"`
	NextBeforeSeq int64         `json:"next_before_seq,omitempty"`
	NextCursor    string        `json:"next_cursor,omitempty"`
}

// SincePage lists messages after a sequence number, oldest first. LastSeq is
// the conversation's newest seq when the page was read.
type SincePage struct {
	Items   []MessageView `json:"items"`
	HasMore bool          `json:"has_more"`
	LastSeq int64         `json:"last_seq"`
}

// ReadResult is a participant's read state after moving the read position.
type ReadResult struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	ReadSeq        int64     `json:"read_seq"`
	Unread         int64     `json:"unread"`
}

// viewer describes who a view is rendered for.
type viewer struct {
	ID    uuid.UUID
	Admin bool
}

func messageView(m *domain.Message) MessageView {
	v := MessageView{ID: m.ID, ConversationID: m.ConversationID, SessionID: m.SessionID, Seq: m.Seq, SenderID: m.SenderID,
		Kind: string(m.Kind), Body: m.Body, CreatedAt: m.CreatedAt,
		OffSession: m.SessionID == nil && m.Kind != domain.MessageSystem, replyToID: m.ReplyToID,
		Held: m.Held, HoldID: m.HoldID, bodyLen: utf8.RuneCountInString(m.Body)} // revisions 6.0
	if m.ClientMsgID != nil {
		v.ClientMsgID = *m.ClientMsgID
	}
	return v
}

// participants resolves display identities for users, caching per call.
type participants struct {
	svc   *ChatService
	cache map[uuid.UUID]ParticipantView
	// holds caches the holds of the sessions rendered in this call (§26.1).
	holds map[uuid.UUID]*domain.ChatHold
}

func (c *ChatService) newParticipants() *participants {
	return &participants{svc: c, cache: map[uuid.UUID]ParticipantView{}, holds: map[uuid.UUID]*domain.ChatHold{}}
}

func (p *participants) client(ctx context.Context, id uuid.UUID) ParticipantView {
	if v, ok := p.cache[id]; ok {
		return v
	}
	v := ParticipantView{ID: id, Role: string(domain.RoleClient), Name: "Client"}
	if u, err := p.svc.users.GetByID(ctx, id); err == nil {
		v.Name = u.DisplayName
	}
	if prof, err := p.svc.users.GetProfile(ctx, id); err == nil {
		if prof.Nickname != "" {
			v.Name = prof.Nickname
		}
		v.AvatarURL = prof.AvatarURL
	}
	p.cache[id] = v
	return v
}

func (p *participants) psychic(ctx context.Context, id uuid.UUID) ParticipantView {
	if v, ok := p.cache[id]; ok {
		return v
	}
	v := ParticipantView{ID: id, Role: string(domain.RolePsychic), Name: "Advisor"}
	if ps, err := p.svc.psychicsRepo.GetByUserID(ctx, id); err == nil {
		v.Name, v.AvatarURL, v.Slug = ps.Name, ps.ImageURL, ps.Slug
	}
	p.cache[id] = v
	return v
}

// sessionView renders s for w at now.
func (c *ChatService) sessionView(ctx context.Context, ps *participants, s *domain.Session, w viewer) SessionView {
	now := c.clock.Now()
	v := SessionView{
		ID: s.ID, ConversationID: s.ConversationID, Status: string(s.Status), EndReason: string(s.EndReason),
		Client: ps.client(ctx, s.ClientID), Psychic: ps.psychic(ctx, s.PsychicID),
		RatePerMinute: s.RatePerMinute, ListRatePerMinute: max(s.ListRatePerMinute, s.RatePerMinute),
		RequestedAt: s.RequestedAt, AcceptedAt: s.AcceptedAt, StartedAt: s.StartedAt,
		DisconnectedAt: s.DisconnectedAt, DisconnectedParty: s.DisconnectedParty, GraceExpiresAt: s.GraceExpiresAt,
		EndedAt: s.EndedAt, SettledAt: s.SettledAt, NextBillingAt: s.NextBillingAt,
		ActiveSeconds: int64(s.ElapsedActive(now) / time.Second), BilledMinutes: s.BilledMinutes,
		PauseOnHold: s.PauseOnHold, FreeMinutesUsed: s.FreeMinutesUsed, Reconnects: s.Reconnects, ServerTime: now,
		Sponsored: s.Sponsored, SponsoredMinutes: s.SponsoredMinutes, SponsoredCredits: s.SponsoredCredits, // revisions 3.0
	}
	if s.Status == domain.SessionRequested || s.Status == domain.SessionAccepted {
		v.ExpiresAt = ptr(s.ExpiresAt)
	}
	if w.Admin || w.ID == s.ClientID {
		v.CreditsCharged = ptr(s.CreditsCharged)
		v.DiscountPct = float64(s.DiscountBps) / 100
	} else {
		// The advisor sees their own rate; a client's membership discount
		// is the client's business (the platform funds it).
		v.RatePerMinute = v.ListRatePerMinute
		v.SponsoredCredits = int64(s.SponsoredMinutes) * v.ListRatePerMinute // revisions 3.0
	}
	if h := ps.holdOf(ctx, s); h != nil { // revisions 6.0 (§26.1)
		hv := holdView(h, w)
		v.Hold = &hv
	}
	if w.Admin || w.ID == s.PsychicID {
		if s.CreatorBookingID != nil && s.Status.IsLive() {
			v.Partner = c.partnerOf(ctx, s)
		}
		earned := s.PsychicEarnings
		if s.Status != domain.SessionSettled {
			// Live: the advisor's share of the minutes paid so far.
			earned, _ = domain.SplitEarnings(s.AdvisorGross(), s.AdvisorCommissionPercent)
		}
		v.PsychicEarnings = ptr(earned)
		if c.cfg.PayoutCentsPerCredit > 0 {
			v.PsychicEarningsCents, v.Currency = ptr(earned*c.cfg.PayoutCentsPerCredit), c.cfg.Currency
		}
	}
	return v
}

// publishSession sends eventType with a per-viewer session view to both
// participants, merging extra fields into the payload.
func (c *ChatService) publishSession(ctx context.Context, eventType string, s *domain.Session, extra map[string]any) {
	ps := c.newParticipants()
	for _, uid := range []uuid.UUID{s.ClientID, s.PsychicID} {
		payload := map[string]any{"session": c.sessionView(ctx, ps, s, viewer{ID: uid})}
		for k, v := range extra {
			payload[k] = v
		}
		warnErr(ctx, "chat: publish "+eventType, c.events.Publish(ctx, eventType, payload, uid))
	}
}

// summary builds the end-of-session recap for w.
func (c *ChatService) summary(ctx context.Context, s *domain.Session, w viewer) SessionSummary {
	n, err := c.chat.CountSessionMessages(ctx, s.ID)
	warnErr(ctx, "chat: count messages", err)
	sum := SessionSummary{Session: c.sessionView(ctx, c.newParticipants(), s, w), DurationSeconds: s.ActiveSeconds, Messages: n}
	if w.ID == s.ClientID && c.extras.Reviews != nil {
		sum.CanReview, sum.Review = c.extras.Reviews.CanReview(ctx, s, s.ClientID)
	}
	return sum
}

// loadParticipantSession returns the session if userID may see it.
func (c *ChatService) loadParticipantSession(ctx context.Context, userID uuid.UUID, admin bool, id uuid.UUID) (*domain.Session, error) {
	s, err := c.chat.GetSession(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "Session")
	}
	if !admin && !s.IsParticipant(userID) {
		// Do not reveal the existence of other users' sessions.
		return nil, mapRepoErr(repository.ErrNotFound, "Session")
	}
	return s, nil
}

// isNotFound reports a repository not-found error.
func isNotFound(err error) bool { return errors.Is(err, repository.ErrNotFound) }
