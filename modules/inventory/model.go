package inventory

import "time"

const (
	ZoneReceiving = "RECEIVING"
	ZoneStorage   = "STORAGE"
	ZonePacking   = "PACKING"
	ZoneShipping  = "SHIPPING"
)

var ValidZones = []string{ZoneReceiving, ZoneStorage, ZonePacking, ZoneShipping}

const (
	MovementIn          = "IN"
	MovementOut         = "OUT"
	MovementReserve     = "RESERVE"
	MovementRelease     = "RELEASE"
	MovementAdjustment  = "ADJUSTMENT"
	MovementTransferOut = "TRANSFER_OUT"
	MovementTransferIn  = "TRANSFER_IN"
)

var ValidMovementTypes = []string{
	MovementIn,
	MovementOut,
	MovementReserve,
	MovementRelease,
	MovementAdjustment,
	MovementTransferOut,
	MovementTransferIn,
}

// ProductRef is a read-only view of the catalog products table owned by
// modules/catalog, keeping module boundaries decoupled without circular imports.
type ProductRef struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	SKU       string     `json:"sku"`
	Stock     int64      `json:"stock"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func (ProductRef) TableName() string { return "products" }

type Location struct {
	ID        int64      `json:"id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Zone      string     `json:"zone" db:",default"`
	IsActive  bool       `json:"is_active" db:",default"`
	DeletedAt *time.Time `json:"deleted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Balance struct {
	ID         int64     `json:"id"`
	ProductID  int64     `json:"product_id"`
	LocationID int64     `json:"location_id"`
	OnHand     int64     `json:"on_hand" db:",default"`
	Reserved   int64     `json:"reserved" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Product  *ProductRef `json:"product,omitzero" model:"belongs_to"`
	Location *Location   `json:"location,omitzero" model:"belongs_to"`
}

func (Balance) TableName() string { return "inventory_balances" }

func (b Balance) Available() int64 {
	return b.OnHand - b.Reserved
}

type Movement struct {
	ID             int64     `json:"id"`
	ProductID      int64     `json:"product_id"`
	LocationID     int64     `json:"location_id"`
	MovementType   string    `json:"movement_type"`
	QtyDelta       int64     `json:"qty_delta"`
	BalanceAfter   int64     `json:"balance_after"`
	ReservedAfter  int64     `json:"reserved_after"`
	ReferenceType  *string   `json:"reference_type"`
	ReferenceID    *int64    `json:"reference_id"`
	IdempotencyKey *string   `json:"idempotency_key"`
	PerformedBy    *int64    `json:"performed_by"`
	Note           *string   `json:"note"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Product   *ProductRef `json:"product,omitzero" model:"belongs_to"`
	Location  *Location   `json:"location,omitzero" model:"belongs_to"`
	Performer *UserRef    `json:"performer,omitzero" model:"belongs_to,foreign_key=performed_by"`
}

func (Movement) TableName() string { return "stock_movements" }

type UserRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func (UserRef) TableName() string { return "users" }

type Summary struct {
	TotalOnHand    int64 `json:"total_on_hand"`
	TotalReserved  int64 `json:"total_reserved"`
	TotalAvailable int64 `json:"total_available"`
	LowStockCount  int   `json:"low_stock_count"`
	LocationCount  int   `json:"location_count"`
}
