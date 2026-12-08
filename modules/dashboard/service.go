package dashboard

import (
	"context"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/modules/shared"
)

const overviewCacheTTL = 60 * time.Second

type Service struct {
	cache shared.Cache
	ttl   time.Duration
}

func NewService(c ...shared.Cache) *Service {
	var store shared.Cache = shared.NoopCache{}
	if len(c) > 0 && c[0] != nil {
		store = c[0]
	}
	return &Service{
		cache: store,
		ttl:   overviewCacheTTL,
	}
}

type rawDailyRow struct {
	DateKey string
	Inbound int64
	Other   int64
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	return shared.RememberJSON(ctx, s.cache, shared.CacheKeyDashboardOverview, s.ttl, s.loadOverview)
}

func (s *Service) loadOverview(ctx context.Context) (Overview, error) {
	kpis, err := loadKPIs(ctx)
	if err != nil {
		return Overview{}, err
	}

	zones, err := loadZoneStats(ctx)
	if err != nil {
		return Overview{}, err
	}

	daily, movements7Days, err := loadDailyActivity(ctx)
	if err != nil {
		return Overview{}, err
	}
	kpis.Movements7Days = movements7Days

	tiers, err := loadStockTiers(ctx)
	if err != nil {
		return Overview{}, err
	}

	upcoming, err := loadUpcomingReceipts(ctx)
	if err != nil {
		return Overview{}, err
	}

	racks, err := loadRackTraffic(ctx)
	if err != nil {
		return Overview{}, err
	}

	recentMovements, err := loadRecentMovements(ctx)
	if err != nil {
		return Overview{}, err
	}

	recentProducts, err := loadRecentProducts(ctx)
	if err != nil {
		return Overview{}, err
	}

	return Overview{
		KPIs:            kpis,
		ZoneStats:       zones,
		DailyActivity:   daily,
		StockTiers:      tiers,
		UpcomingGRNs:    upcoming,
		RackTraffic:     racks,
		RecentMovements: recentMovements,
		RecentProducts:  recentProducts,
	}, nil
}

func loadKPIs(ctx context.Context) (KPIs, error) {
	return db.SelectOne[KPIs](ctx, `
		SELECT
			(SELECT COUNT(*) FROM products WHERE deleted_at IS NULL) AS total_products,
			COALESCE((
				SELECT SUM(b.on_hand - b.reserved)
				FROM inventory_balances b
				INNER JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
				INNER JOIN locations l ON l.id = b.location_id AND l.deleted_at IS NULL
			), 0) AS available_units,
			(SELECT COUNT(*) FROM products WHERE deleted_at IS NULL AND stock > 0 AND stock < 10) AS low_stock_products,
			(SELECT COUNT(*) FROM products WHERE deleted_at IS NULL AND stock = 0) AS out_of_stock_products,
			(SELECT COUNT(*) FROM locations WHERE deleted_at IS NULL AND is_active = 1) AS active_locations,
			(SELECT COUNT(*) FROM suppliers WHERE deleted_at IS NULL) AS active_suppliers,
			(SELECT COUNT(*) FROM inbound_receipts WHERE status IN ('draft', 'receiving')) AS pending_receipts,
			COALESCE((
				SELECT SUM(b.on_hand)
				FROM inventory_balances b
				INNER JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
				INNER JOIN locations l ON l.id = b.location_id AND l.deleted_at IS NULL
			), 0) AS total_on_hand,
			COALESCE((
				SELECT SUM(b.reserved)
				FROM inventory_balances b
				INNER JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
				INNER JOIN locations l ON l.id = b.location_id AND l.deleted_at IS NULL
			), 0) AS total_reserved
	`)
}

func loadZoneStats(ctx context.Context) ([]ZoneStat, error) {
	rows, err := db.Select[ZoneStat](ctx, `
		SELECT
			COALESCE(NULLIF(TRIM(l.zone), ''), 'Umum') AS zone,
			COUNT(DISTINCT l.id) AS locations,
			COALESCE(SUM(CASE WHEN p.id IS NOT NULL THEN b.on_hand ELSE 0 END), 0) AS total_units
		FROM locations l
		LEFT JOIN inventory_balances b ON b.location_id = l.id
		LEFT JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
		WHERE l.deleted_at IS NULL
		GROUP BY COALESCE(NULLIF(TRIM(l.zone), ''), 'Umum')
		ORDER BY total_units DESC, zone ASC
	`)
	if err != nil {
		return nil, err
	}

	var grandTotal int64
	for _, r := range rows {
		grandTotal += r.TotalUnits
	}

	for i := range rows {
		if grandTotal > 0 {
			rows[i].Percentage = math.Round((float64(rows[i].TotalUnits)/float64(grandTotal))*1000) / 10
		}
	}

	return rows, nil
}

var shortDayNames = []string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}

