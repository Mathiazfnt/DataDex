package battlenet

import (
	"DataDex/models"
	"encoding/json"
	"fmt"
	"testing"
)

// TestBattleNetClassDetailsIntegration analyse l'index
// et les détails de toutes les classes disponibles.
func TestBattleNetClassDetailsIntegration(t *testing.T) {
	client := newDiscoveryClient(t)

	rawIndex := fetchDiscoveryJSON(
		t,
		client,
		"/data/wow/playable-class/index",
	)

	logDiscoveryJSON(t, "Index des classes", rawIndex)

	type classIndex struct {
		Classes []models.ResourceReference `json:"classes"`
	}

	var index classIndex

	err := json.Unmarshal(rawIndex, &index)

	if err != nil {
		t.Fatalf(
			"impossible de décoder l'index des classes : %v",
			err,
		)
	}

	validateDiscoveryReferences(t, index.Classes)

	t.Logf(
		"Nombre total de classes : %d",
		len(index.Classes),
	)

	for _, class := range index.Classes {
		t.Logf(
			"ID : %d | Nom : %s",
			class.ID,
			class.Name,
		)
	}

	for _, class := range index.Classes {
		t.Run(
			fmt.Sprintf("class_%d", class.ID),
			func(t *testing.T) {
				endpoint := fmt.Sprintf(
					"/data/wow/playable-class/%d",
					class.ID,
				)

				result := fetchDiscoveryJSON(
					t,
					client,
					endpoint,
				)

				logDiscoveryJSON(
					t,
					fmt.Sprintf(
						"Données de la classe %d - %s",
						class.ID,
						class.Name,
					),
					result,
				)

				validateDiscoveryResource(
					t,
					result,
					class.ID,
				)
			},
		)
	}

	t.Log("========== FIN DE L'ANALYSE DES CLASSES ==========")
}
