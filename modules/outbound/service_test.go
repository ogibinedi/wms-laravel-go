package outbound_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/modules/outbound"
	"app/modules/shared"
)

type fakeOrderRepo struct {
	nextOrderID int64
	nextItemID  int64
	nextScanID  int64
	orders      map[int64]outbound.OutboundOrder
	items       map[int64][]outbound.OutboundItem
	scans       map[string]outbound.OutboundScan
}

func newFakeOrderRepo() *fakeOrderRepo {
	return &fakeOrderRepo{
		orders: make(map[int64]outbound.OutboundOrder),
		items:  make(map[int64][]outbound.OutboundItem),
		scans:  make(map[string]outbound.OutboundScan),
	}
}

func (f *fakeOrderRepo) List(context.Context, string, string, pagination.Page) (*pagination.Paginator[outbound.OutboundOrder], error) {
	return nil, nil
}
func (f *fakeOrderRepo) FindWithDetails(_ context.Context, id int64) (outbound.OutboundOrder, error) {
	o, ok := f.orders[id]
	if !ok {
		return outbound.OutboundOrder{}, outbound.ErrNotFound
	}
	o.Items = append([]outbound.OutboundItem(nil), f.items[id]...)
	return o, nil
}
func (f *fakeOrderRepo) LockByID(_ context.Context, id int64) (outbound.OutboundOrder, error) {
	o, ok := f.orders[id]
	if !ok {
		return outbound.OutboundOrder{}, outbound.ErrNotFound
	}
	return o, nil
}
func (f *fakeOrderRepo) Create(_ context.Context, o *outbound.OutboundOrder) error {
	f.nextOrderID++
	o.ID = f.nextOrderID
	if o.Version == 0 {
		o.Version = 1
	}
	f.orders[o.ID] = *o
	return nil
}
func (f *fakeOrderRepo) TransitionOptimistic(
	_ context.Context,
	id int64,
	expectedStatus, nextStatus string,
	expectedVersion int64,
	extra db.Values,
) (bool, error) {
	o, ok := f.orders[id]
	if !ok || o.Status != expectedStatus || o.Version != expectedVersion {
		return false, nil
	}
	o.Status = nextStatus
	o.Version = expectedVersion + 1
	if ts, ok := extra["reserved_at"].(time.Time); ok {
		o.ReservedAt = &ts
	}
	if ts, ok := extra["picked_at"].(time.Time); ok {
		o.PickedAt = &ts
	}
	if ts, ok := extra["packed_at"].(time.Time); ok {
		o.PackedAt = &ts
	}
	f.orders[id] = o
	return true, nil
}
func (f *fakeOrderRepo) UpsertItem(_ context.Context, orderID, productID, locationID, orderedQty int64) (outbound.OutboundItem, error) {
	list := f.items[orderID]
	for i := range list {
		if list[i].ProductID == productID && list[i].LocationID == locationID {
			list[i].OrderedQty = orderedQty
			f.items[orderID] = list
			return list[i], nil
		}
	}
	f.nextItemID++
	it := outbound.OutboundItem{
		ID:              f.nextItemID,
		OutboundOrderID: orderID,
		ProductID:       productID,
		LocationID:      locationID,
		OrderedQty:      orderedQty,
	}
	f.items[orderID] = append(list, it)
	return it, nil
}
func (f *fakeOrderRepo) ListItemsSorted(_ context.Context, orderID int64) ([]outbound.OutboundItem, error) {
	// Intentionally return insertion order in fake so unit test verifies service defensive sort!
	list := f.items[orderID]
	out := make([]outbound.OutboundItem, len(list))
	copy(out, list)
	return out, nil
}
func (f *fakeOrderRepo) UpdateItemProgress(_ context.Context, itemID, pickedQty, packedQty int64, lastCode *string) error {
	for orderID, list := range f.items {
		for i := range list {
			if list[i].ID == itemID {
				list[i].PickedQty = pickedQty
				list[i].PackedQty = packedQty
				list[i].LastScannedCode = lastCode
				f.items[orderID] = list
				return nil
			}
		}
	}
	return outbound.ErrNotFound
}
func (f *fakeOrderRepo) DeleteItem(_ context.Context, orderID, itemID int64) error {
	list := f.items[orderID]
	for i := range list {
		if list[i].ID == itemID {
			f.items[orderID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return outbound.ErrNotFound
}
func (f *fakeOrderRepo) FindScanByScanID(_ context.Context, scanID string) (outbound.OutboundScan, error) {
	sc, ok := f.scans[scanID]
	if !ok {
		return outbound.OutboundScan{}, outbound.ErrNotFound
	}
	return sc, nil
}
func (f *fakeOrderRepo) CreateScan(_ context.Context, s *outbound.OutboundScan) error {
	f.nextScanID++
	s.ID = f.nextScanID
	f.scans[s.ScanID] = *s
	return nil
}
func (f *fakeOrderRepo) ListRecentScans(context.Context, int64, int) ([]outbound.OutboundScan, error) {
	return nil, nil
}

type fakeRefRepo struct {
	products  map[int64]bool
	locations map[int64]bool
}

func (f fakeRefRepo) ListActiveProducts(context.Context) ([]outbound.ProductRef, error) {
	return nil, nil
}
func (f fakeRefRepo) ListActiveLocations(context.Context) ([]outbound.LocationRef, error) {
	return nil, nil
}
func (f fakeRefRepo) ProductExists(_ context.Context, id int64) (bool, error) {
	return f.products[id], nil
}
func (f fakeRefRepo) LocationExists(_ context.Context, id int64) (bool, error) {
	return f.locations[id], nil
}
func (f fakeRefRepo) ListAvailableBalances(context.Context) ([]outbound.AvailableBalance, error) {
	return nil, nil
}

type fakeBarcodeLookup struct {
	codes map[string]outbound.BarcodeMatch
}

func (f fakeBarcodeLookup) LookupBarcode(_ context.Context, code string) (outbound.BarcodeMatch, error) {
	if m, ok := f.codes[code]; ok {
		return m, nil
	}
	return outbound.BarcodeMatch{}, outbound.ErrNotFound
}

type fakeAllocator struct {
	reserveSeq []outbound.StockReserveInput
	releaseSeq []outbound.StockReserveInput
	failErr    error
}

func (f *fakeAllocator) Reserve(_ context.Context, in outbound.StockReserveInput) error {
	if f.failErr != nil {
		return f.failErr
	}
	f.reserveSeq = append(f.reserveSeq, in)
	return nil
}
func (f *fakeAllocator) Release(_ context.Context, in outbound.StockReserveInput) error {
	f.releaseSeq = append(f.releaseSeq, in)
	return nil
}

func TestReserveAndCancelSortItemsDeterministicallyAntiDeadlock(t *testing.T) {
	ctx := context.Background()
	orders := newFakeOrderRepo()
	alloc := &fakeAllocator{}
	svc := outbound.NewService(
		orders,
		fakeRefRepo{
			products:  map[int64]bool{10: true, 20: true},
			locations: map[int64]bool{1: true, 2: true, 5: true},
		},
		fakeBarcodeLookup{},
		alloc,
		shared.NoopTransactor{},
	)

	ord, err := svc.CreateOrder(ctx, outbound.CreateOrderInput{CustomerName: "Toko Uji"})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	// Insert intentionally out-of-order: (20,2), (10,5), (10,1).
	_, _ = svc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{ProductID: 20, LocationID: 2, OrderedQty: 3})
	_, _ = svc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{ProductID: 10, LocationID: 5, OrderedQty: 2})
	_, _ = svc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{ProductID: 10, LocationID: 1, OrderedQty: 1})

	reserved, err := svc.ReserveOrder(ctx, ord.ID, 1)
	if err != nil {
		t.Fatalf("reserve order: %v", err)
	}
	if reserved.Status != outbound.StatusReserved || reserved.Version != 2 {
		t.Fatalf("unexpected reserved state: %+v", reserved)
	}

	wantOrder := [][2]int64{{10, 1}, {10, 5}, {20, 2}}
	if len(alloc.reserveSeq) != len(wantOrder) {
		t.Fatalf("expected %d reserves, got %d", len(wantOrder), len(alloc.reserveSeq))
	}
	for i, w := range wantOrder {
		if alloc.reserveSeq[i].ProductID != w[0] || alloc.reserveSeq[i].LocationID != w[1] {
			t.Fatalf("reserve[%d] = (%d,%d), want (%d,%d)", i, alloc.reserveSeq[i].ProductID, alloc.reserveSeq[i].LocationID, w[0], w[1])
		}
	}

	cancelled, err := svc.CancelOrder(ctx, ord.ID, reserved.Version)
	if err != nil {
		t.Fatalf("cancel order: %v", err)
	}
	if cancelled.Status != outbound.StatusCancelled {
		t.Fatalf("expected CANCELLED, got %s", cancelled.Status)
	}
	for i, w := range wantOrder {
		if alloc.releaseSeq[i].ProductID != w[0] || alloc.releaseSeq[i].LocationID != w[1] {
			t.Fatalf("release[%d] = (%d,%d), want (%d,%d)", i, alloc.releaseSeq[i].ProductID, alloc.releaseSeq[i].LocationID, w[0], w[1])
		}
	}
}

