package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSoftDeletesToProductsTable(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.SoftDeletes()
		table.Index("deleted_at")
	})
}
