package models

// DefaultFavorites is the favorites list every new account starts with.
func DefaultFavorites(userID int64) []Item {
	defaults := []struct {
		name     string
		category Category
	}{
		{"Bananas", Produce},
		{"Apples", Produce},
		{"Lettuce", Produce},
		{"Tomatoes", Produce},
		{"Milk", Dairy},
		{"Eggs", Dairy},
		{"Cheese", Dairy},
		{"Yogurt", Dairy},
		{"Chicken Breast", Meat},
		{"Ground Beef", Meat},
		{"Bread", Bakery},
		{"Rice", Pantry},
		{"Pasta", Pantry},
		{"Olive Oil", Pantry},
		{"Paper Towels", Household},
		{"Dish Soap", Household},
	}

	items := make([]Item, len(defaults))
	for i, d := range defaults {
		items[i] = Item{UserID: userID, Name: d.name, Category: d.category, ListType: Favorites}
	}

	return items
}
