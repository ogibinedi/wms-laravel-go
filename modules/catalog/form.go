package catalog

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// ProductForm is shared by Store and Update; ignoreID is set on update so the
// product's own SKU doesn't fail the unique check.
type ProductForm struct {
	Name        string `json:"name"`
	SKU         string `json:"sku" transform:"uppercase"`
	Price       int64  `json:"price"`
	Stock       int64  `json:"stock"`
	Description string `json:"description"`

	ignoreID int64
}

func (f *ProductForm) Rules() validation.Rules {
	unique := rule.Unique("products", "sku")
	if f.ignoreID != 0 {
		unique = unique.Ignore(f.ignoreID)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(64), rule.Regex(`(?i)^[A-Z0-9-]+$`), unique),
		rule.Field(&f.Price, rule.Min(0)),
		rule.Field(&f.Stock, rule.Min(0)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func (f *ProductForm) input() ProductInput {
	return ProductInput{
		Name:        f.Name,
		SKU:         f.SKU,
		Price:       f.Price,
		Stock:       f.Stock,
		Description: f.Description,
	}
}

type BarcodeForm struct {
	Code      string `json:"code" transform:"uppercase"`
	Label     string `json:"label"`
	PackQty   int    `json:"pack_qty"`
	IsPrimary bool   `json:"is_primary"`
}

func (f *BarcodeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(128), rule.Regex(`(?i)^[A-Z0-9._-]+$`), rule.Unique("product_barcodes", "code")),
		rule.Field(&f.Label, rule.Max(64)),
		rule.Field(&f.PackQty, rule.Min(1)),
	)
}

func (f *BarcodeForm) input() BarcodeInput {
	return BarcodeInput{
		Code:      f.Code,
		Label:     f.Label,
		PackQty:   f.PackQty,
		IsPrimary: f.IsPrimary,
	}
}

type ProductImageForm struct {
	Image *web.Upload `json:"image"`
}

func (f *ProductImageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Image, rule.Max(3072)),
	)
}
