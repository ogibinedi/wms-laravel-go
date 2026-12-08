package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/catalog"
	"app/modules/inventory"
	"app/modules/shared"
)

type demoLocation struct {
	Code string
	Name string
	Zone string
}

func inventorySeeder(ctx context.Context) error {
	locs := []demoLocation{
		{Code: "RCV-01", Name: "Area Penerimaan", Zone: inventory.ZoneReceiving},
		{Code: "A-01-01", Name: "Rak A1 Tingkat 1", Zone: inventory.ZoneStorage},
		{Code: "A-01-02", Name: "Rak A1 Tingkat 2", Zone: inventory.ZoneStorage},
		{Code: "B-01-01", Name: "Rak B1 Tingkat 1", Zone: inventory.ZoneStorage},
		{Code: "PACK-01", Name: "Area Packing", Zone: inventory.ZonePacking},
	}

	var storageIDs []int64
	for _, item := range locs {
		loc, _, err := model.FirstOrCreate[inventory.Location](
			ctx,
			db.Values{"code": item.Code},
			db.Values{
				"name":      item.Name,
				"zone":      item.Zone,
				"is_active": true,
			},
		)
		if err != nil {
			return err
		}
		if item.Zone == inventory.ZoneStorage {
			storageIDs = append(storageIDs, loc.ID)
		}
	}

	if len(storageIDs) == 0 {
		return nil
	}

	svc := inventory.NewService(
		inventory.NewLocationRepository(),
		inventory.NewBalanceRepository(),
		inventory.NewMovementRepository(),
		inventory.NewProductLookupRepository(),
		shared.NewTransactor(shared.DefaultTxAttempts),
	)

	products, err := model.Query[catalog.Product]().
		WhereNull("deleted_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for i, p := range products {
		locID := storageIDs[i%len(storageIDs)]
		if _, err := svc.Adjust(ctx, inventory.AdjustInput{
			ProductID:      p.ID,
			LocationID:     locID,
			NewOnHand:      p.Stock,
			IdempotencyKey: "SEED-OPENING-" + p.SKU,
			Note:           "Saldo awal demo",
		}); err != nil {
			return err
		}
	}

	return nil
}
