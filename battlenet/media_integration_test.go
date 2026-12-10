package battlenet

import (
	"DataDex/models"
	"encoding/json"
	"fmt"
	"testing"
)

// TestBattleNetMediaIntegration analyse les médias
// associés aux classes et aux mascottes.
func TestBattleNetMediaIntegration(t *testing.T) {
	client := newDiscoveryClient(t)

	type mediaTestCase struct {
		name     string
		endpoint string
	}

	tests := []mediaTestCase{
		{
			name:     "class_warrior",
			endpoint: "/data/wow/media/playable-class/1",
		},
		{
			name:     "class_paladin",
			endpoint: "/data/wow/media/playable-class/2",
		},
		{
			name:     "class_mage",
			endpoint: "/data/wow/media/playable-class/8",
		},
		{
			name:     "class_demon_hunter",
			endpoint: "/data/wow/media/playable-class/12",
		},
	}

	// Récupération des identifiants réels des mascottes.
	rawIndex := fetchDiscoveryJSON(
		t,
		client,
		"/data/wow/pet/index",
	)

	var index struct {
		Pets []models.ResourceReference `json:"pets"`
	}

	err := json.Unmarshal(rawIndex, &index)

	if err != nil {
		t.Fatalf(
			"impossible de décoder l'index des mascottes : %v",
			err,
		)
	}

	validateDiscoveryReferences(t, index.Pets)

	sampleCount := min(3, len(index.Pets))

	for i := 0; i < sampleCount; i++ {
		pet := index.Pets[i]

		tests = append(
			tests,
			mediaTestCase{
				name: fmt.Sprintf(
					"pet_%d",
					pet.ID,
				),
				endpoint: fmt.Sprintf(
					"/data/wow/media/pet/%d",
					pet.ID,
				),
			},
		)
	}

	for _, test := range tests {
		t.Run(
			test.name,
			func(t *testing.T) {
				result := fetchDiscoveryJSON(
					t,
					client,
					test.endpoint,
				)

				logDiscoveryJSON(
					t,
					fmt.Sprintf(
						"Média %s",
						test.name,
					),
					result,
				)

				var response map[string]json.RawMessage

				err := json.Unmarshal(
					result,
					&response,
				)

				if err != nil {
					t.Fatalf(
						"réponse média invalide : %v",
						err,
					)
				}

				if len(response) == 0 {
					t.Error("la réponse média est vide")
				}

				if assets, exists := response["assets"]; exists {
					logDiscoveryJSON(
						t,
						"Assets disponibles",
						assets,
					)
				} else {
					t.Log(
						"aucun champ assets présent dans la réponse",
					)
				}
			},
		)
	}

	t.Log("========== FIN DE L'ANALYSE DES MÉDIAS ==========")
}
