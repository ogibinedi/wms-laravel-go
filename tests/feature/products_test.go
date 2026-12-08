package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/modules/catalog"
	"app/tests"
)

func TestRootRedirectsToDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertRedirect("/dashboard").
		AssertInertia("Dashboard")
}

func TestProductsIndexListsAndSearchesByNameSKUAndBarcode(t *testing.T) {
	client := tests.New(t)

	kaos := client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Kaos Polos"; p.SKU = "KAOS-001" })
	client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Topi"; p.SKU = "TOPI-001" })
	client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = kaos.ID
		b.Code = "8991001000011"
		b.Label = "Satuan"
		b.PackQty = 1
		b.IsPrimary = true
	})

	client.Get("/products").
		AssertOK().
		AssertInertia("Products/Index").
		AssertProp("products.total", 2)

	client.Get("/products?search=kaos").
		AssertOK().
		AssertProp("products.total", 1).
		AssertProp("products.data.0.sku", "KAOS-001")

	client.Get("/products?search=8991001000011").
		AssertOK().
		AssertProp("products.total", 1).
		AssertProp("products.data.0.sku", "KAOS-001")
}

func TestStoringAProductNormalizesInput(t *testing.T) {
	client := tests.New(t)

	client.Post("/products", url.Values{
		"name":        {"  Kaos Polos  "},
		"sku":         {"kaos-001"},
		"price":       {"75000"},
		"stock":       {"12"},
		"description": {""},
	}).AssertRedirect("/products").
		AssertFlash("success", `Produk "Kaos Polos" berhasil ditambahkan.`)

	client.AssertDatabaseHas("products", db.Values{
		"name":        "Kaos Polos",
		"sku":         "KAOS-001",
		"price":       75000,
		"stock":       12,
		"description": nil,
	})
}

func TestStoringAProductValidatesInput(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Product, func(p *catalog.Product) { p.SKU = "DUP-1" })

	client.From("/products/create").
		Post("/products", url.Values{"name": {""}, "sku": {"dup-1"}, "price": {"-1"}}).
		AssertRedirectBackWithErrors("name", "sku", "price")

	client.AssertDatabaseCount("products", 1)
}

func TestUpdatingAProductKeepsItsOwnSKUAndRejectsOthers(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product, func(p *catalog.Product) { p.SKU = "KEEP-1" })
	other := client.Create(factories.Product, func(p *catalog.Product) { p.SKU = "TAKEN-1" })

	client.Put(fmt.Sprintf("/products/%d", product.ID), url.Values{
		"name":  {"Nama Baru"},
		"sku":   {"KEEP-1"},
		"price": {"1000"},
		"stock": {"0"},
	}).AssertRedirect("/products").
		AssertFlash("success", `Produk "Nama Baru" berhasil diperbarui.`)

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "name": "Nama Baru", "sku": "KEEP-1"})

	editPath := fmt.Sprintf("/products/%d/edit", product.ID)
	client.From(editPath).
		Put(fmt.Sprintf("/products/%d", product.ID), url.Values{
			"name":  {"Nama Baru"},
			"sku":   {other.SKU},
			"price": {"1000"},
			"stock": {"0"},
		}).AssertRedirectBackWithErrors("sku")
}

func TestShowingAndDeletingAProduct(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product)
	path := fmt.Sprintf("/products/%d", product.ID)

	client.Get(path).AssertOK().AssertInertia("Products/Show").AssertProp("product.sku", product.SKU)
	client.Get(path + "/edit").AssertOK().AssertInertia("Products/Form")

	client.Delete(path).
		AssertRedirect("/products").
		AssertFlash("success", fmt.Sprintf(`Produk %q dipindahkan ke sampah.`, product.Name)).
		AssertProp("trashedCount", 1).
		AssertProp("products.total", 0)
	client.AssertModelExists(&product)

	client.Get(path).AssertNotFound()
	client.Get("/products/abc").AssertNotFound()
}

