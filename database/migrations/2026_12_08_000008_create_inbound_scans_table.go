package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInboundScansTable(ctx context.Context) error {
	return schema.Create(ctx, "inbound_scans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("inbound_receipt_id").Constrained().CascadeOnDelete()
		table.String("scan_id").Length(128).Unique()
		table.String("barcode_code").Length(128)
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.BigInteger("pack_qty").Default(1)
		table.BigInteger("qty_added").Default(1)
		table.Timestamps()

		table.Index("inbound_receipt_id", "created_at")
	})
}
