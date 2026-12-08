package catalog_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/modules/catalog"
	"app/modules/shared"
)

type fakeProductRepo struct {
	nextID int64

	created      *catalog.Product
	updated      *catalog.Product
	updatedVals  db.Values
	deleted      *catalog.Product
	restored     *catalog.Product
	forceDeleted *catalog.Product

	found        catalog.Product
	trashed      catalog.Product
	trashedCount int
	findID       int64
	searchBy     string
	searchTrash  bool
	page         pagination.Page
	list         *pagination.Paginator[catalog.Product]

	err error
}

func (f *fakeProductRepo) Paginate(_ context.Context, page pagination.Page, _ ...shared.Scope[catalog.Product]) (*pagination.Paginator[catalog.Product], error) {
	f.page = page
	return f.list, f.err
}

func (f *fakeProductRepo) Find(_ context.Context, id int64) (catalog.Product, error) {
	f.findID = id
	return f.found, f.err
}

func (f *fakeProductRepo) FindTrashed(_ context.Context, id int64) (catalog.Product, error) {
	f.findID = id
	if f.err != nil {
		return catalog.Product{}, f.err
	}
	if f.trashed.ID == 0 || f.trashed.ID != id {
		return catalog.Product{}, catalog.ErrNotFound
	}
	return f.trashed, nil
}

func (f *fakeProductRepo) FindWithBarcodes(_ context.Context, id int64) (catalog.Product, error) {
	f.findID = id
	return f.found, f.err
}

func (f *fakeProductRepo) Create(_ context.Context, m *catalog.Product) error {
	if f.err != nil {
		return f.err
	}

	f.nextID++
	m.ID = f.nextID
	copyProduct := *m
	f.created = &copyProduct
	return nil
}

func (f *fakeProductRepo) Update(_ context.Context, m *catalog.Product, values db.Values) error {
	if f.err != nil {
		return f.err
	}

	f.updated = m
	f.updatedVals = values
	return nil
}

func (f *fakeProductRepo) Delete(_ context.Context, m *catalog.Product) error {
	if f.err != nil {
		return f.err
	}

	f.deleted = m
	return nil
}

func (f *fakeProductRepo) Restore(_ context.Context, m *catalog.Product) error {
	if f.err != nil {
		return f.err
	}
	m.DeletedAt = nil
	f.restored = m
	return nil
}

func (f *fakeProductRepo) ForceDelete(_ context.Context, m *catalog.Product) error {
	if f.err != nil {
		return f.err
	}
	f.forceDeleted = m
	return nil
}

func (f *fakeProductRepo) CountTrashed(_ context.Context) (int, error) {
	return f.trashedCount, f.err
}

func (f *fakeProductRepo) Search(_ context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[catalog.Product], error) {
	f.searchBy = term
	f.searchTrash = trashed
	f.page = page
	return f.list, f.err
}

type fakeBarcodeRepo struct {
	nextID   int64
	items    []catalog.Barcode
	lastCode string
	err      error
}

func (f *fakeBarcodeRepo) Paginate(_ context.Context, _ pagination.Page, _ ...shared.Scope[catalog.Barcode]) (*pagination.Paginator[catalog.Barcode], error) {
	return nil, f.err
}

