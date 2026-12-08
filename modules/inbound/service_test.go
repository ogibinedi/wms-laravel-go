package inbound_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/modules/inbound"
	"app/modules/shared"
)

type fakeSupplierRepo struct {
	nextID      int64
	items       map[int64]inbound.Supplier
	trashed     map[int64]inbound.Supplier
	hasReceipts map[int64]bool
}

func newFakeSupplierRepo(seed ...inbound.Supplier) *fakeSupplierRepo {
	r := &fakeSupplierRepo{
		items:       make(map[int64]inbound.Supplier),
		trashed:     make(map[int64]inbound.Supplier),
		hasReceipts: make(map[int64]bool),
	}
	for _, s := range seed {
		if s.ID > r.nextID {
			r.nextID = s.ID
		}
		r.items[s.ID] = s
	}
	return r
}

func (f *fakeSupplierRepo) Paginate(context.Context, pagination.Page, ...shared.Scope[inbound.Supplier]) (*pagination.Paginator[inbound.Supplier], error) {
	return nil, nil
}
func (f *fakeSupplierRepo) Find(_ context.Context, id int64) (inbound.Supplier, error) {
	if s, ok := f.items[id]; ok {
		return s, nil
	}
	return inbound.Supplier{}, inbound.ErrNotFound
}
func (f *fakeSupplierRepo) FindTrashed(_ context.Context, id int64) (inbound.Supplier, error) {
	if s, ok := f.trashed[id]; ok {
		return s, nil
	}
	return inbound.Supplier{}, inbound.ErrNotFound
}
func (f *fakeSupplierRepo) Create(_ context.Context, m *inbound.Supplier) error {
	f.nextID++
	m.ID = f.nextID
	f.items[m.ID] = *m
	return nil
}
func (f *fakeSupplierRepo) Update(_ context.Context, m *inbound.Supplier, v db.Values) error {
	if code, ok := v["code"].(string); ok {
		m.Code = code
	}
	if name, ok := v["name"].(string); ok {
		m.Name = name
	}
	f.items[m.ID] = *m
	return nil
}
func (f *fakeSupplierRepo) Delete(_ context.Context, m *inbound.Supplier) error {
	delete(f.items, m.ID)
	f.trashed[m.ID] = *m
	return nil
}
func (f *fakeSupplierRepo) Restore(_ context.Context, m *inbound.Supplier) error {
	delete(f.trashed, m.ID)
	f.items[m.ID] = *m
	return nil
}
func (f *fakeSupplierRepo) ForceDelete(_ context.Context, m *inbound.Supplier) error {
	delete(f.trashed, m.ID)
	return nil
}
func (f *fakeSupplierRepo) CountTrashed(context.Context) (int, error) { return len(f.trashed), nil }
func (f *fakeSupplierRepo) Search(context.Context, string, bool, pagination.Page) (*pagination.Paginator[inbound.Supplier], error) {
	return nil, nil
}
func (f *fakeSupplierRepo) ListActive(context.Context) ([]inbound.Supplier, error) { return nil, nil }
func (f *fakeSupplierRepo) HasReceipts(_ context.Context, id int64) (bool, error) {
	return f.hasReceipts[id], nil
}

type fakeReceiptRepo struct {
	nextID   int64
	nextItem int64
	nextScan int64
	receipts map[int64]inbound.InboundReceipt
	items    map[int64][]inbound.InboundItem
	scans    map[string]inbound.InboundScan
}

func newFakeReceiptRepo() *fakeReceiptRepo {
	return &fakeReceiptRepo{
		receipts: make(map[int64]inbound.InboundReceipt),
		items:    make(map[int64][]inbound.InboundItem),
		scans:    make(map[string]inbound.InboundScan),
	}
}

