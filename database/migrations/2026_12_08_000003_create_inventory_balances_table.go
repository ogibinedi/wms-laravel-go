package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryBalancesTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_balances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("location_id").Constrained().RestrictOnDelete()
		table.BigInteger("on_hand").Default(0)
		table.BigInteger("reserved").Default(0)
		table.Timestamps()

		table.Unique("product_id", "location_id")
		table.Index("location_id")
	})
}
