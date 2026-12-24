package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func favoritesFile(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "favorites.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

const twoFavorites = `{"version": "1.0", "items": [
	{"id": "abc", "name": " Oat Milk ", "category": "dairy", "note": "barista", "createdAt": "2026-01-02T03:04:05.000Z"},
	{"id": "def", "name": "Coffee", "category": "pantry", "note": null, "createdAt": "2026-01-02T03:04:05.000Z"}
]}`

func createFavorite(client *laraveltest.Client, user models.User, name string) models.Item {
	return client.Create(factories.Item, func(item *models.Item) {
		item.UserID = user.ID
		item.Name = name
		item.ListType = models.Favorites
	})
}

func TestImportingReplacesOnlyThatAccountsFavorites(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	alex := client.Create(factories.User)
	old := createFavorite(client, sam, "Bananas")
	toBuy := client.Create(factories.Item, func(item *models.Item) {
		item.UserID = sam.ID
		item.ListType = models.ToBuy
	})
	others := createFavorite(client, alex, "Tea")
	file := favoritesFile(t, twoFavorites)

	// Twice, because running it again must not duplicate anything.
	for range 2 {
		client.CommandArgs([]string{"app:import-favorites", "--force", sam.Email, file}).AssertSuccessful()
	}

	client.AssertModelMissing(&old).AssertModelExists(&toBuy).AssertModelExists(&others)
	client.AssertDatabaseCount("items", 4)
	client.AssertDatabaseHas("items", map[string]any{
		"user_id": sam.ID, "name": "Oat Milk", "category": "dairy", "list_type": "favorites", "note": "barista",
		"created_at": "2026-01-02 03:04:05",
	})
	client.AssertDatabaseHas("items", map[string]any{"user_id": sam.ID, "name": "Coffee", "note": nil})
}

func TestImportingAsksFirst(t *testing.T) {
	client := tests.New(t)
	sam := client.Create(factories.User)
	old := createFavorite(client, sam, "Bananas")
	args := []string{"app:import-favorites", sam.Email, favoritesFile(t, twoFavorites)}
	question := "Replace 1 favorites of " + sam.Email + " with 2 from the file?"

	client.CommandArgs(args, laraveltest.Answer(question, "no")).AssertFailed()
	client.AssertModelExists(&old).AssertDatabaseCount("items", 1)

	client.CommandArgs(args, laraveltest.Answer(question, "yes")).AssertSuccessful()
	client.AssertModelMissing(&old).AssertDatabaseCount("items", 2)
}

func TestABadImportChangesNothing(t *testing.T) {
	cases := map[string]string{
		"not json":         `nope`,
		"no items":         `{"items": []}`,
		"no name":          `{"items": [{"name": " ", "category": "dairy"}]}`,
		"unknown category": `{"items": [{"name": "Milk", "category": "dairy"}, {"name": "Ball", "category": "toys"}]}`,
	}

	for name, contents := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			sam := client.Create(factories.User)
			old := createFavorite(client, sam, "Bananas")

			client.CommandArgs([]string{"app:import-favorites", "--force", sam.Email, favoritesFile(t, contents)}).AssertFailed()

			client.AssertModelExists(&old).AssertDatabaseCount("items", 1)
		})
	}
}

func TestImportingNeedsAnExistingAccount(t *testing.T) {
	client := tests.New(t)

	client.CommandArgs([]string{"app:import-favorites", "--force", "nobody@example.com", favoritesFile(t, twoFavorites)}).
		AssertFailed().
		AssertErrorOutputContains("no account uses nobody@example.com")

	client.AssertDatabaseCount("items", 0)
}

func TestSettingAPasswordReplacesTheOldOneAndLogsOut(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signUp("sam@example.com")).AssertRedirectToRoute("home")
	client.Get("/").AssertOK()

	client.CommandArgs([]string{"app:set-password", "Sam@Example.com"},
		laraveltest.Answer("New password", "a brand new password"),
		laraveltest.Answer("Repeat the password", "a brand new password"),
	).AssertSuccessful()

	client.Get("/").AssertRedirectToRoute("login")
	client.Post("/login", url.Values{"email": {"sam@example.com"}, "password": {"correct horse battery"}}).
		AssertInvalid("email")
	client.Post("/login", url.Values{"email": {"sam@example.com"}, "password": {"a brand new password"}}).
		AssertOK().AssertAuthenticated()
}

func TestSettingAPasswordNeedsMatchingAnswers(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signUp("sam@example.com"))

	client.CommandArgs([]string{"app:set-password", "sam@example.com"},
		laraveltest.Answer("New password", "a brand new password"),
		laraveltest.Answer("Repeat the password", "something else"),
	).AssertFailed()

	client.Get("/").AssertOK()
}
