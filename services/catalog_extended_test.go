package services

import (
	"DataDex/battlenet"
	"DataDex/config"
	"DataDex/models"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"time"
)

// extendedCatalogState contient les compteurs
// et les erreurs simulées pour chaque endpoint.
type extendedCatalogState struct {
	mutex    sync.Mutex
	requests map[string]int
	failures map[string]bool
}

func (state *extendedCatalogState) count(path string) int {
	state.mutex.Lock()
	defer state.mutex.Unlock()

	return state.requests[path]
}

func (state *extendedCatalogState) setFailure(path string, value bool) {
	state.mutex.Lock()
	defer state.mutex.Unlock()

	state.failures[path] = value
}

func (state *extendedCatalogState) record(path string) bool {
	state.mutex.Lock()
	defer state.mutex.Unlock()

	state.requests[path]++

	return state.failures[path]
}

func newExtendedCatalogTestService(
	t *testing.T,
	ttl time.Duration,
) (*CatalogService, *extendedCatalogState) {
	t.Helper()

	state := &extendedCatalogState{
		requests: make(map[string]int),
		failures: make(map[string]bool),
	}

	responses := map[string]string{
		"/data/wow/playable-race/index": `{
			"races":[{"id":1,"name":"Humain"}]
		}`,

		"/data/wow/playable-race/1": `{
			"id":1,
			"name":"Humain",
			"gender_name":{"male":"Humain","female":"Humaine"},
			"faction":{"type":"ALLIANCE","name":"Alliance"},
			"is_selectable":true,
			"is_allied_race":false,
			"playable_classes":[{"id":1,"name":"Guerrier"}],
			"racial_spells":[{"id":20598,"name":"L'esprit humain"}]
		}`,

		"/data/wow/playable-class/index": `{
			"classes":[
				{"id":1,"name":"Guerrier"},
				{"id":8,"name":"Mage"}
			]
		}`,

		"/data/wow/playable-class/1": `{
			"id":1,
			"name":"Guerrier",
			"gender_name":{"male":"Guerrier","female":"Guerrière"},
			"power_type":{"id":1,"name":"Rage"},
			"specializations":[{"id":71,"name":"Armes"}],
			"media":{"id":1}
		}`,

		"/data/wow/playable-class/8": `{
			"id":8,
			"name":"Mage",
			"gender_name":{"male":"Mage","female":"Mage"},
			"power_type":{"id":0,"name":"Mana"},
			"specializations":[{"id":62,"name":"Arcanes"}],
			"media":{"id":8}
		}`,

		"/data/wow/pet/index": `{
			"pets":[
				{"id":39,"name":"Chat"},
				{"id":40,"name":"Chien"}
			]
		}`,

		"/data/wow/pet/39": `{
			"id":39,
			"name":"Chat",
			"description":"Description du chat.",
			"battle_pet_type":{"id":8,"type":"BEAST","name":"Bête"},
			"source":{"type":"VENDOR","name":"Vendeur"},
			"is_capturable":true,
			"is_tradable":true,
			"is_battlepet":true,
			"abilities":[
				{
					"ability":{"id":110,"name":"Morsure"},
					"slot":0,
					"required_level":1
				}
			],
			"creature":{"id":100,"name":"Chat"},
			"media":{"id":39}
		}`,

		"/data/wow/pet/40": `{
			"id":40,
			"name":"Chien",
			"description":"Description du chien.",
			"media":{"id":40}
		}`,

		"/data/wow/media/playable-class/1": `{
			"id":1,
			"assets":[
				{"key":"icon","value":"https://example.com/class.png"}
			]
		}`,

		"/data/wow/media/playable-class/39": `{
			"id":39,
			"assets":[
				{"key":"icon","value":"https://example.com/class39.png"}
			]
		}`,

		"/data/wow/media/pet/39": `{
			"id":39,
			"assets":[
				{"key":"portrait","value":"https://example.com/pet.png"}
			]
		}`,

		"/data/wow/media/pet/40": `{
			"id":40,
			"assets":[]
		}`,
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			path := r.URL.Path
			fail := state.record(path)

			if fail {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, err := w.Write([]byte(`{"error":"unavailable"}`))

				if err != nil {
					t.Error(err)
				}

				return
			}

			if path == "/token" {
				if r.Method != http.MethodPost {
					t.Error("méthode OAuth incorrecte")
				}

				user, password, ok := r.BasicAuth()

				if !ok || user != "test_id" || password != "test_secret" {
					t.Error("identifiants OAuth incorrects")
				}

				_, err := w.Write([]byte(`{
					"access_token":"test_token",
					"token_type":"bearer",
					"expires_in":3600
				}`))

				if err != nil {
					t.Error(err)
				}

				return
			}

			if r.Method != http.MethodGet {
				t.Error("méthode API incorrecte")
			}

			if r.Header.Get("Authorization") != "Bearer test_token" {
				t.Error("token incorrect")
			}

			if r.Header.Get("Accept") != "application/json" {
				t.Error("header Accept incorrect")
			}

			if r.URL.Query().Get("namespace") != "static-eu" ||
				r.URL.Query().Get("locale") != "fr_FR" {
				t.Error("paramètres Battle.net incorrects")
			}

			response, exists := responses[path]

			if !exists {
				t.Errorf("endpoint inattendu : %s", path)
				http.NotFound(w, r)
				return
			}

			_, err := w.Write([]byte(response))

			if err != nil {
				t.Error(err)
			}
		},
	))

	t.Cleanup(server.Close)

	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		BaseURL:      server.URL,
		TokenURL:     server.URL + "/token",
		Namespace:    "static-eu",
		Locale:       "fr_FR",
		CacheTTL:     ttl,
	}

	client := battlenet.NewClient(cfg)

	service, err := NewCatalogService(client, ttl)

	if err != nil {
		t.Fatal(err)
	}

	return service, state
}

