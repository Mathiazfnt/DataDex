package battlenet

import (
	"DataDex/models"
	"fmt"
	"strings"
)

// GetClassIndex récupère et valide l'index
// des classes disponibles dans Battle.net.
func (client *Client) GetClassIndex() (models.ClassIndex, error) {
	const endpoint string = "/data/wow/playable-class/index"

	var result models.ClassIndex
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.ClassIndex{}, fmt.Errorf(
			"impossible de récupérer l'index des classes : %w",
			err,
		)
	}

	if len(result.Classes) == 0 {
		return models.ClassIndex{}, fmt.Errorf(
			"l'index des classes Battle.net est vide",
		)
	}

	var seenIDs map[int]bool = make(map[int]bool)

	for index, class := range result.Classes {
		if class.ID <= 0 {
			return models.ClassIndex{}, fmt.Errorf(
				"identifiant de classe invalide à l'index %d",
				index,
			)
		}

		if strings.TrimSpace(class.Name) == "" {
			return models.ClassIndex{}, fmt.Errorf(
				"nom manquant pour la classe d'identifiant %d",
				class.ID,
			)
		}

		if seenIDs[class.ID] {
			return models.ClassIndex{}, fmt.Errorf(
				"identifiant de classe dupliqué : %d",
				class.ID,
			)
		}

		seenIDs[class.ID] = true
	}

	return result, nil
}

// GetClass récupère les informations détaillées
// d'une classe à partir de son identifiant.
func (client *Client) GetClass(id int) (models.Class, error) {
	if id <= 0 {
		return models.Class{}, fmt.Errorf(
			"identifiant de classe invalide : %d",
			id,
		)
	}

	var endpoint string = fmt.Sprintf(
		"/data/wow/playable-class/%d",
		id,
	)

	var result models.Class
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.Class{}, fmt.Errorf(
			"impossible de récupérer la classe %d : %w",
			id,
			err,
		)
	}

	if result.ID != id {
		return models.Class{}, fmt.Errorf(
			"identifiant de classe incorrect : attendu %d, obtenu %d",
			id,
			result.ID,
		)
	}

	if strings.TrimSpace(result.Name) == "" {
		return models.Class{}, fmt.Errorf(
			"nom manquant pour la classe %d",
			id,
		)
	}

	// Validation du type de puissance, lorsqu'il est présent.
	if result.PowerType != nil {
		if result.PowerType.ID < 0 ||
			strings.TrimSpace(result.PowerType.Name) == "" {
			return models.Class{}, fmt.Errorf(
				"type de puissance invalide pour la classe %d",
				id,
			)
		}
	}

	// Validation des spécialisations.
	var seenIDs map[int]bool = make(map[int]bool)

	for index, specialization := range result.Specializations {
		if specialization.ID <= 0 ||
			strings.TrimSpace(specialization.Name) == "" {
			return models.Class{}, fmt.Errorf(
				"spécialisation invalide à l'index %d pour la classe %d",
				index,
				id,
			)
		}

		if seenIDs[specialization.ID] {
			return models.Class{}, fmt.Errorf(
				"spécialisation dupliquée %d pour la classe %d",
				specialization.ID,
				id,
			)
		}

		seenIDs[specialization.ID] = true
	}

	// Validation de la référence du média.
	if result.Media != nil && result.Media.ID <= 0 {
		return models.Class{}, fmt.Errorf(
			"identifiant de média invalide pour la classe %d",
			id,
		)
	}

	return result, nil
}

// GetAllClasses récupère le catalogue complet des classes
// avec leurs informations détaillées.
func (client *Client) GetAllClasses() ([]models.Class, error) {
	var classIndex models.ClassIndex
	var err error

	classIndex, err = client.GetClassIndex()

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de récupérer la liste des classes : %w",
			err,
		)
	}

	var classes []models.Class = make(
		[]models.Class,
		0,
		len(classIndex.Classes),
	)

	for _, reference := range classIndex.Classes {
		var class models.Class

		class, err = client.GetClass(reference.ID)

		if err != nil {
			return nil, fmt.Errorf(
				"impossible de récupérer les détails de la classe %d : %w",
				reference.ID,
				err,
			)
		}

		classes = append(classes, class)
	}

	return classes, nil
}
