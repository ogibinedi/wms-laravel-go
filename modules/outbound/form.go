package outbound

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type CreateOrderForm struct {
	OrderNumber     string `json:"order_number" transform:"uppercase"`
	CustomerName    string `json:"customer_name"`
	CustomerPhone   string `json:"customer_phone"`
	ShippingAddress string `json:"shipping_address"`
	Note            string `json:"note"`
}

func (f *CreateOrderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrderNumber, rule.Max(64), rule.When(f.OrderNumber != "", rule.Regex(`(?i)^[A-Z0-9-]+$`), rule.Unique("outbound_orders", "order_number"))),
		rule.Field(&f.CustomerName, rule.Required, rule.Max(160)),
		rule.Field(&f.CustomerPhone, rule.Max(32)),
		rule.Field(&f.ShippingAddress, rule.Max(500)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *CreateOrderForm) input() CreateOrderInput {
	return CreateOrderInput{
		OrderNumber:     f.OrderNumber,
		CustomerName:    f.CustomerName,
		CustomerPhone:   f.CustomerPhone,
		ShippingAddress: f.ShippingAddress,
		Note:            f.Note,
	}
}

type SaveItemForm struct {
	ProductID  int64 `json:"product_id"`
	LocationID int64 `json:"location_id"`
	OrderedQty int64 `json:"ordered_qty"`
}

func (f *SaveItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.LocationID, rule.Required, rule.Min(1)),
		rule.Field(&f.OrderedQty, rule.Required, rule.Min(1)),
	)
}

func (f *SaveItemForm) input() SaveItemInput {
	return SaveItemInput{
		ProductID:  f.ProductID,
		LocationID: f.LocationID,
		OrderedQty: f.OrderedQty,
	}
}

type ScanBarcodeForm struct {
	Code       string `json:"code" transform:"uppercase"`
	Multiplier int64  `json:"multiplier"`
	ScanID     string `json:"scan_id"`
}

func (f *ScanBarcodeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(128)),
		rule.Field(&f.Multiplier, rule.When(f.Multiplier != 0, rule.Min(1))),
		rule.Field(&f.ScanID, rule.Max(64)),
	)
}

func (f *ScanBarcodeForm) input() ScanInput {
	return ScanInput{
		Code:       f.Code,
		Multiplier: f.Multiplier,
		ScanID:     f.ScanID,
	}
}

type VersionForm struct {
	Version int64 `json:"version"`
}