func assertExtendedRequestCount(
	t *testing.T,
	state *extendedCatalogState,
	path string,
	expected int,
) {
	t.Helper()

	result := state.count(path)

	if result != expected {
		t.Errorf(
			"%s : %d requêtes attendues, obtenu : %d",
			path, expected, result,
		)
	}
}

func TestCatalogExtendedInitialization(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	if service.client == nil ||
		service.raceCache == nil ||
		service.classCache == nil ||
		service.petIndexCache == nil ||
		service.petCache == nil ||
		service.classMediaCache == nil ||
		service.petMediaCache == nil {
		t.Error("tous les caches doivent être initialisés")
	}

	assertExtendedRequestCount(t, state, "/token", 0)
}

func TestCatalogExtendedCloneClasses(t *testing.T) {
	original := []models.Class{
		{
			ID:   1,
			Name: "Guerrier",
			PowerType: &models.ResourceReference{
				ID:   1,
				Name: "Rage",
			},
			Specializations: []models.ResourceReference{
				{ID: 71, Name: "Armes"},
			},
			Media: &models.MediaReference{ID: 1},
		},
		{
			ID:   14,
			Name: "Aventurier",
		},
	}

	cloned := cloneClasses(original)

	if !reflect.DeepEqual(original, cloned) {
		t.Fatal("la copie initiale est incorrecte")
	}

	cloned[0].Name = "Modifié"
	cloned[0].PowerType.Name = "Modifié"
	cloned[0].Specializations[0].Name = "Modifié"
	cloned[0].Media.ID = 999

	if original[0].Name != "Guerrier" ||
		original[0].PowerType.Name != "Rage" ||
		original[0].Specializations[0].Name != "Armes" ||
		original[0].Media.ID != 1 {
		t.Error("la copie partage des données modifiables")
	}

	if cloned[1].PowerType != nil || cloned[1].Media != nil {
		t.Error("les pointeurs nil doivent être conservés")
	}

	if cloneClasses(nil) != nil {
		t.Error("un slice nil devait être conservé")
	}

	if cloneClasses([]models.Class{}) == nil {
		t.Error("un slice vide non nil devait être conservé")
	}
}

func TestCatalogExtendedGetClasses(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for i := 0; i < 100; i++ {
		result, err := service.GetClasses()

		if err != nil {
			t.Fatal(err)
		}

		if len(result) != 2 {
			t.Fatal("deux classes étaient attendues")
		}

		if result[0].ID != 1 || result[1].ID != 8 {
			t.Error("ordre incorrect")
		}

		if result[0].PowerType == nil ||
			result[0].PowerType.Name != "Rage" {
			t.Error("type de puissance incorrect")
		}

		if result[1].PowerType == nil ||
			result[1].PowerType.ID != 0 {
			t.Error("le type de puissance d'identifiant zéro doit être accepté")
		}
	}

	assertExtendedRequestCount(t, state, "/token", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/1", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/8", 1)
}