func loadDailyActivity(ctx context.Context) ([]DailyActivity, int64, error) {
	now := date.Now(ctx)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -6)

	rows, err := db.Select[rawDailyRow](ctx, `
		SELECT
			DATE_FORMAT(created_at, '%Y-%m-%d') AS date_key,
			COALESCE(SUM(CASE WHEN qty_delta > 0 THEN qty_delta ELSE 0 END), 0) AS inbound,
			COALESCE(SUM(CASE WHEN qty_delta < 0 THEN ABS(qty_delta) ELSE 0 END), 0) AS other
		FROM stock_movements
		WHERE created_at >= ?
		GROUP BY DATE_FORMAT(created_at, '%Y-%m-%d')
		ORDER BY date_key ASC
	`, start)
	if err != nil {
		return nil, 0, err
	}

	byDate := make(map[string]rawDailyRow, len(rows))
	for _, r := range rows {
		byDate[r.DateKey] = r
	}

	series := make([]DailyActivity, 0, 7)
	var totalMovements int64
	for offset := range 7 {
		day := start.AddDate(0, 0, offset)
		key := day.Format("2006-01-02")
		item := byDate[key]
		dayTotal := item.Inbound + item.Other
		totalMovements += dayTotal
		series = append(series, DailyActivity{
			Date:    key,
			Label:   shortDayNames[int(day.Weekday())],
			Inbound: item.Inbound,
			Other:   item.Other,
			Total:   dayTotal,
		})
	}

	return series, totalMovements, nil
}

func loadStockTiers(ctx context.Context) ([]StockTier, error) {
	type tierSummary struct {
		HighCount int64
		HighUnits int64
		LowCount  int64
		LowUnits  int64
		ZeroCount int64
	}

	s, err := db.SelectOne[tierSummary](ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN stock >= 10 THEN 1 ELSE 0 END), 0) AS high_count,
			COALESCE(SUM(CASE WHEN stock >= 10 THEN stock ELSE 0 END), 0) AS high_units,
			COALESCE(SUM(CASE WHEN stock > 0 AND stock < 10 THEN 1 ELSE 0 END), 0) AS low_count,
			COALESCE(SUM(CASE WHEN stock > 0 AND stock < 10 THEN stock ELSE 0 END), 0) AS low_units,
			COALESCE(SUM(CASE WHEN stock = 0 THEN 1 ELSE 0 END), 0) AS zero_count
		FROM products
		WHERE deleted_at IS NULL
	`)
	if err != nil {
		return nil, err
	}

	return []StockTier{
		{Key: "high", Label: "Stok Aman (>= 10)", Count: s.HighCount, TotalUnits: s.HighUnits},
		{Key: "low", Label: "Stok Menipis (1-9)", Count: s.LowCount, TotalUnits: s.LowUnits},
		{Key: "zero", Label: "Stok Habis (0)", Count: s.ZeroCount, TotalUnits: 0},
	}, nil
}

func loadUpcomingReceipts(ctx context.Context) ([]UpcomingReceipt, error) {
	return db.Select[UpcomingReceipt](ctx, `
		SELECT
			r.id,
			r.receipt_number,
			r.status,
			COALESCE(s.name, '-') AS supplier_name,
			COALESCE(l.code, '-') AS location_code,
			COALESCE(SUM(ii.expected_qty), 0) AS expected_total,
			COALESCE(SUM(ii.received_qty), 0) AS received_total,
			r.updated_at
		FROM inbound_receipts r
		LEFT JOIN suppliers s ON s.id = r.supplier_id
		LEFT JOIN locations l ON l.id = r.location_id
		LEFT JOIN inbound_items ii ON ii.inbound_receipt_id = r.id
		GROUP BY r.id, r.receipt_number, r.status, s.name, l.code, r.updated_at
		ORDER BY FIELD(r.status, 'receiving', 'draft', 'completed', 'cancelled'), r.updated_at DESC
		LIMIT 5
	`)
}

func loadRackTraffic(ctx context.Context) ([]RackDistribution, error) {
	return db.Select[RackDistribution](ctx, `
		SELECT
			l.id AS location_id,
			l.code,
			l.name,
			COALESCE(NULLIF(TRIM(l.zone), ''), 'Umum') AS zone,
			COALESCE(SUM(CASE WHEN p.id IS NOT NULL THEN b.on_hand ELSE 0 END), 0) AS total_units,
			COUNT(DISTINCT CASE WHEN p.id IS NOT NULL AND b.on_hand > 0 THEN b.product_id ELSE NULL END) AS sku_count
		FROM locations l
		LEFT JOIN inventory_balances b ON b.location_id = l.id
		LEFT JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
		WHERE l.deleted_at IS NULL AND l.is_active = 1
		GROUP BY l.id, l.code, l.name, l.zone
		ORDER BY total_units DESC, l.id ASC
		LIMIT 6
	`)
}

func loadRecentMovements(ctx context.Context) ([]RecentActivity, error) {
	return db.Select[RecentActivity](ctx, `
		SELECT
			m.id,
			m.movement_type,
			m.qty_delta,
			m.balance_after,
			COALESCE(p.name, 'Produk Terhapus') AS product_name,
			COALESCE(p.sku, '-') AS sku,
			COALESCE(l.code, '-') AS location_code,
			COALESCE(u.name, 'Sistem') AS performed_by_name,
			COALESCE(m.note, '') AS note,
			m.created_at
		FROM stock_movements m
		LEFT JOIN products p ON p.id = m.product_id
		LEFT JOIN locations l ON l.id = m.location_id
		LEFT JOIN users u ON u.id = m.performed_by
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT 6
	`)
}

func loadRecentProducts(ctx context.Context) ([]RecentProduct, error) {
	return db.Select[RecentProduct](ctx, `
		SELECT
			p.id,
			p.name,
			p.sku,
			p.price,
			p.stock,
			COALESCE((
				SELECT pb.code
				FROM product_barcodes pb
				WHERE pb.product_id = p.id
				ORDER BY pb.is_primary DESC, pb.id ASC
				LIMIT 1
			), '') AS primary_barcode
		FROM products p
		WHERE p.deleted_at IS NULL
		ORDER BY p.id DESC
		LIMIT 6
	`)
}
