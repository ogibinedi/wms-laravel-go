package outbound

import (
	"context"
	"time"
)

const (
	StatusDraft       = "DRAFT"
	StatusReserved    = "RESERVED"
	StatusPicking     = "PICKING"
	StatusPacking     = "PACKING"
	StatusReadyToShip = "READY_TO_SHIP"
	StatusShipped     = "SHIPPED"
	StatusCancelled   = "CANCELLED"

	PhasePick = "PICK"
	PhasePack = "PACK"
)

var AllStatuses = []string{
	StatusDraft,
	StatusReserved,
	StatusPicking,
	StatusPacking,
	StatusReadyToShip,
	StatusShipped,
	StatusCancelled,
}

// ProductRef and LocationRef are read-only projections of tables owned by
// catalog and inventory so modules/outbound stays free of circular imports.
type ProductRef struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	SKU       string     `json:"sku"`
	Stock     int64      `json:"stock"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func (ProductRef) TableName() string { return "products" }

type LocationRef struct {
	ID        int64      `json:"id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Zone      string     `json:"zone"`
	IsActive  bool       `json:"is_active"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func (LocationRef) TableName() string { return "locations" }

type AvailableBalance struct {
	ProductID    int64  `json:"product_id"`
	ProductName  string `json:"product_name"`
	SKU          string `json:"sku"`
	LocationID   int64  `json:"location_id"`
	LocationCode string `json:"location_code"`
	LocationName string `json:"location_name"`
	OnHand       int64  `json:"on_hand"`
	Reserved     int64  `json:"reserved"`
	Available    int64  `json:"available"`
}

type OutboundOrder struct {
	ID              int64      `json:"id"`
	OrderNumber     string     `json:"order_number"`
	CustomerName    string     `json:"customer_name"`
	CustomerPhone   *string    `json:"customer_phone"`
	ShippingAddress *string    `json:"shipping_address"`
	Status          string     `json:"status" db:",default"`
	Version         int64      `json:"version" db:",default"`
	Note            *string    `json:"note"`
	PerformedBy     *int64     `json:"performed_by"`
	ReservedAt      *time.Time `json:"reserved_at"`
	PickedAt        *time.Time `json:"picked_at"`
	PackedAt        *time.Time `json:"packed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Items []OutboundItem `json:"items,omitzero" model:"has_many"`
}

type OutboundItem struct {
	ID              int64     `json:"id"`
	OutboundOrderID int64     `json:"outbound_order_id"`
	ProductID       int64     `json:"product_id"`
	LocationID      int64     `json:"location_id"`
	OrderedQty      int64     `json:"ordered_qty" db:",default"`
	PickedQty       int64     `json:"picked_qty" db:",default"`
	PackedQty       int64     `json:"packed_qty" db:",default"`
	LastScannedCode *string   `json:"last_scanned_code"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Product  *ProductRef  `json:"product,omitzero" model:"belongs_to"`
	Location *LocationRef `json:"location,omitzero" model:"belongs_to"`
}

type OutboundScan struct {
	ID              int64     `json:"id"`
	OutboundOrderID int64     `json:"outbound_order_id"`
	Phase           string    `json:"phase"`
	ScanID          string    `json:"scan_id"`
	BarcodeCode     string    `json:"barcode_code"`
	ProductID       int64     `json:"product_id"`
	LocationID      *int64    `json:"location_id"`
	PackQty         int64     `json:"pack_qty" db:",default"`
	QtyAdded        int64     `json:"qty_added" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Product  *ProductRef  `json:"product,omitzero" model:"belongs_to"`
	Location *LocationRef `json:"location,omitzero" model:"belongs_to"`
}

// Port interfaces wired in services/services.go to catalog & inventory.
type BarcodeMatch struct {
	Code        string `json:"code"`
	Label       string `json:"label"`
	PackQty     int    `json:"pack_qty"`
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	ProductSKU  string `json:"product_sku"`
}

type BarcodeLookup interface {
	LookupBarcode(ctx context.Context, code string) (BarcodeMatch, error)
}

type StockReserveInput struct {
	ProductID      int64
	LocationID     int64
	Qty            int64
	ReferenceType  string
	ReferenceID    int64
	IdempotencyKey string
	Note           string
}

type StockAllocator interface {
	Reserve(ctx context.Context, in StockReserveInput) error
	Release(ctx context.Context, in StockReserveInput) error
}
