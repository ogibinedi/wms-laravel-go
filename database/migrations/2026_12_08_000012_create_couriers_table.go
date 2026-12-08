package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCouriersTable(ctx context.Context) error {
	return schema.Create(ctx, "couriers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(32).Unique()
		table.String("name").Length(128)
		table.String("service_type").Length(64).Nullable()
		table.String("phone").Length(32).Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamp("deleted_at").Nullable()
		table.Timestamps()

		table.Index("deleted_at")
	})
}
