package redisx

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/Jihed-khelifi/staryield/backend/internal/config"
)

// A transport can return just the first bytes of a Pub/Sub message.
// Force a split inside the word "message" in the subscription header.
type fragmentedConn struct {
	net.Conn
	split *atomic.Bool
}

func (c fragmentedConn) Read(p []byte) (int, error) {
	if c.split.Load() {
		p = p[:min(11, len(p))]
	}
	return c.Conn.Read(p)
}

type fragmentedDial struct{ split *atomic.Bool }

func (d fragmentedDial) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := next(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return fragmentedConn{conn, d.split}, nil
	}
}
func (fragmentedDial) ProcessHook(next redis.ProcessHook) redis.ProcessHook { return next }
func (fragmentedDial) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

func TestFragmentedSubscriptionPreservesEachDelivery(t *testing.T) {
	mr := miniredis.RunT(t)
	cfg := config.RedisConfig{URL: "redis://" + mr.Addr() + "/0", ConnectTimeout: time.Second}
	client, err := New(t.Context(), cfg, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.Options().Protocol != 2 {
		t.Fatal("default subscriptions must not pass through RESP3 push inspection")
	}
	var split atomic.Bool
	client.AddHook(fragmentedDial{&split})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	sub := client.Subscribe(ctx, "events")
	defer sub.Close()
	if _, err = sub.ReceiveTimeout(ctx, time.Second); err != nil {
		t.Fatal(err)
	}
	split.Store(true)
	for _, v := range []string{"first", "second"} {
		if err := client.Publish(ctx, "events", v).Err(); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{"first", "second"} {
		raw, err := sub.ReceiveTimeout(ctx, time.Second)
		msg, ok := raw.(*redis.Message)
		if err != nil || !ok || msg.Payload != want {
			t.Fatalf("expected %s, got %+v (%v)", want, raw, err)
		}
	}
}
