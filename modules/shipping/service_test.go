package shipping_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/modules/shared"
	"app/modules/shipping"
)

type fakeCourierRepo struct {
	nextID       int64
	couriers     map[int64]shipping.Courier
	trashed      map[int64]shipping.Courier
	hasShipments map[int64]bool
}

func newFakeCourierRepo(seed ...shipping.Courier) *fakeCourierRepo {
	r := &fakeCourierRepo{
		couriers:     make(map[int64]shipping.Courier),
		trashed:      make(map[int64]shipping.Courier),
		hasShipments: make(map[int64]bool),
	}
	for _, c := range seed {
		if c.ID > r.nextID {
			r.nextID = c.ID
		}
		r.couriers[c.ID] = c
	}
	return r
}

func (f *fakeCourierRepo) Paginate(context.Context, pagination.Page, ...shared.Scope[shipping.Courier]) (*pagination.Paginator[shipping.Courier], error) {
	return nil, nil
}
func (f *fakeCourierRepo) Find(_ context.Context, id int64) (shipping.Courier, error) {
	if c, ok := f.couriers[id]; ok {
		return c, nil
	}
	return shipping.Courier{}, shipping.ErrNotFound
}
func (f *fakeCourierRepo) FindTrashed(_ context.Context, id int64) (shipping.Courier, error) {
	if c, ok := f.trashed[id]; ok {
		return c, nil
	}
	return shipping.Courier{}, shipping.ErrNotFound
}
func (f *fakeCourierRepo) Create(_ context.Context, m *shipping.Courier) error {
	f.nextID++
	m.ID = f.nextID
	f.couriers[m.ID] = *m
	return nil
}
func (f *fakeCourierRepo) Update(_ context.Context, m *shipping.Courier, v db.Values) error {
	f.couriers[m.ID] = *m
	return nil
}
func (f *fakeCourierRepo) Delete(_ context.Context, m *shipping.Courier) error {
	delete(f.couriers, m.ID)
	f.trashed[m.ID] = *m
	return nil
}
func (f *fakeCourierRepo) Restore(_ context.Context, m *shipping.Courier) error {
	delete(f.trashed, m.ID)
	f.couriers[m.ID] = *m
	return nil
}
func (f *fakeCourierRepo) ForceDelete(_ context.Context, m *shipping.Courier) error {
	delete(f.trashed, m.ID)
	return nil
}
func (f *fakeCourierRepo) CountTrashed(context.Context) (int, error) { return len(f.trashed), nil }
func (f *fakeCourierRepo) Search(context.Context, string, bool, pagination.Page) (*pagination.Paginator[shipping.Courier], error) {
	return nil, nil
}
func (f *fakeCourierRepo) ListActive(context.Context) ([]shipping.Courier, error) { return nil, nil }
func (f *fakeCourierRepo) HasShipments(_ context.Context, id int64) (bool, error) {
	return f.hasShipments[id], nil
}

type fakeShipmentRepo struct {
	nextID    int64
	shipments map[int64]shipping.Shipment
}

func newFakeShipmentRepo() *fakeShipmentRepo {
	return &fakeShipmentRepo{shipments: make(map[int64]shipping.Shipment)}
}

