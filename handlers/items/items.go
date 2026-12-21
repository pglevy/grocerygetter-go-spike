package items

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewItem struct {
	Name     string          `json:"name"`
	Category models.Category `json:"category"`
	ListType models.ListType `json:"list_type"`
	Note     *string         `json:"note"`
}

func (f *NewItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, nameRules...),
		rule.Field(&f.Category, categoryRules...),
		rule.Field(&f.ListType, rule.Required, rule.In(models.ToBuy, models.Favorites)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

// EditedItem has no list_type: an item stays on the list it was added to.
type EditedItem struct {
	Name     string          `json:"name"`
	Category models.Category `json:"category"`
	Note     *string         `json:"note"`
}

func (f *EditedItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, nameRules...),
		rule.Field(&f.Category, categoryRules...),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

var nameRules = []validation.Rule{rule.Required, rule.Max(255)}

var categoryRules = []validation.Rule{rule.Required, rule.In(
	models.Produce, models.Dairy, models.Meat, models.Bakery,
	models.Frozen, models.Pantry, models.Household,
)}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categoryOrder, err := models.CategoryOrder(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Items/Index", inertia.Props{"items": items, "categoryOrder": categoryOrder})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewItem]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.Item{
		UserID:   models.CurrentUser(r).ID,
		Name:     form.Name,
		Category: form.Category,
		ListType: form.ListType,
		Note:     form.Note,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func Update(r *web.Request) *web.Response {
	item, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EditedItem]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &item, db.Values{"name": form.Name, "category": form.Category, "note": form.Note})
	if err != nil {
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
