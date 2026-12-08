package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSuppliersTable(ctx context.Context) error {
	return schema.Create(ctx, "suppliers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(32).Unique()
		table.String("name").Length(128)
		table.String("phone").Length(32).Nullable()
		table.String("email").Length(128).Nullable()
		table.String("address").Length(255).Nullable()
		table.SoftDeletes()
		table.Timestamps()

		table.Index("deleted_at")
		table.Index("name")
	})
}
