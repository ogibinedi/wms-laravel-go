package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/inbound"
)

type demoSupplier struct {
	Code    string
	Name    string
	Phone   string
	Email   string
	Address string
}

func inboundSeeder(ctx context.Context) error {
	suppliers := []demoSupplier{
		{Code: "SUP-001", Name: "PT Tekstil Nusantara", Phone: "021-5550101", Email: "sales@tekstilnusantara.example", Address: "Kawasan Industri Jababeka, Cikarang"},
		{Code: "SUP-002", Name: "CV Aksesoris Jaya", Phone: "022-4440202", Email: "order@aksesorisjaya.example", Address: "Jl. Soekarno Hatta No. 88, Bandung"},
		{Code: "SUP-003", Name: "UD Kemasan Makmur", Phone: "031-7770303", Email: "info@kemasanmakmur.example", Address: "Rungkut Industri, Surabaya"},
	}

	for _, item := range suppliers {
		if _, _, err := model.FirstOrCreate[inbound.Supplier](
			ctx,
			db.Values{"code": item.Code},
			db.Values{
				"name":    item.Name,
				"phone":   item.Phone,
				"email":   item.Email,
				"address": item.Address,
			},
		); err != nil {
			return err
		}
	}

	return nil
}
