package inventory_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/modules/inventory"
	"app/modules/shared"
)

type fakeLocationRepo struct {
	nextID  int64
	items   map[int64]inventory.Location
	trashed map[int64]inventory.Location
}

func newFakeLocationRepo(seed ...inventory.Location) *fakeLocationRepo {
	r := &fakeLocationRepo{
		items:   make(map[int64]inventory.Location),
		trashed: make(map[int64]inventory.Location),
	}
	for _, loc := range seed {
		if loc.ID > r.nextID {
			r.nextID = loc.ID
		}
		r.items[loc.ID] = loc
	}
	return r
}

func (f *fakeLocationRepo) Paginate(context.Context, pagination.Page, ...shared.Scope[inventory.Location]) (*pagination.Paginator[inventory.Location], error) {
	return nil, nil
}
func (f *fakeLocationRepo) Find(_ context.Context, id int64) (inventory.Location, error) {
	if loc, ok := f.items[id]; ok {
		return loc, nil
	}
	return inventory.Location{}, inventory.ErrNotFound
}
func (f *fakeLocationRepo) FindTrashed(_ context.Context, id int64) (inventory.Location, error) {
	if loc, ok := f.trashed[id]; ok {
		return loc, nil
	}
	return inventory.Location{}, inventory.ErrNotFound
}
func (f *fakeLocationRepo) Create(_ context.Context, m *inventory.Location) error {
	f.nextID++
	m.ID = f.nextID
	f.items[m.ID] = *m
	return nil
}
func (f *fakeLocationRepo) Update(_ context.Context, m *inventory.Location, v db.Values) error {
	if code, ok := v["code"].(string); ok {
		m.Code = code
	}
	if name, ok := v["name"].(string); ok {
		m.Name = name
	}
	if zone, ok := v["zone"].(string); ok {
		m.Zone = zone
	}
	if active, ok := v["is_active"].(bool); ok {
		m.IsActive = active
	}
	f.items[m.ID] = *m
	return nil
}
func (f *fakeLocationRepo) Delete(_ context.Context, m *inventory.Location) error {
	delete(f.items, m.ID)
	f.trashed[m.ID] = *m
	return nil
}
func (f *fakeLocationRepo) Restore(_ context.Context, m *inventory.Location) error {
	delete(f.trashed, m.ID)
	f.items[m.ID] = *m
	return nil
}
func (f *fakeLocationRepo) ForceDelete(_ context.Context, m *inventory.Location) error {
	delete(f.trashed, m.ID)
	return nil
}
func (f *fakeLocationRepo) CountTrashed(context.Context) (int, error) { return len(f.trashed), nil }
func (f *fakeLocationRepo) Search(context.Context, string, bool, pagination.Page) (*pagination.Paginator[inventory.Location], error) {
	return nil, nil
}
func (f *fakeLocationRepo) ListActive(context.Context) ([]inventory.Location, error) {
	return nil, nil
}
func (f *fakeLocationRepo) FindByCode(_ context.Context, code string) (inventory.Location, error) {
	for _, loc := range f.items {
		if loc.Code == code {
			return loc, nil
		}
	}
	return inventory.Location{}, inventory.ErrNotFound
}

type balKey struct {
	productID  int64
	locationID int64
}

type fakeBalanceRepo struct {
	balances  map[balKey]inventory.Balance
	lockOrder []int64
	synced    map[int64]int64
	hasStock  map[int64]bool
}

func newFakeBalanceRepo() *fakeBalanceRepo {
	return &fakeBalanceRepo{
		balances: make(map[balKey]inventory.Balance),
		synced:   make(map[int64]int64),
		hasStock: make(map[int64]bool),
	}
}

func (f *fakeBalanceRepo) List(context.Context, string, int64, bool, pagination.Page) (*pagination.Paginator[inventory.Balance], error) {
	return nil, nil
}
func (*fakeBalanceRepo) EnsureRow(context.Context, int64, int64) error { return nil }
func (f *fakeBalanceRepo) LockOrCreate(_ context.Context, productID, locationID int64) (inventory.Balance, error) {
	f.lockOrder = append(f.lockOrder, locationID)
	k := balKey{productID, locationID}
	b, ok := f.balances[k]
	if !ok {
		b = inventory.Balance{ID: int64(len(f.balances) + 1), ProductID: productID, LocationID: locationID}
		f.balances[k] = b
	}
	return b, nil
}
func (f *fakeBalanceRepo) SaveBalance(_ context.Context, b *inventory.Balance) error {
	f.balances[balKey{b.ProductID, b.LocationID}] = *b
	return nil
}
func (f *fakeBalanceRepo) SyncProductStock(_ context.Context, productID int64) error {
	var total int64
	for k, b := range f.balances {
		if k.productID == productID {
			total += b.OnHand
		}
	}
	f.synced[productID] = total
	return nil
}
func (f *fakeBalanceRepo) Summary(context.Context) (inventory.Summary, error) {
	return inventory.Summary{}, nil
}
func (f *fakeBalanceRepo) HasStock(_ context.Context, locationID int64) (bool, error) {
	return f.hasStock[locationID], nil
}

