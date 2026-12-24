package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// SetPassword gives an account a new password. Changing it also logs the
// account out everywhere.
type SetPassword struct{}

func (*SetPassword) Name() string        { return "app:set-password" }
func (*SetPassword) Description() string { return "Set a new password for an account" }

func (*SetPassword) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The account's email address", Required: true},
	}
}

func (*SetPassword) Run(ctx context.Context, c *console.Console) error {
	user, err := userByEmail(ctx, c.Args[0])
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "New password", console.Required(), console.Validate(validPassword))
	if err != nil {
		return err
	}

	repeated, err := c.Secret(ctx, "Repeat the password", console.Required())
	if err != nil {
		return err
	}
	if repeated != password {
		return errors.New("the passwords don't match")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &user, db.Values{"password": hashed}); err != nil {
		return err
	}

	c.Successf("Changed the password for %s.", user.Email)

	return nil
}

func validPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 {
		return errors.New("Use at least 8 characters.")
	}
	if len(password) > hash.MaxBytes {
		return fmt.Errorf("Use at most %d bytes.", hash.MaxBytes)
	}

	return nil
}

func userByEmail(ctx context.Context, email string) (models.User, error) {
	user, err := model.Query[models.User]().
		WhereEq("email", strings.ToLower(strings.TrimSpace(email))).
		First(ctx)
	if db.IsNotFound(err) {
		return user, fmt.Errorf("no account uses %s", email)
	}

	return user, err
}