func (f *fakeBarcodeRepo) Find(_ context.Context, id int64) (catalog.Barcode, error) {
	if f.err != nil {
		return catalog.Barcode{}, f.err
	}
	for _, b := range f.items {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Barcode{}, catalog.ErrNotFound
}

func (f *fakeBarcodeRepo) Create(_ context.Context, m *catalog.Barcode) error {
	if f.err != nil {
		return f.err
	}
	f.nextID++
	m.ID = f.nextID
	f.items = append(f.items, *m)
	return nil
}

func (f *fakeBarcodeRepo) Update(_ context.Context, m *catalog.Barcode, values db.Values) error {
	if f.err != nil {
		return f.err
	}
	if v, ok := values["is_primary"].(bool); ok {
		m.IsPrimary = v
	}
	for i := range f.items {
		if f.items[i].ID == m.ID {
			f.items[i] = *m
		}
	}
	return nil
}

func (f *fakeBarcodeRepo) Delete(_ context.Context, m *catalog.Barcode) error {
	if f.err != nil {
		return f.err
	}
	kept := f.items[:0]
	for _, b := range f.items {
		if b.ID != m.ID {
			kept = append(kept, b)
		}
	}
	f.items = kept
	return nil
}

func (f *fakeBarcodeRepo) ListByProduct(_ context.Context, productID int64) ([]catalog.Barcode, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []catalog.Barcode
	for _, b := range f.items {
		if b.ProductID == productID {
			out = append(out, b)
		}
	}
	return out, nil
}

func (f *fakeBarcodeRepo) FindByCode(_ context.Context, code string) (catalog.Barcode, error) {
	f.lastCode = code
	if f.err != nil {
		return catalog.Barcode{}, f.err
	}
	for _, b := range f.items {
		if b.Code == code {
			return b, nil
		}
	}
	return catalog.Barcode{}, catalog.ErrNotFound
}

func (f *fakeBarcodeRepo) ClearPrimary(_ context.Context, productID int64) error {
	if f.err != nil {
		return f.err
	}
	for i := range f.items {
		if f.items[i].ProductID == productID {
			f.items[i].IsPrimary = false
		}
	}
	return nil
}

func TestCreateNormalizesInputAndBlankDescription(t *testing.T) {
	svc := catalog.NewService(&fakeProductRepo{}, &fakeBarcodeRepo{}, shared.NoopTransactor{})
	ctx := context.Background()

	got, err := svc.Create(ctx, catalog.ProductInput{
		Name:        "  Kaos Polos  ",
		SKU:         "  kaos-001 ",
		Price:       75000,
		Stock:       12,
		Description: "   ",
	})
	if err != nil {
		t.Fatalf("Create returned unexpected error: %v", err)
	}

	if got.ID != 1 {
		t.Fatalf("got ID %d, want 1", got.ID)
	}
	if got.Name != "Kaos Polos" {
		t.Errorf("got Name %q, want %q", got.Name, "Kaos Polos")
	}
	if got.SKU != "KAOS-001" {
		t.Errorf("got SKU %q, want %q", got.SKU, "KAOS-001")
	}
	if got.Description != nil {
		t.Errorf("got Description %v, want nil", *got.Description)
	}

	gotWithDesc, err := svc.Create(ctx, catalog.ProductInput{
		Name:        "Topi",
		SKU:         "topi-1",
		Price:       45000,
		Stock:       5,
		Description: "  Bahan katun  ",
	})
	if err != nil {
		t.Fatalf("Create returned unexpected error: %v", err)
	}
	if gotWithDesc.ID != 2 {
		t.Fatalf("got ID %d, want 2", gotWithDesc.ID)
	}
	if gotWithDesc.Description == nil || *gotWithDesc.Description != "Bahan katun" {
		t.Errorf("got Description %v, want %q", gotWithDesc.Description, "Bahan katun")
	}
}

func TestCreatePropagatesError(t *testing.T) {
	wantErr := errors.New("db down")
	svc := catalog.NewService(&fakeProductRepo{err: wantErr}, &fakeBarcodeRepo{}, shared.NoopTransactor{})

	got, err := svc.Create(context.Background(), catalog.ProductInput{
		Name: "Kaos",
		SKU:  "KAOS-1",
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
	if !reflect.ValueOf(got).IsZero() {
		t.Errorf("got %+v, want zero Product on error", got)
	}
}

func TestUpdateNormalizesValues(t *testing.T) {
	repo := &fakeProductRepo{}
	svc := catalog.NewService(repo, &fakeBarcodeRepo{}, shared.NoopTransactor{})
	ctx := context.Background()
	p := catalog.Product{ID: 7, Name: "Old", SKU: "OLD-1"}

	if err := svc.Update(ctx, &p, catalog.ProductInput{
		Name:        "  New Name  ",
		SKU:         " new-1 ",
		Price:       99000,
		Stock:       3,
		Description: "   ",
	}); err != nil {
		t.Fatalf("Update returned unexpected error: %v", err)
	}

	if repo.updated != &p {
		t.Fatal("Update did not forward product pointer")
	}
	if repo.updatedVals["name"] != "New Name" {
		t.Errorf("updated name = %v, want %q", repo.updatedVals["name"], "New Name")
	}
	if repo.updatedVals["sku"] != "NEW-1" {
		t.Errorf("updated sku = %v, want %q", repo.updatedVals["sku"], "NEW-1")
	}
	if repo.updatedVals["price"] != int64(99000) {
		t.Errorf("updated price = %v, want 99000", repo.updatedVals["price"])
	}
	if repo.updatedVals["stock"] != int64(3) {
		t.Errorf("updated stock = %v, want 3", repo.updatedVals["stock"])
	}
	if desc, ok := repo.updatedVals["description"].(*string); !ok || desc != nil {
		t.Errorf("updated description = %#v, want (*string)(nil)", repo.updatedVals["description"])
	}
}

func TestListFindDeleteRestoreAndForceDelete(t *testing.T) {
	now := time.Now()
	wantList := &pagination.Paginator[catalog.Product]{}
	wantProduct := catalog.Product{ID: 42, Name: "Jaket", SKU: "JAK-42"}
	trashedProduct := catalog.Product{ID: 42, Name: "Jaket", SKU: "JAK-42", DeletedAt: &now}
	repo := &fakeProductRepo{
		list:         wantList,
		found:        wantProduct,
		trashed:      trashedProduct,
		trashedCount: 1,
	}
	svc := catalog.NewService(repo, &fakeBarcodeRepo{}, shared.NoopTransactor{})
	ctx := context.Background()
	page := pagination.Page{Number: 2, Size: catalog.PerPage}

	gotList, err := svc.List(ctx, "jaket", true, page)
	if err != nil {
		t.Fatalf("List returned unexpected error: %v", err)
	}
	if gotList != wantList || repo.searchBy != "jaket" || !repo.searchTrash || !reflect.DeepEqual(repo.page, page) {
		t.Errorf("List delegation mismatch: got (%v, search=%q, trashed=%v, page=%+v)", gotList, repo.searchBy, repo.searchTrash, repo.page)
	}

	gotCount, err := svc.CountTrashed(ctx)
	if err != nil || gotCount != 1 {
		t.Fatalf("CountTrashed = (%d, %v), want (1, nil)", gotCount, err)
	}

	gotProduct, err := svc.Find(ctx, 42)
	if err != nil || gotProduct.ID != wantProduct.ID {
		t.Fatalf("Find = (%+v, %v)", gotProduct, err)
	}

	gotWithBarcodes, err := svc.FindWithBarcodes(ctx, 42)
	if err != nil || gotWithBarcodes.ID != wantProduct.ID {
		t.Fatalf("FindWithBarcodes = (%+v, %v)", gotWithBarcodes, err)
	}

	if err := svc.Delete(ctx, &wantProduct); err != nil || repo.deleted != &wantProduct {
		t.Fatalf("Delete err=%v, deleted=%v", err, repo.deleted)
	}

	restored, err := svc.Restore(ctx, 42)
	if err != nil || restored.DeletedAt != nil || repo.restored == nil {
		t.Fatalf("Restore = (%+v, %v)", restored, err)
	}

	forced, err := svc.ForceDelete(ctx, 42)
	if err != nil || forced.ID != 42 || repo.forceDeleted == nil {
		t.Fatalf("ForceDelete = (%+v, %v)", forced, err)
	}

	if _, err := svc.Restore(ctx, 999); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("Restore missing: got %v, want ErrNotFound", err)
	}
}

func TestAddBarcodeDefaultsAndPrimarySwitching(t *testing.T) {
	barcodes := &fakeBarcodeRepo{}
	svc := catalog.NewService(&fakeProductRepo{}, barcodes, shared.NoopTransactor{})
	ctx := context.Background()

	first, err := svc.AddBarcode(ctx, 10, catalog.BarcodeInput{
		Code:      "  8991001000011 ",
		Label:     "   ",
		PackQty:   0,
		IsPrimary: false,
	})
	if err != nil {
		t.Fatalf("AddBarcode first error: %v", err)
	}
	if first.Code != "8991001000011" || first.Label != "Satuan" || first.PackQty != 1 {
		t.Errorf("unexpected normalization: %+v", first)
	}
	if !first.IsPrimary {
		t.Error("expected first barcode for product to become primary automatically")
	}

	second, err := svc.AddBarcode(ctx, 10, catalog.BarcodeInput{
		Code:      " ctn-kaos-1 ",
		Label:     " Dus (12 pcs) ",
		PackQty:   12,
		IsPrimary: true,
	})
	if err != nil {
		t.Fatalf("AddBarcode second error: %v", err)
	}
	if second.Code != "CTN-KAOS-1" || second.Label != "Dus (12 pcs)" || second.PackQty != 12 || !second.IsPrimary {
		t.Errorf("unexpected second barcode: %+v", second)
	}

	list, _ := barcodes.ListByProduct(ctx, 10)
	if list[0].IsPrimary {
		t.Error("expected first barcode primary flag to be cleared when second is added as primary")
	}
}

func TestSetPrimaryAndDeleteBarcodeOwnershipAndPromotion(t *testing.T) {
	barcodes := &fakeBarcodeRepo{
		items: []catalog.Barcode{
			{ID: 1, ProductID: 10, Code: "B-1", IsPrimary: true},
			{ID: 2, ProductID: 10, Code: "B-2", IsPrimary: false},
			{ID: 3, ProductID: 99, Code: "OTHER", IsPrimary: true},
		},
	}
	svc := catalog.NewService(&fakeProductRepo{}, barcodes, shared.NoopTransactor{})
	ctx := context.Background()

	if _, err := svc.SetPrimaryBarcode(ctx, 10, 3); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("SetPrimaryBarcode across products: got %v, want ErrNotFound", err)
	}

	updated, err := svc.SetPrimaryBarcode(ctx, 10, 2)
	if err != nil {
		t.Fatalf("SetPrimaryBarcode error: %v", err)
	}
	if !updated.IsPrimary {
		t.Error("expected barcode 2 to be primary")
	}
	list, _ := barcodes.ListByProduct(ctx, 10)
	if list[0].IsPrimary || !list[1].IsPrimary {
		t.Errorf("unexpected primary flags after switch: %+v", list)
	}

	if _, err := svc.DeleteBarcode(ctx, 10, 3); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("DeleteBarcode across products: got %v, want ErrNotFound", err)
	}

	if _, err := svc.DeleteBarcode(ctx, 10, 2); err != nil {
		t.Fatalf("DeleteBarcode error: %v", err)
	}
	remaining, _ := barcodes.ListByProduct(ctx, 10)
	if len(remaining) != 1 || !remaining[0].IsPrimary {
		t.Errorf("expected remaining barcode 1 to be promoted to primary, got %+v", remaining)
	}
}

