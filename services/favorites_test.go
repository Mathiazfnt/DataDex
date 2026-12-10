package services

import (
	"DataDex/models"
	"DataDex/storage"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newFavoriteTestService(
	t *testing.T,
) (*FavoriteService, *extendedCatalogState, string) {
	t.Helper()

	catalog, state := newExtendedCatalogTestService(
		t,
		30*time.Minute,
	)

	path := filepath.Join(t.TempDir(), "favorites.json")

	store, err := storage.NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	service, err := NewFavoriteService(catalog, store)

	if err != nil {
		t.Fatal(err)
	}

	return service, state, path
}

func TestNewFavoriteService(t *testing.T) {
	catalog, _ := newExtendedCatalogTestService(t, time.Minute)

	store, err := storage.NewFavoriteStore(
		filepath.Join(t.TempDir(), "favorites.json"),
	)

	if err != nil {
		t.Fatal(err)
	}

	service, err := NewFavoriteService(catalog, store)

	if err != nil {
		t.Fatal(err)
	}

	if service == nil || service.catalog != catalog ||
		service.store != store {
		t.Error("initialisation incorrecte")
	}

	service, err = NewFavoriteService(nil, store)

	if err == nil || service != nil {
		t.Error("un catalogue nil devait être refusé")
	}

	service, err = NewFavoriteService(catalog, nil)

	if err == nil || service != nil {
		t.Error("un stockage nil devait être refusé")
	}

	service, err = NewFavoriteService(nil, nil)

	if err == nil || service != nil {
		t.Error("une configuration vide devait être refusée")
	}
}

func TestFavoriteServiceEmptyList(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if result == nil || len(result) != 0 {
		t.Error("un tableau vide non nil était attendu")
	}

	assertExtendedRequestCount(t, state, "/token", 0)
}

func TestFavoriteServiceAdd(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	expected := []struct {
		resourceType string
		id           int
		name         string
	}{
		{"race", 1, "Humain"},
		{"class", 1, "Guerrier"},
		{"pet", 39, "Chat"},
	}

	before := time.Now()

	for _, test := range expected {
		if err := service.Add(test.resourceType, test.id); err != nil {
			t.Fatal(err)
		}
	}

	after := time.Now()

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != len(expected) {
		t.Fatalf("nombre de favoris incorrect : %d", len(result))
	}

	for index, favorite := range result {
		test := expected[index]

		if favorite.Type != test.resourceType ||
			favorite.ID != test.id ||
			favorite.Name != test.name {
			t.Errorf("favori incorrect : %+v", favorite)
		}

		if favorite.AddedAt.IsZero() ||
			favorite.AddedAt.Before(before) ||
			favorite.AddedAt.After(after) {
			t.Error("date d'ajout incorrecte")
		}

		exists, err := service.Contains(
			favorite.Type,
			favorite.ID,
		)

		if err != nil || !exists {
			t.Error("le favori devait être présent")
		}
	}

	assertExtendedRequestCount(t, state, "/token", 1)

	// L'ajout d'une mascotte utilise uniquement son index.
	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 0)
}

func TestFavoriteServiceInvalidAdd(t *testing.T) {
	service, state, path := newFavoriteTestService(t)

	tests := []struct {
		resourceType string
		id           int
	}{
		{"invalid", 1},
		{"", 1},
		{"RACE", 1},
		{" race", 1},
		{"race", 0},
		{"class", -1},
		{"pet", -100},
	}

	for _, test := range tests {
		err := service.Add(test.resourceType, test.id)

		if err == nil {
			t.Errorf(
				"ressource invalide acceptée : %s/%d",
				test.resourceType, test.id,
			)
		}
	}

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Error("aucun favori ne devait être ajouté")
	}

	assertExtendedRequestCount(t, state, "/token", 0)

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("aucun fichier ne devait être créé")
	}
}

func TestFavoriteServiceResourceNotFound(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	for _, resourceType := range []string{"race", "class", "pet"} {
		err := service.Add(resourceType, 999)

		if !errors.Is(err, ErrResourceNotFound) {
			t.Errorf("erreur inattendue pour %s : %v", resourceType, err)
		}
	}

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Error("une ressource inexistante ne doit pas être enregistrée")
	}

	assertExtendedRequestCount(t, state, "/data/wow/pet/999", 0)
}

func TestFavoriteServiceDuplicate(t *testing.T) {
	service, state, path := newFavoriteTestService(t)

	if err := service.Add("race", 1); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	service.catalog.InvalidateRaces()

	state.setFailure("/data/wow/playable-race/index", true)

	// Le favori existe déjà : aucune requête API n'est nécessaire.
	for i := 0; i < 10; i++ {
		if err := service.Add("race", 1); err != nil {
			t.Fatal(err)
		}
	}

	after, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if string(before) != string(after) {
		t.Error("un doublon ne doit pas modifier le fichier")
	}

	assertExtendedRequestCount(
		t, state, "/data/wow/playable-race/index", 1,
	)

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 {
		t.Error("un seul favori devait être enregistré")
	}

}

