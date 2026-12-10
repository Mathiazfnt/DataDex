package battlenet

import (
	"DataDex/config"
	"DataDex/models"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// newDiscoveryClient initialise un client Battle.net
// pour les tests d'intégration exploratoires.
func newDiscoveryClient(t *testing.T) *Client {
	t.Helper()

	if os.Getenv("DATADEX_INTEGRATION_TEST") != "1" {
		t.Skip("test d'intégration Battle.net désactivé")
	}

	t.Chdir("..")

	cfg, err := config.LoadConfig()

	if err != nil {
		t.Fatalf(
			"impossible de charger la configuration : %v",
			err,
		)
	}

	return NewClient(cfg)
}

// fetchDiscoveryJSON récupère une réponse JSON brute
// depuis un endpoint Battle.net.
func fetchDiscoveryJSON(
	t *testing.T,
	client *Client,
	endpoint string,
) json.RawMessage {
	t.Helper()

	var result json.RawMessage

	err := client.GetJSON(endpoint, &result)

	if err != nil {
		t.Fatalf(
			"impossible de récupérer %s : %v",
			endpoint,
			err,
		)
	}

	if len(result) == 0 || string(result) == "null" {
		t.Fatalf(
			"réponse vide pour l'endpoint %s",
			endpoint,
		)
	}

	return result
}

// logDiscoveryJSON affiche une réponse JSON formatée
// afin de faciliter son analyse.
func logDiscoveryJSON(
	t *testing.T,
	label string,
	result json.RawMessage,
) {
	t.Helper()

	formattedJSON, err := json.MarshalIndent(
		result,
		"",
		"    ",
	)

	if err != nil {
		t.Fatalf(
			"impossible de formater la réponse JSON : %v",
			err,
		)
	}

	t.Logf("%s :\n%s", label, string(formattedJSON))
}

// validateDiscoveryReferences vérifie les identifiants
// et les noms des ressources présentes dans un index.
func validateDiscoveryReferences(
	t *testing.T,
	references []models.ResourceReference,
) {
	t.Helper()

	if len(references) == 0 {
		t.Fatal("aucune ressource retournée")
	}

	seenIDs := make(map[int]bool)

	for index, reference := range references {
		if reference.ID <= 0 {
			t.Errorf(
				"identifiant invalide à l'index %d : %d",
				index,
				reference.ID,
			)
		}

		if strings.TrimSpace(reference.Name) == "" {
			t.Errorf(
				"nom manquant pour la ressource %d",
				reference.ID,
			)
		}

		if seenIDs[reference.ID] {
			t.Errorf(
				"identifiant dupliqué : %d",
				reference.ID,
			)
		}

		seenIDs[reference.ID] = true
	}

	if t.Failed() {
		t.FailNow()
	}
}

// validateDiscoveryResource vérifie l'identifiant
// et le nom d'une ressource détaillée.
func validateDiscoveryResource(
	t *testing.T,
	result json.RawMessage,
	expectedID int,
) {
	t.Helper()

	var reference models.ResourceReference

	err := json.Unmarshal(result, &reference)

	if err != nil {
		t.Fatalf(
			"impossible de décoder la ressource : %v",
			err,
		)
	}

	if reference.ID != expectedID {
		t.Errorf(
			"identifiant attendu : %d, obtenu : %d",
			expectedID,
			reference.ID,
		)
	}

	if strings.TrimSpace(reference.Name) == "" {
		t.Error("le nom de la ressource est manquant")
	}
}
