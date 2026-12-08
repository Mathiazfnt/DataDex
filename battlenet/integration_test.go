package battlenet

import (
	"DataDex/config"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBattleNetIntegration(t *testing.T) {
	var integrationEnabled string = os.Getenv("DATADEX_INTEGRATION_TEST")

	if integrationEnabled != "1" {
		t.Skip("test d'intégration Battle.net désactivé")
	}

	t.Chdir("..")

	cfg, err := config.LoadConfig()

	if err != nil {
		t.Fatalf("impossible de charger la configuration : %v", err)
	}

	var client *Client = NewClient(cfg)

	result, err := client.GetRaceIndex()

	if err != nil {
		t.Fatalf("échec de la récupération des races Battle.net : %v", err)
	}

	var raceCount int = len(result.Races)

	if raceCount == 0 {
		t.Fatal("aucune race retournée par l'API Battle.net")
	}

	t.Logf("%d races récupérées depuis Battle.net", raceCount)

	for _, race := range result.Races {
		if race.ID <= 0 || race.Name == "" {
			t.Error("une race contient des données invalides")
			continue
		}

		t.Logf("ID : %d | Nom : %s", race.ID, race.Name)
	}
}

func TestBattleNetRaceDetailsIntegration(t *testing.T) {
	var integrationEnabled string = os.Getenv("DATADEX_INTEGRATION_TEST")

	if integrationEnabled != "1" {
		t.Skip("test d'intégration Battle.net désactivé")
	}

	t.Chdir("..")

	cfg, err := config.LoadConfig()

	if err != nil {
		t.Fatalf("impossible de charger la configuration : %v", err)
	}

	var client *Client = NewClient(cfg)

	var raceIDs []int = []int{1, 2, 24, 25, 26, 29}

	for _, raceID := range raceIDs {
		var endpoint string = fmt.Sprintf("/data/wow/playable-race/%d", raceID)
		var result json.RawMessage

		err = client.GetJSON(endpoint, &result)

		if err != nil {
			t.Errorf("impossible de récupérer la race %d : %v", raceID, err)
			continue
		}

		var formattedJSON []byte

		formattedJSON, err = json.MarshalIndent(result, "", "    ")

		if err != nil {
			t.Errorf("impossible de formater les données de la race %d : %v", raceID, err)
			continue
		}

		t.Logf("Données de la race %d :\n%s", raceID, string(formattedJSON))
	}
}
