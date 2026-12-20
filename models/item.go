package models

import (
	"time"

	"go.laravel.com/model"
)

type Item struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func OwnedBy(user *User) func(*model.Builder[Item]) *model.Builder[Item] {
	return func(q *model.Builder[Item]) *model.Builder[Item] {
		return q.WhereEq("user_id", user.ID)
	}
}
