package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/joho/godotenv"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/modules/catalog"
	"app/modules/inventory"
	"app/services"
)

func setupConcurrencyClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	baseURL := os.Getenv("DATABASE_URL")
	if baseURL == "" {
		envMap, err := godotenv.Read(filepath.Join("..", "..", ".env"))
		if err != nil {
			t.Fatalf("read .env: %v", err)
		}
		baseURL = envMap["DATABASE_URL"]
	}
	if baseURL == "" {
		t.Fatal("DATABASE_URL is not set")
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("parse DATABASE_URL: %v", err)
	}

	adminDB, err := db.Open(db.Config{URL: baseURL}, mysql.Driver)
	if err != nil {
		t.Fatalf("open admin db: %v", err)
	}

	concName := "laravel_go_test_conc"
	if _, err := adminDB.Exec(t.Context(), "DROP DATABASE IF EXISTS `"+concName+"`"); err != nil {
		adminDB.Close()
		t.Fatalf("drop conc db: %v", err)
	}
	if _, err := adminDB.Exec(t.Context(), "CREATE DATABASE `"+concName+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		adminDB.Close()
		t.Fatalf("create conc db: %v", err)
	}

	t.Cleanup(func() {
		_, _ = adminDB.Exec(t.Context(), "DROP DATABASE IF EXISTS `"+concName+"`")
		_ = adminDB.Close()
	})

	u.Path = "/" + concName
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "memory",
		"DATABASE_URL":         u.String(),
		"FEATURE_STORE":        "memory",
		"INERTIA_SSR":          "false",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SEARCH_ENGINE":        "database",
		"SESSION_DRIVER":       "memory",
		"SMS_SENDER":           "log",
		"WORKFLOW_STORE":       "memory",
	}))

	client.Command("migrate").AssertSuccessful()
	return client
}

