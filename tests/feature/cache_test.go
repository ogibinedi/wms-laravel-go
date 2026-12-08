package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/cache"

	"app/database/factories"
	"app/models"
	"app/modules/catalog"
	"app/modules/inventory"
	"app/modules/shared"
	"app/tests"
)

func TestDashboardOverviewCachesAndInvalidatesOnMutations(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("overview.kpis.total_products", 0)

	cached, err := cache.Has(ctx, shared.CacheKeyDashboardOverview)
	if err != nil || !cached {
		t.Fatalf("expected dashboard overview to be cached (%v)", err)
	}

	// Creating a product via HTTP must invalidate dashboard cache immediately.
	client.Post("/products", url.Values{
		"name":  {"Cached Box"},
		"sku":   {"CCH-001"},
		"price": {"15000"},
		"stock": {"0"},
	}).AssertRedirect("/products")

	cached, err = cache.Has(ctx, shared.CacheKeyDashboardOverview)
	if err != nil || cached {
		t.Fatalf("expected dashboard cache to be invalidated after product create (cached=%v err=%v)", cached, err)
	}

	client.Get("/dashboard").
		AssertOK().
		AssertProp("overview.kpis.total_products", 1)

	prod := client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Stocked Item"
		p.SKU = "CCH-002"
		p.Stock = 0
	})
	loc := client.Create(factories.Location, func(l *inventory.Location) {
		l.Code = "C-01-01"
		l.Name = "Rak Cache"
		l.Zone = inventory.ZoneStorage
		l.IsActive = true
	})

	client.Post("/inventory/adjust", url.Values{
		"product_id":      {fmt.Sprintf("%d", prod.ID)},
		"location_id":     {fmt.Sprintf("%d", loc.ID)},
		"new_on_hand":     {"12"},
		"idempotency_key": {"CACHE-ADJ-1"},
		"note":            {"Uji cache invalidation"},
	}).AssertRedirect("/inventory")

	cached, err = cache.Has(ctx, shared.CacheKeyDashboardOverview)
	if err != nil || cached {
		t.Fatalf("expected dashboard cache to be invalidated after stock adjust (cached=%v err=%v)", cached, err)
	}

	client.Get("/dashboard").
		AssertOK().
		AssertProp("overview.kpis.available_units", 12)
}

func TestBarcodeLookupCachesAndInvalidatesOnProductOrBarcodeChanges(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	prod := client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Scanner Item"
		p.SKU = "SCN-100"
		p.Price = 20000
	})

	client.Post(fmt.Sprintf("/products/%d/barcodes", prod.ID), url.Values{
		"code":       {"8990001112223"},
		"label":      {"PCS"},
		"pack_qty":   {"1"},
		"is_primary": {"true"},
	}).AssertRedirect(fmt.Sprintf("/products/%d", prod.ID))

	client.GetJSON("/api/barcodes/lookup?code=8990001112223").
		AssertOK().
		AssertJSONPath("barcode.code", "8990001112223")

	key := shared.CacheKeyBarcode("8990001112223")
	cached, err := cache.Has(ctx, key)
	if err != nil || !cached {
		t.Fatalf("expected barcode lookup key %q to be cached (%v)", key, err)
	}

	// Updating product must evict all cached barcode keys for that product.
	client.Put(fmt.Sprintf("/products/%d", prod.ID), url.Values{
		"name":  {"Scanner Item Updated"},
		"sku":   {"SCN-100"},
		"price": {"25000"},
		"stock": {"0"},
	}).AssertRedirect("/products")

	cached, err = cache.Has(ctx, key)
	if err != nil || cached {
		t.Fatalf("expected barcode cache to be invalidated after product update (cached=%v err=%v)", cached, err)
	}

	client.GetJSON("/api/barcodes/lookup?code=8990001112223").
		AssertOK().
		AssertJSONPath("barcode.product.name", "Scanner Item Updated")

	// Soft deleting product must evict barcode cache and return 404 on lookup.
	client.Delete(fmt.Sprintf("/products/%d", prod.ID)).AssertRedirect("/products")

	cached, err = cache.Has(ctx, key)
	if err != nil || cached {
		t.Fatalf("expected barcode cache to be invalidated after product delete (cached=%v err=%v)", cached, err)
	}

	client.GetJSON("/api/barcodes/lookup?code=8990001112223").AssertStatus(http.StatusNotFound)
}

func TestAdminCanFlushCache(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/dashboard").AssertOK()
	if cached, err := cache.Has(ctx, shared.CacheKeyDashboardOverview); err != nil || !cached {
		t.Fatalf("expected cached dashboard before flush (%v)", err)
	}

	client.Post("/monitoring/cache/flush", nil).AssertRedirect("/monitoring/errors")

	if cached, err := cache.Has(ctx, shared.CacheKeyDashboardOverview); err != nil || cached {
		t.Fatalf("expected dashboard cache cleared after flush (cached=%v err=%v)", cached, err)
	}

	// Verify non-admin cannot flush cache.
	guest := tests.NewGuest(t)
	shippingUser := guest.Create(factories.User, func(u *models.User) {
		u.Email = "ship-cache@wms.test"
		u.Role = models.RoleShipping
	})
	guest.ActingAs(&shippingUser).Post("/monitoring/cache/flush", nil).AssertStatus(http.StatusForbidden)
}
