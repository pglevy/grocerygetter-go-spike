// Package purchaseditems clears ticked items off the to-buy list.
package purchaseditems

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	_, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		Scope(models.OnList(models.ToBuy)).
		WhereEq("purchased", true).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
