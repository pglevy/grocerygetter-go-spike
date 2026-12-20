package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Index("user_id")
	})
}