func TestOutboundFullLifecycleIdempotencyAndGuards(t *testing.T) {
	ctx := context.Background()
	orders := newFakeOrderRepo()
	alloc := &fakeAllocator{}
	svc := outbound.NewService(
		orders,
		fakeRefRepo{
			products:  map[int64]bool{1: true, 2: true},
			locations: map[int64]bool{1: true},
		},
		fakeBarcodeLookup{
			codes: map[string]outbound.BarcodeMatch{
				"SKU1-BOX6": {Code: "SKU1-BOX6", Label: "Dus", PackQty: 6, ProductID: 1, ProductName: "Item 1"},
				"SKU1-PCS":  {Code: "SKU1-PCS", Label: "Satuan", PackQty: 1, ProductID: 1, ProductName: "Item 1"},
				"OTHER-PCS": {Code: "OTHER-PCS", Label: "Satuan", PackQty: 1, ProductID: 2, ProductName: "Other"},
			},
		},
		alloc,
		shared.NoopTransactor{},
	)

	ord, err := svc.CreateOrder(ctx, outbound.CreateOrderInput{CustomerName: "Pelanggan Test"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.ReserveOrder(ctx, ord.ID, 1); !errors.Is(err, outbound.ErrEmptyOrder) {
		t.Fatalf("expected ErrEmptyOrder, got %v", err)
	}

	_, _ = svc.SaveItem(ctx, ord.ID, outbound.SaveItemInput{ProductID: 1, LocationID: 1, OrderedQty: 7})

	ord, err = svc.ReserveOrder(ctx, ord.ID, 1)
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}

	// ScanPick on RESERVED promotes automatically to PICKING.
	res1, err := svc.ScanPick(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-BOX6", ScanID: "pick-uuid-1"})
	if err != nil || res1.Scan.QtyAdded != 6 || res1.Duplicate {
		t.Fatalf("unexpected res1: %+v err=%v", res1, err)
	}

	// Duplicate scan_id returns Duplicate=true without adding qty again.
	dup, err := svc.ScanPick(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-BOX6", ScanID: "pick-uuid-1"})
	if err != nil || !dup.Duplicate {
		t.Fatalf("expected duplicate pick, got %+v err=%v", dup, err)
	}

	// Wrong item & over-pick guards.
	if _, err := svc.ScanPick(ctx, ord.ID, outbound.ScanInput{Code: "OTHER-PCS"}); !errors.Is(err, outbound.ErrItemNotInOrder) {
		t.Fatalf("expected ErrItemNotInOrder, got %v", err)
	}
	if _, err := svc.ScanPick(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-BOX6"}); !errors.Is(err, outbound.ErrExceedsOrderedQty) {
		t.Fatalf("expected ErrExceedsOrderedQty, got %v", err)
	}
	if _, err := svc.CompletePicking(ctx, ord.ID, 0); !errors.Is(err, outbound.ErrIncompletePicking) {
		t.Fatalf("expected ErrIncompletePicking, got %v", err)
	}

	// Finish remaining 1 unit pick, then transition to PACKING.
	if _, err := svc.ScanPick(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-PCS"}); err != nil {
		t.Fatalf("pick final unit: %v", err)
	}
	ord, err = svc.CompletePicking(ctx, ord.ID, 0)
	if err != nil || ord.Status != outbound.StatusPacking {
		t.Fatalf("expected PACKING, got %+v err=%v", ord, err)
	}

	// Packing scan guards.
	if _, err := svc.ScanPack(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-PCS", Multiplier: 8}); !errors.Is(err, outbound.ErrExceedsPickedQty) {
		t.Fatalf("expected ErrExceedsPickedQty, got %v", err)
	}
	if _, err := svc.ScanPack(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-BOX6"}); err != nil {
		t.Fatalf("pack 6: %v", err)
	}
	if _, err := svc.CompletePacking(ctx, ord.ID, 0); !errors.Is(err, outbound.ErrIncompletePacking) {
		t.Fatalf("expected ErrIncompletePacking, got %v", err)
	}
	if _, err := svc.ScanPack(ctx, ord.ID, outbound.ScanInput{Code: "SKU1-PCS"}); err != nil {
		t.Fatalf("pack final unit: %v", err)
	}

	ord, err = svc.CompletePacking(ctx, ord.ID, 0)
	if err != nil || ord.Status != outbound.StatusReadyToShip {
		t.Fatalf("expected READY_TO_SHIP, got %+v err=%v", ord, err)
	}
	if _, err := svc.CancelOrder(ctx, ord.ID, ord.Version); !errors.Is(err, outbound.ErrInvalidStatusTransition) {
		t.Fatalf("expected ErrInvalidStatusTransition canceling packed order, got %v", err)
	}
}
