package inbound

import (
	"context"
	"time"
)

const (
	StatusDraft     = "DRAFT"
	StatusCompleted = "COMPLETED"
	StatusCancelled = "CANCELLED"
)

var ValidStatuses = []string{StatusDraft, StatusCompleted, StatusCancelled}

// ProductRef and LocationRef are read-only projections of tables owned by
// catalog and inventory so modules/inbound stays free of circular imports.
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

type Supplier struct {
	ID        int64      `json:"id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Phone     *string    `json:"phone"`
	Email     *string    `json:"email"`
	Address   *string    `json:"address"`
	DeletedAt *time.Time `json:"deleted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type InboundReceipt struct {
	ID            int64      `json:"id"`
	ReceiptNumber string     `json:"receipt_number"`
	SupplierID    int64      `json:"supplier_id"`
	LocationID    int64      `json:"location_id"`
	Status        string     `json:"status" db:",default"`
	Version       int64      `json:"version" db:",default"`
	Note          *string    `json:"note"`
	PerformedBy   *int64     `json:"performed_by"`
	ReceivedAt    *time.Time `json:"received_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Supplier *Supplier     `json:"supplier,omitzero" model:"belongs_to"`
	Location *LocationRef  `json:"location,omitzero" model:"belongs_to"`
	Items    []InboundItem `json:"items,omitzero" model:"has_many"`
}

type InboundItem struct {
	ID               int64     `json:"id"`
	InboundReceiptID int64     `json:"inbound_receipt_id"`
	ProductID        int64     `json:"product_id"`
	ExpectedQty      int64     `json:"expected_qty" db:",default"`
	ReceivedQty      int64     `json:"received_qty" db:",default"`
	LastScannedCode  *string   `json:"last_scanned_code"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Product *ProductRef `json:"product,omitzero" model:"belongs_to"`
}

type InboundScan struct {
	ID               int64     `json:"id"`
	InboundReceiptID int64     `json:"inbound_receipt_id"`
	ScanID           string    `json:"scan_id"`
	BarcodeCode      string    `json:"barcode_code"`
	ProductID        int64     `json:"product_id"`
	PackQty          int64     `json:"pack_qty" db:",default"`
	QtyAdded         int64     `json:"qty_added" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Product *ProductRef `json:"product,omitzero" model:"belongs_to"`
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

type ReceiveStockInput struct {
	ProductID      int64
	LocationID     int64
	Qty            int64
	ReferenceType  string
	ReferenceID    int64
	IdempotencyKey string
	Note           string
}

type StockReceiver interface {
	Receive(ctx context.Context, in ReceiveStockInput) error
}
