package dashboard

import "time"

type Overview struct {
	KPIs            KPIs               `json:"kpis"`
	ZoneStats       []ZoneStat         `json:"zoneStats"`
	DailyActivity   []DailyActivity    `json:"dailyActivity"`
	StockTiers      []StockTier        `json:"stockTiers"`
	UpcomingGRNs    []UpcomingReceipt  `json:"upcomingGrns"`
	RackTraffic     []RackDistribution `json:"rackTraffic"`
	RecentMovements []RecentActivity   `json:"recentMovements"`
	RecentProducts  []RecentProduct    `json:"recentProducts"`
}

type KPIs struct {
	TotalProducts      int64 `json:"total_products"`
	AvailableUnits     int64 `json:"available_units"`
	LowStockProducts   int64 `json:"low_stock_products"`
	OutOfStockProducts int64 `json:"out_of_stock_products"`
	ActiveLocations    int64 `json:"active_locations"`
	ActiveSuppliers    int64 `json:"active_suppliers"`
	PendingReceipts    int64 `json:"pending_receipts"`
	TotalOnHand        int64 `json:"total_on_hand"`
	TotalReserved      int64 `json:"total_reserved"`
	Movements7Days     int64 `json:"movements_7_days"`
}

type ZoneStat struct {
	Zone       string  `json:"zone"`
	Locations  int64   `json:"locations"`
	TotalUnits int64   `json:"total_units"`
	Percentage float64 `json:"percentage"`
}

type DailyActivity struct {
	Date    string `json:"date"`
	Label   string `json:"label"`
	Inbound int64  `json:"inbound"`
	Other   int64  `json:"other"`
	Total   int64  `json:"total"`
}

type StockTier struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Count      int64  `json:"count"`
	TotalUnits int64  `json:"total_units"`
}

type UpcomingReceipt struct {
	ID            int64     `json:"id"`
	ReceiptNumber string    `json:"receipt_number"`
	Status        string    `json:"status"`
	SupplierName  string    `json:"supplier_name"`
	LocationCode  string    `json:"location_code"`
	ExpectedTotal int64     `json:"expected_total"`
	ReceivedTotal int64     `json:"received_total"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RackDistribution struct {
	LocationID int64  `json:"location_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Zone       string `json:"zone"`
	TotalUnits int64  `json:"total_units"`
	SkuCount   int64  `json:"sku_count"`
}

type RecentActivity struct {
	ID              int64     `json:"id"`
	MovementType    string    `json:"movement_type"`
	QtyDelta        int64     `json:"qty_delta"`
	BalanceAfter    int64     `json:"balance_after"`
	ProductName     string    `json:"product_name"`
	SKU             string    `json:"sku"`
	LocationCode    string    `json:"location_code"`
	PerformedByName string    `json:"performed_by_name"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"created_at"`
}

type RecentProduct struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	SKU            string `json:"sku"`
	Price          int64  `json:"price"`
	Stock          int64  `json:"stock"`
	PrimaryBarcode string `json:"primary_barcode"`
}
