package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOutboundScansTable(ctx context.Context) error {
	return schema.Create(ctx, "outbound_scans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("outbound_order_id").Constrained().CascadeOnDelete()
		table.String("phase").Length(16)
		table.String("scan_id").Length(64).Unique()
		table.String("barcode_code").Length(128)
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("location_id").Nullable().Constrained().RestrictOnDelete()
		table.BigInteger("pack_qty").Default(1)
		table.BigInteger("qty_added").Default(1)
		table.Timestamps()

		table.Index("outbound_order_id", "phase", "created_at")
	})
}