func (f *fakeShipmentRepo) List(context.Context, string, string, pagination.Page) (*pagination.Paginator[shipping.Shipment], error) {
	return nil, nil
}
func (f *fakeShipmentRepo) FindWithDetails(_ context.Context, id int64) (shipping.Shipment, error) {
	sh, ok := f.shipments[id]
	if !ok {
		return shipping.Shipment{}, shipping.ErrNotFound
	}
	return sh, nil
}
func (f *fakeShipmentRepo) LockByID(_ context.Context, id int64) (shipping.Shipment, error) {
	sh, ok := f.shipments[id]
	if !ok {
		return shipping.Shipment{}, shipping.ErrNotFound
	}
	return sh, nil
}
func (f *fakeShipmentRepo) HasActiveForOrder(_ context.Context, orderID int64) (bool, error) {
	for _, sh := range f.shipments {
		if sh.OutboundOrderID == orderID && sh.Status != shipping.StatusCancelled {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeShipmentRepo) Create(_ context.Context, s *shipping.Shipment) error {
	f.nextID++
	s.ID = f.nextID
	if s.Version == 0 {
		s.Version = 1
	}
	f.shipments[s.ID] = *s
	return nil
}
func (f *fakeShipmentRepo) UpdatePending(_ context.Context, id, expectedVersion int64, values db.Values) (bool, error) {
	sh, ok := f.shipments[id]
	if !ok || sh.Status != shipping.StatusPending || sh.Version != expectedVersion {
		return false, nil
	}
	sh.Version = expectedVersion + 1
	if cid, ok := values["courier_id"].(int64); ok {
		sh.CourierID = cid
	}
	if trk, ok := values["tracking_number"].(*string); ok {
		sh.TrackingNumber = trk
	}
	f.shipments[id] = sh
	return true, nil
}
func (f *fakeShipmentRepo) TransitionOptimistic(
	_ context.Context,
	id int64,
	expectedStatus, nextStatus string,
	expectedVersion int64,
	extra db.Values,
) (bool, error) {
	sh, ok := f.shipments[id]
	if !ok || sh.Status != expectedStatus || sh.Version != expectedVersion {
		return false, nil
	}
	sh.Status = nextStatus
	sh.Version = expectedVersion + 1
	if trk, ok := extra["tracking_number"].(string); ok {
		sh.TrackingNumber = &trk
	}
	if ts, ok := extra["dispatched_at"].(time.Time); ok {
		sh.DispatchedAt = &ts
	}
	if ts, ok := extra["delivered_at"].(time.Time); ok {
		sh.DeliveredAt = &ts
	}
	f.shipments[id] = sh
	return true, nil
}

func (f *fakeShipmentRepo) UpdatePodImage(_ context.Context, id int64, path *string) error {
	sh, ok := f.shipments[id]
	if !ok {
		return shipping.ErrNotFound
	}
	sh.PodImagePath = path
	f.shipments[id] = sh
	return nil
}

type fakeShippingRefs struct {
	orders map[int64]shipping.OrderRef
}

func (f fakeShippingRefs) ListReadyOrders(context.Context) ([]shipping.ReadyOrderRef, error) {
	return nil, nil
}
func (f fakeShippingRefs) FindOrder(_ context.Context, orderID int64) (shipping.OrderRef, error) {
	o, ok := f.orders[orderID]
	if !ok {
		return shipping.OrderRef{}, shipping.ErrNotFound
	}
	return o, nil
}

type fakeOrderPort struct {
	info shipping.OrderInfo
	err  error
}

func (f *fakeOrderPort) MarkShipped(context.Context, int64) (shipping.OrderInfo, error) {
	if f.err != nil {
		return shipping.OrderInfo{}, f.err
	}
	return f.info, nil
}

type fakeFulfiller struct {
	calls []shipping.FulfillStockInput
}

func (f *fakeFulfiller) FulfillReserved(_ context.Context, in shipping.FulfillStockInput) error {
	f.calls = append(f.calls, in)
	return nil
}

func TestCourierDeleteBlockedWithShipments(t *testing.T) {
	ctx := context.Background()
	c := shipping.Courier{ID: 1, Code: "JNE", Name: "JNE Express", IsActive: true}
	repo := newFakeCourierRepo(c)
	repo.hasShipments[1] = true

	svc := shipping.NewService(repo, newFakeShipmentRepo(), fakeShippingRefs{}, &fakeOrderPort{}, &fakeFulfiller{}, shared.NoopTransactor{})
	if err := svc.DeleteCourier(ctx, &c); !errors.Is(err, shipping.ErrCourierHasShipments) {
		t.Fatalf("expected ErrCourierHasShipments, got %v", err)
	}
}

func TestCreateDispatchSortedFulfillDeliverAndCancelGuards(t *testing.T) {
	ctx := context.Background()
	couriers := newFakeCourierRepo(shipping.Courier{ID: 1, Code: "JNE", Name: "JNE Express", IsActive: true})
	shipments := newFakeShipmentRepo()
	refs := fakeShippingRefs{
		orders: map[int64]shipping.OrderRef{
			10: {ID: 10, OrderNumber: "OUT-READY", Status: "READY_TO_SHIP"},
			11: {ID: 11, OrderNumber: "OUT-DRAFT", Status: "DRAFT"},
		},
	}
	orderPort := &fakeOrderPort{
		info: shipping.OrderInfo{
			ID:          10,
			OrderNumber: "OUT-READY",
			Status:      "SHIPPED",
			Items: []shipping.OrderItemInfo{
				{ID: 2, ProductID: 30, LocationID: 2, OrderedQty: 4},
				{ID: 1, ProductID: 10, LocationID: 1, OrderedQty: 2},
			},
		},
	}
	fulfiller := &fakeFulfiller{}
	svc := shipping.NewService(couriers, shipments, refs, orderPort, fulfiller, shared.NoopTransactor{})

	// Order not READY_TO_SHIP is rejected.
	if _, err := svc.CreateShipment(ctx, shipping.CreateShipmentInput{
		OutboundOrderID: 11,
		CourierID:       1,
		ColliCount:      1,
	}); !errors.Is(err, shipping.ErrOrderNotReadyToShip) {
		t.Fatalf("expected ErrOrderNotReadyToShip, got %v", err)
	}

	sh, err := svc.CreateShipment(ctx, shipping.CreateShipmentInput{
		OutboundOrderID: 10,
		CourierID:       1,
		WeightGrams:     1500,
		ColliCount:      1,
	})
	if err != nil {
		t.Fatalf("create shipment: %v", err)
	}

	// Duplicate active shipment for same order rejected.
	if _, err := svc.CreateShipment(ctx, shipping.CreateShipmentInput{
		OutboundOrderID: 10,
		CourierID:       1,
	}); !errors.Is(err, shipping.ErrOrderAlreadyHasShipment) {
		t.Fatalf("expected ErrOrderAlreadyHasShipment, got %v", err)
	}

	// Cancel pending shipment frees order to create a new shipment.
	cancelled, err := svc.CancelShipment(ctx, sh.ID, sh.Version)
	if err != nil || cancelled.Status != shipping.StatusCancelled {
		t.Fatalf("cancel shipment failed: %+v err=%v", cancelled, err)
	}

	sh2, err := svc.CreateShipment(ctx, shipping.CreateShipmentInput{
		OutboundOrderID: 10,
		CourierID:       1,
		WeightGrams:     1800,
		ColliCount:      2,
	})
	if err != nil {
		t.Fatalf("re-create shipment after cancel: %v", err)
	}

	// Dispatch auto-generates AWB-... tracking if blank and sorts fulfillments by ProductID ASC.
	dispatched, err := svc.DispatchShipment(ctx, sh2.ID, shipping.DispatchInput{
		Version:      sh2.Version,
		HandedOverTo: "Budi",
	})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if dispatched.Status != shipping.StatusDispatched || dispatched.TrackingNumber == nil || !strings.HasPrefix(*dispatched.TrackingNumber, "AWB-") {
		t.Fatalf("unexpected dispatched shipment: %+v", dispatched)
	}
	if len(fulfiller.calls) != 2 || fulfiller.calls[0].ProductID != 10 || fulfiller.calls[1].ProductID != 30 {
		t.Fatalf("expected sorted fulfillments [10, 30], got %+v", fulfiller.calls)
	}

	// Cannot cancel dispatched shipment.
	if _, err := svc.CancelShipment(ctx, dispatched.ID, dispatched.Version); !errors.Is(err, shipping.ErrShipmentNotPending) {
		t.Fatalf("expected ErrShipmentNotPending, got %v", err)
	}

	// Mark delivered.
	delivered, err := svc.MarkDelivered(ctx, dispatched.ID, dispatched.Version)
	if err != nil || delivered.Status != shipping.StatusDelivered {
		t.Fatalf("deliver failed: %+v err=%v", delivered, err)
	}
}

func TestSetPodImageReplacesOldPathAndRejectsCancelledShipment(t *testing.T) {
	ctx := context.Background()
	couriers := newFakeCourierRepo(shipping.Courier{ID: 1, Code: "JNE", Name: "JNE", IsActive: true})
	shipments := newFakeShipmentRepo()
	refs := fakeShippingRefs{
		orders: map[int64]shipping.OrderRef{
			10: {ID: 10, OrderNumber: "OUT-10", Status: "READY_TO_SHIP"},
			11: {ID: 11, OrderNumber: "OUT-11", Status: "READY_TO_SHIP"},
		},
	}
	svc := shipping.NewService(couriers, shipments, refs, &fakeOrderPort{}, &fakeFulfiller{}, shared.NoopTransactor{})

	sh, err := svc.CreateShipment(ctx, shipping.CreateShipmentInput{OutboundOrderID: 10, CourierID: 1})
	if err != nil {
		t.Fatal(err)
	}

	first := "pod/first.png"
	old, updated, err := svc.SetPodImage(ctx, sh.ID, &first)
	if err != nil || old != "" || updated.PodImagePath == nil || *updated.PodImagePath != first {
		t.Fatalf("unexpected first SetPodImage: old=%q sh=%+v err=%v", old, updated, err)
	}

	second := "pod/second.png"
	old, updated, err = svc.SetPodImage(ctx, sh.ID, &second)
	if err != nil || old != first || updated.PodImagePath == nil || *updated.PodImagePath != second {
		t.Fatalf("expected old=%q replaced with %q: sh=%+v err=%v", first, second, updated, err)
	}

	old, updated, err = svc.SetPodImage(ctx, sh.ID, nil)
	if err != nil || old != second || updated.PodImagePath != nil {
		t.Fatalf("expected clear POD: old=%q sh=%+v err=%v", old, updated, err)
	}

	cancelled, err := svc.CreateShipment(ctx, shipping.CreateShipmentInput{OutboundOrderID: 11, CourierID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CancelShipment(ctx, cancelled.ID, cancelled.Version); err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.SetPodImage(ctx, cancelled.ID, &first); !errors.Is(err, shipping.ErrShipmentCancelled) {
		t.Fatalf("expected ErrShipmentCancelled, got %v", err)
	}
}
