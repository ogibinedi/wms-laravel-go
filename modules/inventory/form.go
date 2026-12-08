package inventory

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type LocationForm struct {
	Code     string `json:"code" transform:"uppercase"`
	Name     string `json:"name"`
	Zone     string `json:"zone" transform:"uppercase"`
	IsActive bool   `json:"is_active"`

	ignoreID int64
}

func (f *LocationForm) Rules() validation.Rules {
	unique := rule.Unique("locations", "code")
	if f.ignoreID != 0 {
		unique = unique.Ignore(f.ignoreID)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(32), rule.Regex(`(?i)^[A-Z0-9-]+$`), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(128)),
		rule.Field(&f.Zone, rule.Required, rule.In(ValidZones...)),
	)
}

func (f *LocationForm) input() LocationInput {
	return LocationInput{
		Code:     f.Code,
		Name:     f.Name,
		Zone:     f.Zone,
		IsActive: f.IsActive,
	}
}

type AdjustForm struct {
	ProductID      int64  `json:"product_id"`
	LocationID     int64  `json:"location_id"`
	NewOnHand      int64  `json:"new_on_hand"`
	IdempotencyKey string `json:"idempotency_key"`
	Note           string `json:"note"`
}

func (f *AdjustForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.LocationID, rule.Required, rule.Min(1)),
		rule.Field(&f.NewOnHand, rule.Min(0)),
		rule.Field(&f.IdempotencyKey, rule.Max(128)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *AdjustForm) input() AdjustInput {
	return AdjustInput{
		ProductID:      f.ProductID,
		LocationID:     f.LocationID,
		NewOnHand:      f.NewOnHand,
		IdempotencyKey: f.IdempotencyKey,
		Note:           f.Note,
	}
}

type TransferForm struct {
	ProductID      int64  `json:"product_id"`
	FromLocationID int64  `json:"from_location_id"`
	ToLocationID   int64  `json:"to_location_id"`
	Qty            int64  `json:"qty"`
	IdempotencyKey string `json:"idempotency_key"`
	Note           string `json:"note"`
}

func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.FromLocationID, rule.Required, rule.Min(1)),
		rule.Field(&f.ToLocationID, rule.Required, rule.Min(1)),
		rule.Field(&f.Qty, rule.Required, rule.Min(1)),
		rule.Field(&f.IdempotencyKey, rule.Max(128)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *TransferForm) input() TransferInput {
	return TransferInput{
		ProductID:      f.ProductID,
		FromLocationID: f.FromLocationID,
		ToLocationID:   f.ToLocationID,
		Qty:            f.Qty,
		IdempotencyKey: f.IdempotencyKey,
		Note:           f.Note,
	}
}
