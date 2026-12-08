package shipping

import (
	"context"
	"time"
)

const (
	StatusPending    = "PENDING"
	StatusDispatched = "DISPATCHED"
	StatusDelivered  = "DELIVERED"
	StatusCancelled  = "CANCELLED"
)

var AllStatuses = []string{
	StatusPending,
	StatusDispatched,
	StatusDelivered,
	StatusCancelled,
}

type Courier struct {
	ID          int64      `json:"id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	ServiceType *string    `json:"service_type"`
	Phone       *string    `json:"phone"`
	IsActive    bool       `json:"is_active" db:",default"`
	DeletedAt   *time.Time `json:"deleted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ProductRef, LocationRef, OrderItemRef, and OrderRef are read-only projections
// so modules/shipping remains decoupled from catalog, inventory, and outbound.
type ProductRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	SKU  string `json:"sku"`
}

func (ProductRef) TableName() string { return "products" }

type LocationRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func (LocationRef) TableName() string { return "locations" }

type OrderItemRef struct {
	ID              int64 `json:"id"`
	OutboundOrderID int64 `json:"outbound_order_id"`
	ProductID       int64 `json:"product_id"`
	LocationID      int64 `json:"location_id"`
	OrderedQty      int64 `json:"ordered_qty"`
	PickedQty       int64 `json:"picked_qty"`
	PackedQty       int64 `json:"packed_qty"`

	Product  *ProductRef  `json:"product,omitzero" model:"belongs_to"`
	Location *LocationRef `json:"location,omitzero" model:"belongs_to"`
}

func (OrderItemRef) TableName() string { return "outbound_items" }

type OrderRef struct {
	ID              int64      `json:"id"`
	OrderNumber     string     `json:"order_number"`
	CustomerName    string     `json:"customer_name"`
	CustomerPhone   *string    `json:"customer_phone"`
	ShippingAddress *string    `json:"shipping_address"`
	Status          string     `json:"status"`
	PackedAt        *time.Time `json:"packed_at"`

	Items []OrderItemRef `json:"items,omitzero" model:"has_many,foreign_key=outbound_order_id"`
}

func (OrderRef) TableName() string { return "outbound_orders" }

type ReadyOrderRef struct {
	ID            int64  `json:"id"`
	OrderNumber   string `json:"order_number"`
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	ItemCount     int64  `json:"item_count"`
	TotalUnits    int64  `json:"total_units"`
}

type Shipment struct {
	ID              int64      `json:"id"`
	ShipmentNumber  string     `json:"shipment_number"`
	OutboundOrderID int64      `json:"outbound_order_id"`
	CourierID       int64      `json:"courier_id"`
	TrackingNumber  *string    `json:"tracking_number"`
	Status          string     `json:"status" db:",default"`
	Version         int64      `json:"version" db:",default"`
	WeightGrams     int64      `json:"weight_grams" db:",default"`
	ColliCount      int64      `json:"colli_count" db:",default"`
	HandedOverTo    *string    `json:"handed_over_to"`
	PodImagePath    *string    `json:"pod_image_path"`
	Note            *string    `json:"note"`
	PerformedBy     *int64     `json:"performed_by"`
	DispatchedAt    *time.Time `json:"dispatched_at"`
	DeliveredAt     *time.Time `json:"delivered_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Courier *Courier  `json:"courier,omitzero" model:"belongs_to"`
	Order   *OrderRef `json:"order,omitzero" model:"belongs_to,foreign_key=outbound_order_id"`
}

// Port interfaces wired in services/services.go to outbound & inventory.
type OrderItemInfo struct {
	ID         int64
	ProductID  int64
	LocationID int64
	OrderedQty int64
	PackedQty  int64
}

type OrderInfo struct {
	ID          int64
	OrderNumber string
	Status      string
	Items       []OrderItemInfo
}

type OrderPort interface {
	MarkShipped(ctx context.Context, orderID int64) (OrderInfo, error)
}

type FulfillStockInput struct {
	ProductID      int64
	LocationID     int64
	Qty            int64
	ReferenceType  string
	ReferenceID    int64
	IdempotencyKey string
	Note           string
}

type StockFulfiller interface {
	FulfillReserved(ctx context.Context, in FulfillStockInput) error
}
