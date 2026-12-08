package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStockMovementsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("location_id").Constrained().RestrictOnDelete()
		table.String("movement_type").Length(32)
		table.BigInteger("qty_delta")
		table.BigInteger("balance_after")
		table.BigInteger("reserved_after")
		table.String("reference_type").Length(64).Nullable()
		table.BigInteger("reference_id").Nullable()
		table.String("idempotency_key").Length(128).Nullable().Unique()
		table.String("note").Length(255).Nullable()
		table.Timestamps()

		table.Index("product_id", "created_at")
		table.Index("location_id", "created_at")
	})
}
