package repository

import (
	"context"
	"encoding/json"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/google/uuid"
)

type replayKey struct {
	Sender uuid.UUID `json:"sender"`
	Token  string    `json:"token"`
}

func (r *GormChatRepository) loadReplays(ctx context.Context, keys []replayKey) (map[replayKey]*domain.Message, error) {
	raw, err := json.Marshal(keys)
	if err != nil {
		return nil, err
	}
	// Keep each lookup bounded by the unique index even with stale NULL
	// statistics after a wave of clients starts sending idempotency keys.
	var found []domain.Message
	err = database.Conn(ctx, r.db).Raw(`SELECT m.* FROM jsonb_to_recordset(?::jsonb) AS i(sender uuid,token text)
 CROSS JOIN LATERAL (SELECT * FROM chat_messages WHERE sender_id=i.sender
 AND client_msg_id=i.token AND client_msg_id IS NOT NULL LIMIT 1) m`, string(raw)).Find(&found).Error
	if err != nil {
		return nil, err
	}
	rows := make(map[replayKey]*domain.Message, len(found))
	for i := range found {
		m := &found[i]
		rows[replayKey{*m.SenderID, *m.ClientMsgID}] = m
	}
	return rows, nil
}

// MessageUnread observes both sides at the same committed snapshot. Joining
// partial unread indexes avoids one conversation read and two totals queries
// for every message that passes through the fan-out workers.
type MessageUnread struct {
	ID                                                                   uuid.UUID
	ClientUnread, PsychicUnread                                          int64
	ClientCount, ClientConversations, PsychicCount, PsychicConversations int64
}

type MessageUnreadReader interface {
	MessageUnread(context.Context, uuid.UUID) (MessageUnread, error)
}

func (r *GormChatRepository) MessageUnread(ctx context.Context, id uuid.UUID) (MessageUnread, error) {
	if database.InTx(ctx) {
		rows, err := r.loadUnread(ctx, []uuid.UUID{id})
		return rows[id], err
	}
	return r.unread.Do(ctx, id, id, r.loadUnread)
}
func (r *GormChatRepository) loadUnread(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]MessageUnread, error) {
	var rows []MessageUnread
	err := database.Conn(ctx, r.db).Raw(`SELECT c.id,c.client_unread,c.psychic_unread,
 cl.total client_count,cl.n client_conversations,ps.total psychic_count,ps.n psychic_conversations
 FROM conversations c
 CROSS JOIN LATERAL (SELECT coalesce(sum(client_unread),0) total,count(*) n FROM conversations
    WHERE client_id=c.client_id AND client_unread>0) cl
 CROSS JOIN LATERAL (SELECT coalesce(sum(psychic_unread),0) total,count(*) n FROM conversations
    WHERE psychic_id=c.psychic_id AND psychic_unread>0) ps
 WHERE c.id IN ?`, ids).Find(&rows).Error
	result := make(map[uuid.UUID]MessageUnread, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, err
}
