// Package cartitems puts favorites on the to-buy list and takes them off again.
// The favorite itself is left alone.
package cartitems

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	favorite, err := favoriteFromRoute(r, user)
	if err != nil {
		return web.Fail(err)
	}

	inCart, err := models.InCart(r, user, favorite.Name)
	if err != nil {
		return web.Fail(err)
	}

	if len(inCart) == 0 {
		item := models.Item{
			UserID:   user.ID,
			Name:     favorite.Name,
			Category: favorite.Category,
			ListType: models.ToBuy,
			Note:     favorite.Note,
		}
		if err := model.Create(r, &item); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("home")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	favorite, err := favoriteFromRoute(r, user)
	if err != nil {
		return web.Fail(err)
	}

	inCart, err := models.InCart(r, user, favorite.Name)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, len(inCart))
	for i, item := range inCart {
		ids[i] = item.ID
	}
	if _, err := model.Destroy[models.Item](r, ids...); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func favoriteFromRoute(r *web.Request, user *models.User) (models.Item, error) {
	return model.Query[models.Item]().
		Scope(models.OwnedBy(user)).
		Scope(models.OnList(models.Favorites)).
		FromRoute(r)
}
