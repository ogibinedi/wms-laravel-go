package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/modules/catalog"
	"app/modules/inventory"
	"app/modules/outbound"
	"app/modules/shipping"
	"app/tests"
)

func TestCouriersCRUDSoftDeleteRestoreAndBlockedDelete(t *testing.T) {
	client := tests.New(t)

	client.Get("/couriers").AssertOK().AssertInertia("Couriers/Index")
	client.Get("/couriers/create").AssertOK().AssertInertia("Couriers/Form")

	client.Post("/couriers", url.Values{
		"code":         {" jne-test "},
		"name":         {"JNE Uji"},
		"service_type": {"REG"},
		"phone":        {"021-111"},
		"is_active":    {"true"},
	}).AssertRedirect("/couriers").
		AssertFlash("success", `Kurir "JNE Uji" berhasil ditambahkan.`)

	client.AssertDatabaseHas("couriers", db.Values{"code": "JNE-TEST", "name": "JNE Uji"})

	cur := client.Get("/couriers").Prop[[]shipping.Courier]("couriers.data")[0]
	path := fmt.Sprintf("/couriers/%d", cur.ID)

	client.Get(path + "/edit").AssertOK().AssertInertia("Couriers/Form")
	client.Put(path, url.Values{
		"code":      {"JNE-TEST"},
		"name":      {"JNE Express Baru"},
		"is_active": {"true"},
	}).AssertRedirect("/couriers")

	// Soft delete -> restore.
	client.Delete(path).AssertRedirect("/couriers").AssertProp("trashedCount", 1)
	client.Get("/couriers?trashed=1").AssertOK().AssertProp("couriers.total", 1)
	client.Post(path+"/restore", nil).AssertRedirect("/couriers").AssertProp("trashedCount", 0)

	// Link courier to a READY_TO_SHIP order shipment -> delete blocked.
	ord := client.Create(factories.OutboundOrder, func(o *outbound.OutboundOrder) {
		o.OrderNumber = "OUT-CUR-BLK"
		o.Status = outbound.StatusReadyToShip
	})
	client.Post("/shipping", url.Values{
		"outbound_order_id": {fmt.Sprintf("%d", ord.ID)},
		"courier_id":        {fmt.Sprintf("%d", cur.ID)},
		"weight_grams":      {"500"},
		"colli_count":       {"1"},
	})

	client.Delete(path).
		AssertRedirect("/couriers").
		AssertFlash("error", `Kurir "JNE Express Baru" sudah memiliki riwayat pengiriman.`)
	client.AssertDatabaseHas("couriers", db.Values{"id": cur.ID, "deleted_at": nil})
}