type fakeMovementRepo struct {
	nextID int64
	items  []inventory.Movement
}

func (f *fakeMovementRepo) List(context.Context, string, int64, string, pagination.Page) (*pagination.Paginator[inventory.Movement], error) {
	return nil, nil
}
func (f *fakeMovementRepo) FindByIdempotencyKey(_ context.Context, key string) (inventory.Movement, error) {
	for _, m := range f.items {
		if m.IdempotencyKey != nil && *m.IdempotencyKey == key {
			return m, nil
		}
	}
	return inventory.Movement{}, inventory.ErrNotFound
}
func (f *fakeMovementRepo) Create(_ context.Context, m *inventory.Movement) error {
	f.nextID++
	m.ID = f.nextID
	f.items = append(f.items, *m)
	return nil
}

type fakeProductLookup struct {
	exists map[int64]bool
}

func (f *fakeProductLookup) ListActiveProducts(context.Context) ([]inventory.ProductRef, error) {
	return nil, nil
}
func (f *fakeProductLookup) ProductExists(_ context.Context, id int64) (bool, error) {
	return f.exists[id], nil
}

func newTestService(locs ...inventory.Location) (*inventory.Service, *fakeLocationRepo, *fakeBalanceRepo, *fakeMovementRepo) {
	lr := newFakeLocationRepo(locs...)
	br := newFakeBalanceRepo()
	mr := &fakeMovementRepo{}
	pr := &fakeProductLookup{exists: map[int64]bool{1: true, 2: true}}
	return inventory.NewService(lr, br, mr, pr, shared.NoopTransactor{}), lr, br, mr
}

