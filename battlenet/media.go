package battlenet

import (
	"DataDex/models"
	"fmt"
	"strings"
)

// getMedia récupère et valide les illustrations
// associées à une ressource.
func (client *Client) getMedia(resourceType string, id int) (models.Media, error) {
	if id <= 0 {
		return models.Media{}, fmt.Errorf(
			"identifiant de média invalide : %d",
			id,
		)
	}

	switch resourceType {
	case "playable-class", "pet":
		// Types de médias autorisés.

	default:
		return models.Media{}, fmt.Errorf(
			"type de média non autorisé : %s",
			resourceType,
		)
	}

	var endpoint string = fmt.Sprintf(
		"/data/wow/media/%s/%d",
		resourceType,
		id,
	)

	var result models.Media
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.Media{}, fmt.Errorf(
			"impossible de récupérer le média %s/%d : %w",
			resourceType,
			id,
			err,
		)
	}

	if result.ID != id {
		return models.Media{}, fmt.Errorf(
			"identifiant de média incorrect : attendu %d, obtenu %d",
			id,
			result.ID,
		)
	}

	// Conservation des illustrations valides uniquement.
	var validAssets []models.MediaAsset = make(
		[]models.MediaAsset,
		0,
		len(result.Assets),
	)

	for _, asset := range result.Assets {
		if strings.TrimSpace(asset.Key) == "" {
			continue
		}

		if !models.IsValidMediaURL(asset.Value) {
			continue
		}

		validAssets = append(validAssets, asset)
	}

	result.Assets = validAssets

	return result, nil
}

// GetClassMedia récupère les illustrations
// associées à une classe.
func (client *Client) GetClassMedia(id int) (models.Media, error) {
	return client.getMedia("playable-class", id)
}

// GetPetMedia récupère les illustrations
// associées à une mascotte.
func (client *Client) GetPetMedia(id int) (models.Media, error) {
	return client.getMedia("pet", id)
}
