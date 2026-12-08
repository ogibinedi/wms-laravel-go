package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShipmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "shipments", func(table *schema.Blueprint) {
		table.ID()
		table.String("shipment_number").Length(64).Unique()
		table.ForeignID("outbound_order_id").Constrained().RestrictOnDelete()
		table.ForeignID("courier_id").Constrained().RestrictOnDelete()
		table.String("tracking_number").Length(128).Nullable().Unique()
		table.String("status").Length(24).Default("PENDING")
		table.BigInteger("version").Default(1)
		table.BigInteger("weight_grams").Default(0)
		table.BigInteger("colli_count").Default(1)
		table.String("handed_over_to").Length(128).Nullable()
		table.String("note").Length(255).Nullable()
		table.Timestamp("dispatched_at").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("outbound_order_id")
		table.Index("courier_id")
	})
}
