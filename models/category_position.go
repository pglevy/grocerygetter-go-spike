package models

import (
	"context"

	"go.laravel.com/model"
)

// CategoryPosition is where a category falls on the way through the store.
type CategoryPosition struct {
	model.Model

	ID       int64    `json:"id"`
	Category Category `json:"category"`
	Position int      `json:"position"`
}

// CategoryOrder returns the categories in the order they're shown.
func CategoryOrder(ctx context.Context) ([]Category, error) {
	positions, err := model.Query[CategoryPosition]().OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}

	order := make([]Category, len(positions))
	for i, p := range positions {
		order[i] = p.Category
	}

	return order, nil
}
