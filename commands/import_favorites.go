package commands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ImportFavorites replaces an account's favorites with the ones in an export file.
type ImportFavorites struct {
	force bool
}

func (*ImportFavorites) Name() string { return "app:import-favorites" }
func (*ImportFavorites) Description() string {
	return "Replace an account's favorites with the ones in an export file"
}

func (*ImportFavorites) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The account's email address", Required: true},
		{Name: "FILE", Description: "The exported favorites, as JSON", Required: true},
	}
}

func (i *ImportFavorites) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&i.force, "force", false, "Replace the favorites without asking")
}

func (i *ImportFavorites) Run(ctx context.Context, c *console.Console) error {
	favorites, err := readFavorites(c.Args[1])
	if err != nil {
		return err
	}

	user, err := userByEmail(ctx, c.Args[0])
	if err != nil {
		return err
	}

	existing := model.Query[models.Item]().
		Scope(models.OwnedBy(&user)).
		Scope(models.OnList(models.Favorites))
	count, err := existing.Count(ctx)
	if err != nil {
		return err
	}

	if !i.force {
		question := fmt.Sprintf("Replace %d favorites of %s with %d from the file?", count, user.Email, len(favorites))
		confirmed, err := c.Confirm(ctx, question, false)
		if err != nil {
			return err
		}
		if !confirmed {
			c.Warn("Nothing was changed.")

			return console.Exit(1)
		}
	}

	for n := range favorites {
		favorites[n].UserID = user.ID
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.Item]().
			Scope(models.OwnedBy(&user)).
			Scope(models.OnList(models.Favorites)).
			Delete(ctx)
		if err != nil {
			return err
		}

		return model.CreateMany(ctx, favorites)
	})
	if err != nil {
		return err
	}

	c.Successf("Imported %d favorites for %s.", len(favorites), user.Email)

	return nil
}

// readFavorites checks the whole file before anything is replaced.
func readFavorites(path string) ([]models.Item, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var export struct {
		Items []struct {
			Name      string          `json:"name"`
			Category  models.Category `json:"category"`
			Note      string          `json:"note"`
			CreatedAt time.Time       `json:"createdAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(contents, &export); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if len(export.Items) == 0 {
		return nil, errors.New("the file has no favorites in it")
	}

	favorites := make([]models.Item, len(export.Items))
	for n, item := range export.Items {
		name, note := strings.TrimSpace(item.Name), strings.TrimSpace(item.Note)
		switch {
		case name == "" || utf8.RuneCountInString(name) > 255:
			return nil, fmt.Errorf("favorite %d: the name must be 1 to 255 characters", n+1)
		case !slices.Contains(models.Categories, item.Category):
			return nil, fmt.Errorf("favorite %d (%s): unknown category %q", n+1, name, item.Category)
		case utf8.RuneCountInString(note) > 1000:
			return nil, fmt.Errorf("favorite %d (%s): the note is over 1000 characters", n+1, name)
		}

		favorites[n] = models.Item{
			Name:      name,
			Category:  item.Category,
			ListType:  models.Favorites,
			CreatedAt: item.CreatedAt,
		}
		if note != "" {
			favorites[n].Note = &note
		}
	}

	return favorites, nil
}
