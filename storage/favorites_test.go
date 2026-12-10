package storage

import (
	"DataDex/models"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func newFavoriteTestStore(t *testing.T) (*FavoriteStore, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "data", "favorites.json")

	store, err := NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	return store, path
}

func favoriteTestValue(resourceType string, id int) models.Favorite {
	return models.Favorite{
		Type:    resourceType,
		ID:      id,
		AddedAt: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC),
	}
}

func checkFavoriteStoreError(t *testing.T, err error, expected string) {
	t.Helper()

	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	if !strings.Contains(
		strings.ToLower(err.Error()),
		strings.ToLower(expected),
	) {
		t.Errorf("erreur attendue : %s, obtenue : %v", expected, err)
	}
}

func TestNewFavoriteStore(t *testing.T) {
	for _, path := range []string{"", " ", "\t\n"} {
		store, err := NewFavoriteStore(path)

		if err == nil || store != nil {
			t.Error("un chemin vide devait être refusé")
		}
	}

	path := filepath.Join(t.TempDir(), "favorites.json")

	store, err := NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	if store.path != filepath.Clean(path) {
		t.Error("le chemin enregistré est incorrect")
	}
}

func TestFavoriteStoreMissingFile(t *testing.T) {
	store, path := newFavoriteTestStore(t)

	favorites, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if favorites == nil || len(favorites) != 0 {
		t.Error("un tableau vide non nil était attendu")
	}

	exists, err := store.Contains(models.FavoriteTypeRace, 1)

	if err != nil || exists {
		t.Error("le favori ne doit pas exister")
	}

	err = store.Remove(models.FavoriteTypeRace, 1)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("la consultation ne devait pas créer de fichier")
	}
}

func TestFavoriteStoreAdd(t *testing.T) {
	store, path := newFavoriteTestStore(t)

	expected := favoriteTestValue("race", 1)

	favoriteWithDisplayName := expected
	favoriteWithDisplayName.Name = "Humain"
	err := store.Add(favoriteWithDisplayName)

	if err != nil {
		t.Fatal(err)
	}

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, []models.Favorite{expected}) {
		t.Errorf("favoris incorrects : %+v", result)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if !json.Valid(data) {
		t.Error("le fichier généré ne contient pas un JSON valide")
	}

	var decoded []models.Favorite

	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(decoded, result) {
		t.Error("les données enregistrées sont incorrectes")
	}
}

func TestFavoriteStoreAutomaticTimestamp(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	before := time.Now()

	err := store.Add(models.Favorite{
		Type: "race",
		ID:   1,
		Name: "Humain",
	})

	after := time.Now()

	if err != nil {
		t.Fatal(err)
	}

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 {
		t.Fatal("un favori était attendu")
	}

	timestamp := result[0].AddedAt

	if timestamp.IsZero() {
		t.Error("la date doit être initialisée automatiquement")
	}

	if timestamp.Before(before) || timestamp.After(after) {
		t.Error("la date d'ajout est incorrecte")
	}

	if timestamp.Location() != time.UTC {
		t.Error("la date doit être enregistrée en UTC")
	}
}

func TestFavoriteStoreDuplicate(t *testing.T) {
	store, path := newFavoriteTestStore(t)

	first := favoriteTestValue("race", 1)

	if err := store.Add(first); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	duplicate := favoriteTestValue("race", 1)
	duplicate.AddedAt = duplicate.AddedAt.Add(time.Hour)

	if err := store.Add(duplicate); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Error("un doublon ne doit pas modifier le fichier")
	}

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, []models.Favorite{first}) {
		t.Error("le favori original doit être conservé")
	}
}

func TestFavoriteStoreSameIDDifferentTypes(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	expected := []models.Favorite{
		favoriteTestValue("race", 1),
		favoriteTestValue("class", 1),
		favoriteTestValue("pet", 1),
	}

	for _, favorite := range expected {
		if err := store.Add(favorite); err != nil {
			t.Fatal(err)
		}
	}

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Error("les ressources de types différents doivent être distinctes")
	}
}

func TestFavoriteStoreInvalidAdd(t *testing.T) {
	tests := []struct {
		name     string
		favorite models.Favorite
		expected string
	}{
		{
			"invalid_type",
			favoriteTestValue("unknown", 1),
			"type de favori invalide",
		},
		{
			"empty_type",
			favoriteTestValue("", 1),
			"type de favori invalide",
		},
		{
			"zero_id",
			favoriteTestValue("race", 0),
			"identifiant de favori invalide",
		},
		{
			"negative_id",
			favoriteTestValue("race", -1),
			"identifiant de favori invalide",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store, path := newFavoriteTestStore(t)

			err := store.Add(test.favorite)

			checkFavoriteStoreError(t, err, test.expected)

			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Error("aucun fichier ne devait être créé")
			}
		})
	}
}

