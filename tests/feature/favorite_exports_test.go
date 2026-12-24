package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotDownloadFavorites(t *testing.T) {
	tests.New(t).Get("/favorites/export").AssertRedirectToRoute("login")
}

func TestDownloadedFavoritesCanBeImportedAgain(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	createFavorite(client, alex, "Secret Snacks")
	createItem(client, sam, "On The Grocery List")
	createFavorite(client, sam, "Bananas")
	client.Create(factories.Item, func(item *models.Item) {
		item.UserID = sam.ID
		item.Name = "Oat Milk"
		item.Category = models.Dairy
		item.ListType = models.Favorites
		item.Note = new("Barista")
	})

	response := client.ActingAs(&sam).Get("/favorites/export").
		AssertOK().
		AssertSee("Oat Milk").
		AssertDontSee("Secret Snacks").
		AssertDontSee("On The Grocery List")

	file := favoritesFile(t, response.Body)
	client.CommandArgs([]string{"app:import-favorites", "--force", alex.Email, file}).AssertSuccessful()

	client.AssertDatabaseMissing("items", map[string]any{"name": "Secret Snacks"})
	client.AssertDatabaseHas("items", map[string]any{"user_id": alex.ID, "name": "Bananas", "list_type": "favorites"})
	client.AssertDatabaseHas("items", map[string]any{
		"user_id": alex.ID, "name": "Oat Milk", "category": "dairy", "note": "Barista",
	})
	client.AssertDatabaseCount("items", 5)
}
