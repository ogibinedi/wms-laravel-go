package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLocationsTable(ctx context.Context) error {
	return schema.Create(ctx, "locations", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(32).Unique()
		table.String("name").Length(128)
		table.String("zone").Length(32).Default("STORAGE")
		table.Boolean("is_active").Default(true)
		table.SoftDeletes()
		table.Timestamps()

		table.Index("deleted_at")
		table.Index("zone")
	})
}
