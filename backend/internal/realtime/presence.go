package realtime

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Control instructions carried by Broker.Control / Delivery.Control.
const (
	ControlRevoke = "revoke"
	ControlResync = "resync"
)

// Presence tracks which connections are alive and which chat sessions each
// connection has joined. Entries carry an expiry score and are refreshed by
// heartbeats, so a crashed instance's connections age out on their own.
type Presence interface {
	// Connect registers a live connection for userID.
	Connect(ctx context.Context, connID string, userID uuid.UUID) error
	// ConnectLimited registers a live connection unless userID already has
	// max live connections across all instances (max <= 0: unlimited). It
	// reports whether the connection was admitted.
	ConnectLimited(ctx context.Context, connID string, userID uuid.UUID, max int) (bool, error)
	// Heartbeat refreshes the connection and every session it joined.
	Heartbeat(ctx context.Context, connID string, userID uuid.UUID) error
	// Disconnect removes the connection and returns the sessions it had joined.
	Disconnect(ctx context.Context, connID string, userID uuid.UUID) ([]uuid.UUID, error)
	// ConnectionOwner returns the user owning a live connection.
	ConnectionOwner(ctx context.Context, connID string) (uuid.UUID, bool, error)
	// Join marks the connection as present in a session.
	Join(ctx context.Context, connID string, userID, sessionID uuid.UUID) error
	// Leave removes the connection from a session.
	Leave(ctx context.Context, connID string, userID, sessionID uuid.UUID) error
	// InSession reports whether userID has any live connection in sessionID.
	InSession(ctx context.Context, sessionID, userID uuid.UUID) (bool, error)
	// Online reports which users have at least one live connection.
	Online(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error)
	// OnlineUsers lists users with a live connection (at most limit).
	OnlineUsers(ctx context.Context, limit int) ([]uuid.UUID, error)
}

// RedisPresence implements Presence with sorted sets scored by expiry time.
type RedisPresence struct {
	client *redis.Client
	prefix string
	ttl    time.Duration
	now    func() time.Time
}

// NewRedisPresence returns a Redis presence tracker.
func NewRedisPresence(client *redis.Client, prefix string, ttl time.Duration) *RedisPresence {
	return &RedisPresence{client: client, prefix: prefix, ttl: ttl, now: time.Now}
}

func (p *RedisPresence) userKey(u uuid.UUID) string      { return p.prefix + "rt:up:" + u.String() }
func (p *RedisPresence) connKey(c string) string         { return p.prefix + "rt:c:" + c }
func (p *RedisPresence) connSessionsKey(c string) string { return p.prefix + "rt:cs:" + c }
func (p *RedisPresence) onlineKey() string               { return p.prefix + "rt:online" }
func (p *RedisPresence) sessionKey(s, u uuid.UUID) string {
	return p.prefix + "rt:sp:" + s.String() + ":" + u.String()
}

func (p *RedisPresence) expiry() float64 { return float64(p.now().Add(p.ttl).UnixMilli()) }

// Connect implements Presence.
func (p *RedisPresence) Connect(ctx context.Context, connID string, userID uuid.UUID) error {
	pipe := p.client.TxPipeline()
	pipe.Set(ctx, p.connKey(connID), userID.String(), p.ttl)
	pipe.ZAdd(ctx, p.userKey(userID), redis.Z{Score: p.expiry(), Member: connID})
	pipe.PExpire(ctx, p.userKey(userID), 2*p.ttl)
	pipe.ZAdd(ctx, p.onlineKey(), redis.Z{Score: p.expiry(), Member: userID.String()})
	_, err := pipe.Exec(ctx)
	return err
}

// connectLimitedScript prunes expired connections of the user, refuses a new
// one at the cap, and otherwise registers it exactly like Connect — in one
// atomic step, so concurrent handshakes on different instances cannot both
// take the last slot.
//
//	KEYS: user connections zset, connection key, online zset
//	ARGV: now ms, expiry ms, max, connection id, user id, ttl ms
var connectLimitedScript = redis.NewScript(`
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', '(' .. ARGV[1])
local max = tonumber(ARGV[3])
if max > 0 and not redis.call('ZSCORE', KEYS[1], ARGV[4]) and redis.call('ZCARD', KEYS[1]) >= max then
  return 0
end
redis.call('SET', KEYS[2], ARGV[5], 'PX', ARGV[6])
redis.call('ZADD', KEYS[1], ARGV[2], ARGV[4])
redis.call('PEXPIRE', KEYS[1], 2 * tonumber(ARGV[6]))
redis.call('ZADD', KEYS[3], ARGV[2], ARGV[5])
return 1
`)

