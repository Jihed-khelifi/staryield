// Package batch coalesces concurrent calls into bounded operations.
package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Queue groups only independent operations. A repeated key starts a new statement.
// Each caller waits for its own result, including commit. No background
// worker lives beyond the request group. An existing transaction never joins.
type Queue[K comparable, V, R any] struct {
	mu      sync.Mutex
	current [2]*group[K, V, R]
}
type group[K comparable, V, R any] struct {
	items map[K]*callItem[V, R]
	done  chan struct{}
}
type callItem[V, R any] struct {
	ctx    context.Context
	input  V
	result R
	err    error
}

func (b *Queue[K, V, R]) Do(ctx context.Context, key K, value V, run func(context.Context, []V) (map[K]R, error)) (R, error) {
	call := &callItem[V, R]{ctx: ctx, input: value}
	b.mu.Lock()
	// Both peers often send simultaneously. Give the second writer its own
	// group so a hot conversation cannot fragment unrelated batches.
	slot := 0
	if front := b.current[0]; front != nil && front.items[key] != nil {
		slot = 1
	}
	g := b.current[slot]
	if g == nil || g.items[key] != nil {
		g = &group[K, V, R]{items: make(map[K]*callItem[V, R]), done: make(chan struct{})}
		b.current[slot] = g
		time.AfterFunc(500*time.Microsecond, func() {
			b.mu.Lock()
			if b.current[slot] == g {
				b.current[slot] = nil
			}
			b.mu.Unlock()
			defer close(g.done)
			defer func() {
				if recovered := recover(); recovered != nil {
					for _, c := range g.items {
						c.err = fmt.Errorf("batch operation panicked (%T)", recovered)
					}
				}
			}()
			inputs := make([]V, 0, len(g.items))
			for _, c := range g.items {
				c.err = c.ctx.Err()
				if c.err == nil {
					inputs = append(inputs, c.input)
				}
			}
			if len(inputs) == 0 {
				return
			}
			// One disconnected peer must not cancel commits for other users.
			groupCtx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			rows, err := run(groupCtx, inputs)
			for k, c := range g.items {
				if c.err == nil {
					c.result, c.err = rows[k], err
				}
			}
		})
	}
	g.items[key] = call
	if len(g.items) >= 32 {
		b.current[slot] = nil
	}
	b.mu.Unlock()
	<-g.done
	return call.result, call.err
}
