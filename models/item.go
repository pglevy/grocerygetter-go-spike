package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/model"
)

// Category is the part of the store an item is picked up in, which isn't always
// what kind of food it is.
type Category string

const (
	Produce   Category = "produce"
	Dairy     Category = "dairy"
	Meat      Category = "meat"
	Bakery    Category = "bakery"
	Frozen    Category = "frozen"
	Pantry    Category = "pantry"
	Household Category = "household"
)

var Categories = []Category{Produce, Dairy, Meat, Bakery, Frozen, Pantry, Household}

type ListType string

const (
	ToBuy     ListType = "tobuy"
	Favorites ListType = "favorites"
)

type Item struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Category  Category  `json:"category"`
	ListType  ListType  `json:"list_type"`
	Note      *string   `json:"note"`
	Purchased bool      `json:"purchased"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func OwnedBy(user *User) func(*model.Builder[Item]) *model.Builder[Item] {
	return func(q *model.Builder[Item]) *model.Builder[Item] {
		return q.WhereEq("user_id", user.ID)
	}
}

func OnList(list ListType) func(*model.Builder[Item]) *model.Builder[Item] {
	return func(q *model.Builder[Item]) *model.Builder[Item] {
		return q.WhereEq("list_type", list)
	}
}

// InCart returns the user's to-buy items with this name, ignoring case, that
// haven't been purchased yet.
func InCart(ctx context.Context, user *User, name string) ([]Item, error) {
	unpurchased, err := model.Query[Item]().
		Scope(OwnedBy(user)).
		Scope(OnList(ToBuy)).
		WhereEq("purchased", false).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	var matches []Item
	for _, item := range unpurchased {
		if strings.EqualFold(item.Name, name) {
			matches = append(matches, item)
		}
	}

	return matches, nil
}
