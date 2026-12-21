package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func itemPath(item models.Item, suffix string) string {
	return "/items/" + strconv.FormatInt(item.ID, 10) + suffix
}

func createListItem(client *laraveltest.Client, user models.User, list models.ListType, name string, purchased bool) models.Item {
	return client.Create(factories.Item, func(item *models.Item) {
		item.UserID = user.ID
		item.ListType = list
		item.Name = name
		item.Purchased = purchased
	})
}

func editForm(name string) url.Values {
	return url.Values{"name": {name}, "category": {"frozen"}, "note": {"two bags"}}
}

func TestGuestsCannotUseItemActions(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	favorite := createListItem(client, sam, models.Favorites, "milk", false)
	bought := createListItem(client, sam, models.ToBuy, "eggs", true)

	client.Patch(itemPath(favorite, ""), editForm("oat milk")).AssertRedirectToRoute("login")
	client.Post(itemPath(bought, "/purchase"), url.Values{}).AssertRedirectToRoute("login")
	client.Delete(itemPath(bought, "/purchase")).AssertRedirectToRoute("login")
	client.Delete("/purchased-items").AssertRedirectToRoute("login")
	client.Post(itemPath(favorite, "/cart"), url.Values{}).AssertRedirectToRoute("login")
	client.Delete(itemPath(favorite, "/cart")).AssertRedirectToRoute("login")

	client.AssertDatabaseCount("items", 2)
	client.AssertDatabaseHas("items", map[string]any{"name": "milk"})
	client.AssertDatabaseHas("items", map[string]any{"name": "eggs", "purchased": true})
}

func TestUsersCannotActOnSomeoneElsesItems(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	favorite := createListItem(client, alex, models.Favorites, "milk", false)
	unbought := createListItem(client, alex, models.ToBuy, "eggs", false)
	bought := createListItem(client, alex, models.ToBuy, "rice", true)
	client = client.ActingAs(&sam)

	client.Patch(itemPath(favorite, ""), editForm("oat milk")).AssertNotFound()
	client.Post(itemPath(unbought, "/purchase"), url.Values{}).AssertNotFound()
	client.Delete(itemPath(bought, "/purchase")).AssertNotFound()
	client.Post(itemPath(favorite, "/cart"), url.Values{}).AssertNotFound()
	client.Delete(itemPath(favorite, "/cart")).AssertNotFound()
	client.Delete("/purchased-items").AssertRedirectToRoute("home")

	client.AssertDatabaseCount("items", 3)
	client.AssertDatabaseHas("items", map[string]any{"name": "milk"})
	client.AssertDatabaseHas("items", map[string]any{"name": "eggs", "purchased": false})
	client.AssertDatabaseHas("items", map[string]any{"name": "rice", "purchased": true})
}

func TestUsersCanEditAnItemAndClearItsNote(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	item := createListItem(client, sam, models.Favorites, "peas", false)
	client = client.ActingAs(&sam)

	client.Patch(itemPath(item, ""), editForm("garden peas")).AssertRedirectToRoute("home")
	client.AssertDatabaseHas("items", map[string]any{
		"id": item.ID, "name": "garden peas", "category": "frozen", "note": "two bags", "list_type": "favorites",
	})

	form := editForm("garden peas")
	form.Set("note", "")
	client.Patch(itemPath(item, ""), form).AssertRedirectToRoute("home")
	client.AssertDatabaseHas("items", map[string]any{"id": item.ID, "note": nil})
}

func TestEditsAreValidated(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	item := createListItem(client, sam, models.ToBuy, "peas", false)
	form := url.Values{"name": {""}, "category": {"toys"}}

	client.ActingAs(&sam).Patch(itemPath(item, ""), form).AssertInvalid("name", "category")

	client.AssertDatabaseHas("items", map[string]any{"id": item.ID, "name": "peas", "category": "produce"})
}

func TestUsersCanTickAndUntickAToBuyItem(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	item := createListItem(client, sam, models.ToBuy, "eggs", false)
	client = client.ActingAs(&sam)

	client.Post(itemPath(item, "/purchase"), url.Values{}).AssertRedirectToRoute("home")
	client.Post(itemPath(item, "/purchase"), url.Values{}).AssertRedirectToRoute("home")
	client.AssertDatabaseHas("items", map[string]any{"id": item.ID, "purchased": true})

	client.Delete(itemPath(item, "/purchase")).AssertRedirectToRoute("home")
	client.AssertDatabaseHas("items", map[string]any{"id": item.ID, "purchased": false})
}

func TestFavoritesCannotBeTicked(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	favorite := createListItem(client, sam, models.Favorites, "eggs", false)

	client.ActingAs(&sam).Post(itemPath(favorite, "/purchase"), url.Values{}).AssertNotFound()
}

func TestClearingRemovesOnlyTickedToBuyItems(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	bought := createListItem(client, sam, models.ToBuy, "eggs", true)
	unbought := createListItem(client, sam, models.ToBuy, "rice", false)
	favorite := createListItem(client, sam, models.Favorites, "eggs", false)

	client.ActingAs(&sam).Delete("/purchased-items").AssertRedirectToRoute("home")

	client.AssertModelMissing(&bought)
	client.AssertModelExists(&unbought)
	client.AssertModelExists(&favorite)
}

func TestAddingAFavoriteToTheCartCopiesItOnce(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	favorite := createListItem(client, sam, models.Favorites, "Milk", false)
	createListItem(client, sam, models.ToBuy, "milk", true)
	client = client.ActingAs(&sam)

	client.Post(itemPath(favorite, "/cart"), url.Values{}).AssertRedirectToRoute("home")
	client.Post(itemPath(favorite, "/cart"), url.Values{}).AssertRedirectToRoute("home")

	// The favorite, the already bought copy and one new copy.
	client.AssertDatabaseCount("items", 3)
	client.AssertDatabaseHas("items", map[string]any{"name": "Milk", "list_type": "tobuy", "purchased": false})
	client.AssertModelExists(&favorite)
}

func TestTakingAFavoriteOutOfTheCartLeavesBoughtAndOtherItems(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	favorite := createListItem(client, sam, models.Favorites, "Milk", false)
	wanted := createListItem(client, sam, models.ToBuy, "milk", false)
	bought := createListItem(client, sam, models.ToBuy, "Milk", true)
	other := createListItem(client, sam, models.ToBuy, "Oat Milk", false)

	client.ActingAs(&sam).Delete(itemPath(favorite, "/cart")).AssertRedirectToRoute("home")

	client.AssertModelMissing(&wanted)
	client.AssertModelExists(&bought)
	client.AssertModelExists(&other)
	client.AssertModelExists(&favorite)
}

func TestToBuyItemsCannotBeAddedToTheCart(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	item := createListItem(client, sam, models.ToBuy, "eggs", true)

	client.ActingAs(&sam).Post(itemPath(item, "/cart"), url.Values{}).AssertNotFound()

	client.AssertDatabaseCount("items", 1)
}
