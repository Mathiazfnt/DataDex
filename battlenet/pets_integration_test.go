package battlenet

import (
	"DataDex/models"
	"encoding/json"
	"fmt"
	"testing"
)

// TestBattleNetPetDetailsIntegration analyse l'index
// des mascottes ainsi qu'un échantillon de leurs détails.
func TestBattleNetPetDetailsIntegration(t *testing.T) {
	client := newDiscoveryClient(t)

	rawIndex := fetchDiscoveryJSON(
		t,
		client,
		"/data/wow/pet/index",
	)

	type petIndex struct {
		Pets []models.ResourceReference `json:"pets"`
	}

	var index petIndex

	err := json.Unmarshal(rawIndex, &index)

	if err != nil {
		t.Fatalf(
			"impossible de décoder l'index des mascottes : %v",
			err,
		)
	}

	validateDiscoveryReferences(t, index.Pets)

	petCount := len(index.Pets)

	t.Log("========== INDEX DES MASCOTTES ==========")

	t.Logf(
		"Nombre total de mascottes : %d",
		petCount,
	)

	t.Logf(
		"Taille de la réponse JSON : %d octets",
		len(rawIndex),
	)

	// Affichage d'un aperçu de l'index.
	previewCount := min(20, petCount)

	for index := 0; index < previewCount; index++ {
		pet := indexPetReference(index, rawIndex, t)

		t.Logf(
			"ID : %d | Nom : %s",
			pet.ID,
			pet.Name,
		)
	}

	// Sélection de dix ressources réparties dans l'index.
	sampleCount := min(10, petCount)

	selectedPets := make(
		[]models.ResourceReference,
		0,
		sampleCount,
	)

	if sampleCount == 1 {
		selectedPets = append(
			selectedPets,
			index.Pets[0],
		)
	} else {
		for i := 0; i < sampleCount; i++ {
			position := i * (petCount - 1) / (sampleCount - 1)

			selectedPets = append(
				selectedPets,
				index.Pets[position],
			)
		}
	}

	t.Log("========== MASCOTTES SÉLECTIONNÉES ==========")

	for _, pet := range selectedPets {
		t.Logf(
			"ID : %d | Nom : %s",
			pet.ID,
			pet.Name,
		)
	}

	for _, pet := range selectedPets {
		t.Run(
			fmt.Sprintf("pet_%d", pet.ID),
			func(t *testing.T) {
				endpoint := fmt.Sprintf(
					"/data/wow/pet/%d",
					pet.ID,
				)

				result := fetchDiscoveryJSON(
					t,
					client,
					endpoint,
				)

				logDiscoveryJSON(
					t,
					fmt.Sprintf(
						"Données de la mascotte %d - %s",
						pet.ID,
						pet.Name,
					),
					result,
				)

				validateDiscoveryResource(
					t,
					result,
					pet.ID,
				)
			},
		)
	}

	t.Log("========== FIN DE L'ANALYSE DES MASCOTTES ==========")
}

// indexPetReference extrait une référence
// à partir de l'index JSON des mascottes.
func indexPetReference(
	position int,
	rawIndex json.RawMessage,
	t *testing.T,
) models.ResourceReference {
	t.Helper()

	var index struct {
		Pets []models.ResourceReference `json:"pets"`
	}

	err := json.Unmarshal(rawIndex, &index)

	if err != nil {
		t.Fatal(err)
	}

	if position < 0 || position >= len(index.Pets) {
		t.Fatalf("position invalide : %d", position)
	}

	return index.Pets[position]
}
