package favoriteexports

import (
	"bytes"
	"encoding/json"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	favorites, err := model.Query[models.Item]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		Scope(models.OnList(models.Favorites)).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	contents, err := json.MarshalIndent(models.NewFavoritesExport(favorites, now), "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	name := "grocerygetter-favorites-" + now.Format("2006-01-02") + ".json"

	return web.Attachment(name, bytes.NewReader(contents)).WithHeader("Cache-Control", "no-store")
}
