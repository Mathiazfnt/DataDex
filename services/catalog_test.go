package services

import (
	"DataDex/battlenet"
	"DataDex/config"
	"DataDex/models"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// catalogTestServer contient les compteurs et les paramètres
// du serveur Battle.net simulé.
type catalogTestServer struct {
	tokenRequests atomic.Int32
	apiRequests   atomic.Int32
	indexRequests atomic.Int32
	raceRequests  atomic.Int32
	failIndex     atomic.Bool
	failRace      atomic.Bool
}

// writeCatalogTestResponse écrit une réponse HTTP simulée.
func writeCatalogTestResponse(
	t *testing.T,
	w http.ResponseWriter,
	statusCode int,
	response string,
) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_, err := w.Write([]byte(response))

	if err != nil {
		t.Errorf("impossible d'écrire la réponse : %v", err)
	}
}

// newCatalogTestService initialise un service du catalogue
// connecté à un serveur HTTP local simulant Battle.net.
func newCatalogTestService(
	t *testing.T,
	ttl time.Duration,
) (*CatalogService, *catalogTestServer) {
	t.Helper()

	state := &catalogTestServer{}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/token" {
				state.tokenRequests.Add(1)

				if r.Method != http.MethodPost {
					t.Errorf("méthode OAuth incorrecte : %s", r.Method)
				}

				username, password, ok := r.BasicAuth()

				if !ok || username != "test_id" ||
					password != "test_secret" {
					t.Error("authentification OAuth incorrecte")
				}

				writeCatalogTestResponse(
					t,
					w,
					http.StatusOK,
					`{
						"access_token": "test_token",
						"token_type": "bearer",
						"expires_in": 3600
					}`,
				)

				return
			}

			state.apiRequests.Add(1)

			if r.Method != http.MethodGet {
				t.Errorf("méthode API incorrecte : %s", r.Method)
			}

			if r.Header.Get("Authorization") != "Bearer test_token" {
				t.Error("authentification Bearer incorrecte")
			}

			if r.Header.Get("Accept") != "application/json" {
				t.Error("header Accept incorrect")
			}

			if r.URL.Query().Get("namespace") != "static-eu" {
				t.Error("namespace incorrect")
			}

			if r.URL.Query().Get("locale") != "fr_FR" {
				t.Error("locale incorrecte")
			}

			switch r.URL.Path {
			case "/data/wow/playable-race/index":
				state.indexRequests.Add(1)

				if state.failIndex.Load() {
					writeCatalogTestResponse(
						t,
						w,
						http.StatusServiceUnavailable,
						`{"error":"service_unavailable"}`,
					)

					return
				}

				writeCatalogTestResponse(
					t,
					w,
					http.StatusOK,
					`{
						"races": [
							{"id": 1, "name": "Humain"},
							{"id": 2, "name": "Orc"}
						]
					}`,
				)

			case "/data/wow/playable-race/1":
				state.raceRequests.Add(1)

				writeCatalogTestResponse(
					t,
					w,
					http.StatusOK,
					`{
						"id": 1,
						"name": "Humain",
						"gender_name": {
							"male": "Humain",
							"female": "Humaine"
						},
						"faction": {
							"type": "ALLIANCE",
							"name": "Alliance"
						},
						"is_selectable": true,
						"is_allied_race": false,
						"playable_classes": [
							{"id": 1, "name": "Guerrier"},
							{"id": 8, "name": "Mage"}
						],
						"racial_spells": [
							{"id": 20598, "name": "L'esprit humain"}
						]
					}`,
				)

			case "/data/wow/playable-race/2":
				state.raceRequests.Add(1)

				if state.failRace.Load() {
					writeCatalogTestResponse(
						t,
						w,
						http.StatusServiceUnavailable,
						`{"error":"service_unavailable"}`,
					)

					return
				}

				writeCatalogTestResponse(
					t,
					w,
					http.StatusOK,
					`{
						"id": 2,
						"name": "Orc",
						"gender_name": {
							"male": "Orc",
							"female": "Orque"
						},
						"faction": {
							"type": "HORDE",
							"name": "Horde"
						},
						"is_selectable": true,
						"is_allied_race": false,
						"playable_classes": [
							{"id": 1, "name": "Guerrier"},
							{"id": 7, "name": "Chaman"}
						],
						"racial_spells": [
							{"id": 20572, "name": "Fureur sanguinaire"}
						]
					}`,
				)

			default:
				t.Errorf("endpoint inattendu : %s", r.URL.Path)

				http.NotFound(w, r)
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
		t.Fatalf("impossible de créer le service : %v", err)
	}

	return service, state
}

