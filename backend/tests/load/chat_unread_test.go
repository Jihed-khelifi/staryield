//go:build load

package load

// revisions 3.0: chat unread (spec §18).

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/realtime"
)

// TestLoadChatUnreadCount adds the header badge's request to the signed-in
// mix: every page of a signed-in user calls it on load and on focus, so it
// runs at a higher rate than the other dashboard reads. It is cached per user
// (30 s) and backed by an index-only sum, so it must stay cheap.
func TestLoadChatUnreadCount(t *testing.T) {
	cfg := LoadConfig()
	RequireAPI(t, cfg)
	ctx := context.Background()
	pool := signedInClients(t, ctx, cfg, cfg.Users)
	fast := SLO{P95: 100 * time.Millisecond, P99: 250 * time.Millisecond, MaxErrRate: 0.001}
	heavy := SLO{P95: 150 * time.Millisecond, P99: 400 * time.Millisecond, MaxErrRate: 0.001}
	scenarios := []Scenario{
		{Name: "GET /chat/unread-count", Rate: cfg.Rate(200), Duration: cfg.Duration, Do: get("/api/v1/chat/unread-count"), SLO: fast},
		{Name: "GET /me", Rate: cfg.Rate(100), Duration: cfg.Duration, Do: get("/api/v1/me"), SLO: fast},
		{Name: "GET /chat/conversations", Rate: cfg.Rate(60), Duration: cfg.Duration, Do: get("/api/v1/chat/conversations"), SLO: heavy},
		{Name: "GET /me/notifications/unread-count", Rate: cfg.Rate(100), Duration: cfg.Duration, Do: get("/api/v1/me/notifications/unread-count"), SLO: fast},
	}
	results := runAll(ctx, scenarios, pool)
	Report(t, cfg, "chat-unread-count", results)
}

// TestLoadChatUnreadDelivery measures the time from sending a message to the
// recipient's chat.unread frame while LOAD_CHAT_PAIRS live chats (default 50)
// exchange LOAD_CHAT_MESSAGES messages (default 20) in parallel, with the
// unread-count endpoint polled on the side. The SLO matches message delivery.
func TestLoadChatUnreadDelivery(t *testing.T) {
	cfg := LoadConfig()
	RequireAPI(t, cfg)
	pairs, perPair := envInt("LOAD_CHAT_PAIRS", 50), envInt("LOAD_CHAT_MESSAGES", 20)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	var (
		errs      atomic.Int64
		mu        sync.Mutex
		latencies []time.Duration
		samples   []string
	)
	fail := func(format string, args ...any) {
		errs.Add(1)
		mu.Lock()
		if len(samples) < 10 {
			samples = append(samples, fmt.Sprintf(format, args...))
		}
		mu.Unlock()
	}

	ps := chatFixture{reverse: true}.connect(t, ctx, cfg, pairs, fail)
	setupErrors := errs.Load()
	connected := int64(len(ps)) - setupErrors
	t.Logf("chat unread: %d pairs, %d messages per pair", connected, perPair)
	var wg sync.WaitGroup

	// Each pair alternates: the sender sends, the recipient's chat.unread
	// frame is timed, and the recipient reads (so the next message raises the
	// count again). Totals are polled over REST in parallel.
	started := time.Now()
	var sent atomic.Int64
	for _, p := range ps {
		if p == nil {
			continue
		}
		wg.Add(1)
		go func(p *chatPair) {
			defer wg.Done()
			for k := 0; k < perPair; k++ {
				sender, recipient, who := p.clientWS, p.advisorWS, p.advisor
				if k%2 == 1 {
					sender, recipient, who = p.advisorWS, p.clientWS, p.client
				}
				frame := recipient.expect(realtime.EventChatUnread)
				at := time.Now()
				sent.Add(1)
				if err := sender.request(realtime.FrameMessageSend, map[string]any{"session_id": p.session,
					"body": fmt.Sprintf("unread load %d", k), "client_msg_id": uuid.NewString()}); err != nil {
					fail("send: %v", err)
					recipient.types.Delete(realtime.EventChatUnread)
					continue
				}
				select {
				case <-frame:
					mu.Lock()
					latencies = append(latencies, time.Since(at))
					mu.Unlock()
				case <-time.After(5 * time.Second):
					fail("no chat.unread frame for message %d", k)
				}
				var tot struct{ Count int64 }
				if _, err := who.Do(ctx, http.MethodGet, "/api/v1/chat/unread-count", nil, &tot); err != nil {
					fail("unread-count: %v", err)
				} else if tot.Count < 1 {
					fail("unread-count %d right after a message", tot.Count)
				}
				time.Sleep(250 * time.Millisecond)
			}
		}(p)
	}
	wg.Wait()
	elapsed := time.Since(started)

	closeChatPairs(ctx, ps)

	sort.Slice(latencies, func(a, b int) bool { return latencies[a] < latencies[b] })
	res := Result{Name: fmt.Sprintf("chat.unread delivery (%d sessions)", connected), Rate: int(float64(sent.Load()) / max(elapsed.Seconds(), 1)),
		Duration: elapsed, Sent: sent.Load(), OK: int64(len(latencies)), Errors: errs.Load(), Status: map[int]int64{}, ErrorSamples: samples,
		SLO: SLO{P95: 250 * time.Millisecond, P99: 500 * time.Millisecond, MaxErrRate: 0.001}}
	if len(latencies) > 0 {
		res.P50, res.P90 = percentile(latencies, 0.50), percentile(latencies, 0.90)
		res.P95, res.P99, res.Max = percentile(latencies, 0.95), percentile(latencies, 0.99), latencies[len(latencies)-1]
		res.Throughput = float64(len(latencies)) / elapsed.Seconds()
	}
	res.Check()
	if setupErrors > 0 {
		res.Violations = append(res.Violations, fmt.Sprintf("%d pairs failed to connect", setupErrors))
	}
	if missing := sent.Load() - res.OK; missing > 0 {
		res.Violations = append(res.Violations, fmt.Sprintf("%d unread events did not reach the recipient", missing))
	}
	Report(t, cfg, "chat-unread-delivery", []Result{res})
}
