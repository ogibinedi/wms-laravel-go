package feature_test

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"go.laravel.com/model"

	"app/modules/catalog"
	"app/modules/inventory"
	"app/modules/outbound"
	"app/services"
)

func TestOutbound20ConcurrentOppositeReservesNoDeadlock(t *testing.T) {
	client := setupConcurrencyClient(t)
	ctx := client.Context()
	svc := services.From(ctx)
	inv := svc.Inventory
	outSvc := svc.Outbound

	p1 := catalog.Product{Name: "Outbound Conc A", SKU: "OCONC-A", Price: 10000, Stock: 0}
	p2 := catalog.Product{Name: "Outbound Conc B", SKU: "OCONC-B", Price: 20000, Stock: 0}
	if err := model.Create(ctx, &p1); err != nil {
		t.Fatalf("create p1: %v", err)
	}
	if err := model.Create(ctx, &p2); err != nil {
		t.Fatalf("create p2: %v", err)
	}

	loc, err := inv.CreateLocation(ctx, inventory.LocationInput{
		Code:     "OUT-A1",
		Name:     "Rak Concurrency Outbound",
		Zone:     inventory.ZoneStorage,
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("create loc: %v", err)
	}

	if _, err := inv.Receive(ctx, inventory.MutateInput{ProductID: p1.ID, LocationID: loc.ID, Qty: 10}); err != nil {
		t.Fatalf("seed p1: %v", err)
	}
	if _, err := inv.Receive(ctx, inventory.MutateInput{ProductID: p2.ID, LocationID: loc.ID, Qty: 10}); err != nil {
		t.Fatalf("seed p2: %v", err)
	}

	const totalOrders = 20
	orderIDs := make([]int64, 0, totalOrders)
	for i := range totalOrders {
		ord, err := outSvc.CreateOrder(ctx, outbound.CreateOrderInput{
			OrderNumber:  fmt.Sprintf("OUT-CONC-%02d", i+1),
			CustomerName: fmt.Sprintf("Cust %d", i+1),
		})
		if err != nil {
			t.Fatalf("create order %d: %v", i, err)
		}

		// Half add (P1, P2), half add (P2, P1) to deliberately provoke lock-order inversion
		// unless ReserveOrder sorts items identically by (product_id, location_id).
		firstProd, secondProd := p1.ID, p2.ID
		if i%2 == 1 {
			firstProd, secondProd = p2.ID, p1.ID
		}
		if _, err := outSvc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{ProductID: firstProd, LocationID: loc.ID, OrderedQty: 1}); err != nil {
			t.Fatalf("save item 1 order %d: %v", i, err)
		}
		if _, err := outSvc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{ProductID: secondProd, LocationID: loc.ID, OrderedQty: 1}); err != nil {
			t.Fatalf("save item 2 order %d: %v", i, err)
		}
		orderIDs = append(orderIDs, ord.ID)
	}

	var succeeded, insufficient, unexpected atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup

	for _, id := range orderIDs {
		wg.Go(func() {
			<-start
			_, err := outSvc.ReserveOrder(ctx, id, 1)
			switch {
			case err == nil:
				succeeded.Add(1)
			case errors.Is(err, outbound.ErrInsufficientStock):
				insufficient.Add(1)
			default:
				unexpected.Add(1)
				t.Errorf("unexpected reserve err for order %d: %v", id, err)
			}
		})
	}
	close(start)
	wg.Wait()

	if got := unexpected.Load(); got != 0 {
		t.Fatalf("expected 0 unexpected/deadlock errors, got %d", got)
	}
	if succeeded.Load() != 10 || insufficient.Load() != 10 {
		t.Fatalf("expected 10 succeeded & 10 insufficient, got ok=%d insuff=%d", succeeded.Load(), insufficient.Load())
	}

	for _, pid := range []int64{p1.ID, p2.ID} {
		bal, err := model.Query[inventory.Balance]().
			WhereEq("product_id", pid).
			WhereEq("location_id", loc.ID).
			First(ctx)
		if err != nil {
			t.Fatalf("load balance product %d: %v", pid, err)
		}
		if bal.OnHand != 10 || bal.Reserved != 10 || bal.Available() != 0 {
			t.Fatalf("product %d balance mismatch: on_hand=%d reserved=%d avail=%d", pid, bal.OnHand, bal.Reserved, bal.Available())
		}
	}
}