// expectedCatalogRaces retourne les données attendues
// après le décodage des réponses du serveur simulé.
func expectedCatalogRaces() []models.Race {
	return []models.Race{
		{
			ID:   1,
			Name: "Humain",
			GenderName: models.GenderName{
				Male:   "Humain",
				Female: "Humaine",
			},
			Faction: models.Faction{
				Type: "ALLIANCE",
				Name: "Alliance",
			},
			IsSelectable: true,
			IsAlliedRace: false,
			PlayableClasses: []models.ResourceReference{
				{ID: 1, Name: "Guerrier"},
				{ID: 8, Name: "Mage"},
			},
			RacialSpells: []models.ResourceReference{
				{ID: 20598, Name: "L'esprit humain"},
			},
		},
		{
			ID:   2,
			Name: "Orc",
			GenderName: models.GenderName{
				Male:   "Orc",
				Female: "Orque",
			},
			Faction: models.Faction{
				Type: "HORDE",
				Name: "Horde",
			},
			IsSelectable: true,
			IsAlliedRace: false,
			PlayableClasses: []models.ResourceReference{
				{ID: 1, Name: "Guerrier"},
				{ID: 7, Name: "Chaman"},
			},
			RacialSpells: []models.ResourceReference{
				{ID: 20572, Name: "Fureur sanguinaire"},
			},
		},
	}
}

// checkCatalogTestError vérifie qu'une erreur est présente
// et contient le message attendu.
func checkCatalogTestError(
	t *testing.T,
	err error,
	expected string,
) {
	t.Helper()

	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	if !strings.Contains(
		strings.ToLower(err.Error()),
		strings.ToLower(expected),
	) {
		t.Errorf(
			"erreur attendue : %s, obtenue : %v",
			expected,
			err,
		)
	}
}

// checkCatalogRequestCounts vérifie le nombre de requêtes
// envoyées aux endpoints OAuth et Battle.net.
func checkCatalogRequestCounts(
	t *testing.T,
	state *catalogTestServer,
	expectedTokens int32,
	expectedIndexes int32,
	expectedRaces int32,
) {
	t.Helper()

	if state.tokenRequests.Load() != expectedTokens {
		t.Errorf(
			"requêtes OAuth attendues : %d, obtenues : %d",
			expectedTokens,
			state.tokenRequests.Load(),
		)
	}

	if state.indexRequests.Load() != expectedIndexes {
		t.Errorf(
			"requêtes index attendues : %d, obtenues : %d",
			expectedIndexes,
			state.indexRequests.Load(),
		)
	}

	if state.raceRequests.Load() != expectedRaces {
		t.Errorf(
			"requêtes détails attendues : %d, obtenues : %d",
			expectedRaces,
			state.raceRequests.Load(),
		)
	}

	expectedAPI := expectedIndexes + expectedRaces

	if state.apiRequests.Load() != expectedAPI {
		t.Errorf(
			"requêtes API attendues : %d, obtenues : %d",
			expectedAPI,
			state.apiRequests.Load(),
		)
	}
}

