package batch

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
)

func TestBatchKeepsResultsSeparate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var q Queue[int, int, int]
		var sizes []int
		var mu sync.Mutex
		run := func(_ context.Context, values []int) (map[int]int, error) {
			mu.Lock()
			sizes = append(sizes, len(values))
			mu.Unlock()
			out := make(map[int]int)
			for _, v := range values {
				key := v % 64
				if _, ok := out[key]; ok {
					t.Errorf("duplicate key %d in batch", key)
				}
				out[key] = v * 2
			}
			return out, nil
		}
		var wg sync.WaitGroup
		for i := range 128 {
			wg.Go(func() {
				got, err := q.Do(t.Context(), i%64, i, run)
				if err != nil || got != i*2 {
					t.Errorf("item %d returned %d, %v", i, got, err)
				}
			})
		}
		wg.Wait()
		if len(sizes) >= 128 {
			t.Fatal("no calls were grouped")
		}
		for _, size := range sizes {
			if size > 32 {
				t.Errorf("oversized batch %d", size)
			}
		}
	})
}

func TestBatchFailureCancellationAndRecovery(t *testing.T) {
	var q Queue[int, int, int]
	sentinel := errors.New("operation failed")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := q.Do(ctx, 1, 1, func(context.Context, []int) (map[int]int, error) { panic("canceled item reached operation") })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	_, err = q.Do(t.Context(), 1, 1, func(context.Context, []int) (map[int]int, error) { return nil, sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	_, err = q.Do(t.Context(), 1, 1, func(context.Context, []int) (map[int]int, error) { panic("private") })
	if err == nil {
		t.Fatal("expected an error after panic")
	}
}
