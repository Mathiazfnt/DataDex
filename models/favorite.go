package models

import "time"

const (
	FavoriteTypeRace  string = "race"
	FavoriteTypeClass string = "class"
	FavoriteTypePet   string = "pet"
)

// Favorite représente une ressource enregistrée
// dans la collection partagée des favoris.
type Favorite struct {
	Type    string    `json:"type"`
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	AddedAt time.Time `json:"added_at"`
}

// IsFavoriteType vérifie que le type de ressource
// est pris en charge par le système de favoris.
func IsFavoriteType(resourceType string) bool {
	switch resourceType {
	case FavoriteTypeRace,
		FavoriteTypeClass,
		FavoriteTypePet:
		return true

	default:
		return false
	}
}
