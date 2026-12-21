package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func signUp(email string) url.Values {
	return url.Values{
		"name":        {"Sam Shopper"},
		"email":       {email},
		"password":    {"correct horse battery"},
		"invite_code": {"test-invite-code"},
	}
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirectToRoute("login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestVisitorsCanRegisterWithTheInviteCode(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", signUp("sam@example.com")).AssertRedirectToRoute("home").AssertAuthenticated()

	client.AssertDatabaseHas("users", map[string]any{"email": "sam@example.com", "name": "Sam Shopper"})
	client.Get("/").AssertOK().AssertInertia("Items/Index").AssertProp("auth.user.email", "sam@example.com")
}

func TestNewAccountsStartWithTheDefaultFavorites(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", signUp("sam@example.com")).AssertRedirectToRoute("home")

	client.AssertDatabaseCount("items", 16)
	client.AssertDatabaseHas("items", map[string]any{"name": "Chicken Breast", "category": "meat", "list_type": "favorites"})
	client.Get("/").AssertPropCount("items", 16)
}

func TestRegistrationNeedsTheRightInviteCode(t *testing.T) {
	client := tests.New(t)
	form := signUp("sam@example.com")
	form.Set("invite_code", "wrong")

	client.Post("/register", form).AssertInvalid("invite_code").AssertGuest()

	client.AssertDatabaseCount("users", 0)
	client.AssertDatabaseCount("items", 0)
}

func TestRegistrationIsClosedWhenNoInviteCodeIsConfigured(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"REGISTRATION_CODE": ""}))

	client.Post("/register", signUp("sam@example.com")).AssertInvalid("invite_code")

	client.AssertDatabaseCount("users", 0)
}

func TestRegistrationRejectsATakenEmailAndAWeakPassword(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)
	form := signUp(existing.Email)
	form.Set("password", "short")

	client.Post("/register", form).AssertInvalid("email", "password")

	client.AssertDatabaseCount("users", 1)
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("home").
		AssertAuthenticatedAs(&user)
	client.Get("/").AssertOK()

	client.Post("/logout", url.Values{}).AssertRedirectToRoute("login").AssertGuest()
	client.Get("/").AssertRedirectToRoute("login")
}

// Sessions lapse after two idle hours, so staying signed in relies on the remember cookie.
func TestPeopleStayLoggedInAfterTheirSessionExpires(t *testing.T) {
	ways := map[string]func(*laraveltest.Client){
		"after registering": func(client *laraveltest.Client) {
			client.Post("/register", signUp("sam@example.com")).AssertRedirectToRoute("home")
		},
		"after logging in": func(client *laraveltest.Client) {
			user := client.Create(factories.User)
			client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
				AssertRedirectToRoute("home")
		},
	}

	for name, signIn := range ways {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			signIn(client)

			client.Travel(3 * time.Hour)

			client.Get("/").AssertOK().AssertInertia("Items/Index")
		})
	}
}

func TestAWrongPasswordDoesNotLogTheUserIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"not-it"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoggedInUsersSkipTheGuestPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirectToRoute("home")
}
