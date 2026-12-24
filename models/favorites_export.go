package models

import "time"

// FavoritesExport is the file people download their favorites as, and the one
// app:import-favorites reads. The old app wrote the same format.
type FavoritesExport struct {
	Version   string             `json:"version"`
	Timestamp time.Time          `json:"timestamp"`
	ItemCount int                `json:"itemCount"`
	Items     []ExportedFavorite `json:"items"`
}

type ExportedFavorite struct {
	Name      string    `json:"name"`
	Category  Category  `json:"category"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"createdAt"`
}

func NewFavoritesExport(favorites []Item, at time.Time) FavoritesExport {
	exported := make([]ExportedFavorite, len(favorites))
	for i, item := range favorites {
		exported[i] = ExportedFavorite{
			Name:      item.Name,
			Category:  item.Category,
			Note:      item.Note,
			CreatedAt: item.CreatedAt.UTC(),
		}
	}

	return FavoritesExport{Version: "1.0", Timestamp: at.UTC(), ItemCount: len(exported), Items: exported}
}
