package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSecurityEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "security_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("event_type").Length(32)
		table.String("ip_address").Length(64)
		table.String("method").Length(12)
		table.String("path").Length(255)
		table.ForeignID("user_id").Nullable().References("users", "id").NullOnDelete()
		table.String("user_agent").Length(255).Nullable()
		table.String("detail").Length(255).Nullable()
		table.Timestamps()

		table.Index("event_type", "created_at")
		table.Index("ip_address", "created_at")
	})
}