// TestNewCatalogService vérifie la création du service,
// la validation du client et celle du TTL.
func TestNewCatalogService(t *testing.T) {
	client := battlenet.NewClient(config.Config{})

	type testCase struct {
		name          string
		client        *battlenet.Client
		ttl           time.Duration
		expectedError string
	}

	tests := []testCase{
		{
			name:   "valid_configuration",
			client: client,
			ttl:    30 * time.Minute,
		},
		{
			name:   "short_ttl",
			client: client,
			ttl:    time.Second,
		},
		{
			name:   "minimum_ttl",
			client: client,
			ttl:    time.Nanosecond,
		},
		{
			name:          "nil_client",
			client:        nil,
			ttl:           time.Minute,
			expectedError: "le client Battle.net ne peut pas être nil",
		},
		{
			name:          "zero_ttl",
			client:        client,
			ttl:           0,
			expectedError: "la durée de validité du cache doit être positive",
		},
		{
			name:          "negative_ttl",
			client:        client,
			ttl:           -time.Minute,
			expectedError: "la durée de validité du cache doit être positive",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, err := NewCatalogService(
				test.client,
				test.ttl,
			)

			if test.expectedError != "" {
				checkCatalogTestError(
					t,
					err,
					test.expectedError,
				)

				if service != nil {
					t.Error("aucun service ne devait être créé")
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if service == nil {
				t.Fatal("le service devait être créé")
			}

			if service.client != test.client {
				t.Error("le client enregistré est incorrect")
			}

			if service.raceCache == nil {
				t.Error("le cache des races devait être initialisé")
			}
		})
	}
}

// TestCloneRaces vérifie que la copie du catalogue
// ne partage pas les données modifiables de l'original.
func TestCloneRaces(t *testing.T) {
	original := expectedCatalogRaces()

	cloned := cloneRaces(original)

	if !reflect.DeepEqual(original, cloned) {
		t.Fatal("la copie doit initialement être identique")
	}

	cloned[0].ID = 999
	cloned[0].Name = "Race modifiée"
	cloned[0].GenderName.Male = "Nom modifié"
	cloned[0].Faction.Type = "MODIFIED"
	cloned[0].Faction.Name = "Faction modifiée"
	cloned[0].IsSelectable = false
	cloned[0].IsAlliedRace = true

	cloned[0].PlayableClasses[0].ID = 999
	cloned[0].PlayableClasses[0].Name = "Classe modifiée"

	cloned[0].RacialSpells[0].ID = 999
	cloned[0].RacialSpells[0].Name = "Sort modifié"

	cloned[0], cloned[1] = cloned[1], cloned[0]

	if !reflect.DeepEqual(original, expectedCatalogRaces()) {
		t.Error("la copie a modifié les données originales")
	}
}

// TestCloneRacesNil vérifie le comportement
// lorsque le catalogue est nil.
func TestCloneRacesNil(t *testing.T) {
	result := cloneRaces(nil)

	if result != nil {
		t.Error("un slice nil était attendu")
	}
}

// TestCloneRacesEmpty vérifie qu'un slice vide
// non nil reste un slice vide non nil.
func TestCloneRacesEmpty(t *testing.T) {
	original := make([]models.Race, 0)

	result := cloneRaces(original)

	if result == nil {
		t.Fatal("un slice non nil était attendu")
	}

	if len(result) != 0 {
		t.Error("le slice devait rester vide")
	}
}

// TestCloneRacesOptionalLists vérifie la conservation
// des listes internes absentes ou vides.
func TestCloneRacesOptionalLists(t *testing.T) {
	original := []models.Race{
		{
			ID:              1,
			Name:            "Humain",
			PlayableClasses: nil,
			RacialSpells:    nil,
		},
		{
			ID:              2,
			Name:            "Orc",
			PlayableClasses: []models.ResourceReference{},
			RacialSpells:    []models.ResourceReference{},
		},
	}

	result := cloneRaces(original)

	if !reflect.DeepEqual(result, original) {
		t.Error("les listes optionnelles doivent être conservées")
	}

	if result[0].PlayableClasses != nil {
		t.Error("la liste des classes devait rester nil")
	}

	if result[0].RacialSpells != nil {
		t.Error("la liste des sorts devait rester nil")
	}

	if result[1].PlayableClasses == nil {
		t.Error("la liste vide des classes devait rester non nil")
	}

	if result[1].RacialSpells == nil {
		t.Error("la liste vide des sorts devait rester non nil")
	}
}

// TestCatalogServiceGetRaces vérifie la récupération
// initiale du catalogue complet.
func TestCatalogServiceGetRaces(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	checkCatalogRequestCounts(t, state, 0, 0, 0)

	result, err := service.GetRaces()

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	expected := expectedCatalogRaces()

	if !reflect.DeepEqual(result, expected) {
		t.Errorf(
			"catalogue attendu : %+v, obtenu : %+v",
			expected,
			result,
		)
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)
}

// TestCatalogServiceCacheReuse vérifie que plusieurs
// appels ne déclenchent pas de nouvelles requêtes.
func TestCatalogServiceCacheReuse(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	const requestCount = 100

	expected := expectedCatalogRaces()

	for i := 0; i < requestCount; i++ {
		result, err := service.GetRaces()

		if err != nil {
			t.Fatalf("échec de l'appel %d : %v", i, err)
		}

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("données incorrectes à l'appel %d", i)
		}
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)
}

// TestCatalogServiceCacheIsolation vérifie que la
// modification des données retournées ne modifie pas le cache.
func TestCatalogServiceCacheIsolation(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	firstResult, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(firstResult, expectedCatalogRaces()) {
		t.Fatal("catalogue initial incorrect")
	}

	firstResult[0].Name = "Race modifiée"
	firstResult[0].GenderName.Male = "Nom modifié"
	firstResult[0].Faction.Name = "Faction modifiée"

	firstResult[0].IsSelectable = false
	firstResult[0].IsAlliedRace = true

	firstResult[0].PlayableClasses[0].Name = "Classe modifiée"
	firstResult[0].RacialSpells[0].Name = "Sort modifié"

	firstResult[0], firstResult[1] =
		firstResult[1], firstResult[0]

	secondResult, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(secondResult, expectedCatalogRaces()) {
		t.Error("les données mises en cache ont été modifiées")
	}

	// Vérification dans le sens inverse.
	secondResult[0].PlayableClasses[0].Name = "Autre modification"

	thirdResult, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(thirdResult, expectedCatalogRaces()) {
		t.Error("les différentes copies ne sont pas indépendantes")
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)
}

