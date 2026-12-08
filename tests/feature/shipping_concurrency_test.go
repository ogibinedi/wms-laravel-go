package feature_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/catalog"
	"app/modules/inventory"
	"app/modules/outbound"
	"app/modules/shipping"
	"app/services"
)

func TestConcurrentDispatchSameShipmentDeductsStockExactlyOnce(t *testing.T) {
	client := setupConcurrencyClient(t)
	ctx := client.Context()
	svc := services.From(ctx)
	inv := svc.Inventory
	outSvc := svc.Outbound
	shpSvc := svc.Shipping

	prod := catalog.Product{Name: "Concurrent Ship Tee", SKU: "SHP-CONC-1", Price: 75000, Stock: 0}
	if err := model.Create(ctx, &prod); err != nil {
		t.Fatalf("create prod: %v", err)
	}
	loc, err := inv.CreateLocation(ctx, inventory.LocationInput{
		Code:     "SHP-A1",
		Name:     "Rak Dispatch",
		Zone:     inventory.ZoneStorage,
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("create loc: %v", err)
	}
	if _, err := inv.Receive(ctx, inventory.MutateInput{ProductID: prod.ID, LocationID: loc.ID, Qty: 10}); err != nil {
		t.Fatalf("receive: %v", err)
	}

	ord, err := outSvc.CreateOrder(ctx, outbound.CreateOrderInput{
		OrderNumber:  "OUT-SHP-CONC",
		CustomerName: "Conc Customer",
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if _, err := outSvc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{
		ProductID:  prod.ID,
		LocationID: loc.ID,
		OrderedQty: 4,
	}); err != nil {
		t.Fatalf("save item: %v", err)
	}
	if _, err := inv.Reserve(ctx, inventory.MutateInput{
		ProductID:      prod.ID,
		LocationID:     loc.ID,
		Qty:            4,
		ReferenceType:  "outbound",
		ReferenceID:    ord.ID,
		IdempotencyKey: "CONC-RES-1",
	}); err != nil {
		t.Fatalf("reserve balance: %v", err)
	}

	// Promote order straight to READY_TO_SHIP in DB for focused Dispatch concurrency test.
	if _, err := db.Table("outbound_orders").
		WhereEq("id", ord.ID).
		Update(ctx, db.Values{"status": outbound.StatusReadyToShip}); err != nil {
		t.Fatalf("set order READY_TO_SHIP: %v", err)
	}

	courier, err := shpSvc.CreateCourier(ctx, shipping.CourierInput{
		Code:     "CONC-KUR",
		Name:     "Concurrent Courier",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("create courier: %v", err)
	}
	sh, err := shpSvc.CreateShipment(ctx, shipping.CreateShipmentInput{
		ShipmentNumber:  "SHP-CONC-1",
		OutboundOrderID: ord.ID,
		CourierID:       courier.ID,
		WeightGrams:     1000,
		ColliCount:      1,
	})
	if err != nil {
		t.Fatalf("create shipment: %v", err)
	}

	const workers = 10
	var succeeded, expectedConflict, unexpected atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			<-start
			_, err := shpSvc.DispatchShipment(ctx, sh.ID, shipping.DispatchInput{
				Version:        1,
				TrackingNumber: "AWB-CONC-UNIQUE",
				HandedOverTo:   "Driver 1",
			})
			switch {
			case err == nil:
				succeeded.Add(1)
			case errors.Is(err, shipping.ErrVersionConflict), errors.Is(err, shipping.ErrShipmentNotPending):
				expectedConflict.Add(1)
			default:
				unexpected.Add(1)
				t.Errorf("unexpected dispatch err: %v", err)
			}
		})
	}
	close(start)
	wg.Wait()

	if got := unexpected.Load(); got != 0 {
		t.Fatalf("expected 0 unexpected errors, got %d", got)
	}
	if succeeded.Load() != 1 || expectedConflict.Load() != workers-1 {
		t.Fatalf("expected 1 succeeded & %d conflicts, got ok=%d conflict=%d", workers-1, succeeded.Load(), expectedConflict.Load())
	}

	bal, err := model.Query[inventory.Balance]().
		WhereEq("product_id", prod.ID).
		WhereEq("location_id", loc.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	if bal.OnHand != 6 || bal.Reserved != 0 {
		t.Fatalf("expected on_hand=6 reserved=0, got on_hand=%d reserved=%d", bal.OnHand, bal.Reserved)
	}

	outCount, err := model.Query[inventory.Movement]().
		WhereEq("product_id", prod.ID).
		WhereEq("movement_type", inventory.MovementOut).
		Count(ctx)
	if err != nil || outCount != 1 {
		t.Fatalf("expected exactly 1 OUT movement, got %d err=%v", outCount, err)
	}
}
