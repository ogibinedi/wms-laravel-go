package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInboundItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "inbound_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("inbound_receipt_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.BigInteger("expected_qty").Default(0)
		table.BigInteger("received_qty").Default(0)
		table.String("last_scanned_code").Length(128).Nullable()
		table.Timestamps()

		table.Unique("inbound_receipt_id", "product_id")
	})
}
