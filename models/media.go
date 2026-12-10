package models

import "net/url"

// MediaAsset représente une illustration disponible
// pour une ressource Battle.net.
type MediaAsset struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	FileDataID int    `json:"file_data_id"`
}

// Media contient les illustrations d'une ressource.
type Media struct {
	ID     int          `json:"id"`
	Assets []MediaAsset `json:"assets"`
}

// IsValidMediaURL vérifie que l'adresse correspond
// à une URL HTTPS absolue sans identifiants intégrés.
func IsValidMediaURL(value string) bool {
	parsedURL, err := url.Parse(value)

	if err != nil {
		return false
	}

	return parsedURL.Scheme == "https" &&
		parsedURL.Hostname() != "" &&
		parsedURL.User == nil
}

// ImageURL retourne en priorité une icône ou un portrait.
// Une chaîne vide est retournée si aucune URL n'est valide.
func (media Media) ImageURL() string {
	preferredKeys := []string{
		"icon",
		"portrait",
		"image",
		"main",
	}

	for _, key := range preferredKeys {
		for _, asset := range media.Assets {
			if asset.Key == key &&
				IsValidMediaURL(asset.Value) {
				return asset.Value
			}
		}
	}

	for _, asset := range media.Assets {
		if IsValidMediaURL(asset.Value) {
			return asset.Value
		}
	}

	return ""
}