func TestCatalogExtendedClassIsolation(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	first, err := service.GetClasses()

	if err != nil {
		t.Fatal(err)
	}

	first[0].Name = "Modifié"
	first[0].PowerType.Name = "Modifié"
	first[0].Media.ID = 999
	first[0].Specializations[0].Name = "Modifié"

	first[0], first[1] = first[1], first[0]

	second, err := service.GetClasses()

	if err != nil {
		t.Fatal(err)
	}

	if second[0].Name != "Guerrier" ||
		second[0].PowerType.Name != "Rage" ||
		second[0].Specializations[0].Name != "Armes" ||
		second[0].Media.ID != 1 {
		t.Error("les données du cache ont été modifiées")
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
}

func TestCatalogExtendedGetClass(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	result, err := service.GetClass(8)

	if err != nil {
		t.Fatal(err)
	}

	if result.ID != 8 || result.Name != "Mage" {
		t.Error("classe incorrecte")
	}

	result.PowerType.Name = "Modifié"

	second, err := service.GetClass(8)

	if err != nil {
		t.Fatal(err)
	}

	if second.PowerType.Name != "Mana" {
		t.Error("le détail de classe partage la mémoire du cache")
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/8", 1)
}

func TestCatalogExtendedGetRace(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	result, err := service.GetRace(1)

	if err != nil {
		t.Fatal(err)
	}

	if result.ID != 1 || result.Name != "Humain" {
		t.Error("race incorrecte")
	}

	result.PlayableClasses[0].Name = "Modifié"

	second, err := service.GetRace(1)

	if err != nil {
		t.Fatal(err)
	}

	if second.PlayableClasses[0].Name != "Guerrier" {
		t.Error("la race retournée partage la mémoire du cache")
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-race/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-race/1", 1)
}

func TestCatalogExtendedNotFound(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	_, err := service.GetRace(999)

	if !errors.Is(err, ErrResourceNotFound) {
		t.Errorf("erreur de race inattendue : %v", err)
	}

	_, err = service.GetClass(999)

	if !errors.Is(err, ErrResourceNotFound) {
		t.Errorf("erreur de classe inattendue : %v", err)
	}

	_, err = service.GetPetReference(999)

	if !errors.Is(err, ErrResourceNotFound) {
		t.Errorf("erreur de référence inattendue : %v", err)
	}

	_, err = service.GetPet(999)

	if !errors.Is(err, ErrResourceNotFound) {
		t.Errorf("erreur de mascotte inattendue : %v", err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/999", 0)
}

func TestCatalogExtendedInvalidIDs(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for _, id := range []int{0, -1} {
		if _, err := service.GetRace(id); err == nil {
			t.Error("identifiant de race invalide accepté")
		}

		if _, err := service.GetClass(id); err == nil {
			t.Error("identifiant de classe invalide accepté")
		}

		if _, err := service.GetPetReference(id); err == nil {
			t.Error("identifiant de référence invalide accepté")
		}

		if _, err := service.GetPet(id); err == nil {
			t.Error("identifiant de mascotte invalide accepté")
		}

		if _, err := service.GetClassMedia(id); err == nil {
			t.Error("identifiant de média de classe invalide accepté")
		}

		if _, err := service.GetPetMedia(id); err == nil {
			t.Error("identifiant de média de mascotte invalide accepté")
		}
	}

	assertExtendedRequestCount(t, state, "/token", 0)
}

func TestCatalogExtendedClassFailure(t *testing.T) {
	for _, path := range []string{
		"/data/wow/playable-class/index",
		"/data/wow/playable-class/8",
	} {
		t.Run(path, func(t *testing.T) {
			service, state := newExtendedCatalogTestService(t, time.Minute)

			state.setFailure(path, true)

			result, err := service.GetClasses()

			if err == nil || result != nil {
				t.Error("aucun catalogue partiel ne doit être retourné")
			}

			state.setFailure(path, false)

			result, err = service.GetClasses()

			if err != nil || len(result) != 2 {
				t.Fatalf("récupération incorrecte : %v", err)
			}

			assertExtendedRequestCount(
				t, state, "/data/wow/playable-class/index", 2,
			)
		})
	}
}

func TestCatalogExtendedInvalidateClasses(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	if _, err := service.GetClasses(); err != nil {
		t.Fatal(err)
	}

	service.InvalidateClasses()

	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)

	if _, err := service.GetClasses(); err != nil {
		t.Fatal(err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 2)
	assertExtendedRequestCount(t, state, "/token", 1)
}

func TestCatalogExtendedPetIndex(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	expected := []models.ResourceReference{
		{ID: 39, Name: "Chat"},
		{ID: 40, Name: "Chien"},
	}

	for i := 0; i < 100; i++ {
		result, err := service.GetPetIndex()

		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(result.Pets, expected) {
			t.Error("index incorrect")
		}

		// La modification locale ne doit pas modifier le cache.
		result.Pets[0].Name = "Modifié"
	}

	pets, err := service.GetPets()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(pets, expected) {
		t.Error("catalogue des mascottes incorrect")
	}

	reference, err := service.GetPetReference(39)

	if err != nil || reference.Name != "Chat" {
		t.Errorf("référence incorrecte : %+v, %v", reference, err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 0)
	assertExtendedRequestCount(t, state, "/data/wow/pet/40", 0)
}

func TestCatalogExtendedPetDetails(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for _, id := range []int{39, 39, 40, 39, 40} {
		result, err := service.GetPet(id)

		if err != nil {
			t.Fatal(err)
		}

		if result.ID != id {
			t.Error("identifiant incorrect")
		}
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/40", 1)
	assertExtendedRequestCount(t, state, "/token", 1)
}

func TestCatalogExtendedPetCatalogDetailsAreCachedAndIsolated(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	first, err := service.GetPetCatalogDetails()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].Name != "Chat" || first[1].Name != "Chien" {
		t.Fatalf("pet details = %+v, want Chat and Chien", first)
	}

	first[0].Name = "Modifié"
	first[0].Abilities[0].Ability.Name = "Modifié"

	second, err := service.GetPetCatalogDetails()
	if err != nil {
		t.Fatal(err)
	}
	if second[0].Name != "Chat" || second[0].Abilities[0].Ability.Name != "Morsure" {
		t.Fatal("les détails du catalogue en cache ont été modifiés")
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/40", 1)

	service.InvalidatePets()
	if _, err := service.GetPetCatalogDetails(); err != nil {
		t.Fatal(err)
	}
	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 2)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 2)
	assertExtendedRequestCount(t, state, "/data/wow/pet/40", 2)
}

func TestCatalogExtendedPetIsolation(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	first, err := service.GetPet(39)

	if err != nil {
		t.Fatal(err)
	}

	first.Name = "Modifié"
	first.Abilities[0].Ability.Name = "Modifié"
	first.Creature.Name = "Modifié"
	first.Media.ID = 999

	second, err := service.GetPet(39)

	if err != nil {
		t.Fatal(err)
	}

	if second.Name != "Chat" ||
		second.Abilities[0].Ability.Name != "Morsure" ||
		second.Creature.Name != "Chat" ||
		second.Media.ID != 39 {
		t.Error("les données mises en cache ont été modifiées")
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 1)
}

func TestCatalogExtendedPetOptionalClone(t *testing.T) {
	original := models.Pet{
		ID:   40,
		Name: "Chien",
	}

	result := clonePet(original)

	if !reflect.DeepEqual(original, result) {
		t.Error("copie incorrecte")
	}

	if result.Creature != nil ||
		result.Media != nil ||
		result.Abilities != nil {
		t.Error("les champs facultatifs doivent rester nil")
	}
}

func TestCatalogExtendedPetFailure(t *testing.T) {
	for _, path := range []string{
		"/data/wow/pet/index",
		"/data/wow/pet/39",
	} {
		t.Run(path, func(t *testing.T) {
			service, state := newExtendedCatalogTestService(t, time.Minute)

			state.setFailure(path, true)

			result, err := service.GetPet(39)

			if err == nil || !reflect.DeepEqual(result, models.Pet{}) {
				t.Error("une mascotte vide et une erreur étaient attendues")
			}

			state.setFailure(path, false)

			result, err = service.GetPet(39)

			if err != nil || result.ID != 39 {
				t.Fatalf("la nouvelle tentative devait réussir : %v", err)
			}

			assertExtendedRequestCount(t, state, path, 2)
		})
	}
}

func TestCatalogExtendedInvalidatePets(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	if _, err := service.GetPet(39); err != nil {
		t.Fatal(err)
	}

	service.InvalidatePets()

	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 1)

	if _, err := service.GetPet(39); err != nil {
		t.Fatal(err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 2)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 2)
}

func TestCatalogExtendedMedia(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for i := 0; i < 25; i++ {
		classMedia, err := service.GetClassMedia(1)

		if err != nil {
			t.Fatal(err)
		}

		if classMedia.ImageURL() != "https://example.com/class.png" {
			t.Error("image de classe incorrecte")
		}

		petMedia, err := service.GetPetMedia(39)

		if err != nil {
			t.Fatal(err)
		}

		if petMedia.ImageURL() != "https://example.com/pet.png" {
			t.Error("image de mascotte incorrecte")
		}
	}

	assertExtendedRequestCount(t, state, "/data/wow/media/playable-class/1", 1)
	assertExtendedRequestCount(t, state, "/data/wow/media/pet/39", 1)
	assertExtendedRequestCount(t, state, "/token", 1)
}

func TestCatalogExtendedMediaSameID(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	classMedia, err := service.GetClassMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	petMedia, err := service.GetPetMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	if classMedia.ImageURL() == petMedia.ImageURL() {
		t.Error("les médias des deux catégories ne doivent pas être confondus")
	}

	assertExtendedRequestCount(t, state, "/data/wow/media/playable-class/39", 1)
	assertExtendedRequestCount(t, state, "/data/wow/media/pet/39", 1)
}

func TestCatalogExtendedMediaIsolation(t *testing.T) {
	service, _ := newExtendedCatalogTestService(t, time.Minute)

	first, err := service.GetPetMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	first.Assets[0].Value = "https://example.com/modified.png"

	second, err := service.GetPetMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	if second.ImageURL() != "https://example.com/pet.png" {
		t.Error("les données du média ont été modifiées")
	}
}

func TestCatalogExtendedEmptyMedia(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for i := 0; i < 5; i++ {
		result, err := service.GetPetMedia(40)

		if err != nil {
			t.Fatal(err)
		}

		if result.ImageURL() != "" || len(result.Assets) != 0 {
			t.Error("aucune illustration attendue")
		}
	}

	assertExtendedRequestCount(t, state, "/data/wow/media/pet/40", 1)
}

func TestCatalogExtendedMediaFailure(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	path := "/data/wow/media/pet/39"

	state.setFailure(path, true)

	result, err := service.GetPetMedia(39)

	if err == nil || !reflect.DeepEqual(result, models.Media{}) {
		t.Error("un média vide et une erreur étaient attendus")
	}

	state.setFailure(path, false)

	result, err = service.GetPetMedia(39)

	if err != nil || result.ID != 39 {
		t.Fatalf("nouvelle tentative incorrecte : %v", err)
	}

	assertExtendedRequestCount(t, state, path, 2)
}

func TestCatalogExtendedInvalidateMedia(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for i := 0; i < 2; i++ {
		if _, err := service.GetClassMedia(1); err != nil {
			t.Fatal(err)
		}

		if _, err := service.GetPetMedia(39); err != nil {
			t.Fatal(err)
		}

		if i == 0 {
			service.InvalidateMedia()
		}
	}

	assertExtendedRequestCount(t, state, "/data/wow/media/playable-class/1", 2)
	assertExtendedRequestCount(t, state, "/data/wow/media/pet/39", 2)
}

func TestCatalogExtendedInvalidateAll(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	for i := 0; i < 2; i++ {
		if _, err := service.GetRaces(); err != nil {
			t.Fatal(err)
		}

		if _, err := service.GetClasses(); err != nil {
			t.Fatal(err)
		}

		if _, err := service.GetPet(39); err != nil {
			t.Fatal(err)
		}

		if _, err := service.GetClassMedia(1); err != nil {
			t.Fatal(err)
		}

		if _, err := service.GetPetMedia(39); err != nil {
			t.Fatal(err)
		}

		if i == 0 {
			service.InvalidateAll()
		}
	}

	paths := []string{
		"/data/wow/playable-race/index",
		"/data/wow/playable-race/1",
		"/data/wow/playable-class/index",
		"/data/wow/playable-class/1",
		"/data/wow/playable-class/8",
		"/data/wow/pet/index",
		"/data/wow/pet/39",
		"/data/wow/media/playable-class/1",
		"/data/wow/media/pet/39",
	}

	for _, path := range paths {
		assertExtendedRequestCount(t, state, path, 2)
	}

	assertExtendedRequestCount(t, state, "/token", 1)
}

func TestCatalogExtendedCacheIndependence(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	if _, err := service.GetClasses(); err != nil {
		t.Fatal(err)
	}

	if _, err := service.GetPet(39); err != nil {
		t.Fatal(err)
	}

	service.InvalidateClasses()

	if _, err := service.GetPet(39); err != nil {
		t.Fatal(err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 1)
}

func TestCatalogExtendedExpiration(t *testing.T) {
	const ttl = time.Millisecond

	service, state := newExtendedCatalogTestService(t, ttl)

	if _, err := service.GetClasses(); err != nil {
		t.Fatal(err)
	}

	if _, err := service.GetPet(39); err != nil {
		t.Fatal(err)
	}

	if _, err := service.GetPetMedia(39); err != nil {
		t.Fatal(err)
	}

	time.Sleep(10 * ttl)

	if _, err := service.GetClasses(); err != nil {
		t.Fatal(err)
	}

	if _, err := service.GetPet(39); err != nil {
		t.Fatal(err)
	}

	if _, err := service.GetPetMedia(39); err != nil {
		t.Fatal(err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 2)
	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 2)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 2)
	assertExtendedRequestCount(t, state, "/data/wow/media/pet/39", 2)
}

func TestCatalogExtendedConcurrentIsolation(t *testing.T) {
	service, state := newExtendedCatalogTestService(t, time.Minute)

	const count = 50

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(count)

	for i := 0; i < count; i++ {
		go func(id int) {
			defer wg.Done()

			<-start

			classes, err := service.GetClasses()

			if err != nil {
				t.Error(err)
				return
			}

			pet, err := service.GetPet(39)

			if err != nil {
				t.Error(err)
				return
			}

			media, err := service.GetPetMedia(39)

			if err != nil {
				t.Error(err)
				return
			}

			if classes[0].Name != "Guerrier" ||
				pet.Name != "Chat" ||
				media.ImageURL() != "https://example.com/pet.png" {
				t.Error("données initiales incorrectes")
				return
			}

			name := fmt.Sprintf("Utilisateur %d", id)

			classes[0].Name = name
			classes[0].PowerType.Name = name
			classes[0].Specializations[0].Name = name
			classes[0].Media.ID = id + 100

			pet.Name = name
			pet.Abilities[0].Ability.Name = name
			pet.Creature.Name = name
			pet.Media.ID = id + 100

			media.Assets[0].Value = name

			if classes[0].PowerType.Name != name ||
				pet.Abilities[0].Ability.Name != name ||
				media.Assets[0].Value != name {
				t.Error("les copies ne sont pas indépendantes")
			}
		}(i)
	}

	close(start)
	wg.Wait()

	classes, err := service.GetClasses()

	if err != nil {
		t.Fatal(err)
	}

	pet, err := service.GetPet(39)

	if err != nil {
		t.Fatal(err)
	}

	media, err := service.GetPetMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	if classes[0].Name != "Guerrier" ||
		classes[0].PowerType.Name != "Rage" ||
		classes[0].Specializations[0].Name != "Armes" ||
		classes[0].Media.ID != 1 {
		t.Error("le cache des classes a été modifié")
	}

	if pet.Name != "Chat" ||
		pet.Abilities[0].Ability.Name != "Morsure" ||
		pet.Creature.Name != "Chat" ||
		pet.Media.ID != 39 {
		t.Error("le cache des mascottes a été modifié")
	}

	if media.ImageURL() != "https://example.com/pet.png" {
		t.Error("le cache des médias a été modifié")
	}

	assertExtendedRequestCount(t, state, "/token", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 1)
	assertExtendedRequestCount(t, state, "/data/wow/media/pet/39", 1)
}
