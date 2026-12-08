package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/inventory"
	"app/modules/outbound"
)

func outboundSeeder(ctx context.Context) error {
	exists, err := model.Query[outbound.OutboundOrder]().
		WhereEq("order_number", "OUT-DEMO-001").
		Exists(ctx)
	if err != nil || exists {
		return err
	}

	balances, err := model.Query[inventory.Balance]().
		WhereGt("on_hand", 2).
		OrderBy("id").
		Limit(2).
		Get(ctx)
	if err != nil || len(balances) == 0 {
		return err
	}

	phone := "0812-3456-7890"
	addr := "Jl. Sudirman Kav. 52, Jakarta Selatan"
	note := "Order demo siap untuk test reservasi, picking & packing"

	order := outbound.OutboundOrder{
		OrderNumber:     "OUT-DEMO-001",
		CustomerName:    "Toko Sinar Mandiri",
		CustomerPhone:   &phone,
		ShippingAddress: &addr,
		Status:          outbound.StatusDraft,
		Version:         1,
		Note:            &note,
	}
	if err := model.Create(ctx, &order); err != nil {
		return err
	}

	for _, b := range balances {
		if _, _, err := model.FirstOrCreate[outbound.OutboundItem](
			ctx,
			db.Values{
				"outbound_order_id": order.ID,
				"product_id":        b.ProductID,
				"location_id":       b.LocationID,
			},
			db.Values{
				"ordered_qty": 2,
			},
		); err != nil {
			return err
		}
	}

	return nil
}
