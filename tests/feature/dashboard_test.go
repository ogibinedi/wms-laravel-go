package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/modules/catalog"
	"app/modules/dashboard"
	"app/modules/inbound"
	"app/modules/inventory"
	"app/tests"
)

func TestDashboardRendersEmptyState(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("overview.kpis.total_products", 0).
		AssertProp("overview.kpis.available_units", 0).
		AssertProp("overview.kpis.pending_receipts", 0)

	overview := res.Prop[dashboard.Overview]("overview")
	if len(overview.DailyActivity) != 7 {
		t.Fatalf("expected 7 daily activity points, got %d", len(overview.DailyActivity))
	}
	if len(overview.StockTiers) != 3 {
		t.Fatalf("expected 3 stock tiers, got %d", len(overview.StockTiers))
	}
}

func TestDashboardAggregatesKPIsZonesAndActivity(t *testing.T) {
	client := tests.New(t)

	sup := client.Create(factories.Supplier, func(s *inbound.Supplier) {
		s.Code = "SUP-DASH"
		s.Name = "PT Maju Jaya"
	})
	loc := client.Create(factories.Location, func(l *inventory.Location) {
		l.Code = "A-01-01"
		l.Name = "Rak Utama"
		l.Zone = inventory.ZoneStorage
		l.IsActive = true
	})
	prodWithStock := client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Karton Pack 10"
		p.SKU = "KRT-010"
		p.Stock = 0
	})
	client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Lakban Bening"
		p.SKU = "LKB-001"
		p.Stock = 0
	})

	// Stock Opname +25 unit ke rak A-01-01 via handler inventory.
	client.Post("/inventory/adjust", url.Values{
		"product_id":      {fmt.Sprintf("%d", prodWithStock.ID)},
		"location_id":     {fmt.Sprintf("%d", loc.ID)},
		"new_on_hand":     {"25"},
		"idempotency_key": {"DASH-OPNAME-1"},
		"note":            {"Stok awal dashboard"},
	}).AssertRedirect("/inventory")

	// Buat 1 GRN status draft.
	client.Post("/inbound", url.Values{
		"supplier_id": {fmt.Sprintf("%d", sup.ID)},
		"location_id": {fmt.Sprintf("%d", loc.ID)},
		"note":        {"PO Bulanan"},
	})

	res := client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard")

	overview := res.Prop[dashboard.Overview]("overview")
	if overview.KPIs.TotalProducts != 2 {
		t.Fatalf("expected 2 products, got %d", overview.KPIs.TotalProducts)
	}
	if overview.KPIs.AvailableUnits != 25 || overview.KPIs.TotalOnHand != 25 {
		t.Fatalf("expected 25 available/on-hand units, got avail=%d on_hand=%d", overview.KPIs.AvailableUnits, overview.KPIs.TotalOnHand)
	}
	if overview.KPIs.OutOfStockProducts != 1 {
		t.Fatalf("expected 1 out-of-stock product, got %d", overview.KPIs.OutOfStockProducts)
	}
	if overview.KPIs.ActiveLocations != 1 || overview.KPIs.ActiveSuppliers != 1 || overview.KPIs.PendingReceipts != 1 {
		t.Fatalf("unexpected counts: loc=%d sup=%d grn=%d", overview.KPIs.ActiveLocations, overview.KPIs.ActiveSuppliers, overview.KPIs.PendingReceipts)
	}
	if len(overview.ZoneStats) != 1 || overview.ZoneStats[0].TotalUnits != 25 {
		t.Fatalf("unexpected zoneStats: %+v", overview.ZoneStats)
	}
	if len(overview.RecentMovements) != 1 || overview.RecentMovements[0].QtyDelta != 25 {
		t.Fatalf("unexpected recentMovements: %+v", overview.RecentMovements)
	}
	if len(overview.RecentProducts) != 2 || len(overview.UpcomingGRNs) != 1 {
		t.Fatalf("expected 2 products and 1 upcoming GRN, got %d and %d", len(overview.RecentProducts), len(overview.UpcomingGRNs))
	}
}
