package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// LiveTextWriter can route an ordinary text, allocate its sequence, persist it
// and return the allowance snapshot in a single PostgreSQL statement. A nil
// conversation asks the caller to re-evaluate the full set of gates.
type LiveTextWriter interface {
	AppendLiveText(context.Context, *domain.Message) (*domain.Conversation, OffSessionCount, error)
}

// serializeText prevents a second write on this instance from blocking
// unrelated transactions behind its session lock. Release at commit so
// Redis delivery and cache maintenance can overlap the next write. Row
// locks across instances and the Redis sequence gate remain authoritative.
func (r *GormChatRepository) serializeText(ctx context.Context, id uuid.UUID) (func(), error) {
	done := make(chan struct{})
	for {
		prior, busy := r.sending.LoadOrStore(id, done)
		if !busy {
			return func() { r.sending.Delete(id); close(done) }, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-prior.(chan struct{}):
		}
	}
}

func (r *GormChatRepository) AppendLiveText(ctx context.Context, m *domain.Message) (*domain.Conversation, OffSessionCount, error) {
	if m.SenderID == nil || m.Kind != domain.MessageText || m.Held || m.HoldID != nil || m.ReplyToID != nil || m.SessionID != nil {
		return nil, OffSessionCount{}, nil
	}
	if database.InTx(ctx) {
		return nil, OffSessionCount{}, nil
	}
	release, err := r.serializeText(ctx, m.ConversationID)
	if err != nil {
		return nil, OffSessionCount{}, err
	}
	defer release()
	row, err := r.liveTexts.Do(ctx, m.ConversationID, newAppendInput(m), r.appendBatch)
	if errors.Is(err, ErrDuplicate) {
		// The entire group rolled back. Isolate the retry so only the owner
		// of the duplicate receives a replay.
		return r.appendMessage(ctx, m, true)
	}
	return applyAppend(m, row, err)
}

func (r *GormChatRepository) AppendMessage(ctx context.Context, m *domain.Message) (*domain.Conversation, error) {
	conv, _, err := r.appendMessage(ctx, m, false)
	if err == nil && conv == nil {
		return nil, ErrNotFound
	}
	return conv, err
}

// PostgreSQL rechecks the status after acquiring the row lock. A concurrent
// hold, settlement or disconnect therefore cannot be bypassed. As in billing,
// lock the session before the conversation. The other route is already locked
// and authorized by the caller's transaction (including off-session messages).
// Resolve the participant pair before probing its unique open session.
// Even when the planner thinks there are no open sessions after a sudden
// ramp-up, each candidate partial index now has an equality constraint.
const lockLiveText = `SELECT i.cid, live.id AS sid FROM (SELECT * FROM input ORDER BY cid) i
 CROSS JOIN LATERAL (
    SELECT client_id,psychic_id FROM conversations
    WHERE id=i.cid AND i.sender IN (client_id,psychic_id)
    LIMIT 1
 ) member
 CROSS JOIN LATERAL (
    SELECT s.id FROM chat_sessions s
    WHERE s.conversation_id=i.cid AND s.status IN ('active','disconnected') AND s.started_at IS NOT NULL
      AND s.client_id=member.client_id AND s.psychic_id=member.psychic_id
    ORDER BY s.requested_at DESC LIMIT 1 FOR UPDATE OF s
 ) live`

// Both routes use one definition of sequence and unread arithmetic. The
// INSERT must abort on duplicate, rolling back the UPDATE with it. An ON
// CONFLICT DO NOTHING here would introduce a sequence gap on retries.
const writeMessage = `), bumped AS (
 UPDATE conversations c SET
    last_seq=last_seq+1,last_message_id=i.mid,last_message_at=i.at,last_activity_at=i.at,updated_at=i.at,
    client_read_seq=CASE WHEN client_id=i.sender THEN last_seq+1 ELSE client_read_seq END,
    psychic_read_seq=CASE WHEN psychic_id=i.sender THEN last_seq+1 ELSE psychic_read_seq END,
    client_unread=CASE WHEN client_id=i.sender THEN 0 ELSE client_unread+1 END,
    psychic_unread=CASE WHEN psychic_id=i.sender THEN 0 ELSE psychic_unread+1 END,
    client_last_read_at=CASE WHEN client_id=i.sender THEN i.at ELSE client_last_read_at END,
    psychic_last_read_at=CASE WHEN psychic_id=i.sender THEN i.at ELSE psychic_last_read_at END
 FROM route JOIN input i ON i.cid=route.cid WHERE c.id=i.cid RETURNING c.*,route.sid
), inserted AS (
 INSERT INTO chat_messages (id,conversation_id,session_id,seq,sender_id,kind,body,client_msg_id,reply_to_id,created_at,updated_at,held,hold_id)
 SELECT i.mid,b.id,b.sid,b.last_seq,i.sender,i.kind,i.body,i.token,i.reply,i.at,i.modified,i.held,i.hold_id FROM bumped b JOIN input i ON b.id=i.cid
 RETURNING id
) SELECT b.*`