// ConnectLimited implements Presence.
func (p *RedisPresence) ConnectLimited(ctx context.Context, connID string, userID uuid.UUID, max int) (bool, error) {
	n, err := connectLimitedScript.Run(ctx, p.client, []string{p.userKey(userID), p.connKey(connID), p.onlineKey()},
		p.now().UnixMilli(), int64(p.expiry()), max, connID, userID.String(), p.ttl.Milliseconds()).Int()
	return n == 1, err
}

// Heartbeat implements Presence.
func (p *RedisPresence) Heartbeat(ctx context.Context, connID string, userID uuid.UUID) error {
	sessions, err := p.client.SMembers(ctx, p.connSessionsKey(connID)).Result()
	if err != nil {
		return err
	}
	exp := p.expiry()
	pipe := p.client.TxPipeline()
	pipe.Set(ctx, p.connKey(connID), userID.String(), p.ttl)
	pipe.ZAdd(ctx, p.userKey(userID), redis.Z{Score: exp, Member: connID})
	pipe.PExpire(ctx, p.userKey(userID), 2*p.ttl)
	pipe.ZAdd(ctx, p.onlineKey(), redis.Z{Score: exp, Member: userID.String()})
	if len(sessions) > 0 {
		pipe.PExpire(ctx, p.connSessionsKey(connID), 2*p.ttl)
	}
	for _, s := range sessions {
		sid, err := uuid.Parse(s)
		if err != nil {
			continue
		}
		pipe.ZAdd(ctx, p.sessionKey(sid, userID), redis.Z{Score: exp, Member: connID})
		pipe.PExpire(ctx, p.sessionKey(sid, userID), 2*p.ttl)
	}
	_, err = pipe.Exec(ctx)
	return err
}

// Disconnect implements Presence.
func (p *RedisPresence) Disconnect(ctx context.Context, connID string, userID uuid.UUID) ([]uuid.UUID, error) {
	members, err := p.client.SMembers(ctx, p.connSessionsKey(connID)).Result()
	if err != nil {
		return nil, err
	}
	pipe := p.client.TxPipeline()
	pipe.Del(ctx, p.connKey(connID), p.connSessionsKey(connID))
	pipe.ZRem(ctx, p.userKey(userID), connID)
	var out []uuid.UUID
	for _, s := range members {
		sid, err := uuid.Parse(s)
		if err != nil {
			continue
		}
		pipe.ZRem(ctx, p.sessionKey(sid, userID), connID)
		out = append(out, sid)
	}
	if _, err = pipe.Exec(ctx); err != nil {
		return out, err
	}
	// Drop the user from the online index once their last connection ends.
	if n, err := p.client.ZCount(ctx, p.userKey(userID), strconv.FormatInt(p.now().UnixMilli(), 10), "+inf").Result(); err == nil && n == 0 {
		p.client.ZRem(ctx, p.onlineKey(), userID.String())
	}
	return out, nil
}

// OnlineUsers implements Presence.
func (p *RedisPresence) OnlineUsers(ctx context.Context, limit int) ([]uuid.UUID, error) {
	now := strconv.FormatInt(p.now().UnixMilli(), 10)
	if err := p.client.ZRemRangeByScore(ctx, p.onlineKey(), "-inf", "("+now).Err(); err != nil {
		return nil, err
	}
	members, err := p.client.ZRangeByScore(ctx, p.onlineKey(), &redis.ZRangeBy{Min: now, Max: "+inf", Count: int64(limit)}).Result()
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(members))
	for _, m := range members {
		if id, err := uuid.Parse(m); err == nil {
			out = append(out, id)
		}
	}
	return out, nil
}

// ConnectionOwner implements Presence.
func (p *RedisPresence) ConnectionOwner(ctx context.Context, connID string) (uuid.UUID, bool, error) {
	v, err := p.client.Get(ctx, p.connKey(connID)).Result()
	if err == redis.Nil {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return uuid.Nil, false, nil
	}
	return id, true, nil
}

