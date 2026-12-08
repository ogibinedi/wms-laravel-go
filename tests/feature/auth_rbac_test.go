package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/modules/catalog"
	"app/modules/inbound"
	"app/modules/inventory"
	"app/modules/outbound"
	"app/modules/shipping"
	"app/tests"
)

func TestGuestsRedirectToLoginAndPublicAPIVersionStaysOpen(t *testing.T) {
	guest := tests.NewGuest(t)

	guest.Get("/dashboard").AssertRedirect("/login")
	guest.Get("/products").AssertRedirect("/login")
	guest.Get("/users").AssertRedirect("/login")

	guest.GetJSON("/api/barcodes/lookup?code=123").AssertStatus(http.StatusUnauthorized)
	guest.PostJSON("/api/inbound/1/scan", map[string]any{"code": "123"}).AssertStatus(http.StatusUnauthorized)
	guest.Get("/api/version").AssertOK()
}

func TestLoginRateLimitInactiveUserAndLogoutFlow(t *testing.T) {
	guest := tests.NewGuest(t)
	user := guest.Create(factories.User, func(u *models.User) {
		u.Email = "staff@wms.test"
		u.Role = models.RolePicker
	})
	inactive := guest.Create(factories.User, func(u *models.User) {
		u.Email = "inactive@wms.test"
		u.Role = models.RolePicker
		u.IsActive = false
	})

	// Inactive account cannot log in.
	guest.From("/login").
		Post("/login", url.Values{"email": {inactive.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()

	// Successful login & logout.
	guest.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	guest.Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	guest.Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()

	guest.Get("/dashboard").AssertRedirect("/login")

	// Rate limit kicks in after 5 failed attempts.
	client2 := tests.NewGuest(t)
	for range 5 {
		client2.From("/login").
			Post("/login", url.Values{"email": {"brute@wms.test"}, "password": {"wrong"}}).
			AssertRedirectBackWithErrors("email")
	}
	client2.From("/login").
		Post("/login", url.Values{"email": {"brute@wms.test"}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email")
}

func TestRBACPermissionsAcrossWarehouseRoles(t *testing.T) {
	guest := tests.NewGuest(t)

	inboundUser := guest.Create(factories.User, func(u *models.User) { u.Role = models.RoleInbound })
	pickerUser := guest.Create(factories.User, func(u *models.User) { u.Role = models.RolePicker })
	packerUser := guest.Create(factories.User, func(u *models.User) { u.Role = models.RolePacker })
	shippingUser := guest.Create(factories.User, func(u *models.User) { u.Role = models.RoleShipping })

	// Catalog + Inventory read is allowed for everyone logged in, write is restricted.
	guest.ActingAs(&pickerUser).Get("/products").AssertOK()
	guest.ActingAs(&pickerUser).Get("/products/create").AssertStatus(http.StatusForbidden)
	guest.ActingAs(&inboundUser).Get("/products/create").AssertOK()

	// Users admin screen is admin-only.
	for _, u := range []*models.User{&inboundUser, &pickerUser, &packerUser, &shippingUser} {
		guest.ActingAs(u).Get("/users").AssertStatus(http.StatusForbidden)
	}

	// Inbound screens: inbound allowed, others forbidden.
	guest.ActingAs(&inboundUser).Get("/inbound").AssertOK()
	guest.ActingAs(&inboundUser).Get("/suppliers").AssertOK()
	guest.ActingAs(&pickerUser).Get("/inbound").AssertStatus(http.StatusForbidden)
	guest.ActingAs(&shippingUser).PostJSON("/api/inbound/1/scan", map[string]any{"code": "X"}).AssertStatus(http.StatusForbidden)

	// Outbound picking vs packing boundaries.
	guest.ActingAs(&pickerUser).Get("/outbound").AssertOK()
	guest.ActingAs(&packerUser).Get("/outbound").AssertOK()
	guest.ActingAs(&inboundUser).Get("/outbound").AssertStatus(http.StatusForbidden)
	guest.ActingAs(&shippingUser).Get("/outbound").AssertStatus(http.StatusForbidden)

	// Packer cannot start/complete picking or hit scan-pick; Picker cannot complete packing or hit scan-pack.
	guest.ActingAs(&packerUser).Post("/outbound/1/start-picking", nil).AssertStatus(http.StatusForbidden)
	guest.ActingAs(&packerUser).PostJSON("/api/outbound/1/scan-pick", map[string]any{"code": "X"}).AssertStatus(http.StatusForbidden)
	guest.ActingAs(&pickerUser).Post("/outbound/1/complete-packing", nil).AssertStatus(http.StatusForbidden)
	guest.ActingAs(&pickerUser).PostJSON("/api/outbound/1/scan-pack", map[string]any{"code": "X"}).AssertStatus(http.StatusForbidden)

	// Shipping role cannot adjust inventory directly, shipping routes allowed only for shipping/admin.
	guest.ActingAs(&shippingUser).Get("/shipping").AssertOK()
	guest.ActingAs(&shippingUser).Get("/couriers").AssertOK()
	guest.ActingAs(&shippingUser).Post("/inventory/adjust", nil).AssertStatus(http.StatusForbidden)
	guest.ActingAs(&pickerUser).Get("/shipping").AssertStatus(http.StatusForbidden)
}

func TestAdminUsersCRUDAndAuditTrailPerformedBy(t *testing.T) {
	adminClient := tests.New(t)

	// Admin manages staff users.
	adminClient.Get("/users").AssertOK().AssertInertia("Users/Index")
	adminClient.Get("/users/create").AssertOK().AssertInertia("Users/Form")

	adminClient.Post("/users", url.Values{
		"name":      {"Budi Inbound"},
		"email":     {"BUDI.INB@WMS.TEST"},
		"role":      {models.RoleInbound},
		"password":  {"secret123"},
		"is_active": {"true"},
	}).AssertRedirect("/users")

	adminClient.AssertDatabaseHas("users", db.Values{
		"email":     "budi.inb@wms.test",
		"role":      models.RoleInbound,
		"is_active": true,
	})

	budi := adminClient.Get("/users?search=budi.inb@wms.test").Prop[[]models.User]("users.data")[0]
	adminClient.Post(fmt.Sprintf("/users/%d/toggle-active", budi.ID), nil).AssertRedirect("/users")
	adminClient.AssertDatabaseHas("users", db.Values{"id": budi.ID, "is_active": false})

	// Reactivate budi & test audit performed_by stamping across Inventory, Inbound, Outbound, Shipping.
	adminClient.Post(fmt.Sprintf("/users/%d/toggle-active", budi.ID), nil).AssertRedirect("/users")

	budiClient := adminClient.ActingAs(&budi)
	picker := adminClient.Create(factories.User, func(u *models.User) { u.Role = models.RolePicker })
	pickerClient := adminClient.ActingAs(&picker)
	shipper := adminClient.Create(factories.User, func(u *models.User) { u.Role = models.RoleShipping })
	shipperClient := adminClient.ActingAs(&shipper)

	loc := adminClient.Create(factories.Location, func(l *inventory.Location) { l.Code = "AUD-A1"; l.IsActive = true })
	prod := adminClient.Create(factories.Product, func(p *catalog.Product) { p.Name = "Audit Item"; p.SKU = "AUD-1" })
	sup := adminClient.Create(factories.Supplier, func(s *inbound.Supplier) { s.Code = "SUP-AUD" })
	cur := adminClient.Create(factories.Courier, func(c *shipping.Courier) { c.Code = "KUR-AUD"; c.IsActive = true })

	// 1. Budi (inbound) creates & completes GRN -> stamped with budi.ID.
	budiClient.Post("/inbound", url.Values{
		"supplier_id": {fmt.Sprintf("%d", sup.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
	})
	rec := budiClient.Get("/inbound").Prop[[]inbound.InboundReceipt]("receipts.data")[0]
	budiClient.Post(fmt.Sprintf("/inbound/%d/items", rec.ID), url.Values{
		"product_id":   {fmt.Sprintf("%d", prod.ID)},
		"expected_qty": {"10"},
		"received_qty": {"10"},
	})
	budiClient.Post(fmt.Sprintf("/inbound/%d/complete", rec.ID), url.Values{"version": {"1"}})

	adminClient.AssertDatabaseHas("inbound_receipts", db.Values{"id": rec.ID, "performed_by": budi.ID})
	adminClient.AssertDatabaseHas("stock_movements", db.Values{
		"product_id":    prod.ID,
		"movement_type": inventory.MovementIn,
		"performed_by":  budi.ID,
	})

	// 2. Picker creates & reserves outbound order -> stamped with picker.ID.
	pickerClient.Post("/outbound", url.Values{"customer_name": {"Audit Cust"}})
	ord := pickerClient.Get("/outbound").Prop[[]outbound.OutboundOrder]("orders.data")[0]
	pickerClient.Post(fmt.Sprintf("/outbound/%d/items", ord.ID), url.Values{
		"product_id":  {fmt.Sprintf("%d", prod.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
		"ordered_qty": {"3"},
	})
	pickerClient.Post(fmt.Sprintf("/outbound/%d/reserve", ord.ID), url.Values{"version": {"1"}})
	adminClient.AssertDatabaseHas("outbound_orders", db.Values{"id": ord.ID, "performed_by": picker.ID})
	adminClient.AssertDatabaseHas("stock_movements", db.Values{
		"product_id":    prod.ID,
		"movement_type": inventory.MovementReserve,
		"performed_by":  picker.ID,
	})

	// Promote order to READY_TO_SHIP and let shipper create & dispatch shipment -> stamped with shipper.ID.
	if _, err := db.Table("outbound_orders").WhereEq("id", ord.ID).Update(adminClient.Context(), db.Values{"status": outbound.StatusReadyToShip}); err != nil {
		t.Fatalf("set READY_TO_SHIP: %v", err)
	}
	shipperClient.Post("/shipping", url.Values{
		"outbound_order_id": {fmt.Sprintf("%d", ord.ID)},
		"courier_id":        {fmt.Sprintf("%d", cur.ID)},
		"weight_grams":      {"500"},
		"colli_count":       {"1"},
	})
	sh := shipperClient.Get("/shipping").Prop[[]shipping.Shipment]("shipments.data")[0]
	shipperClient.Post(fmt.Sprintf("/shipping/%d/dispatch", sh.ID), url.Values{
		"version":        {"1"},
		"handed_over_to": {"Supir Shipper"},
	})
	adminClient.AssertDatabaseHas("shipments", db.Values{"id": sh.ID, "performed_by": shipper.ID})
	adminClient.AssertDatabaseHas("stock_movements", db.Values{
		"product_id":    prod.ID,
		"movement_type": inventory.MovementOut,
		"performed_by":  shipper.ID,
	})
}
