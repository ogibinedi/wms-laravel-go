package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/shipping"
)

type demoCourier struct {
	Code        string
	Name        string
	ServiceType string
	Phone       string
}

func shippingSeeder(ctx context.Context) error {
	couriers := []demoCourier{
		{Code: "JNE", Name: "JNE Express", ServiceType: "REG / YES / JTR", Phone: "021-29278888"},
		{Code: "JNT", Name: "J&T Express", ServiceType: "EZ / Super", Phone: "021-80661888"},
		{Code: "SICEPAT", Name: "SiCepat Ekspres", ServiceType: "REG / BEST", Phone: "021-50200050"},
		{Code: "ARMADA", Name: "Armada Gudang Internal", ServiceType: "Same Day / Fleet", Phone: "021-5550999"},
	}

	for _, c := range couriers {
		if _, _, err := model.FirstOrCreate[shipping.Courier](
			ctx,
			db.Values{"code": c.Code},
			db.Values{
				"name":         c.Name,
				"service_type": c.ServiceType,
				"phone":        c.Phone,
				"is_active":    true,
			},
		); err != nil {
			return err
		}
	}

	return nil
}