// Join implements Presence.
func (p *RedisPresence) Join(ctx context.Context, connID string, userID, sessionID uuid.UUID) error {
	pipe := p.client.TxPipeline()
	pipe.SAdd(ctx, p.connSessionsKey(connID), sessionID.String())
	pipe.PExpire(ctx, p.connSessionsKey(connID), 2*p.ttl)
	pipe.ZAdd(ctx, p.sessionKey(sessionID, userID), redis.Z{Score: p.expiry(), Member: connID})
	pipe.PExpire(ctx, p.sessionKey(sessionID, userID), 2*p.ttl)
	_, err := pipe.Exec(ctx)
	return err
}

// Leave implements Presence.
func (p *RedisPresence) Leave(ctx context.Context, connID string, userID, sessionID uuid.UUID) error {
	pipe := p.client.TxPipeline()
	pipe.SRem(ctx, p.connSessionsKey(connID), sessionID.String())
	pipe.ZRem(ctx, p.sessionKey(sessionID, userID), connID)
	_, err := pipe.Exec(ctx)
	return err
}

// InSession implements Presence.
func (p *RedisPresence) InSession(ctx context.Context, sessionID, userID uuid.UUID) (bool, error) {
	n, err := p.client.ZCount(ctx, p.sessionKey(sessionID, userID), strconv.FormatInt(p.now().UnixMilli(), 10), "+inf").Result()
	return n > 0, err
}

// SessionMember identifies one side of a reading during presence sweeps.
type SessionMember struct{ SessionID, UserID uuid.UUID }
type SessionPresenceReader interface {
	SessionsPresent(context.Context, []SessionMember) (map[SessionMember]bool, error)
}

// SessionsPresent reads both participants at the same expiry cutoff. Use
// bounded pipelines so other Redis clients can run between chunks.
func (p *RedisPresence) SessionsPresent(ctx context.Context, members []SessionMember) (map[SessionMember]bool, error) {
	result := make(map[SessionMember]bool, len(members))
	cutoff := strconv.FormatInt(p.now().UnixMilli(), 10)
	for len(members) > 0 {
		n := min(128, len(members))
		pipe := p.client.Pipeline()
		cmds := make([]*redis.IntCmd, n)
		for i, m := range members[:n] {
			cmds[i] = pipe.ZCount(ctx, p.sessionKey(m.SessionID, m.UserID), cutoff, "+inf")
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return nil, err
		}
		for i, m := range members[:n] {
			result[m] = cmds[i].Val() > 0
		}
		members = members[n:]
	}
	return result, nil
}

// Online implements Presence.
func (p *RedisPresence) Online(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := make(map[uuid.UUID]bool, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	now := strconv.FormatInt(p.now().UnixMilli(), 10)
	pipe := p.client.Pipeline()
	cmds := make([]*redis.IntCmd, len(userIDs))
	for i, u := range userIDs {
		cmds[i] = pipe.ZCount(ctx, p.userKey(u), now, "+inf")
	}
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, err
	}
	for i, u := range userIDs {
		out[u] = cmds[i].Val() > 0
	}
	return out, nil
}

// MemoryPresence implements Presence in-process (tests, single instance).
type MemoryPresence struct {
	mu       sync.Mutex
	ttl      time.Duration
	now      func() time.Time
	conns    map[string]memConn
	sessions map[string]map[string]time.Time // "sid:uid" -> connID -> expiry
}

type memConn struct {
	user     uuid.UUID
	expires  time.Time
	sessions map[uuid.UUID]struct{}
}

// NewMemoryPresence returns an in-memory presence tracker.
func NewMemoryPresence(ttl time.Duration, now func() time.Time) *MemoryPresence {
	if now == nil {
		now = time.Now
	}
	return &MemoryPresence{ttl: ttl, now: now, conns: map[string]memConn{}, sessions: map[string]map[string]time.Time{}}
}

func skey(s, u uuid.UUID) string { return s.String() + ":" + u.String() }

// Connect implements Presence.
func (m *MemoryPresence) Connect(_ context.Context, connID string, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.conns[connID] = memConn{user: userID, expires: m.now().Add(m.ttl), sessions: map[uuid.UUID]struct{}{}}
	return nil
}