func (f *fakeReceiptRepo) List(context.Context, string, string, pagination.Page) (*pagination.Paginator[inbound.InboundReceipt], error) {
	return nil, nil
}
func (f *fakeReceiptRepo) FindWithDetails(_ context.Context, id int64) (inbound.InboundReceipt, error) {
	r, ok := f.receipts[id]
	if !ok {
		return inbound.InboundReceipt{}, inbound.ErrNotFound
	}
	r.Items = f.items[id]
	return r, nil
}
func (f *fakeReceiptRepo) LockByID(_ context.Context, id int64) (inbound.InboundReceipt, error) {
	r, ok := f.receipts[id]
	if !ok {
		return inbound.InboundReceipt{}, inbound.ErrNotFound
	}
	return r, nil
}
func (f *fakeReceiptRepo) Create(_ context.Context, r *inbound.InboundReceipt) error {
	f.nextID++
	r.ID = f.nextID
	f.receipts[r.ID] = *r
	return nil
}
func (f *fakeReceiptRepo) CompleteOptimistic(_ context.Context, id, expectedVersion int64, receivedAt time.Time, performedBy *int64) (bool, error) {
	r := f.receipts[id]
	if r.Status != inbound.StatusDraft || r.Version != expectedVersion {
		return false, nil
	}
	r.Status = inbound.StatusCompleted
	r.Version++
	r.ReceivedAt = &receivedAt
	if performedBy != nil {
		r.PerformedBy = performedBy
	}
	f.receipts[id] = r
	return true, nil
}
func (f *fakeReceiptRepo) CancelOptimistic(_ context.Context, id, expectedVersion int64) (bool, error) {
	r := f.receipts[id]
	if r.Status != inbound.StatusDraft || r.Version != expectedVersion {
		return false, nil
	}
	r.Status = inbound.StatusCancelled
	r.Version++
	f.receipts[id] = r
	return true, nil
}
func (f *fakeReceiptRepo) UpsertItemQty(_ context.Context, receiptID, productID, expectedDelta, receivedDelta int64, setExact bool, lastCode *string) (inbound.InboundItem, error) {
	list := f.items[receiptID]
	for i := range list {
		if list[i].ProductID == productID {
			if setExact {
				list[i].ExpectedQty = expectedDelta
				list[i].ReceivedQty = receivedDelta
			} else {
				list[i].ExpectedQty += expectedDelta
				list[i].ReceivedQty += receivedDelta
			}
			if lastCode != nil {
				list[i].LastScannedCode = lastCode
			}
			f.items[receiptID] = list
			return list[i], nil
		}
	}
	f.nextItem++
	item := inbound.InboundItem{
		ID:               f.nextItem,
		InboundReceiptID: receiptID,
		ProductID:        productID,
		ExpectedQty:      expectedDelta,
		ReceivedQty:      receivedDelta,
		LastScannedCode:  lastCode,
	}
	f.items[receiptID] = append(list, item)
	return item, nil
}
func (f *fakeReceiptRepo) ListItems(_ context.Context, receiptID int64) ([]inbound.InboundItem, error) {
	out := append([]inbound.InboundItem(nil), f.items[receiptID]...)
	// Sort ascending by ProductID to mirror SQL ORDER BY product_id.
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].ProductID < out[i].ProductID {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}
func (f *fakeReceiptRepo) DeleteItem(_ context.Context, receiptID, itemID int64) error {
	list := f.items[receiptID]
	for i := range list {
		if list[i].ID == itemID {
			f.items[receiptID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return inbound.ErrNotFound
}
func (f *fakeReceiptRepo) FindScanByScanID(_ context.Context, scanID string) (inbound.InboundScan, error) {
	if s, ok := f.scans[scanID]; ok {
		return s, nil
	}
	return inbound.InboundScan{}, inbound.ErrNotFound
}
func (f *fakeReceiptRepo) CreateScan(_ context.Context, s *inbound.InboundScan) error {
	f.nextScan++
	s.ID = f.nextScan
	f.scans[s.ScanID] = *s
	return nil
}
func (f *fakeReceiptRepo) ListRecentScans(context.Context, int64, int) ([]inbound.InboundScan, error) {
	return nil, nil
}

type fakeRefRepo struct {
	products  map[int64]bool
	locations map[int64]bool
}

func (f *fakeRefRepo) ListActiveProducts(context.Context) ([]inbound.ProductRef, error) {
	return nil, nil
}
func (f *fakeRefRepo) ListActiveLocations(context.Context) ([]inbound.LocationRef, error) {
	return nil, nil
}
func (f *fakeRefRepo) ProductExists(_ context.Context, id int64) (bool, error) {
	return f.products[id], nil
}
func (f *fakeRefRepo) LocationExists(_ context.Context, id int64) (bool, error) {
	return f.locations[id], nil
}

type fakeBarcodeLookup struct {
	matches map[string]inbound.BarcodeMatch
}

func (f *fakeBarcodeLookup) LookupBarcode(_ context.Context, code string) (inbound.BarcodeMatch, error) {
	if m, ok := f.matches[code]; ok {
		return m, nil
	}
	return inbound.BarcodeMatch{}, inbound.ErrNotFound
}

type fakeStockReceiver struct {
	calls []inbound.ReceiveStockInput
}

func (f *fakeStockReceiver) Receive(_ context.Context, in inbound.ReceiveStockInput) error {
	f.calls = append(f.calls, in)
	return nil
}

func newInboundTestSvc() (*inbound.Service, *fakeSupplierRepo, *fakeReceiptRepo, *fakeStockReceiver) {
	sr := newFakeSupplierRepo(inbound.Supplier{ID: 1, Code: "SUP-1", Name: "PT Test"})
	rr := newFakeReceiptRepo()
	refs := &fakeRefRepo{
		products:  map[int64]bool{10: true, 20: true},
		locations: map[int64]bool{5: true},
	}
	bl := &fakeBarcodeLookup{
		matches: map[string]inbound.BarcodeMatch{
			"8991": {Code: "8991", Label: "Satuan", PackQty: 1, ProductID: 20, ProductName: "Topi", ProductSKU: "TOPI-1"},
			"CTN1": {Code: "CTN1", Label: "Dus", PackQty: 12, ProductID: 10, ProductName: "Kaos", ProductSKU: "KAOS-1"},
		},
	}
	rec := &fakeStockReceiver{}
	svc := inbound.NewService(sr, rr, refs, bl, rec, shared.NoopTransactor{})
	return svc, sr, rr, rec
}

func TestSupplierDeleteBlockedWithReceipts(t *testing.T) {
	svc, sr, _, _ := newInboundTestSvc()
	ctx := context.Background()

	sup, err := svc.CreateSupplier(ctx, inbound.SupplierInput{Code: " sup-2 ", Name: " CV Baru "})
	if err != nil || sup.Code != "SUP-2" || sup.Name != "CV Baru" {
		t.Fatalf("CreateSupplier failed: %+v err=%v", sup, err)
	}

	sr.hasReceipts[sup.ID] = true
	if err := svc.DeleteSupplier(ctx, &sup); !errors.Is(err, inbound.ErrSupplierHasReceipts) {
		t.Fatalf("expected ErrSupplierHasReceipts, got %v", err)
	}

	sr.hasReceipts[sup.ID] = false
	if err := svc.DeleteSupplier(ctx, &sup); err != nil {
		t.Fatalf("DeleteSupplier error: %v", err)
	}
	if _, err := svc.RestoreSupplier(ctx, sup.ID); err != nil {
		t.Fatalf("RestoreSupplier error: %v", err)
	}
}

func TestRapidScanIdempotencyAndCompleteReceiptOrder(t *testing.T) {
	svc, _, _, stock := newInboundTestSvc()
	ctx := context.Background()

	rec, err := svc.CreateReceipt(ctx, inbound.CreateReceiptInput{SupplierID: 1, LocationID: 5})
	if err != nil || rec.Status != inbound.StatusDraft || rec.ReceiptNumber == "" {
		t.Fatalf("CreateReceipt failed: %+v err=%v", rec, err)
	}

	// Empty receipt cannot be completed.
	if _, err := svc.CompleteReceipt(ctx, rec.ID, rec.Version); !errors.Is(err, inbound.ErrEmptyReceipt) {
		t.Fatalf("empty CompleteReceipt: got %v, want ErrEmptyReceipt", err)
	}

	// Scan product 20 (unit x3) and product 10 (carton 12 x2 = 24).
	r1, err := svc.ScanBarcode(ctx, rec.ID, inbound.ScanInput{Code: " 8991 ", Multiplier: 3, ScanID: "scan-a"})
	if err != nil || r1.Duplicate || r1.Item.ReceivedQty != 3 {
		t.Fatalf("ScanBarcode 1 failed: %+v err=%v", r1, err)
	}
	r1Dup, err := svc.ScanBarcode(ctx, rec.ID, inbound.ScanInput{Code: "8991", Multiplier: 3, ScanID: "scan-a"})
	if err != nil || !r1Dup.Duplicate {
		t.Fatalf("expected idempotent Duplicate=true, got %+v err=%v", r1Dup, err)
	}

	r2, err := svc.ScanBarcode(ctx, rec.ID, inbound.ScanInput{Code: "ctn1", Multiplier: 2, ScanID: "scan-b"})
	if err != nil || r2.Item.ReceivedQty != 24 {
		t.Fatalf("ScanBarcode 2 failed: %+v err=%v", r2, err)
	}

	// Unknown barcode fails cleanly.
	if _, err := svc.ScanBarcode(ctx, rec.ID, inbound.ScanInput{Code: "NOPE"}); !errors.Is(err, inbound.ErrBarcodeNotFound) {
		t.Fatalf("unknown barcode: got %v, want ErrBarcodeNotFound", err)
	}

	// Version conflict check.
	if _, err := svc.CompleteReceipt(ctx, rec.ID, 999); !errors.Is(err, inbound.ErrVersionConflict) {
		t.Fatalf("stale version: got %v, want ErrVersionConflict", err)
	}

	// Complete receipt: receives stock sorted by product_id ASC (10 before 20).
	done, err := svc.CompleteReceipt(ctx, rec.ID, rec.Version)
	if err != nil || done.Status != inbound.StatusCompleted {
		t.Fatalf("CompleteReceipt failed: %+v err=%v", done, err)
	}
	if len(stock.calls) != 2 || stock.calls[0].ProductID != 10 || stock.calls[0].Qty != 24 || stock.calls[1].ProductID != 20 || stock.calls[1].Qty != 3 {
		t.Fatalf("unexpected stock receive calls: %+v", stock.calls)
	}

	// Scanning completed receipt is rejected.
	if _, err := svc.ScanBarcode(ctx, rec.ID, inbound.ScanInput{Code: "8991", ScanID: "scan-c"}); !errors.Is(err, inbound.ErrReceiptNotDraft) {
		t.Fatalf("scan after complete: got %v, want ErrReceiptNotDraft", err)
	}
}

func TestCancelReceipt(t *testing.T) {
	svc, _, _, stock := newInboundTestSvc()
	ctx := context.Background()

	rec, _ := svc.CreateReceipt(ctx, inbound.CreateReceiptInput{SupplierID: 1, LocationID: 5})
	cancelled, err := svc.CancelReceipt(ctx, rec.ID, rec.Version)
	if err != nil || cancelled.Status != inbound.StatusCancelled || len(stock.calls) != 0 {
		t.Fatalf("CancelReceipt failed: %+v err=%v calls=%d", cancelled, err, len(stock.calls))
	}
}
