package shared

import (
	"context"
	"errors"
	"testing"
)

func TestNoopTransactorRunsAndPropagatesErrors(t *testing.T) {
	tx := NoopTransactor{}
	called := false

	if err := tx.Transaction(context.Background(), func(ctx context.Context) error {
		called = true
		return nil
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("expected fn to be called")
	}

	wantErr := errors.New("boom")
	err := tx.Transaction(context.Background(), func(ctx context.Context) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
}

func TestNewTransactorDefaultsAttempts(t *testing.T) {
	tx, ok := NewTransactor(0).(DBTransactor)
	if !ok {
		t.Fatalf("got %T, want DBTransactor", tx)
	}
	if tx.attempts != DefaultTxAttempts {
		t.Errorf("got attempts %d, want %d", tx.attempts, DefaultTxAttempts)
	}

	custom := NewTransactor(5).(DBTransactor)
	if custom.attempts != 5 {
		t.Errorf("got attempts %d, want 5", custom.attempts)
	}
}

func TestIsRetryableTxError(t *testing.T) {
	if IsRetryableTxError(nil) {
		t.Error("nil should not be retryable")
	}
	if IsRetryableTxError(errors.New("duplicate key")) {
		t.Error("generic error should not be retryable")
	}
	if !IsRetryableTxError(errors.New("Error 1020 (HY000): Record has changed since last read in table 'inventory_balances'")) {
		t.Error("MariaDB Error 1020 should be retryable")
	}
}
