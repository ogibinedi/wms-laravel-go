package inbound

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type SupplierForm struct {
	Code    string `json:"code" transform:"uppercase"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email" transform:"lowercase"`
	Address string `json:"address"`

	ignoreID int64
}

func (f *SupplierForm) Rules() validation.Rules {
	unique := rule.Unique("suppliers", "code")
	if f.ignoreID != 0 {
		unique = unique.Ignore(f.ignoreID)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(32), rule.Regex(`(?i)^[A-Z0-9-]+$`), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(128)),
		rule.Field(&f.Phone, rule.Max(32)),
		rule.Field(&f.Email, rule.Max(128), rule.When(f.Email != "", rule.Email)),
		rule.Field(&f.Address, rule.Max(255)),
	)
}

func (f *SupplierForm) input() SupplierInput {
	return SupplierInput{
		Code:    f.Code,
		Name:    f.Name,
		Phone:   f.Phone,
		Email:   f.Email,
		Address: f.Address,
	}
}

type CreateReceiptForm struct {
	ReceiptNumber string `json:"receipt_number" transform:"uppercase"`
	SupplierID    int64  `json:"supplier_id"`
	LocationID    int64  `json:"location_id"`
	Note          string `json:"note"`
}

func (f *CreateReceiptForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReceiptNumber, rule.Max(64), rule.When(f.ReceiptNumber != "", rule.Regex(`(?i)^[A-Z0-9-]+$`), rule.Unique("inbound_receipts", "receipt_number"))),
		rule.Field(&f.SupplierID, rule.Required, rule.Min(1)),
		rule.Field(&f.LocationID, rule.Required, rule.Min(1)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *CreateReceiptForm) input() CreateReceiptInput {
	return CreateReceiptInput{
		ReceiptNumber: f.ReceiptNumber,
		SupplierID:    f.SupplierID,
		LocationID:    f.LocationID,
		Note:          f.Note,
	}
}

type SaveItemForm struct {
	ProductID   int64 `json:"product_id"`
	ExpectedQty int64 `json:"expected_qty"`
	ReceivedQty int64 `json:"received_qty"`
}

func (f *SaveItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.ExpectedQty, rule.Min(0)),
		rule.Field(&f.ReceivedQty, rule.Min(0)),
	)
}

func (f *SaveItemForm) input() SaveItemInput {
	return SaveItemInput{
		ProductID:   f.ProductID,
		ExpectedQty: f.ExpectedQty,
		ReceivedQty: f.ReceivedQty,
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
		rule.Field(&f.ScanID, rule.Max(128)),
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
