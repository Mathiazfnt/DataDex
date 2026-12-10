package battlenet

import (
	"DataDex/models"
	"fmt"
	"testing"
)

// TestBattleNetPetDetailsIntegration analyse l'index
// des mascottes ainsi qu'un échantillon de leurs détails.
func TestBattleNetPetDetailsIntegration(t *testing.T) {
	client := newDiscoveryClient(t)

	index, err := client.GetPetIndex()
	if err != nil {
		t.Fatal(err)
	}

	petCount := len(index.Pets)

	t.Log("========== INDEX DES MASCOTTES ==========")

	t.Logf(
		"Nombre total de mascottes : %d",
		petCount,
	)

	// Affichage d'un aperçu de l'index.
	previewCount := min(20, petCount)

	for _, pet := range index.Pets[:previewCount] {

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
