package shared_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"app/modules/shared"
)

type memoryCache struct {
	entries map[string][]byte
}

func newMemoryCache() *memoryCache {
	return &memoryCache{entries: make(map[string][]byte)}
}

func (m *memoryCache) Get(_ context.Context, key string) ([]byte, bool, error) {
	v, ok := m.entries[key]
	return v, ok, nil
}

func (m *memoryCache) Put(_ context.Context, key string, value []byte, _ time.Duration) error {
	m.entries[key] = append([]byte(nil), value...)
	return nil
}

func (m *memoryCache) Forget(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(m.entries, k)
	}
	return nil
}

func (m *memoryCache) Flush(context.Context) error {
	clear(m.entries)
	return nil
}

func TestRememberJSONHitsCachesAndSkipsErrors(t *testing.T) {
	ctx := context.Background()
	c := newMemoryCache()

	calls := 0
	loader := func(context.Context) (map[string]int, error) {
		calls++
		return map[string]int{"total": 42}, nil
	}

	first, err := shared.RememberJSON(ctx, c, "k:1", time.Minute, loader)
	if err != nil || first["total"] != 42 || calls != 1 {
		t.Fatalf("unexpected first load: val=%v err=%v calls=%d", first, err, calls)
	}

	second, err := shared.RememberJSON(ctx, c, "k:1", time.Minute, loader)
	if err != nil || second["total"] != 42 || calls != 1 {
		t.Fatalf("expected cache hit on second load: val=%v err=%v calls=%d", second, err, calls)
	}

	// Corrupt cache bytes should be ignored and recomputed cleanly.
	c.entries["k:1"] = []byte("{not-json")
	third, err := shared.RememberJSON(ctx, c, "k:1", time.Minute, loader)
	if err != nil || third["total"] != 42 || calls != 2 {
		t.Fatalf("expected recompute after corrupt cache: val=%v err=%v calls=%d", third, err, calls)
	}

	// Errors must never be cached.
	errCalls := 0
	errLoader := func(context.Context) (int, error) {
		errCalls++
		return 0, errors.New("boom")
	}
	if _, err := shared.RememberJSON(ctx, c, "k:err", time.Minute, errLoader); err == nil {
		t.Fatal("expected error")
	}
	if _, err := shared.RememberJSON(ctx, c, "k:err", time.Minute, errLoader); err == nil || errCalls != 2 {
		t.Fatalf("expected error not to be cached: errCalls=%d", errCalls)
	}

	if err := c.Forget(ctx, "k:1"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := c.Get(ctx, "k:1"); ok {
		t.Fatal("expected k:1 to be forgotten")
	}
}

func TestNoopCacheAlwaysMisses(t *testing.T) {
	ctx := context.Background()
	c := shared.NoopCache{}

	calls := 0
	for range 2 {
		_, err := shared.RememberJSON(ctx, c, "k:noop", time.Minute, func(context.Context) (string, error) {
			calls++
			return "ok", nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Fatalf("expected NoopCache to miss every time, got %d calls", calls)
	}
}
