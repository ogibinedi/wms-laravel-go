package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("sku").Length(64).Unique()
		table.BigInteger("price")
		table.BigInteger("stock").Default(0)
		table.Text("description").Nullable()
		table.Timestamps()

		table.Index("name")
	})
}
