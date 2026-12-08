package shipping

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type CourierForm struct {
	Code        string `json:"code" transform:"uppercase"`
	Name        string `json:"name"`
	ServiceType string `json:"service_type"`
	Phone       string `json:"phone"`
	IsActive    bool   `json:"is_active"`

	ignoreID int64
}

func (f *CourierForm) Rules() validation.Rules {
	unique := rule.Unique("couriers", "code")
	if f.ignoreID != 0 {
		unique = unique.Ignore(f.ignoreID)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(32), rule.Regex(`(?i)^[A-Z0-9-]+$`), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(128)),
		rule.Field(&f.ServiceType, rule.Max(64)),
		rule.Field(&f.Phone, rule.Max(32)),
	)
}

func (f *CourierForm) input() CourierInput {
	return CourierInput{
		Code:        f.Code,
		Name:        f.Name,
		ServiceType: f.ServiceType,
		Phone:       f.Phone,
		IsActive:    f.IsActive,
	}
}

type CreateShipmentForm struct {
	ShipmentNumber  string `json:"shipment_number" transform:"uppercase"`
	OutboundOrderID int64  `json:"outbound_order_id"`
	CourierID       int64  `json:"courier_id"`
	TrackingNumber  string `json:"tracking_number" transform:"uppercase"`
	WeightGrams     int64  `json:"weight_grams"`
	ColliCount      int64  `json:"colli_count"`
	Note            string `json:"note"`
}

func (f *CreateShipmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShipmentNumber, rule.Max(64), rule.When(f.ShipmentNumber != "", rule.Regex(`(?i)^[A-Z0-9-]+$`), rule.Unique("shipments", "shipment_number"))),
		rule.Field(&f.OutboundOrderID, rule.Required, rule.Min(1)),
		rule.Field(&f.CourierID, rule.Required, rule.Min(1)),
		rule.Field(&f.TrackingNumber, rule.Max(128), rule.When(f.TrackingNumber != "", rule.Regex(`(?i)^[A-Z0-9-]+$`), rule.Unique("shipments", "tracking_number"))),
		rule.Field(&f.WeightGrams, rule.Min(0)),
		rule.Field(&f.ColliCount, rule.When(f.ColliCount != 0, rule.Min(1))),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *CreateShipmentForm) input() CreateShipmentInput {
	return CreateShipmentInput{
		ShipmentNumber:  f.ShipmentNumber,
		OutboundOrderID: f.OutboundOrderID,
		CourierID:       f.CourierID,
		TrackingNumber:  f.TrackingNumber,
		WeightGrams:     f.WeightGrams,
		ColliCount:      f.ColliCount,
		Note:            f.Note,
	}
}

type UpdateShipmentForm struct {
	Version        int64  `json:"version"`
	CourierID      int64  `json:"courier_id"`
	TrackingNumber string `json:"tracking_number" transform:"uppercase"`
	WeightGrams    int64  `json:"weight_grams"`
	ColliCount     int64  `json:"colli_count"`
	Note           string `json:"note"`

	ignoreID int64
}

func (f *UpdateShipmentForm) Rules() validation.Rules {
	uniqueTracking := rule.Unique("shipments", "tracking_number")
	if f.ignoreID != 0 {
		uniqueTracking = uniqueTracking.Ignore(f.ignoreID)
	}

	return validation.For(f,
		rule.Field(&f.CourierID, rule.Required, rule.Min(1)),
		rule.Field(&f.TrackingNumber, rule.Max(128), rule.When(f.TrackingNumber != "", rule.Regex(`(?i)^[A-Z0-9-]+$`), uniqueTracking)),
		rule.Field(&f.WeightGrams, rule.Min(0)),
		rule.Field(&f.ColliCount, rule.Required, rule.Min(1)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func (f *UpdateShipmentForm) input() UpdateShipmentInput {
	return UpdateShipmentInput{
		Version:        f.Version,
		CourierID:      f.CourierID,
		TrackingNumber: f.TrackingNumber,
		WeightGrams:    f.WeightGrams,
		ColliCount:     f.ColliCount,
		Note:           f.Note,
	}
}

type DispatchForm struct {
	Version        int64  `json:"version"`
	TrackingNumber string `json:"tracking_number" transform:"uppercase"`
	HandedOverTo   string `json:"handed_over_to"`
}

func (f *DispatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TrackingNumber, rule.Max(128), rule.When(f.TrackingNumber != "", rule.Regex(`(?i)^[A-Z0-9-]+$`))),
		rule.Field(&f.HandedOverTo, rule.Max(128)),
	)
}

func (f *DispatchForm) input() DispatchInput {
	return DispatchInput{
		Version:        f.Version,
		TrackingNumber: f.TrackingNumber,
		HandedOverTo:   f.HandedOverTo,
	}
}

type VersionForm struct {
	Version int64 `json:"version"`
}

type PodImageForm struct {
	Photo *web.Upload `json:"photo"`
}

func (f *PodImageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required, rule.Image, rule.Max(3072)),
	)
}
