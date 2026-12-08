package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/modules/catalog"
	"app/modules/inventory"
	"app/services"
	"app/tests"
)

func TestLocationsCRUDSoftDeleteRestoreAndForceDelete(t *testing.T) {
	client := tests.New(t)

	client.Get("/locations").AssertOK().AssertInertia("Locations/Index")
	client.Get("/locations/create").AssertOK().AssertInertia("Locations/Form")

	client.Post("/locations", url.Values{
		"code":      {" a-01-01 "},
		"name":      {"Rak A1"},
		"zone":      {"storage"},
		"is_active": {"true"},
	}).AssertRedirect("/locations").
		AssertFlash("success", `Lokasi rak "A-01-01" berhasil ditambahkan.`)

	client.AssertDatabaseHas("locations", db.Values{
		"code":      "A-01-01",
		"name":      "Rak A1",
		"zone":      "STORAGE",
		"is_active": true,
	})

	// Duplicate code is rejected.
	client.From("/locations/create").
		Post("/locations", url.Values{"code": {"a-01-01"}, "name": {"Dup"}, "zone": {"STORAGE"}}).
		AssertRedirectBackWithErrors("code")

	loc := client.Get("/locations").Prop[[]inventory.Location]("locations.data")[0]
	path := fmt.Sprintf("/locations/%d", loc.ID)

	client.Get(path + "/edit").AssertOK().AssertInertia("Locations/Form")
	client.Put(path, url.Values{
		"code":      {"A-01-01"},
		"name":      {"Rak A1 Baru"},
		"zone":      {"PACKING"},
		"is_active": {"true"},
	}).AssertRedirect("/locations")
	client.AssertDatabaseHas("locations", db.Values{"id": loc.ID, "name": "Rak A1 Baru", "zone": "PACKING"})

	// Soft delete -> appears in trash -> restore -> soft delete -> force delete.
	client.Delete(path).AssertRedirect("/locations").AssertProp("trashedCount", 1)
	client.Get("/locations?trashed=1").AssertOK().AssertProp("locations.total", 1)

	client.Post(path+"/restore", nil).AssertRedirect("/locations").AssertProp("trashedCount", 0)
	client.Delete(path).AssertRedirect("/locations")
	client.Delete(path+"/force").AssertRedirect("/locations?trashed=1").AssertProp("trashedCount", 0)
	client.AssertModelMissing(&loc)
}

func TestDeleteLocationBlockedWhenHoldingStock(t *testing.T) {
	client := tests.New(t)
	prod := client.Create(factories.Product, func(p *catalog.Product) { p.Stock = 0 })
	loc := client.Create(factories.Location, func(l *inventory.Location) { l.Code = "B-01-01" })

	ctx := client.Context()
	if _, err := services.From(ctx).Inventory.Receive(ctx, inventory.MutateInput{
		ProductID:  prod.ID,
		LocationID: loc.ID,
		Qty:        10,
	}); err != nil {
		t.Fatalf("Receive failed: %v", err)
	}

	client.Delete(fmt.Sprintf("/locations/%d", loc.ID)).
		AssertRedirect("/locations").
		AssertFlash("error", `Lokasi rak "B-01-01" masih memiliki stok. Pindahkan stok terlebih dahulu.`)

	client.AssertDatabaseHas("locations", db.Values{"id": loc.ID, "deleted_at": nil})
}

func TestInventoryAdjustTransferIdempotencyAndMovements(t *testing.T) {
	client := tests.New(t)
	prod := client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Kaos"; p.SKU = "KAOS-1"; p.Stock = 0 })
	locA := client.Create(factories.Location, func(l *inventory.Location) { l.Code = "A-01-01" })
	locB := client.Create(factories.Location, func(l *inventory.Location) { l.Code = "B-01-01" })

	// Opname sets locA on_hand = 25 and syncs products.stock = 25.
	client.From("/inventory").
		PostJSON("/inventory/adjust", map[string]any{
			"product_id":      prod.ID,
			"location_id":     locA.ID,
			"new_on_hand":     25,
			"idempotency_key": "adj-test-1",
			"note":            "Opname awal",
		}).AssertRedirect("/inventory").
		AssertFlash("success", "Stock opname berhasil disimpan.")

	// Replaying the same idempotency_key with a different new_on_hand is ignored safely.
	client.From("/inventory").
		PostJSON("/inventory/adjust", map[string]any{
			"product_id":      prod.ID,
			"location_id":     locA.ID,
			"new_on_hand":     99,
			"idempotency_key": "adj-test-1",
		}).AssertRedirect("/inventory")

	client.AssertDatabaseHas("inventory_balances", db.Values{"product_id": prod.ID, "location_id": locA.ID, "on_hand": 25})
	client.AssertDatabaseHas("products", db.Values{"id": prod.ID, "stock": 25})

	// Transfer 10 from locA -> locB; total stock on products remains 25.
	client.From("/inventory").
		PostJSON("/inventory/transfer", map[string]any{
			"product_id":       prod.ID,
			"from_location_id": locA.ID,
			"to_location_id":   locB.ID,
			"qty":              10,
			"idempotency_key":  "tr-test-1",
			"note":             "Pindah rak",
		}).AssertRedirect("/inventory").
		AssertFlash("success", "Transfer stok antar rak berhasil.")

	client.AssertDatabaseHas("inventory_balances", db.Values{"product_id": prod.ID, "location_id": locA.ID, "on_hand": 15})
	client.AssertDatabaseHas("inventory_balances", db.Values{"product_id": prod.ID, "location_id": locB.ID, "on_hand": 10})
	client.AssertDatabaseHas("products", db.Values{"id": prod.ID, "stock": 25})

	// Over-transfer or same-location transfer fails validation.
	client.From("/inventory").
		PostJSON("/inventory/transfer", map[string]any{
			"product_id":       prod.ID,
			"from_location_id": locA.ID,
			"to_location_id":   locB.ID,
			"qty":              999,
		}).AssertUnprocessable().AssertInvalid("qty")

	client.From("/inventory").
		PostJSON("/inventory/transfer", map[string]any{
			"product_id":       prod.ID,
			"from_location_id": locA.ID,
			"to_location_id":   locA.ID,
			"qty":              1,
		}).AssertUnprocessable().AssertInvalid("to_location_id")

	// Movements ledger shows 3 movements (1 ADJUSTMENT + 1 TRANSFER_OUT + 1 TRANSFER_IN).
	client.Get("/inventory").AssertOK().AssertInertia("Inventory/Index").AssertProp("summary.total_on_hand", 25)
	client.Get("/inventory/movements").AssertOK().AssertInertia("Inventory/Movements").AssertProp("movements.total", 3)
	client.Get("/inventory/movements?movement_type=TRANSFER_IN").AssertOK().AssertProp("movements.total", 1)
}
