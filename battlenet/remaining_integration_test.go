package battlenet

import (
	"DataDex/config"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestBattleNetRemainingIntegration vérifie les mascottes
// et les médias auprès du véritable serveur Blizzard.
func TestBattleNetRemainingIntegration(t *testing.T) {
	if testing.Short() ||
		os.Getenv("DATADEX_INTEGRATION_TEST") != "1" {
		t.Skip("test d'intégration Battle.net désactivé")
	}

	t.Chdir("..")

	cfg, err := config.LoadConfig()

	if err != nil {
		t.Fatalf("configuration invalide : %v", err)
	}

	client := NewClient(cfg)

	// ==================================================
	// INDEX DES MASCOTTES
	// ==================================================

	petIndex, err := client.GetPetIndex()

	if err != nil {
		t.Fatalf("impossible de récupérer les mascottes : %v", err)
	}

	petCount := len(petIndex.Pets)

	if petCount == 0 {
		t.Fatal("aucune mascotte retournée")
	}

	t.Log("========== INDEX DES MASCOTTES ==========")
	t.Logf("Nombre total de mascottes : %d", petCount)

	seenIDs := make(map[int]bool)

	for _, pet := range petIndex.Pets {
		if pet.ID <= 0 {
			t.Errorf("identifiant invalide : %d", pet.ID)
		}

		if strings.TrimSpace(pet.Name) == "" {
			t.Errorf("nom manquant pour la mascotte %d", pet.ID)
		}

		if seenIDs[pet.ID] {
			t.Errorf("identifiant dupliqué : %d", pet.ID)
		}

		seenIDs[pet.ID] = true
	}

	// ==================================================
	// DÉTAILS DES MASCOTTES
	// ==================================================

	sampleCount := min(5, petCount)

	var petMediaCount int

	for i := 0; i < sampleCount; i++ {
		position := 0

		if sampleCount > 1 {
			position = i * (petCount - 1) / (sampleCount - 1)
		}

		reference := petIndex.Pets[position]

		t.Run(fmt.Sprintf("pet_%d", reference.ID), func(t *testing.T) {
			pet, err := client.GetPet(reference.ID)

			if err != nil {
				t.Fatal(err)
			}

			if pet.ID != reference.ID {
				t.Error("identifiant de mascotte incohérent")
			}

			if strings.TrimSpace(pet.Name) == "" {
				t.Error("nom manquant")
			}

			t.Logf("ID : %d", pet.ID)
			t.Logf("Nom : %s", pet.Name)
			t.Logf("Famille : %s", pet.BattlePetType.Name)
			t.Logf("Source : %s", pet.Source.Name)
			t.Logf("Capturable : %t", pet.IsCapturable)
			t.Logf("Échangeable : %t", pet.IsTradable)
			t.Logf("Combattante : %t", pet.IsBattlePet)
			t.Logf("Alliance uniquement : %t", pet.IsAllianceOnly)
			t.Logf("Horde uniquement : %t", pet.IsHordeOnly)
			t.Logf("Nombre de capacités : %d", len(pet.Abilities))

			for _, ability := range pet.Abilities {
				t.Logf(
					"Capacité %d : %s | Niveau : %d | Slot : %d",
					ability.Ability.ID,
					ability.Ability.Name,
					ability.RequiredLevel,
					ability.Slot,
				)
			}

			if pet.Media == nil {
				t.Log("Aucune référence média disponible")
				return
			}

			media, err := client.GetPetMedia(pet.Media.ID)

			if err != nil {
				t.Errorf("récupération du média impossible : %v", err)
				return
			}

			if media.ID != pet.Media.ID {
				t.Error("identifiant de média incohérent")
			}

			if media.ImageURL() == "" {
				t.Log("Aucune illustration valide disponible")
			} else {
				petMediaCount++
				t.Logf("Média valide : %d assets", len(media.Assets))
			}
		})
	}

	// ==================================================
	// MÉDIAS DES CLASSES
	// ==================================================

	classIndex, err := client.GetClassIndex()

	if err != nil {
		t.Fatalf("impossible de récupérer les classes : %v", err)
	}

	if len(classIndex.Classes) == 0 {
		t.Fatal("aucune classe retournée")
	}

	t.Log("========== MÉDIAS DES CLASSES ==========")
	t.Logf("Nombre total de classes : %d", len(classIndex.Classes))

	classSampleCount := min(3, len(classIndex.Classes))

	var classMediaCount int

	for i := 0; i < classSampleCount; i++ {
		reference := classIndex.Classes[i]

		t.Run(fmt.Sprintf("class_media_%d", reference.ID), func(t *testing.T) {
			class, err := client.GetClass(reference.ID)

			if err != nil {
				t.Fatal(err)
			}

			if class.Media == nil {
				t.Logf("Classe %s : aucun média disponible", class.Name)
				return
			}

			media, err := client.GetClassMedia(class.Media.ID)

			if err != nil {
				t.Fatal(err)
			}

			if media.ID != class.Media.ID {
				t.Error("identifiant de média incohérent")
			}

			if media.ImageURL() == "" {
				t.Logf("Classe %s : aucune illustration valide", class.Name)
			} else {
				classMediaCount++

				t.Logf(
					"Classe %s : %d assets disponibles",
					class.Name,
					len(media.Assets),
				)
			}
		})
	}

	// ==================================================
	// STATISTIQUES
	// ==================================================

	t.Log("========== STATISTIQUES ==========")

	t.Logf("Nombre total de mascottes : %d", petCount)
	t.Logf("Mascottes analysées : %d", sampleCount)
	t.Logf("Médias de mascottes valides : %d", petMediaCount)
	t.Logf("Classes analysées : %d", classSampleCount)
	t.Logf("Médias de classes valides : %d", classMediaCount)

	if petMediaCount == 0 {
		t.Log("ATTENTION : aucun média de mascotte vérifié positivement")
	}

	if classMediaCount == 0 {
		t.Log("ATTENTION : aucun média de classe vérifié positivement")
	}
}
