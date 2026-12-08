package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductBarcodesTable(ctx context.Context) error {
	return schema.Create(ctx, "product_barcodes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("code").Length(128).Unique()
		table.String("label").Length(64).Default("Satuan")
		table.Integer("pack_qty").Default(1)
		table.Boolean("is_primary").Default(false)
		table.Timestamps()

		table.Index("product_id")
	})
}
