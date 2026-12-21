// Package purchases ticks and unticks items on the to-buy list.
package purchases

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setPurchased(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return setPurchased(r, false)
}

func setPurchased(r *web.Request, purchased bool) *web.Response {
	item, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		Scope(models.OnList(models.ToBuy)).
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &item, db.Values{"purchased": purchased}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
