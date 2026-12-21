package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCategoryPositionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "category_positions", func(table *schema.Blueprint) {
		table.ID()
		table.String("category").Unique()
		table.Integer("position")
	})
	if err != nil {
		return err
	}

	// The order the categories are walked past in the store.
	walk := []string{"bakery", "produce", "meat", "pantry", "household", "frozen", "dairy"}

	rows := make([]db.Values, len(walk))
	for i, category := range walk {
		rows[i] = db.Values{"category": category, "position": i + 1}
	}

	return db.Table("category_positions").Insert(ctx, rows...)
}
