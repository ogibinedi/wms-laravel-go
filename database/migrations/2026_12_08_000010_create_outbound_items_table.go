package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOutboundItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "outbound_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("outbound_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("location_id").Constrained().RestrictOnDelete()
		table.BigInteger("ordered_qty").Default(0)
		table.BigInteger("picked_qty").Default(0)
		table.BigInteger("packed_qty").Default(0)
		table.String("last_scanned_code").Length(128).Nullable()
		table.Timestamps()

		table.Unique("outbound_order_id", "product_id", "location_id")
		table.Index("product_id")
	})
}
