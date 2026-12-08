package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleAndActiveToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Length(32).Default("picker")
		table.Boolean("is_active").Default(true)
		table.Index("role")
	})
}