func TestEndToEndWMSOutboundToShippingDispatchDeductsStockAndDelivered(t *testing.T) {
	client := tests.New(t)

	loc := client.Create(factories.Location, func(l *inventory.Location) {
		l.Code = "STG-SHP"
		l.Zone = inventory.ZoneStorage
		l.IsActive = true
	})
	prod := client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Jaket Canvas"
		p.SKU = "JKT-001"
		p.Stock = 0
	})
	client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = prod.ID
		b.Code = "899500000001"
		b.Label = "Satuan"
		b.PackQty = 1
		b.IsPrimary = true
	})
	courier := client.Create(factories.Courier, func(c *shipping.Courier) {
		c.Code = "SICEPAT"
		c.Name = "SiCepat Ekspres"
		c.IsActive = true
	})

	// 1. Seed 10 units stock in inventory.
	client.Post("/inventory/adjust", url.Values{
		"product_id":      {fmt.Sprintf("%d", prod.ID)},
		"location_id":     {fmt.Sprintf("%d", loc.ID)},
		"new_on_hand":     {"10"},
		"idempotency_key": {"SHP-E2E-INIT"},
	})

	// 2. Outbound order 4 units -> Reserve -> Pick -> Pack -> READY_TO_SHIP.
	client.Post("/outbound", url.Values{"customer_name": {"Pelanggan E2E"}})
	ord := client.Get("/outbound").Prop[[]outbound.OutboundOrder]("orders.data")[0]
	ordPath := fmt.Sprintf("/outbound/%d", ord.ID)

	client.Post(ordPath+"/items", url.Values{
		"product_id":  {fmt.Sprintf("%d", prod.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
		"ordered_qty": {"4"},
	})
	client.Post(ordPath+"/reserve", url.Values{"version": {"1"}})
	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pick", ord.ID), map[string]any{
		"code":       "899500000001",
		"multiplier": 4,
		"scan_id":    "e2e-pick-1",
	}).AssertOK()
	client.Post(ordPath+"/complete-picking", url.Values{})
	client.PostJSON(fmt.Sprintf("/api/outbound/%d/scan-pack", ord.ID), map[string]any{
		"code":       "899500000001",
		"multiplier": 4,
		"scan_id":    "e2e-pack-1",
	}).AssertOK()
	client.Post(ordPath+"/complete-packing", url.Values{})
	client.AssertDatabaseHas("outbound_orders", db.Values{"id": ord.ID, "status": outbound.StatusReadyToShip})

	// 3. Create shipment -> Cancel pending -> Create fresh shipment -> Dispatch!
	client.Get("/shipping").AssertOK().AssertInertia("Shipping/Index")
	client.Get(fmt.Sprintf("/shipping/create?order_id=%d", ord.ID)).
		AssertOK().
		AssertInertia("Shipping/Create")

	client.Post("/shipping", url.Values{
		"outbound_order_id": {fmt.Sprintf("%d", ord.ID)},
		"courier_id":        {fmt.Sprintf("%d", courier.ID)},
		"weight_grams":      {"1200"},
		"colli_count":       {"1"},
	})
	sh1 := client.Get("/shipping").Prop[[]shipping.Shipment]("shipments.data")[0]
	client.Post(fmt.Sprintf("/shipping/%d/cancel", sh1.ID), url.Values{"version": {"1"}})
	client.AssertDatabaseHas("shipments", db.Values{"id": sh1.ID, "status": shipping.StatusCancelled})

	client.Post("/shipping", url.Values{
		"outbound_order_id": {fmt.Sprintf("%d", ord.ID)},
		"courier_id":        {fmt.Sprintf("%d", courier.ID)},
		"tracking_number":   {"RESI-JKT-001"},
		"weight_grams":      {"1200"},
		"colli_count":       {"2"},
	})
	sh2 := client.Get("/shipping").Prop[[]shipping.Shipment]("shipments.data")[0]

	client.Post(fmt.Sprintf("/shipping/%d/dispatch", sh2.ID), url.Values{
		"version":        {"1"},
		"handed_over_to": {"Rudi Kurir"},
	}).AssertRedirect(fmt.Sprintf("/shipping/%d", sh2.ID))

	// Verify final stock deduction, SHIPPED order, and OUT movement!
	client.AssertDatabaseHas("shipments", db.Values{
		"id":              sh2.ID,
		"status":          shipping.StatusDispatched,
		"tracking_number": "RESI-JKT-001",
		"handed_over_to":  "Rudi Kurir",
	})
	client.AssertDatabaseHas("outbound_orders", db.Values{"id": ord.ID, "status": outbound.StatusShipped})
	client.AssertDatabaseHas("inventory_balances", db.Values{
		"product_id":  prod.ID,
		"location_id": loc.ID,
		"on_hand":     6,
		"reserved":    0,
	})
	client.AssertDatabaseHas("products", db.Values{"id": prod.ID, "stock": 6})
	client.AssertDatabaseHas("stock_movements", db.Values{
		"product_id":     prod.ID,
		"location_id":    loc.ID,
		"movement_type":  inventory.MovementOut,
		"qty_delta":      -4,
		"balance_after":  6,
		"reserved_after": 0,
		"reference_type": "shipping",
		"reference_id":   sh2.ID,
	})

	// Cancel after dispatch blocked; Deliver succeeds.
	client.Post(fmt.Sprintf("/shipping/%d/cancel", sh2.ID), url.Values{"version": {"2"}}).
		AssertFlash("error", "Pengiriman yang sudah diserahkan ke kurir tidak bisa dibatalkan.")
	client.Post(fmt.Sprintf("/shipping/%d/deliver", sh2.ID), url.Values{"version": {"2"}}).
		AssertRedirect(fmt.Sprintf("/shipping/%d", sh2.ID))
	client.AssertDatabaseHas("shipments", db.Values{"id": sh2.ID, "status": shipping.StatusDelivered})
}
