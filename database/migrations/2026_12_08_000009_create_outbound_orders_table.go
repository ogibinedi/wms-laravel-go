package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOutboundOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "outbound_orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("order_number").Length(64).Unique()
		table.String("customer_name").Length(160)
		table.String("customer_phone").Length(32).Nullable()
		table.Text("shipping_address").Nullable()
		table.String("status").Length(24).Default("DRAFT")
		table.BigInteger("version").Default(1)
		table.String("note").Length(255).Nullable()
		table.Timestamp("reserved_at").Nullable()
		table.Timestamp("picked_at").Nullable()
		table.Timestamp("packed_at").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("customer_name")
	})
}
