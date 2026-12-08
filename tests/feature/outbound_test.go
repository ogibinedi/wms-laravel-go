package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/modules/catalog"
	"app/modules/inventory"
	"app/modules/outbound"
	"app/tests"
)

func TestOutboundFullLifecycleReservePickingPackingAndGuards(t *testing.T) {
	client := tests.New(t)

	loc := client.Create(factories.Location, func(l *inventory.Location) {
		l.Code = "STG-A1"
		l.Zone = inventory.ZoneStorage
		l.IsActive = true
	})
	prod := client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Kemeja Linen"
		p.SKU = "KML-001"
		p.Stock = 0
	})
	client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = prod.ID
		b.Code = "899200000001"
		b.Label = "Satuan"
		b.PackQty = 1
		b.IsPrimary = true
	})
	client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = prod.ID
		b.Code = "DUS-KML-5"
		b.Label = "Box 5"
		b.PackQty = 5
	})

	// Receive 12 units into STG-A1.
	client.Post("/inventory/adjust", url.Values{
		"product_id":      {fmt.Sprintf("%d", prod.ID)},
		"location_id":     {fmt.Sprintf("%d", loc.ID)},
		"new_on_hand":     {"12"},
		"idempotency_key": {"OUT-TEST-INIT"},
	}).AssertRedirect("/inventory")

	client.Get("/outbound").AssertOK().AssertInertia("Outbound/Index")
	client.Get("/outbound/create").AssertOK().AssertInertia("Outbound/Create")

	client.Post("/outbound", url.Values{
		"customer_name": {"Toko Maju"},
		"note":          {"Kirim reguler"},
	})

	ord := client.Get("/outbound").Prop[[]outbound.OutboundOrder]("orders.data")[0]
	basePath := fmt.Sprintf("/outbound/%d", ord.ID)

	// Add 6 units to order.
	client.Post(basePath+"/items", url.Values{
		"product_id":  {fmt.Sprintf("%d", prod.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
		"ordered_qty": {"6"},
	}).AssertRedirect(basePath)

	// Reserve stock.
	client.Post(basePath+"/reserve", url.Values{"version": {"1"}}).
		AssertRedirect(basePath)

	client.AssertDatabaseHas("outbound_orders", db.Values{"id": ord.ID, "status": outbound.StatusReserved})
	client.AssertDatabaseHas("inventory_balances", db.Values{
		"product_id":  prod.ID,
		"location_id": loc.ID,
		"on_hand":     12,
		"reserved":    6,
	})

	// Start picking + rapid scan pick box (5 pcs) + duplicate scan_id + over-pick 422 + remaining 1 pcs.
	client.Post(basePath+"/start-picking", url.Values{"version": {"2"}}).AssertRedirect(basePath)

	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pick", ord.ID), map[string]any{
		"code":       "DUS-KML-5",
		"multiplier": 1,
		"scan_id":    "out-pick-dup-1",
	}).AssertOK().AssertJSONPath("scan.qty_added", 5).AssertJSONPath("duplicate", false)

	// Replay same scan_id.
	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pick", ord.ID), map[string]any{
		"code":    "DUS-KML-5",
		"scan_id": "out-pick-dup-1",
	}).AssertOK().AssertJSONPath("duplicate", true)

	// Over-pick by scanning 5 more when only 1 left.
	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pick", ord.ID), map[string]any{
		"code":    "DUS-KML-5",
		"scan_id": "out-pick-over-1",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Complete final 1 unit pick.
	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pick", ord.ID), map[string]any{
		"code":    "899200000001",
		"scan_id": "out-pick-last-1",
	}).AssertOK().AssertJSONPath("scan.qty_added", 1)

	client.Post(basePath+"/complete-picking", url.Values{}).AssertRedirect(basePath)
	client.AssertDatabaseHas("outbound_orders", db.Values{"id": ord.ID, "status": outbound.StatusPacking})

	// Packing over-pack 422 guard then scan 5 + 1.
	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pack", ord.ID), map[string]any{
		"code":       "899200000001",
		"multiplier": 7,
		"scan_id":    "out-pack-over",
	}).AssertStatus(http.StatusUnprocessableEntity)

	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pack", ord.ID), map[string]any{
		"code":    "DUS-KML-5",
		"scan_id": "out-pack-1",
	}).AssertOK().AssertJSONPath("scan.qty_added", 5)

	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pack", ord.ID), map[string]any{
		"code":    "899200000001",
		"scan_id": "out-pack-2",
	}).AssertOK().AssertJSONPath("scan.qty_added", 1)

	client.Post(basePath+"/complete-packing", url.Values{}).AssertRedirect(basePath)
	client.AssertDatabaseHas("outbound_orders", db.Values{
		"id":     ord.ID,
		"status": outbound.StatusReadyToShip,
	})
}

