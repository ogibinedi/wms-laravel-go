package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/modules/catalog"
	"app/modules/inbound"
	"app/modules/inventory"
	"app/tests"
)

func TestSuppliersCRUDSoftDeleteRestoreAndBlockedDelete(t *testing.T) {
	client := tests.New(t)

	client.Get("/suppliers").AssertOK().AssertInertia("Suppliers/Index")
	client.Get("/suppliers/create").AssertOK().AssertInertia("Suppliers/Form")

	client.Post("/suppliers", url.Values{
		"code":    {" sup-10 "},
		"name":    {"PT Supplier Test"},
		"phone":   {"021-1234"},
		"email":   {"TEST@SUP.COM"},
		"address": {"Jakarta"},
	}).AssertRedirect("/suppliers").
		AssertFlash("success", `Supplier "PT Supplier Test" berhasil ditambahkan.`)

	client.AssertDatabaseHas("suppliers", db.Values{
		"code":  "SUP-10",
		"name":  "PT Supplier Test",
		"email": "test@sup.com",
	})

	client.From("/suppliers/create").
		Post("/suppliers", url.Values{"code": {"sup-10"}, "name": {"Dup"}}).
		AssertRedirectBackWithErrors("code")

	sup := client.Get("/suppliers").Prop[[]inbound.Supplier]("suppliers.data")[0]
	path := fmt.Sprintf("/suppliers/%d", sup.ID)

	client.Get(path + "/edit").AssertOK().AssertInertia("Suppliers/Form")
	client.Put(path, url.Values{"code": {"SUP-10"}, "name": {"PT Supplier Baru"}}).AssertRedirect("/suppliers")

	// Soft delete -> restore -> link to GRN -> delete blocked.
	client.Delete(path).AssertRedirect("/suppliers").AssertProp("trashedCount", 1)
	client.Get("/suppliers?trashed=1").AssertOK().AssertProp("suppliers.total", 1)
	client.Post(path+"/restore", nil).AssertRedirect("/suppliers").AssertProp("trashedCount", 0)

	loc := client.Create(factories.Location, func(l *inventory.Location) { l.Code = "RCV-TEST" })
	client.Post("/inbound", url.Values{
		"supplier_id": {fmt.Sprintf("%d", sup.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
	})

	client.Delete(path).
		AssertRedirect("/suppliers").
		AssertFlash("error", `Supplier "PT Supplier Baru" sudah memiliki dokumen penerimaan.`)
	client.AssertDatabaseHas("suppliers", db.Values{"id": sup.ID, "deleted_at": nil})
}

func TestInboundGRNRapidScanIdempotencyAndCompleteUpdatesStock(t *testing.T) {
	client := tests.New(t)

	sup := client.Create(factories.Supplier, func(s *inbound.Supplier) { s.Code = "SUP-INB"; s.Name = "PT Kain" })
	loc := client.Create(factories.Location, func(l *inventory.Location) { l.Code = "RCV-01"; l.Zone = inventory.ZoneReceiving })
	prod := client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Kaos Polos"; p.SKU = "KAOS-1"; p.Stock = 0 })

	client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = prod.ID
		b.Code = "8991000000001"
		b.Label = "Satuan"
		b.PackQty = 1
		b.IsPrimary = true
	})
	client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = prod.ID
		b.Code = "CTN-KAOS-1"
		b.Label = "Dus (12 pcs)"
		b.PackQty = 12
	})

	client.Get("/inbound").AssertOK().AssertInertia("Inbound/Index")
	client.Get("/inbound/create").AssertOK().AssertInertia("Inbound/Create")

	showRes := client.Post("/inbound", url.Values{
		"receipt_number": {"grn-test-001"},
		"supplier_id":    {fmt.Sprintf("%d", sup.ID)},
		"location_id":    {fmt.Sprintf("%d", loc.ID)},
		"note":           {"SJ-01"},
	}).AssertInertia("Inbound/Show")

	rec := showRes.Prop[inbound.InboundReceipt]("receipt")
	if rec.ReceiptNumber != "GRN-TEST-001" || rec.Status != inbound.StatusDraft {
		t.Fatalf("unexpected created receipt: %+v", rec)
	}

	scanURL := fmt.Sprintf("/api/inbound/%d/scan", rec.ID)

	// Scan unit barcode (1 pc).
	client.PostJSON(scanURL, map[string]any{
		"code":       "8991000000001",
		"multiplier": 1,
		"scan_id":    "uuid-scan-1",
	}).AssertOK().
		AssertJSONPath("duplicate", false).
		AssertJSONPath("scan.qty_added", 1).
		AssertJSONPath("item.received_qty", 1)

	// Scan carton barcode (12 pcs).
	client.PostJSON(scanURL, map[string]any{
		"code":       "ctn-kaos-1",
		"multiplier": 1,
		"scan_id":    "uuid-scan-2",
	}).AssertOK().
		AssertJSONPath("duplicate", false).
		AssertJSONPath("scan.qty_added", 12).
		AssertJSONPath("item.received_qty", 13)

	// Replaying uuid-scan-2 returns duplicate=true and keeps received_qty at 13.
	client.PostJSON(scanURL, map[string]any{
		"code":       "ctn-kaos-1",
		"multiplier": 1,
		"scan_id":    "uuid-scan-2",
	}).AssertOK().AssertJSONPath("duplicate", true)

	client.AssertDatabaseHas("inbound_items", db.Values{
		"inbound_receipt_id": rec.ID,
		"product_id":         prod.ID,
		"received_qty":       13,
	})

	// Unknown barcode -> 404.
	client.PostJSON(scanURL, map[string]any{
		"code":    "NOT-FOUND",
		"scan_id": "uuid-scan-3",
	}).AssertNotFound()

	// Complete GRN -> updates inventory_balances, products.stock, and stock_movements.
	completeURL := fmt.Sprintf("/inbound/%d/complete", rec.ID)
	client.Post(completeURL, url.Values{"version": {fmt.Sprintf("%d", rec.Version)}}).
		AssertRedirect(fmt.Sprintf("/inbound/%d", rec.ID)).
		AssertProp("receipt.status", inbound.StatusCompleted)

	client.AssertDatabaseHas("inventory_balances", db.Values{
		"product_id":  prod.ID,
		"location_id": loc.ID,
		"on_hand":     13,
	})
	client.AssertDatabaseHas("products", db.Values{"id": prod.ID, "stock": 13})
	client.AssertDatabaseHas("stock_movements", db.Values{
		"product_id":     prod.ID,
		"location_id":    loc.ID,
		"movement_type":  inventory.MovementIn,
		"qty_delta":      13,
		"reference_type": "inbound",
		"reference_id":   rec.ID,
	})

	// Scanning completed GRN is rejected with 409 Conflict.
	client.PostJSON(scanURL, map[string]any{
		"code":    "8991000000001",
		"scan_id": "uuid-scan-4",
	}).AssertStatus(http.StatusConflict)
}

