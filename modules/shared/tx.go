package shared

import (
	"context"
	"math/rand/v2"
	"strings"
	"time"

	"go.laravel.com/db"
)

// DefaultTxAttempts retries transient MariaDB Deadlock (1213), LockTimeout
// (1205/3572), and Snapshot Isolation (1020) conflicts during concurrency.
const DefaultTxAttempts = 3

type Transactor interface {
	Transaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type DBTransactor struct {
	attempts int
}

func NewTransactor(attempts int) Transactor {
	if attempts < 1 {
		attempts = DefaultTxAttempts
	}

	return DBTransactor{attempts: attempts}
}

func IsRetryableTxError(err error) bool {
	if err == nil {
		return false
	}

	failure := db.FailureOf(err)
	if failure == db.Deadlock || failure == db.LockTimeout {
		return true
	}

	// MariaDB 11.6+/13 enables innodb_snapshot_isolation=1 by default, returning
	// Error 1020 when a concurrent transaction modifies a row before FOR UPDATE.
	return strings.Contains(err.Error(), "Error 1020")
}

func (t DBTransactor) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if db.InTransaction(ctx) {
		return db.Transaction(ctx, fn)
	}

	var err error
	attempts := max(t.attempts, 1)

	for i := range attempts {
		err = db.Transaction(ctx, fn)
		if err == nil || !IsRetryableTxError(err) || ctx.Err() != nil {
			return err
		}
		if i+1 < attempts {
			backoff := time.Duration(3+rand.IntN(10)) * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
	}

	return err
}

type NoopTransactor struct{}

func (NoopTransactor) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