// TestCatalogServiceInvalidateRaces vérifie qu'une
// invalidation provoque un nouveau chargement.
func TestCatalogServiceInvalidateRaces(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	firstResult, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)

	service.InvalidateRaces()

	// L'invalidation seule ne doit déclencher aucune requête.
	checkCatalogRequestCounts(t, state, 1, 1, 2)

	secondResult, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(firstResult, secondResult) {
		t.Error("les données récupérées sont incorrectes")
	}

	// Deux chargements du catalogue, mais un seul token OAuth.
	checkCatalogRequestCounts(t, state, 1, 2, 4)

	_, err = service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, state, 1, 2, 4)
}

// TestCatalogServiceInvalidateEmpty vérifie qu'un cache
// non initialisé peut être invalidé sans effet secondaire.
func TestCatalogServiceInvalidateEmpty(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	service.InvalidateRaces()
	service.InvalidateRaces()

	checkCatalogRequestCounts(t, state, 0, 0, 0)

	result, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("le catalogue récupéré est incorrect")
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)
}

// TestCatalogServiceExpiration vérifie qu'un cache expiré
// provoque automatiquement un nouveau chargement.
func TestCatalogServiceExpiration(t *testing.T) {
	const ttl = time.Millisecond

	service, state := newCatalogTestService(t, ttl)

	_, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)

	// Le délai dépasse volontairement le TTL du cache.
	time.Sleep(10 * ttl)

	result, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("le catalogue renouvelé est incorrect")
	}

	checkCatalogRequestCounts(t, state, 1, 2, 4)
}

// TestCatalogServiceIndexFailure vérifie qu'une erreur
// de l'index ne produit aucune donnée mise en cache.
func TestCatalogServiceIndexFailure(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	state.failIndex.Store(true)

	result, err := service.GetRaces()

	checkCatalogTestError(
		t,
		err,
		"impossible de récupérer le catalogue des races",
	)

	checkCatalogTestError(
		t,
		err,
		"statut HTTP : 503",
	)

	if result != nil {
		t.Error("aucune donnée ne devait être retournée")
	}

	checkCatalogRequestCounts(t, state, 1, 1, 0)

	// Simulation du rétablissement de l'API.
	state.failIndex.Store(false)

	result, err = service.GetRaces()

	if err != nil {
		t.Fatalf("la nouvelle tentative devait réussir : %v", err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("les données récupérées sont incorrectes")
	}

	checkCatalogRequestCounts(t, state, 1, 2, 2)

	// Le catalogue récupéré doit désormais être mis en cache.
	_, err = service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, state, 1, 2, 2)
}

// TestCatalogServicePartialFailure vérifie qu'un catalogue
// incomplet n'est jamais enregistré dans le cache.
func TestCatalogServicePartialFailure(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	state.failRace.Store(true)

	result, err := service.GetRaces()

	checkCatalogTestError(
		t,
		err,
		"impossible de récupérer les détails de la race 2",
	)

	checkCatalogTestError(
		t,
		err,
		"statut HTTP : 503",
	)

	if result != nil {
		t.Error("aucun résultat partiel ne devait être retourné")
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)

	state.failRace.Store(false)

	result, err = service.GetRaces()

	if err != nil {
		t.Fatalf("la nouvelle tentative devait réussir : %v", err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("le catalogue complet devait être récupéré")
	}

	checkCatalogRequestCounts(t, state, 1, 2, 4)

	_, err = service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, state, 1, 2, 4)
}

