package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The first items table only ever held test data, so it is replaced rather than altered.
func recreateItemsTable(ctx context.Context) error {
	if err := schema.Drop(ctx, "items"); err != nil {
		return err
	}

	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("category")
		table.String("list_type")
		table.Text("note").Nullable()
		table.Boolean("purchased").Default(false)
		table.Timestamps()

		table.Index("user_id", "list_type")
	})
}
