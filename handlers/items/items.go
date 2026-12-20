package items

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewItem struct {
	Name string `json:"name"`
}

func (f *NewItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		Latest().
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Items/Index", inertia.Props{"items": items})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewItem]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.Item{UserID: models.CurrentUser(r).ID, Name: form.Name}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
