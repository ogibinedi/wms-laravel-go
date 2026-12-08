package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImageColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("image_path").Length(255).Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "shipments", func(table *schema.Blueprint) {
		table.String("pod_image_path").Length(255).Nullable()
	})
}
