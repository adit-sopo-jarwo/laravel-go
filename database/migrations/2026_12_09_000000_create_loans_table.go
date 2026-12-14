package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLoansTable(ctx context.Context) error {
	return schema.Create(ctx, "loans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("quantity")
		table.String("status")
		table.Timestamp("approved_at").Nullable()
		table.Timestamp("returned_at").Nullable()
		table.Timestamps()
		table.Index("status")
	})
}
