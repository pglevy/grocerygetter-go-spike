package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createItem(client *laraveltest.Client, user models.User, name string) models.Item {
	return client.Create(factories.Item, func(item *models.Item) {
		item.UserID = user.ID
		item.Name = name
	})
}

func itemForm(name string) url.Values {
	return url.Values{"name": {name}, "category": {"produce"}, "list_type": {"tobuy"}}
}

func TestGuestsCannotChangeItems(t *testing.T) {
	client := tests.New(t)

	client.Post("/items", itemForm("milk")).AssertRedirectToRoute("login")

	client.AssertDatabaseCount("items", 0)
}

func TestUsersSeeOnlyTheirOwnItems(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	createItem(client, sam, "milk")
	createItem(client, sam, "eggs")
	createItem(client, alex, "secret snacks")

	client.ActingAs(&sam).Get("/").
		AssertOK().
		AssertInertia("Items/Index").
		AssertPropCount("items", 2).
		AssertDontSee("secret snacks")
	client.ActingAs(&alex).Get("/").AssertPropCount("items", 1)
}

func TestCategoriesAreListedInTheirStoredOrder(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	client = client.ActingAs(&sam)

	client.Get("/").
		AssertPropCount("categoryOrder", 7).
		AssertProp("categoryOrder.0", "bakery").
		AssertProp("categoryOrder.6", "dairy")

	_, err := model.Query[models.CategoryPosition]().
		WhereEq("category", models.Household).
		Update(client.Context(), db.Values{"position": 0})
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertProp("categoryOrder.0", "household")
}

func TestGuestsCannotRemoveItems(t *testing.T) {
	client := tests.New(t)
	item := createItem(client, client.Create(factories.User), "milk")

	client.Delete("/items/" + strconv.FormatInt(item.ID, 10)).AssertRedirectToRoute("login")

	client.AssertModelExists(&item)
}

func TestUsersCanAddAnItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	form := itemForm("bananas")
	form.Set("list_type", "favorites")
	form.Set("note", "the green ones")

	client.ActingAs(&sam).Post("/items", form).AssertRedirectToRoute("home")

	client.AssertDatabaseHas("items", map[string]any{
		"user_id":   sam.ID,
		"name":      "bananas",
		"category":  "produce",
		"list_type": "favorites",
		"note":      "the green ones",
		"purchased": false,
	})
}

func TestABlankNoteIsStoredAsNull(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	form := itemForm("bananas")
	form.Set("note", "")

	client.ActingAs(&sam).Post("/items", form).AssertRedirectToRoute("home")

	client.AssertDatabaseHas("items", map[string]any{"name": "bananas", "note": nil})
}

func TestItemsAreValidated(t *testing.T) {
	cases := map[string]struct{ field, value string }{
		"no name":          {"name", ""},
		"long name":        {"name", strings.Repeat("a", 256)},
		"no category":      {"category", ""},
		"unknown category": {"category", "toys"},
		"no list":          {"list_type", ""},
		"unknown list":     {"list_type", "wishlist"},
		"long note":        {"note", strings.Repeat("a", 1001)},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			sam := client.Create(factories.User)
			form := itemForm("bananas")
			form.Set(c.field, c.value)

			client.ActingAs(&sam).Post("/items", form).AssertInvalid(c.field)

			client.AssertDatabaseCount("items", 0)
		})
	}
}

func TestUsersCanRemoveTheirOwnItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	item := createItem(client, sam, "milk")

	client.ActingAs(&sam).Delete("/items/" + strconv.FormatInt(item.ID, 10)).AssertRedirectToRoute("home")

	client.AssertModelMissing(&item)
}

func TestUsersCannotRemoveSomeoneElsesItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	item := createItem(client, alex, "secret snacks")

	client.ActingAs(&sam).Delete("/items/" + strconv.FormatInt(item.ID, 10)).AssertNotFound()

	client.AssertModelExists(&item)
}
