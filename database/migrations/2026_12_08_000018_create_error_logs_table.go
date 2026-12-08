package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createErrorLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "error_logs", func(table *schema.Blueprint) {
		table.ID()
		table.String("fingerprint").Length(64)
		table.String("level").Length(16).Default("error")
		table.String("source").Length(32).Default("http")
		table.String("error_type").Length(120)
		table.Text("message")
		table.LongText("stack_trace").Nullable()
		table.String("method").Length(12).Nullable()
		table.String("path").Length(255).Nullable()
		table.String("ip_address").Length(64).Nullable()
		table.String("request_id").Length(64).Nullable()
		table.ForeignID("user_id").Nullable().References("users", "id").NullOnDelete()
		table.Integer("occurrences").Default(1)
		table.Timestamp("last_seen_at")
		table.Timestamp("resolved_at").Nullable()
		table.ForeignID("resolved_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("fingerprint", "resolved_at")
		table.Index("resolved_at", "last_seen_at")
	})
}
