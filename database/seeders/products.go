package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/catalog"
)

type demoProduct struct {
	Name        string
	SKU         string
	Price       int64
	Stock       int64
	Description *string
	WithCarton  bool
}

func strPtr(s string) *string { return &s }

func products(ctx context.Context) error {
	items := []demoProduct{
		{Name: "Kaos Polos Katun Combed 30s", SKU: "KAOS-001", Price: 75000, Stock: 42, Description: strPtr("Bahan katun combed 30s adem dan nyaman dipakai sehari-hari."), WithCarton: true},
		{Name: "Kemeja Flanel Kotak Lengan Panjang", SKU: "KEMEJA-001", Price: 165000, Stock: 18, Description: strPtr("Kemeja flanel lembut cocok untuk kerja santai maupun hangout."), WithCarton: true},
		{Name: "Celana Chino Slim Fit Khaki", SKU: "CHINO-001", Price: 215000, Stock: 6, Description: strPtr("Potongan slim fit dengan bahan twill stretch.")},
		{Name: "Jaket Hoodie Fleece Oversize", SKU: "HOODIE-001", Price: 245000, Stock: 0, Description: strPtr("Fleece tebal 280gsm, saku kanguru di bagian depan."), WithCarton: true},
		{Name: "Topi Baseball Canvas Hitam", SKU: "TOPI-001", Price: 65000, Stock: 25, Description: nil},
		{Name: "Tas Ransel Kanvas 18L", SKU: "TAS-001", Price: 289000, Stock: 4, Description: strPtr("Muat laptop hingga 14 inci, dilengkapi kompartemen botol minum.")},
		{Name: "Sepatu Sneakers Kanvas Putih", SKU: "SEPATU-001", Price: 320000, Stock: 15, Description: strPtr("Sol karet anti selip, ringan dipakai seharian."), WithCarton: true},
		{Name: "Kaos Kaki Crew Pack Isi 3", SKU: "KAOSKAKI-001", Price: 45000, Stock: 60, Description: nil, WithCarton: true},
		{Name: "Ikat Pinggang Kulit Sintetis", SKU: "BELT-001", Price: 85000, Stock: 8, Description: strPtr("Gesper logam matte dengan lebar 3.5 cm.")},
		{Name: "Jaket Windbreaker Parasut", SKU: "JAKET-001", Price: 275000, Stock: 0, Description: strPtr("Tahan angin dan gerimis ringan, mudah dilipat.")},
		{Name: "Dompet Lipat Minimalis", SKU: "DOMPET-001", Price: 110000, Stock: 19, Description: nil},
		{Name: "Botol Minum Stainless 600ml", SKU: "TUMBLER-001", Price: 135000, Stock: 3, Description: strPtr("Menjaga suhu minuman dingin hingga 12 jam dan panas 8 jam."), WithCarton: true},
	}

	for i, item := range items {
		product, _, err := model.FirstOrCreate[catalog.Product](
			ctx,
			db.Values{"sku": item.SKU},
			db.Values{
				"name":        item.Name,
				"price":       item.Price,
				"stock":       item.Stock,
				"description": item.Description,
			},
		)
		if err != nil {
			return err
		}

		unitCode := fmt.Sprintf("8991001000%03d", i+1)
		if _, _, err := model.FirstOrCreate[catalog.Barcode](
			ctx,
			db.Values{"code": unitCode},
			db.Values{
				"product_id": product.ID,
				"label":      "Satuan",
				"pack_qty":   1,
				"is_primary": true,
			},
		); err != nil {
			return err
		}

		if item.WithCarton {
			cartonCode := "CTN-" + item.SKU
			if _, _, err := model.FirstOrCreate[catalog.Barcode](
				ctx,
				db.Values{"code": cartonCode},
				db.Values{
					"product_id": product.ID,
					"label":      "Dus (12 pcs)",
					"pack_qty":   12,
					"is_primary": false,
				},
			); err != nil {
				return err
			}
		}
	}

	return nil
}