func TestFavoriteStoreContains(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	if err := store.Add(favoriteTestValue("race", 1)); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		resourceType string
		id           int
		expected     bool
	}{
		{"race", 1, true},
		{"race", 2, false},
		{"class", 1, false},
		{"pet", 1, false},
	}

	for _, test := range tests {
		result, err := store.Contains(test.resourceType, test.id)

		if err != nil {
			t.Fatal(err)
		}

		if result != test.expected {
			t.Errorf("résultat incorrect pour %s/%d", test.resourceType, test.id)
		}
	}
}

func TestFavoriteStoreInvalidIdentity(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	tests := []struct {
		resourceType string
		id           int
	}{
		{"unknown", 1},
		{"", 1},
		{"race", 0},
		{"race", -1},
	}

	for _, test := range tests {
		exists, err := store.Contains(test.resourceType, test.id)

		if err == nil || exists {
			t.Error("identité invalide acceptée par Contains")
		}

		err = store.Remove(test.resourceType, test.id)

		if err == nil {
			t.Error("identité invalide acceptée par Remove")
		}
	}
}

func TestFavoriteStoreRemove(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	first := favoriteTestValue("race", 1)
	second := favoriteTestValue("class", 1)

	for _, favorite := range []models.Favorite{first, second} {
		if err := store.Add(favorite); err != nil {
			t.Fatal(err)
		}
	}

	if err := store.Remove("race", 1); err != nil {
		t.Fatal(err)
	}

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, []models.Favorite{second}) {
		t.Error("seule la race devait être supprimée")
	}

	if err := store.Remove("class", 1); err != nil {
		t.Fatal(err)
	}

	result, err = store.List()

	if err != nil {
		t.Fatal(err)
	}

	if result == nil || len(result) != 0 {
		t.Error("un tableau vide non nil était attendu")
	}
}

func TestFavoriteStoreRemoveMissing(t *testing.T) {
	store, path := newFavoriteTestStore(t)

	if err := store.Add(favoriteTestValue("race", 1)); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if err := store.Remove("race", 999); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Error("le fichier ne devait pas être modifié")
	}
}

func TestFavoriteStorePersistence(t *testing.T) {
	firstStore, path := newFavoriteTestStore(t)

	expected := favoriteTestValue("class", 8)

	if err := firstStore.Add(expected); err != nil {
		t.Fatal(err)
	}

	// Simulation d'un redémarrage du serveur.
	secondStore, err := NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	result, err := secondStore.List()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, []models.Favorite{expected}) {
		t.Error("les données n'ont pas été conservées")
	}
}

func TestFavoriteStoreMigratesLegacyNames(t *testing.T) {
	store, path := newFavoriteTestStore(t)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	legacy := []byte(`[{"type":"race","id":1,"name":"Humain","added_at":"2026-12-10T09:00:00Z"},{"type":"pet","id":39,"name":"Chat","added_at":"2026-12-10T09:00:00Z"}]`)
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}

	favorites, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	expected := []models.Favorite{favoriteTestValue("race", 1), favoriteTestValue("pet", 39)}
	if !reflect.DeepEqual(favorites, expected) {
		t.Fatalf("les références et dates devaient être conservées : %+v", favorites)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(`"name"`)) {
		t.Error("le fichier historique contient toujours les noms Blizzard")
	}

	reopened, err := NewFavoriteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := reopened.List(); err != nil || !reflect.DeepEqual(got, expected) {
		t.Fatalf("la liste devait survivre à la migration : %+v, %v", got, err)
	}
}

func TestFavoriteStoreListIsolation(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	expected := favoriteTestValue("race", 1)

	if err := store.Add(expected); err != nil {
		t.Fatal(err)
	}

	first, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	first[0].ID = 2

	second, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(second, []models.Favorite{expected}) {
		t.Error("la modification locale a altéré les favoris")
	}
}

func TestFavoriteStoreCorruptedFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"invalid_json", `[{`},
		{"empty_file", ""},
		{"null_json", `null`},
		{"object", `{}`},
		{"invalid_type", `[{"type":"unknown","id":1,"name":"Test"}]`},
		{"invalid_id", `[{"type":"race","id":0,"name":"Test"}]`},
		{"invalid_date", `[{"type":"race","id":1,"name":"Test","added_at":"invalid"}]`},
		{
			"duplicate_resource",
			`[
				{"type":"race","id":1,"name":"Humain"},
				{"type":"race","id":1,"name":"Autre"}
			]`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "favorites.json")

			original := []byte(test.content)

			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}

			store, err := NewFavoriteStore(path)

			if err != nil {
				t.Fatal(err)
			}

			result, err := store.List()

			if err == nil || result != nil {
				t.Error("le fichier corrompu devait être refusé")
			}

			if err := store.Add(favoriteTestValue("race", 2)); err == nil {
				t.Error("l'ajout devait échouer")
			}

			if err := store.Remove("race", 1); err == nil {
				t.Error("la suppression devait échouer")
			}

			if _, err := store.Contains("race", 1); err == nil {
				t.Error("la consultation devait échouer")
			}

			after, err := os.ReadFile(path)

			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(original, after) {
				t.Error("le fichier corrompu ne doit pas être écrasé")
			}
		})
	}
}

func TestFavoriteStoreOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "favorites.json")

	data := bytes.Repeat(
		[]byte(" "),
		int(maxFavoritesFileSize)+1,
	)

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	store, err := NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	result, err := store.List()

	checkFavoriteStoreError(t, err, "taille maximale")

	if result != nil {
		t.Error("aucune donnée ne devait être retournée")
	}
}

func TestFavoriteStoreOversizedWrite(t *testing.T) {
	store, path := newFavoriteTestStore(t)

	if err := store.Add(favoriteTestValue("race", 1)); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	manyFavorites := make([]models.Favorite, 60_000)
	for i := range manyFavorites {
		manyFavorites[i] = favoriteTestValue("race", i+1)
	}
	err = store.writeLocked(manyFavorites)
	checkFavoriteStoreError(t, err, "taille maximale")

	after, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Error("l'échec d'écriture a modifié le fichier")
	}
}

func TestFavoriteStoreFileAccessFailure(t *testing.T) {
	path := t.TempDir()

	store, err := NewFavoriteStore(path)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.List(); err == nil {
		t.Error("un répertoire ne doit pas être accepté comme fichier JSON")
	}
}

func TestFavoriteStoreConcurrentAdd(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	const count = 50

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(count)

	for i := 1; i <= count; i++ {
		go func(id int) {
			defer wg.Done()

			<-start

			favorite := favoriteTestValue("race", id)

			if err := store.Add(favorite); err != nil {
				t.Error(err)
			}
		}(i)
	}

	close(start)
	wg.Wait()

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != count {
		t.Fatalf("%d favoris attendus, obtenu : %d", count, len(result))
	}

	seenIDs := make(map[int]bool)

	for _, favorite := range result {
		if seenIDs[favorite.ID] {
			t.Error("favori dupliqué")
		}

		seenIDs[favorite.ID] = true
	}

	for id := 1; id <= count; id++ {
		if !seenIDs[id] {
			t.Errorf("favori %d manquant", id)
		}
	}
}

func TestFavoriteStoreConcurrentDuplicate(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	const count = 50

	var wg sync.WaitGroup

	wg.Add(count)

	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()

			if err := store.Add(favoriteTestValue("race", 1)); err != nil {
				t.Error(err)
			}
		}()
	}

	wg.Wait()

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 {
		t.Errorf("un seul favori attendu, obtenu : %d", len(result))
	}
}

func TestFavoriteStoreConcurrentRemove(t *testing.T) {
	store, _ := newFavoriteTestStore(t)

	const count = 20

	for i := 1; i <= count; i++ {
		if err := store.Add(favoriteTestValue("pet", i)); err != nil {
			t.Fatal(err)
		}
	}

	var wg sync.WaitGroup

	wg.Add(count)

	for i := 1; i <= count; i++ {
		go func(id int) {
			defer wg.Done()

			if err := store.Remove("pet", id); err != nil {
				t.Error(err)
			}
		}(i)
	}

	wg.Wait()

	result, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Error("tous les favoris devaient être supprimés")
	}
}

func TestFavoriteStoreTemporaryFileCleanup(t *testing.T) {
	store, path := newFavoriteTestStore(t)

	for i := 1; i <= 5; i++ {
		if err := store.Add(favoriteTestValue("race", i)); err != nil {
			t.Fatal(err)
		}
	}

	files, err := filepath.Glob(
		filepath.Join(filepath.Dir(path), ".favorites-*.tmp"),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 0 {
		t.Errorf("fichiers temporaires résiduels : %v", files)
	}
}