func TestCancelInboundReceiptDoesNotModifyStock(t *testing.T) {
	client := tests.New(t)
	sup := client.Create(factories.Supplier)
	loc := client.Create(factories.Location)
	prod := client.Create(factories.Product, func(p *catalog.Product) { p.Stock = 0 })

	res := client.Post("/inbound", url.Values{
		"supplier_id": {fmt.Sprintf("%d", sup.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
	}).AssertInertia("Inbound/Show")
	rec := res.Prop[inbound.InboundReceipt]("receipt")

	client.Post(fmt.Sprintf("/inbound/%d/items", rec.ID), url.Values{
		"product_id":   {fmt.Sprintf("%d", prod.ID)},
		"expected_qty": {"5"},
		"received_qty": {"5"},
	}).AssertRedirect(fmt.Sprintf("/inbound/%d", rec.ID))

	client.Post(fmt.Sprintf("/inbound/%d/cancel", rec.ID), url.Values{"version": {fmt.Sprintf("%d", rec.Version)}}).
		AssertRedirect(fmt.Sprintf("/inbound/%d", rec.ID)).
		AssertProp("receipt.status", inbound.StatusCancelled)

	client.AssertDatabaseEmpty("inventory_balances")
	client.AssertDatabaseEmpty("stock_movements")
}