func TestSoftDeleteRestoreAndForceDeleteProduct(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Jaket"; p.SKU = "JAK-01" })
	barcode := client.Create(factories.Barcode, func(b *catalog.Barcode) {
		b.ProductID = product.ID
		b.Code = "8991007770001"
		b.IsPrimary = true
	})
	path := fmt.Sprintf("/products/%d", product.ID)

	// Force-deleting an active product must fail with 404.
	client.Delete(path + "/force").AssertNotFound()

	// Soft-deleting moves the product to trash and hides its barcode from lookup.
	client.Delete(path).
		AssertRedirect("/products").
		AssertFlash("success", `Produk "Jaket" dipindahkan ke sampah.`)

	client.Get("/api/barcodes/lookup?code=8991007770001").AssertNotFound()
	client.Get("/products?trashed=1").
		AssertOK().
		AssertInertia("Products/Index").
		AssertProp("filters.trashed", true).
		AssertProp("trashedCount", 1).
		AssertProp("products.total", 1).
		AssertProp("products.data.0.sku", "JAK-01")

	// Restoring brings the product and its barcode back to active views and lookup.
	client.Post(path+"/restore", nil).
		AssertRedirect("/products").
		AssertFlash("success", `Produk "Jaket" berhasil dipulihkan.`).
		AssertProp("trashedCount", 0).
		AssertProp("products.total", 1)

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "deleted_at": nil})
	client.Get("/api/barcodes/lookup?code=8991007770001").
		AssertOK().
		AssertJSONPath("product.sku", "JAK-01")

	// Soft-delete again, then permanently delete from trash (cascades barcodes).
	client.Delete(path).AssertRedirect("/products")
	client.Delete(path+"/force").
		AssertRedirect("/products?trashed=1").
		AssertFlash("success", `Produk "Jaket" dihapus permanen.`).
		AssertProp("trashedCount", 0).
		AssertProp("products.total", 0)

	client.AssertModelMissing(&product)
	client.AssertModelMissing(&barcode)
}

func TestProductMultipleBarcodesCRUDAndLookup(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product, func(p *catalog.Product) { p.Name = "Kaos"; p.SKU = "KAOS-9" })
	showPath := fmt.Sprintf("/products/%d", product.ID)
	barcodesPath := showPath + "/barcodes"

	// First barcode automatically becomes primary.
	client.From(showPath).
		Post(barcodesPath, url.Values{
			"code":       {"8991009000011"},
			"label":      {"Satuan"},
			"pack_qty":   {"1"},
			"is_primary": {"false"},
		}).AssertRedirect(showPath).
		AssertFlash("success", `Barcode "8991009000011" berhasil ditambahkan.`)

	client.AssertDatabaseHas("product_barcodes", db.Values{
		"product_id": product.ID,
		"code":       "8991009000011",
		"pack_qty":   1,
		"is_primary": true,
	})

	// Second barcode for carton pack_qty=12 and duplicate check.
	client.From(showPath).
		Post(barcodesPath, url.Values{
			"code":       {"ctn-kaos-9"},
			"label":      {"Dus (12 pcs)"},
			"pack_qty":   {"12"},
			"is_primary": {"false"},
		}).AssertRedirect(showPath)

	client.AssertDatabaseHas("product_barcodes", db.Values{
		"product_id": product.ID,
		"code":       "CTN-KAOS-9",
		"pack_qty":   12,
		"is_primary": false,
	})

	client.From(showPath).
		Post(barcodesPath, url.Values{
			"code":     {"ctn-kaos-9"},
			"pack_qty": {"1"},
		}).AssertRedirectBackWithErrors("code")

	// Lookup API finds carton barcode and returns 404 for unknown code.
	client.GetJSON("/api/barcodes/lookup?code=ctn-kaos-9").
		AssertOK().
		AssertJSONPath("barcode.code", "CTN-KAOS-9").
		AssertJSONPath("barcode.pack_qty", 12).
		AssertJSONPath("product.sku", "KAOS-9")

	client.GetJSON("/api/barcodes/lookup?code=NOPE").AssertNotFound()

	// Switch primary via PATCH, then delete it and confirm the remaining barcode is promoted.
	resp := client.Get(showPath).AssertOK()
	firstID := int64(0)
	secondID := int64(0)
	rendered := resp.Prop[catalog.Product]("product")
	for _, b := range rendered.Barcodes {
		if b.Code == "8991009000011" {
			firstID = b.ID
		} else if b.Code == "CTN-KAOS-9" {
			secondID = b.ID
		}
	}
	if firstID == 0 || secondID == 0 {
		t.Fatalf("expected both barcodes on Show page, got %+v", rendered.Barcodes)
	}

	client.Patch(fmt.Sprintf("%s/%d/primary", barcodesPath, secondID), nil).
		AssertRedirect(showPath).
		AssertFlash("success", `Barcode "CTN-KAOS-9" dijadikan barcode utama.`)

	client.AssertDatabaseHas("product_barcodes", db.Values{"id": secondID, "is_primary": true})
	client.AssertDatabaseHas("product_barcodes", db.Values{"id": firstID, "is_primary": false})

	client.Delete(fmt.Sprintf("%s/%d", barcodesPath, secondID)).
		AssertRedirect(showPath).
		AssertFlash("success", `Barcode "CTN-KAOS-9" berhasil dihapus.`)

	client.AssertDatabaseMissing("product_barcodes", db.Values{"id": secondID})
	client.AssertDatabaseHas("product_barcodes", db.Values{"id": firstID, "is_primary": true})
}