func TestCancelReservedOrderReleasesStockAndInsufficientStockFails(t *testing.T) {
	client := tests.New(t)

	loc := client.Create(factories.Location, func(l *inventory.Location) { l.Code = "STG-B1"; l.IsActive = true })
	prod := client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Celana Chino"; p.SKU = "CHN-01" })

	client.Post("/inventory/adjust", url.Values{
		"product_id":      {fmt.Sprintf("%d", prod.ID)},
		"location_id":     {fmt.Sprintf("%d", loc.ID)},
		"new_on_hand":     {"5"},
		"idempotency_key": {"CHN-INIT"},
	})

	// Try reserving 10 units when only 5 available -> stays DRAFT with 0 reserved.
	client.Post("/outbound", url.Values{"customer_name": {"Gagal Reserve"}})
	ordFail := client.Get("/outbound").Prop[[]outbound.OutboundOrder]("orders.data")[0]
	client.Post(fmt.Sprintf("/outbound/%d/items", ordFail.ID), url.Values{
		"product_id":  {fmt.Sprintf("%d", prod.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
		"ordered_qty": {"10"},
	})
	client.Post(fmt.Sprintf("/outbound/%d/reserve", ordFail.ID), url.Values{"version": {"1"}}).
		AssertRedirect(fmt.Sprintf("/outbound/%d", ordFail.ID)).
		AssertFlash("error", "Stok tersedia di rak tidak mencukupi untuk reservasi order ini.")

	client.AssertDatabaseHas("outbound_orders", db.Values{"id": ordFail.ID, "status": outbound.StatusDraft})
	client.AssertDatabaseHas("inventory_balances", db.Values{"product_id": prod.ID, "location_id": loc.ID, "reserved": 0})

	// Reserve 4 units then Cancel -> reserved returns to 0 and RELEASE movement recorded.
	client.Post("/outbound", url.Values{"customer_name": {"Batal Reserve"}})
	ordCancel := client.Get("/outbound").Prop[[]outbound.OutboundOrder]("orders.data")[0]
	client.Post(fmt.Sprintf("/outbound/%d/items", ordCancel.ID), url.Values{
		"product_id":  {fmt.Sprintf("%d", prod.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
		"ordered_qty": {"4"},
	})
	client.Post(fmt.Sprintf("/outbound/%d/reserve", ordCancel.ID), url.Values{"version": {"1"}})
	client.AssertDatabaseHas("inventory_balances", db.Values{"product_id": prod.ID, "location_id": loc.ID, "reserved": 4})

	client.Post(fmt.Sprintf("/outbound/%d/cancel", ordCancel.ID), url.Values{"version": {"2"}}).
		AssertRedirect(fmt.Sprintf("/outbound/%d", ordCancel.ID))
	client.AssertDatabaseHas("outbound_orders", db.Values{"id": ordCancel.ID, "status": outbound.StatusCancelled})
	client.AssertDatabaseHas("inventory_balances", db.Values{"product_id": prod.ID, "location_id": loc.ID, "reserved": 0})
	client.AssertDatabaseHas("stock_movements", db.Values{
		"product_id":    prod.ID,
		"location_id":   loc.ID,
		"movement_type": inventory.MovementRelease,
		"reference_id":  ordCancel.ID,
	})
}