// TestCatalogServiceValidCacheDuringFailure vérifie
// qu'un cache valide reste utilisable lorsque l'API est indisponible.
func TestCatalogServiceValidCacheDuringFailure(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	_, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	state.failIndex.Store(true)
	state.failRace.Store(true)

	result, err := service.GetRaces()

	if err != nil {
		t.Fatalf("le cache valide devait être utilisé : %v", err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("les données mises en cache sont incorrectes")
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)
}

// TestCatalogServiceRefreshFailure vérifie qu'un échec
// de renouvellement ne retourne pas de données expirées.
func TestCatalogServiceRefreshFailure(t *testing.T) {
	const ttl = time.Millisecond

	service, state := newCatalogTestService(t, ttl)

	_, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)

	time.Sleep(10 * ttl)

	state.failIndex.Store(true)

	result, err := service.GetRaces()

	checkCatalogTestError(t, err, "statut HTTP : 503")

	if result != nil {
		t.Error("les données expirées ne devaient pas être retournées")
	}

	checkCatalogRequestCounts(t, state, 1, 2, 2)

	state.failIndex.Store(false)

	result, err = service.GetRaces()

	if err != nil {
		t.Fatalf("le renouvellement devait réussir : %v", err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("le catalogue renouvelé est incorrect")
	}

	checkCatalogRequestCounts(t, state, 1, 3, 4)
}

// TestCatalogServiceConcurrentAccess vérifie que plusieurs
// utilisateurs simultanés ne déclenchent qu'un seul chargement.
func TestCatalogServiceConcurrentAccess(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	const goroutineCount = 50

	runConcurrent := func() {
		t.Helper()

		var wg sync.WaitGroup

		start := make(chan struct{})

		wg.Add(goroutineCount)

		for i := 0; i < goroutineCount; i++ {
			go func() {
				defer wg.Done()

				<-start

				result, err := service.GetRaces()

				if err != nil {
					t.Errorf("erreur concurrente : %v", err)
					return
				}

				if !reflect.DeepEqual(
					result,
					expectedCatalogRaces(),
				) {
					t.Error("catalogue incorrect")
				}
			}()
		}

		close(start)

		wg.Wait()
	}

	// Premier chargement concurrent.
	runConcurrent()

	checkCatalogRequestCounts(t, state, 1, 1, 2)

	// Réutilisation concurrente du cache.
	runConcurrent()

	checkCatalogRequestCounts(t, state, 1, 1, 2)

	// Invalidation et nouveau chargement concurrent.
	service.InvalidateRaces()

	runConcurrent()

	checkCatalogRequestCounts(t, state, 1, 2, 4)
}

// TestCatalogServiceConcurrentIsolation vérifie que chaque
// utilisateur reçoit une copie indépendante du catalogue.
func TestCatalogServiceConcurrentIsolation(t *testing.T) {
	service, state := newCatalogTestService(
		t,
		30*time.Minute,
	)

	const goroutineCount = 50

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func(index int) {
			defer wg.Done()

			<-start

			result, err := service.GetRaces()

			if err != nil {
				t.Errorf("erreur concurrente : %v", err)
				return
			}

			if !reflect.DeepEqual(result, expectedCatalogRaces()) {
				t.Error("catalogue initial incorrect")
				return
			}

			customName := fmt.Sprintf("race_%d", index)

			result[0].Name = customName
			result[0].Faction.Name = customName

			result[0].PlayableClasses[0].Name = customName
			result[0].RacialSpells[0].Name = customName

			result[0], result[1] = result[1], result[0]

			if result[1].Name != customName {
				t.Error("la copie a été modifiée par un autre utilisateur")
			}

			if result[1].PlayableClasses[0].Name != customName {
				t.Error("la liste des classes est partagée")
			}

			if result[1].RacialSpells[0].Name != customName {
				t.Error("la liste des sorts est partagée")
			}
		}(i)
	}

	close(start)

	wg.Wait()

	result, err := service.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expectedCatalogRaces()) {
		t.Error("les accès concurrents ont modifié le cache")
	}

	checkCatalogRequestCounts(t, state, 1, 1, 2)
}

// TestCatalogServiceIndependentInstances vérifie que deux
// services distincts ne partagent pas leurs caches.
func TestCatalogServiceIndependentInstances(t *testing.T) {
	firstService, firstState := newCatalogTestService(
		t,
		30*time.Minute,
	)

	secondService, secondState := newCatalogTestService(
		t,
		time.Hour,
	)

	_, err := firstService.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, firstState, 1, 1, 2)
	checkCatalogRequestCounts(t, secondState, 0, 0, 0)

	_, err = secondService.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, secondState, 1, 1, 2)

	firstService.InvalidateRaces()

	_, err = secondService.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, firstState, 1, 1, 2)
	checkCatalogRequestCounts(t, secondState, 1, 1, 2)

	_, err = firstService.GetRaces()

	if err != nil {
		t.Fatal(err)
	}

	checkCatalogRequestCounts(t, firstState, 1, 2, 4)
	checkCatalogRequestCounts(t, secondState, 1, 1, 2)
}
