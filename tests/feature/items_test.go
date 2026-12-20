package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createItem(t *testing.T, client interface{ Context() context.Context }, user models.User, name string) models.Item {
	t.Helper()

	item := models.Item{UserID: user.ID, Name: name}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	return item
}

func TestGuestsCannotChangeItems(t *testing.T) {
	client := tests.New(t)

	client.Post("/items", url.Values{"name": {"milk"}}).AssertRedirectToRoute("login")

	client.AssertDatabaseCount("items", 0)
}

func TestUsersSeeOnlyTheirOwnItems(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	createItem(t, client, sam, "milk")
	createItem(t, client, sam, "eggs")
	createItem(t, client, alex, "secret snacks")

	client.ActingAs(&sam).Get("/").
		AssertOK().
		AssertInertia("Items/Index").
		AssertPropCount("items", 2).
		AssertDontSee("secret snacks")
	client.ActingAs(&alex).Get("/").AssertPropCount("items", 1)
}

func TestUsersCanAddAnItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)

	client.ActingAs(&sam).Post("/items", url.Values{"name": {"bananas"}}).AssertRedirectToRoute("home")

	client.AssertDatabaseHas("items", map[string]any{"user_id": sam.ID, "name": "bananas"})
}

func TestAnItemNeedsAName(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)

	client.ActingAs(&sam).Post("/items", url.Values{"name": {""}}).AssertInvalid("name")

	client.AssertDatabaseCount("items", 0)
}

func TestUsersCanRemoveTheirOwnItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	item := createItem(t, client, sam, "milk")

	client.ActingAs(&sam).Delete("/items/" + strconv.FormatInt(item.ID, 10)).AssertRedirectToRoute("home")

	client.AssertModelMissing(&item)
}

func TestUsersCannotRemoveSomeoneElsesItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	item := createItem(t, client, alex, "secret snacks")

	client.ActingAs(&sam).Delete("/items/" + strconv.FormatInt(item.ID, 10)).AssertNotFound()

	client.AssertModelExists(&item)
}