func TestLookupBarcodeNormalizesAndSkipsSoftDeletedProduct(t *testing.T) {
	now := time.Now()
	barcodes := &fakeBarcodeRepo{
		items: []catalog.Barcode{
			{ID: 1, ProductID: 10, Code: "CTN-01", PackQty: 12, Product: &catalog.Product{ID: 10, SKU: "KAOS-1"}},
			{ID: 2, ProductID: 11, Code: "DEL-01", PackQty: 1, Product: &catalog.Product{ID: 11, SKU: "OLD-1", DeletedAt: &now}},
		},
	}
	svc := catalog.NewService(&fakeProductRepo{}, barcodes, shared.NoopTransactor{})
	ctx := context.Background()

	if _, err := svc.LookupBarcode(ctx, "   "); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("blank lookup: got %v, want ErrNotFound", err)
	}

	got, err := svc.LookupBarcode(ctx, "  ctn-01 ")
	if err != nil {
		t.Fatalf("LookupBarcode error: %v", err)
	}
	if got.Code != "CTN-01" || got.PackQty != 12 || barcodes.lastCode != "CTN-01" {
		t.Errorf("unexpected lookup result: %+v", got)
	}

	if _, err := svc.LookupBarcode(ctx, "del-01"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("soft-deleted product barcode lookup: got %v, want ErrNotFound", err)
	}
}