type appendInput struct {
	Mid      uuid.UUID          `json:"mid"`
	Cid      uuid.UUID          `json:"cid"`
	Sid      *uuid.UUID         `json:"sid"`
	Sender   *uuid.UUID         `json:"sender"`
	Kind     domain.MessageKind `json:"kind"`
	Body     string             `json:"body"`
	Token    *string            `json:"token"`
	Reply    *uuid.UUID         `json:"reply"`
	At       time.Time          `json:"at"`
	Modified time.Time          `json:"modified"`
	Held     bool               `json:"held"`
	HoldID   *uuid.UUID         `json:"hold_id"`
}

func newAppendInput(m *domain.Message) appendInput {
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = m.CreatedAt
	}
	return appendInput{Mid: m.ID, Cid: m.ConversationID, Sid: m.SessionID, Sender: m.SenderID, Kind: m.Kind, Body: m.Body, Token: m.ClientMsgID, Reply: m.ReplyToID, At: m.CreatedAt, Modified: m.UpdatedAt, Held: m.Held, HoldID: m.HoldID}
}

type appended struct {
	domain.Conversation `gorm:"embedded"`
	OffSessionCount     `gorm:"embedded"`
	Sid                 *uuid.UUID
}

func applyAppend(m *domain.Message, row *appended, err error) (*domain.Conversation, OffSessionCount, error) {
	if err != nil || row == nil {
		return nil, OffSessionCount{}, err
	}
	m.Seq, m.SessionID = row.LastSeq, row.Sid
	return &row.Conversation, row.OffSessionCount, nil
}

func (r *GormChatRepository) appendMessage(ctx context.Context, m *domain.Message, live bool) (*domain.Conversation, OffSessionCount, error) {
	rows, err := r.writeMessages(ctx, []appendInput{newAppendInput(m)}, live)
	return applyAppend(m, rows[m.ConversationID], err)
}

func (r *GormChatRepository) appendBatch(ctx context.Context, batch []appendInput) (map[uuid.UUID]*appended, error) {
	return r.writeMessages(ctx, batch, true)
}

func (r *GormChatRepository) writeMessages(ctx context.Context, batch []appendInput, live bool) (map[uuid.UUID]*appended, error) {
	raw, err := json.Marshal(batch)
	if err != nil {
		return nil, err
	}
	route := "SELECT cid,sid FROM input"
	cols, counts := "", ""
	args := []any{string(raw)}
	if live {
		route = lockLiveText
		cols = ", usage.count,usage.oldest"
		counts = ` CROSS JOIN LATERAL (SELECT count(*) AS count,min(created_at) AS oldest FROM chat_messages
        WHERE conversation_id=b.id AND sender_id=i.sender AND session_id IS NULL
        AND created_at>i.at-?*interval '1 second') usage`
		args = append(args, domain.OffSessionWindow.Seconds())
	}
	query := `WITH input AS MATERIALIZED (SELECT * FROM jsonb_to_recordset(?::jsonb) AS t(
    mid uuid,cid uuid,sid uuid,sender uuid,kind text,body text,token text,reply uuid,at timestamptz,modified timestamptz,held boolean,hold_id uuid
 )), route AS MATERIALIZED (` + route + writeMessage + cols + ` FROM bumped b JOIN inserted x ON x.id=b.last_message_id JOIN input i ON b.id=i.cid` + counts
	var out []appended
	err = database.Conn(ctx, r.db).Raw(query, args...).Find(&out).Error
	if err != nil {
		if isUnique(err, "chat_messages_client_msg_key") {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	result := make(map[uuid.UUID]*appended, len(out))
	for i := range out {
		result[out[i].ID] = &out[i]
	}
	return result, nil
}