func TestFavoriteServiceRemove(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	if err := service.Add("race", 1); err != nil {
		t.Fatal(err)
	}

	if err := service.Add("class", 1); err != nil {
		t.Fatal(err)
	}

	if err := service.Remove("race", 1); err != nil {
		t.Fatal(err)
	}

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 {
		t.Fatal("un seul favori devait rester")
	}

	if result[0].Type != "class" || result[0].ID != 1 {
		t.Error("la mauvaise ressource a été supprimée")
	}

	exists, err := service.Contains("race", 1)

	if err != nil || exists {
		t.Error("la race ne doit plus être présente")
	}

	// Une seconde suppression doit être sans effet.
	if err := service.Remove("race", 1); err != nil {
		t.Fatal(err)
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-race/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
}

func TestFavoriteServiceInvalidIdentity(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	tests := []struct {
		resourceType string
		id           int
	}{
		{"invalid", 1},
		{"", 1},
		{"race", 0},
		{"class", -1},
	}

	for _, test := range tests {
		exists, err := service.Contains(test.resourceType, test.id)

		if err == nil || exists {
			t.Error("une identité invalide a été acceptée")
		}

		err = service.Remove(test.resourceType, test.id)

		if err == nil {
			t.Error("une identité invalide a été acceptée")
		}
	}

	assertExtendedRequestCount(t, state, "/token", 0)
}

func TestFavoriteServiceListByType(t *testing.T) {
	service, _, _ := newFavoriteTestService(t)

	resources := []struct {
		resourceType string
		id           int
	}{
		{"race", 1},
		{"class", 1},
		{"class", 8},
		{"pet", 39},
		{"pet", 40},
	}

	for _, resource := range resources {
		if err := service.Add(resource.resourceType, resource.id); err != nil {
			t.Fatal(err)
		}
	}

	expected := map[string]int{
		"race":  1,
		"class": 2,
		"pet":   2,
	}

	for resourceType, count := range expected {
		result, err := service.ListByType(resourceType)

		if err != nil {
			t.Fatal(err)
		}

		if len(result) != count {
			t.Errorf(
				"%s : %d favoris attendus, obtenu : %d",
				resourceType, count, len(result),
			)
		}

		for _, favorite := range result {
			if favorite.Type != resourceType {
				t.Error("un favori d'une autre catégorie a été retourné")
			}
		}
	}

	result, err := service.ListByType("invalid")

	if err == nil || result != nil {
		t.Error("une catégorie invalide devait être refusée")
	}
}

func TestFavoriteServiceListByTypeEmpty(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	result, err := service.ListByType("pet")

	if err != nil {
		t.Fatal(err)
	}

	if result == nil || len(result) != 0 {
		t.Error("un tableau vide non nil était attendu")
	}

	assertExtendedRequestCount(t, state, "/token", 0)
}

func TestFavoriteServiceAPIFailure(t *testing.T) {
	tests := []struct {
		resourceType string
		id           int
		path         string
	}{
		{"race", 1, "/data/wow/playable-race/index"},
		{"class", 1, "/data/wow/playable-class/index"},
		{"pet", 39, "/data/wow/pet/index"},
	}

	for _, test := range tests {
		t.Run(test.resourceType, func(t *testing.T) {
			service, state, _ := newFavoriteTestService(t)

			state.setFailure(test.path, true)

			err := service.Add(test.resourceType, test.id)

			if err == nil {
				t.Fatal("une erreur API était attendue")
			}

			if !strings.Contains(err.Error(), "503") {
				t.Errorf("erreur HTTP inattendue : %v", err)
			}

			result, err := service.List()

			if err != nil {
				t.Fatal(err)
			}

			if len(result) != 0 {
				t.Error("aucune ressource ne devait être enregistrée")
			}

			state.setFailure(test.path, false)

			if err := service.Add(test.resourceType, test.id); err != nil {
				t.Fatalf("la nouvelle tentative devait réussir : %v", err)
			}

			result, err = service.List()

			if err != nil || len(result) != 1 {
				t.Error("le favori devait être enregistré")
			}
		})
	}
}

func TestFavoriteServiceOfflineOperations(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	if err := service.Add("race", 1); err != nil {
		t.Fatal(err)
	}

	service.catalog.InvalidateAll()

	state.setFailure("/token", true)
	state.setFailure("/data/wow/playable-race/index", true)

	result, err := service.List()

	if err != nil || len(result) != 1 || result[0].Name != "" {
		t.Error("la consultation locale doit rester disponible")
	}

	exists, err := service.Contains("race", 1)

	if err != nil || !exists {
		t.Error("la vérification locale doit rester disponible")
	}

	if err := service.Remove("race", 1); err != nil {
		t.Fatal(err)
	}

	result, err = service.List()

	if err != nil || len(result) != 0 {
		t.Error("la suppression locale devait réussir")
	}

	assertExtendedRequestCount(
		t, state, "/data/wow/playable-race/index", 2,
	)
}

func TestFavoriteServiceCorruptedStorage(t *testing.T) {
	service, state, path := newFavoriteTestService(t)

	original := []byte(`{"invalid":`)

	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := service.List(); err == nil {
		t.Error("la consultation devait échouer")
	}

	if err := service.Add("race", 1); err == nil {
		t.Error("l'ajout devait échouer")
	}

	if err := service.Remove("race", 1); err == nil {
		t.Error("la suppression devait échouer")
	}

	if _, err := service.ListByType("race"); err == nil {
		t.Error("le filtrage devait échouer")
	}

	if _, err := service.Contains("race", 1); err == nil {
		t.Error("la vérification devait échouer")
	}

	after, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if string(original) != string(after) {
		t.Error("le fichier corrompu ne doit pas être écrasé")
	}

	assertExtendedRequestCount(t, state, "/token", 0)
}

func TestFavoriteServicePersistence(t *testing.T) {
	first, state, path := newFavoriteTestService(t)

	if err := first.Add("race", 1); err != nil {
		t.Fatal(err)
	}

	if err := first.Add("class", 8); err != nil {
		t.Fatal(err)
	}

	secondStore, err := storage.NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	second, err := NewFavoriteService(first.catalog, secondStore)

	if err != nil {
		t.Fatal(err)
	}

	result, err := second.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 2 {
		t.Fatal("les favoris doivent survivre au redémarrage")
	}

	if result[0].Name != "Humain" || result[1].Name != "Mage" {
		t.Error("les favoris enregistrés sont incorrects")
	}

	assertExtendedRequestCount(t, state, "/data/wow/playable-race/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
}

func TestFavoriteServiceConcurrentAdd(t *testing.T) {
	service, state, _ := newFavoriteTestService(t)

	resources := []struct {
		resourceType string
		id           int
	}{
		{"race", 1},
		{"class", 1},
		{"class", 8},
		{"pet", 39},
		{"pet", 40},
	}

	const count = 50

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(count)

	for i := 0; i < count; i++ {
		go func(index int) {
			defer wg.Done()

			<-start

			resource := resources[index%len(resources)]

			err := service.Add(resource.resourceType, resource.id)

			if err != nil {
				t.Error(err)
			}
		}(i)
	}

	close(start)
	wg.Wait()

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != len(resources) {
		t.Fatalf(
			"%d favoris attendus, obtenu : %d",
			len(resources), len(result),
		)
	}

	type resourceKey struct {
		resourceType string
		id           int
	}

	seen := make(map[resourceKey]bool)

	for _, favorite := range result {
		key := resourceKey{favorite.Type, favorite.ID}

		if seen[key] {
			t.Error("favori dupliqué")
		}

		seen[key] = true
	}

	for _, resource := range resources {
		key := resourceKey{resource.resourceType, resource.id}

		if !seen[key] {
			t.Errorf("favori manquant : %s/%d", key.resourceType, key.id)
		}
	}

	assertExtendedRequestCount(t, state, "/token", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-race/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/playable-class/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/index", 1)
	assertExtendedRequestCount(t, state, "/data/wow/pet/39", 0)
	assertExtendedRequestCount(t, state, "/data/wow/pet/40", 0)
}

func TestFavoriteServiceConcurrentRemove(t *testing.T) {
	service, _, _ := newFavoriteTestService(t)

	resources := []models.Favorite{
		{Type: "race", ID: 1},
		{Type: "class", ID: 1},
		{Type: "class", ID: 8},
		{Type: "pet", ID: 39},
		{Type: "pet", ID: 40},
	}

	for _, resource := range resources {
		if err := service.Add(resource.Type, resource.ID); err != nil {
			t.Fatal(err)
		}
	}

	var wg sync.WaitGroup

	const count = 50

	wg.Add(count)

	for i := 0; i < count; i++ {
		go func(index int) {
			defer wg.Done()

			resource := resources[index%len(resources)]

			if err := service.Remove(resource.Type, resource.ID); err != nil {
				t.Error(err)
			}
		}(i)
	}

	wg.Wait()

	result, err := service.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Error("tous les favoris devaient être supprimés")
	}
}