// ConnectLimited implements Presence.
func (m *MemoryPresence) ConnectLimited(_ context.Context, connID string, userID uuid.UUID, max int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	if _, existing := m.conns[connID]; !existing && max > 0 {
		live := 0
		for _, c := range m.conns {
			if c.user == userID && c.expires.After(now) {
				live++
			}
		}
		if live >= max {
			return false, nil
		}
	}
	m.conns[connID] = memConn{user: userID, expires: now.Add(m.ttl), sessions: map[uuid.UUID]struct{}{}}
	return true, nil
}

// Heartbeat implements Presence.
func (m *MemoryPresence) Heartbeat(_ context.Context, connID string, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.conns[connID]
	if !ok {
		c = memConn{user: userID, sessions: map[uuid.UUID]struct{}{}}
	}
	exp := m.now().Add(m.ttl)
	c.expires = exp
	m.conns[connID] = c
	for sid := range c.sessions {
		if set := m.sessions[skey(sid, userID)]; set != nil {
			set[connID] = exp
		}
	}
	return nil
}

// Disconnect implements Presence.
func (m *MemoryPresence) Disconnect(_ context.Context, connID string, userID uuid.UUID) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.conns[connID]
	if !ok {
		return nil, nil
	}
	delete(m.conns, connID)
	out := make([]uuid.UUID, 0, len(c.sessions))
	for sid := range c.sessions {
		delete(m.sessions[skey(sid, userID)], connID)
		out = append(out, sid)
	}
	return out, nil
}

// ConnectionOwner implements Presence.
func (m *MemoryPresence) ConnectionOwner(_ context.Context, connID string) (uuid.UUID, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.conns[connID]
	if !ok || m.now().After(c.expires) {
		return uuid.Nil, false, nil
	}
	return c.user, true, nil
}

// Join implements Presence.
func (m *MemoryPresence) Join(_ context.Context, connID string, userID, sessionID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.conns[connID]
	if !ok {
		c = memConn{user: userID, expires: m.now().Add(m.ttl), sessions: map[uuid.UUID]struct{}{}}
	}
	c.sessions[sessionID] = struct{}{}
	m.conns[connID] = c
	k := skey(sessionID, userID)
	if m.sessions[k] == nil {
		m.sessions[k] = map[string]time.Time{}
	}
	m.sessions[k][connID] = m.now().Add(m.ttl)
	return nil
}

// Leave implements Presence.
func (m *MemoryPresence) Leave(_ context.Context, connID string, userID, sessionID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.conns[connID]; ok {
		delete(c.sessions, sessionID)
	}
	delete(m.sessions[skey(sessionID, userID)], connID)
	return nil
}

// InSession implements Presence.
func (m *MemoryPresence) InSession(_ context.Context, sessionID, userID uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	for _, exp := range m.sessions[skey(sessionID, userID)] {
		if exp.After(now) {
			return true, nil
		}
	}
	return false, nil
}

// Online implements Presence.
func (m *MemoryPresence) Online(_ context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	out := make(map[uuid.UUID]bool, len(userIDs))
	want := make(map[uuid.UUID]bool, len(userIDs))
	for _, u := range userIDs {
		want[u] = true
		out[u] = false
	}
	for _, c := range m.conns {
		if want[c.user] && c.expires.After(now) {
			out[c.user] = true
		}
	}
	return out, nil
}

// OnlineUsers implements Presence.
func (m *MemoryPresence) OnlineUsers(_ context.Context, limit int) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	seen := map[uuid.UUID]bool{}
	out := []uuid.UUID{}
	for _, c := range m.conns {
		if c.expires.After(now) && !seen[c.user] && (limit <= 0 || len(out) < limit) {
			seen[c.user] = true
			out = append(out, c.user)
		}
	}
	return out, nil
}

// TicketStore issues single-use WebSocket handshake tickets so long-lived
// credentials never appear in URLs.
type TicketStore interface {
	Issue(ctx context.Context, userID uuid.UUID, role string, ttl time.Duration) (string, error)
	Consume(ctx context.Context, ticket string) (uuid.UUID, string, bool, error)
}
