package catalog

import "time"

type Product struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	SKU         string     `json:"sku"`
	Price       int64      `json:"price"`
	Stock       int64      `json:"stock" db:",default"`
	Description *string    `json:"description"`
	ImagePath   *string    `json:"image_path"`
	DeletedAt   *time.Time `json:"deleted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Barcodes []Barcode `json:"barcodes,omitzero" model:"has_many"`
}

type Barcode struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	Code      string    `json:"code"`
	Label     string    `json:"label" db:",default"`
	PackQty   int       `json:"pack_qty" db:",default"`
	IsPrimary bool      `json:"is_primary" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

func (Barcode) TableName() string { return "product_barcodes" }
