package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAuditUserColumns(ctx context.Context) error {
	tables := []string{
		"stock_movements",
		"inbound_receipts",
		"outbound_orders",
		"shipments",
	}

	for _, tbl := range tables {
		if err := schema.Alter(ctx, tbl, func(table *schema.Blueprint) {
			table.ForeignID("performed_by").Nullable().References("users", "id").NullOnDelete()
			table.Index("performed_by")
		}); err != nil {
			return err
		}
	}

	return nil
}