func TestInventory20ConcurrentGoroutinesOnMariaDB(t *testing.T) {
	client := setupConcurrencyClient(t)
	ctx := client.Context()
	inv := services.From(ctx).Inventory

	// Create test fixtures directly in the real concurrency DB.
	p1 := catalog.Product{Name: "Concurrent Tee", SKU: "CONC-001", Price: 50000, Stock: 0}
	if err := model.Create(ctx, &p1); err != nil {
		t.Fatalf("create p1: %v", err)
	}
	p2 := catalog.Product{Name: "Concurrent Transfer", SKU: "CONC-002", Price: 60000, Stock: 0}
	if err := model.Create(ctx, &p2); err != nil {
		t.Fatalf("create p2: %v", err)
	}
	p3 := catalog.Product{Name: "Concurrent Idempotent", SKU: "CONC-003", Price: 70000, Stock: 0}
	if err := model.Create(ctx, &p3); err != nil {
		t.Fatalf("create p3: %v", err)
	}

	locA := inventory.Location{Code: "CONC-A", Name: "Rak A", Zone: inventory.ZoneStorage, IsActive: true}
	if err := model.Create(ctx, &locA); err != nil {
		t.Fatalf("create locA: %v", err)
	}
	locB := inventory.Location{Code: "CONC-B", Name: "Rak B", Zone: inventory.ZoneStorage, IsActive: true}
	if err := model.Create(ctx, &locB); err != nil {
		t.Fatalf("create locB: %v", err)
	}

	const workers = 20

	// 1) 20 concurrent Receive(+5) -> exact 100 on_hand, 0 errors.
	t.Run("20_concurrent_receives", func(t *testing.T) {
		var wg sync.WaitGroup
		var errs atomic.Int64
		start := make(chan struct{})

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				_, err := inv.Receive(ctx, inventory.MutateInput{
					ProductID:      p1.ID,
					LocationID:     locA.ID,
					Qty:            5,
					IdempotencyKey: fmt.Sprintf("conc-rcv-%d", idx),
				})
				if err != nil {
					errs.Add(1)
					t.Errorf("worker %d Receive err: %v", idx, err)
				}
			}(i)
		}
		close(start)
		wg.Wait()

		if errs.Load() != 0 {
			t.Fatalf("expected 0 errors, got %d", errs.Load())
		}
		bal, err := model.Query[inventory.Balance]().WhereEq("product_id", p1.ID).WhereEq("location_id", locA.ID).First(ctx)
		if err != nil || bal.OnHand != 100 {
			t.Fatalf("got balance %+v (err=%v), want on_hand=100", bal, err)
		}
		prod, _ := model.Find[catalog.Product](ctx, p1.ID)
		if prod.Stock != 100 {
			t.Fatalf("got synced product.stock=%d, want 100", prod.Stock)
		}
	})

	// 2) 20 concurrent Deduct(10) when on_hand=100 -> 10 succeed, 10 get ErrInsufficientStock, final on_hand=0.
	t.Run("20_concurrent_deducts_never_negative", func(t *testing.T) {
		var wg sync.WaitGroup
		var okCount, failCount, otherErr atomic.Int64
		start := make(chan struct{})

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				_, err := inv.Deduct(ctx, inventory.MutateInput{
					ProductID:      p1.ID,
					LocationID:     locA.ID,
					Qty:            10,
					IdempotencyKey: fmt.Sprintf("conc-ded-%d", idx),
				})
				switch {
				case err == nil:
					okCount.Add(1)
				case errors.Is(err, inventory.ErrInsufficientStock):
					failCount.Add(1)
				default:
					otherErr.Add(1)
					t.Errorf("worker %d unexpected Deduct err: %v", idx, err)
				}
			}(i)
		}
		close(start)
		wg.Wait()

		if otherErr.Load() != 0 || okCount.Load() != 10 || failCount.Load() != 10 {
			t.Fatalf("got ok=%d insufficient=%d other=%d, want ok=10 insufficient=10 other=0", okCount.Load(), failCount.Load(), otherErr.Load())
		}
		bal, _ := model.Query[inventory.Balance]().WhereEq("product_id", p1.ID).WhereEq("location_id", locA.ID).First(ctx)
		if bal.OnHand != 0 {
			t.Fatalf("got on_hand=%d, want 0", bal.OnHand)
		}
		prod, _ := model.Find[catalog.Product](ctx, p1.ID)
		if prod.Stock != 0 {
			t.Fatalf("got synced product.stock=%d, want 0", prod.Stock)
		}
	})

	// 3) 20 concurrent bidirectional Transfers (10 A->B qty 2, 10 B->A qty 2) -> 0 deadlocks, total conserved.
	t.Run("20_concurrent_bidirectional_transfers_no_deadlock", func(t *testing.T) {
		if _, err := inv.Receive(ctx, inventory.MutateInput{ProductID: p2.ID, LocationID: locA.ID, Qty: 50}); err != nil {
			t.Fatalf("seed locA: %v", err)
		}
		if _, err := inv.Receive(ctx, inventory.MutateInput{ProductID: p2.ID, LocationID: locB.ID, Qty: 50}); err != nil {
			t.Fatalf("seed locB: %v", err)
		}

		var wg sync.WaitGroup
		var errs atomic.Int64
		start := make(chan struct{})

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				fromID, toID := locA.ID, locB.ID
				if idx%2 == 1 {
					fromID, toID = locB.ID, locA.ID
				}
				_, err := inv.Transfer(ctx, inventory.TransferInput{
					ProductID:      p2.ID,
					FromLocationID: fromID,
					ToLocationID:   toID,
					Qty:            2,
					IdempotencyKey: fmt.Sprintf("conc-tr-%d", idx),
				})
				if err != nil {
					errs.Add(1)
					t.Errorf("worker %d Transfer err: %v", idx, err)
				}
			}(i)
		}
		close(start)
		wg.Wait()

		if errs.Load() != 0 {
			t.Fatalf("expected 0 transfer errors/deadlocks, got %d", errs.Load())
		}
		balA, _ := model.Query[inventory.Balance]().WhereEq("product_id", p2.ID).WhereEq("location_id", locA.ID).First(ctx)
		balB, _ := model.Query[inventory.Balance]().WhereEq("product_id", p2.ID).WhereEq("location_id", locB.ID).First(ctx)
		if balA.OnHand+balB.OnHand != 100 {
			t.Fatalf("stock not conserved: A=%d B=%d total=%d", balA.OnHand, balB.OnHand, balA.OnHand+balB.OnHand)
		}
	})

	// 4) 20 concurrent duplicate Receives with the SAME idempotency_key -> applied exactly once (+7).
	t.Run("20_concurrent_duplicate_idempotency_key", func(t *testing.T) {
		var wg sync.WaitGroup
		var errs atomic.Int64
		start := make(chan struct{})

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				_, err := inv.Receive(ctx, inventory.MutateInput{
					ProductID:      p3.ID,
					LocationID:     locA.ID,
					Qty:            7,
					IdempotencyKey: "same-scan-uuid-123",
				})
				if err != nil {
					errs.Add(1)
					t.Errorf("worker %d duplicate key Receive err: %v", idx, err)
				}
			}(i)
		}
		close(start)
		wg.Wait()

		if errs.Load() != 0 {
			t.Fatalf("expected 0 errors, got %d", errs.Load())
		}
		bal, _ := model.Query[inventory.Balance]().WhereEq("product_id", p3.ID).WhereEq("location_id", locA.ID).First(ctx)
		if bal.OnHand != 7 {
			t.Fatalf("got on_hand=%d, want 7 (applied once)", bal.OnHand)
		}
		count, _ := model.Query[inventory.Movement]().WhereEq("product_id", p3.ID).Count(ctx)
		if count != 1 {
			t.Fatalf("got %d movements, want 1", count)
		}
	})
}
