package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBlockedIPsTable(ctx context.Context) error {
	return schema.Create(ctx, "blocked_ips", func(table *schema.Blueprint) {
		table.ID()
		table.String("ip_address").Length(64).Unique()
		table.String("reason").Length(255)
		table.String("source").Length(24).Default("manual")
		table.BigInteger("hit_count").Default(1)
		table.Timestamp("expires_at").Nullable()
		table.ForeignID("blocked_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("ip_address", "expires_at")
	})
}
