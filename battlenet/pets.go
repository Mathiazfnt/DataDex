package battlenet

import (
	"DataDex/models"
	"fmt"
	"strings"
)

// GetPetIndex récupère et valide l'index complet
// des mascottes disponibles dans Battle.net.
func (client *Client) GetPetIndex() (models.PetIndex, error) {
	const endpoint string = "/data/wow/pet/index"

	var result models.PetIndex
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.PetIndex{}, fmt.Errorf(
			"impossible de récupérer l'index des mascottes : %w",
			err,
		)
	}

	if len(result.Pets) == 0 {
		return models.PetIndex{}, fmt.Errorf(
			"l'index des mascottes Battle.net est vide",
		)
	}

	var seenIDs map[int]bool = make(
		map[int]bool,
		len(result.Pets),
	)

	// Certaines entrées Blizzard n'ont pas de nom pour la langue demandée.
	// Elles ne sont pas affichables, mais ne doivent pas bloquer le catalogue.
	namedPets := result.Pets[:0]
	for index, pet := range result.Pets {
		if pet.ID <= 0 {
			return models.PetIndex{}, fmt.Errorf("identifiant de mascotte invalide à l'index %d", index)
		}
		if seenIDs[pet.ID] {
			return models.PetIndex{}, fmt.Errorf("identifiant de mascotte dupliqué : %d", pet.ID)
		}
		seenIDs[pet.ID] = true
		if strings.TrimSpace(pet.Name) != "" {
			namedPets = append(namedPets, pet)
		}
	}
	if len(namedPets) == 0 {
		return models.PetIndex{}, fmt.Errorf("nom manquant pour toutes les mascottes de l'index")
	}
	result.Pets = namedPets

	return result, nil
}

// GetPet récupère les informations détaillées
// d'une mascotte à partir de son identifiant.
func (client *Client) GetPet(id int) (models.Pet, error) {
	if id <= 0 {
		return models.Pet{}, fmt.Errorf(
			"identifiant de mascotte invalide : %d",
			id,
		)
	}

	var endpoint string = fmt.Sprintf(
		"/data/wow/pet/%d",
		id,
	)

	var result models.Pet
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.Pet{}, fmt.Errorf(
			"impossible de récupérer la mascotte %d : %w",
			id,
			err,
		)
	}

	if result.ID != id {
		return models.Pet{}, fmt.Errorf(
			"identifiant de mascotte incorrect : attendu %d, obtenu %d",
			id,
			result.ID,
		)
	}

	if strings.TrimSpace(result.Name) == "" {
		return models.Pet{}, fmt.Errorf(
			"nom manquant pour la mascotte %d",
			id,
		)
	}

	// Validation des capacités lorsqu'elles sont disponibles.
	for index, ability := range result.Abilities {
		if ability.Ability.ID <= 0 ||
			strings.TrimSpace(ability.Ability.Name) == "" {
			return models.Pet{}, fmt.Errorf(
				"capacité invalide à l'index %d pour la mascotte %d",
				index,
				id,
			)
		}

		if ability.Slot < 0 || ability.RequiredLevel < 0 {
			return models.Pet{}, fmt.Errorf(
				"niveau ou emplacement invalide pour la capacité %d",
				ability.Ability.ID,
			)
		}
	}

	// Validation du média lorsqu'il est disponible.
	if result.Media != nil && result.Media.ID <= 0 {
		return models.Pet{}, fmt.Errorf(
			"identifiant de média invalide pour la mascotte %d",
			id,
		)
	}

	return result, nil
}
