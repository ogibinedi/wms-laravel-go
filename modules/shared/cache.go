package shared

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

const CacheKeyDashboardOverview = "wms:dashboard:overview"

func CacheKeyBarcode(code string) string {
	return "wms:catalog:barcode:" + strings.ToUpper(strings.TrimSpace(code))
}

// Cache abstracts go.laravel.com/cache so domain services can test cleanly with
// NoopCache or an in-memory stub without requiring a full Laravel scope.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Put(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Forget(ctx context.Context, keys ...string) error
	Flush(ctx context.Context) error
}

type LaravelCache struct{}

func NewLaravelCache() Cache {
	return LaravelCache{}
}

func (LaravelCache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	return cache.Get[[]byte](ctx, key)
}

func (LaravelCache) Put(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return cache.Put(ctx, key, value, ttl)
}

func (LaravelCache) Forget(ctx context.Context, keys ...string) error {
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := cache.Forget(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

func (LaravelCache) Flush(ctx context.Context) error {
	return cache.Flush(ctx)
}

type NoopCache struct{}

func (NoopCache) Get(context.Context, string) ([]byte, bool, error)        { return nil, false, nil }
func (NoopCache) Put(context.Context, string, []byte, time.Duration) error { return nil }
func (NoopCache) Forget(context.Context, ...string) error                  { return nil }
func (NoopCache) Flush(context.Context) error                              { return nil }

func RememberJSON[T any](
	ctx context.Context,
	c Cache,
	key string,
	ttl time.Duration,
	fn func(context.Context) (T, error),
) (T, error) {
	if c == nil || key == "" || ttl <= 0 {
		return fn(ctx)
	}

	if raw, ok, err := c.Get(ctx, key); err == nil && ok {
		var cached T
		if err := json.Unmarshal(raw, &cached); err == nil {
			return cached, nil
		}
	}

	val, err := fn(ctx)
	if err != nil {
		return val, err
	}

	if encoded, err := json.Marshal(val); err == nil {
		_ = c.Put(ctx, key, encoded, ttl)
	}

	return val, nil
}

// InvalidateOutsideTx skips cache writes while inside an active DB transaction
// so database-backed cache operations never contend with inventory row locks.
func InvalidateOutsideTx(ctx context.Context, c Cache, keys ...string) {
	if c == nil || len(keys) == 0 || db.InTransaction(ctx) {
		return
	}
	_ = c.Forget(ctx, keys...)
}
