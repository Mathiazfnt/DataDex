package battlenet

import (
	"DataDex/config"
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

	type raceReference struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	type raceIndex struct {
		Races []raceReference `json:"races"`
	}

	var result raceIndex

	err = client.GetJSON("/data/wow/playable-race/index", &result)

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
