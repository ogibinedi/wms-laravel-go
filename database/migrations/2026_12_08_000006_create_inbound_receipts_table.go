package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInboundReceiptsTable(ctx context.Context) error {
	return schema.Create(ctx, "inbound_receipts", func(table *schema.Blueprint) {
		table.ID()
		table.String("receipt_number").Length(64).Unique()
		table.ForeignID("supplier_id").Constrained().RestrictOnDelete()
		table.ForeignID("location_id").Constrained().RestrictOnDelete()
		table.String("status").Length(24).Default("DRAFT")
		table.BigInteger("version").Default(1)
		table.String("note").Length(255).Nullable()
		table.Timestamp("received_at").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("supplier_id")
	})
}