func TestLocationCRUDBlocksDeleteWithStock(t *testing.T) {
	svc, lr, br, _ := newTestService()
	ctx := context.Background()

	loc, err := svc.CreateLocation(ctx, inventory.LocationInput{
		Code:     " a-01-01 ",
		Name:     " Rak A1 ",
		Zone:     "",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateLocation error: %v", err)
	}
	if loc.Code != "A-01-01" || loc.Name != "Rak A1" || loc.Zone != inventory.ZoneStorage {
		t.Fatalf("unexpected normalized location: %+v", loc)
	}

	br.hasStock[loc.ID] = true
	if err := svc.DeleteLocation(ctx, &loc); !errors.Is(err, inventory.ErrLocationHasStock) {
		t.Fatalf("DeleteLocation with stock: got %v, want ErrLocationHasStock", err)
	}

	br.hasStock[loc.ID] = false
	if err := svc.DeleteLocation(ctx, &loc); err != nil {
		t.Fatalf("DeleteLocation empty error: %v", err)
	}
	if _, ok := lr.trashed[loc.ID]; !ok {
		t.Fatal("expected location in trashed map")
	}

	if _, err := svc.RestoreLocation(ctx, loc.ID); err != nil {
		t.Fatalf("RestoreLocation error: %v", err)
	}
	if _, ok := lr.items[loc.ID]; !ok {
		t.Fatal("expected restored location in active items")
	}
}

func TestReceiveDeductReserveReleaseAdjustAndIdempotency(t *testing.T) {
	svc, _, br, mr := newTestService(inventory.Location{ID: 10, Code: "A-01-01", IsActive: true})
	ctx := context.Background()

	// Receive +20 with idempotency key.
	m1, err := svc.Receive(ctx, inventory.MutateInput{
		ProductID:      1,
		LocationID:     10,
		Qty:            20,
		IdempotencyKey: "rcv-1",
		Note:           "Initial",
	})
	if err != nil || m1.BalanceAfter != 20 || br.synced[1] != 20 {
		t.Fatalf("Receive failed: m=%+v err=%v synced=%d", m1, err, br.synced[1])
	}

	// Replaying the same idempotency key does not double-increment stock.
	m1Dup, err := svc.Receive(ctx, inventory.MutateInput{
		ProductID:      1,
		LocationID:     10,
		Qty:            20,
		IdempotencyKey: "rcv-1",
	})
	if err != nil || m1Dup.ID != m1.ID || len(mr.items) != 1 || br.synced[1] != 20 {
		t.Fatalf("Idempotency replay failed: dup=%+v err=%v len=%d synced=%d", m1Dup, err, len(mr.items), br.synced[1])
	}

	// Reserve 12 -> available becomes 8.
	mRes, err := svc.Reserve(ctx, inventory.MutateInput{ProductID: 1, LocationID: 10, Qty: 12})
	if err != nil || mRes.ReservedAfter != 12 {
		t.Fatalf("Reserve failed: m=%+v err=%v", mRes, err)
	}

	// Deduct 9 fails because only 8 available (20 - 12).
	if _, err := svc.Deduct(ctx, inventory.MutateInput{ProductID: 1, LocationID: 10, Qty: 9}); !errors.Is(err, inventory.ErrInsufficientStock) {
		t.Fatalf("Deduct over available: got %v, want ErrInsufficientStock", err)
	}

	// Adjust below reserved (10 < 12) fails.
	if _, err := svc.Adjust(ctx, inventory.AdjustInput{ProductID: 1, LocationID: 10, NewOnHand: 10}); !errors.Is(err, inventory.ErrInvalidNewOnHand) {
		t.Fatalf("Adjust below reserved: got %v, want ErrInvalidNewOnHand", err)
	}

	// Release 15 fails because only 12 reserved.
	if _, err := svc.Release(ctx, inventory.MutateInput{ProductID: 1, LocationID: 10, Qty: 15}); !errors.Is(err, inventory.ErrInvalidReserved) {
		t.Fatalf("Release over reserved: got %v, want ErrInvalidReserved", err)
	}

	// Release 5 -> reserved=7, available=13; Deduct 10 -> on_hand=10, available=3; Adjust to 15 -> delta +5.
	if _, err := svc.Release(ctx, inventory.MutateInput{ProductID: 1, LocationID: 10, Qty: 5}); err != nil {
		t.Fatalf("Release error: %v", err)
	}
	if _, err := svc.Deduct(ctx, inventory.MutateInput{ProductID: 1, LocationID: 10, Qty: 10}); err != nil {
		t.Fatalf("Deduct error: %v", err)
	}
	adj, err := svc.Adjust(ctx, inventory.AdjustInput{ProductID: 1, LocationID: 10, NewOnHand: 15})
	if err != nil || adj.QtyDelta != 5 || adj.BalanceAfter != 15 || br.synced[1] != 15 {
		t.Fatalf("Adjust failed: adj=%+v err=%v synced=%d", adj, err, br.synced[1])
	}
}

func TestTransferLocksAscendingLocationIDsAndConservesTotal(t *testing.T) {
	svc, _, br, _ := newTestService(
		inventory.Location{ID: 5, Code: "A-01-01", IsActive: true},
		inventory.Location{ID: 20, Code: "B-01-01", IsActive: true},
	)
	ctx := context.Background()

	// Seed location 20 with 15 units, then transfer 6 from 20 -> 5 (from > to).
	br.balances[balKey{1, 20}] = inventory.Balance{ID: 1, ProductID: 1, LocationID: 20, OnHand: 15}
	br.lockOrder = nil

	res, err := svc.Transfer(ctx, inventory.TransferInput{
		ProductID:      1,
		FromLocationID: 20,
		ToLocationID:   5,
		Qty:            6,
		IdempotencyKey: "tr-1",
	})
	if err != nil {
		t.Fatalf("Transfer error: %v", err)
	}
	if len(br.lockOrder) != 2 || br.lockOrder[0] != 5 || br.lockOrder[1] != 20 {
		t.Fatalf("expected ascending lock order [5, 20], got %v", br.lockOrder)
	}
	if res.Out.QtyDelta != -6 || res.Out.BalanceAfter != 9 || res.In.QtyDelta != 6 || res.In.BalanceAfter != 6 {
		t.Fatalf("unexpected transfer result: %+v", res)
	}

	if _, err := svc.Transfer(ctx, inventory.TransferInput{
		ProductID:      1,
		FromLocationID: 5,
		ToLocationID:   5,
		Qty:            1,
	}); !errors.Is(err, inventory.ErrSameLocation) {
		t.Fatalf("same location transfer: got %v, want ErrSameLocation", err)
	}
}

func TestFulfillReservedReducesOnHandAndReservedAndGuardsErrors(t *testing.T) {
	svc, _, br, _ := newTestService(inventory.Location{ID: 10, Code: "A-01-01", IsActive: true})
	ctx := context.Background()

	br.balances[balKey{1, 10}] = inventory.Balance{ID: 1, ProductID: 1, LocationID: 10, OnHand: 12, Reserved: 5}

	if _, err := svc.FulfillReserved(ctx, inventory.MutateInput{ProductID: 1, LocationID: 10, Qty: 6}); !errors.Is(err, inventory.ErrInvalidReserved) {
		t.Fatalf("expected ErrInvalidReserved, got %v", err)
	}

	mv, err := svc.FulfillReserved(ctx, inventory.MutateInput{
		ProductID:      1,
		LocationID:     10,
		Qty:            5,
		ReferenceType:  "shipping",
		ReferenceID:    77,
		IdempotencyKey: "fulfill-1",
	})
	if err != nil {
		t.Fatalf("FulfillReserved err: %v", err)
	}
	if mv.MovementType != inventory.MovementOut || mv.QtyDelta != -5 || mv.BalanceAfter != 7 || mv.ReservedAfter != 0 {
		t.Fatalf("unexpected movement: %+v", mv)
	}
	if br.synced[1] != 7 {
		t.Fatalf("expected synced product stock 7, got %d", br.synced[1])
	}
}
