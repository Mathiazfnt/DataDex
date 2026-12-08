package battlenet

import (
	"DataDex/config"
	"DataDex/models"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// newRaceTestClient crée un client Battle.net utilisant
// un serveur HTTP local simulant OAuth et l'API.
func newRaceTestClient(
	t *testing.T,
	handler http.HandlerFunc,
) (*Client, *atomic.Int32) {
	t.Helper()

	var tokenRequests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			if r.URL.Path == "/token" {
				tokenRequests.Add(1)

				if r.Method != http.MethodPost {
					t.Errorf("méthode OAuth incorrecte : %s", r.Method)
				}

				username, password, ok := r.BasicAuth()

				if !ok || username != "test_id" || password != "test_secret" {
					t.Error("authentification OAuth incorrecte")
				}

				w.WriteHeader(http.StatusOK)

				_, err := w.Write([]byte(`{
					"access_token": "test_token",
					"token_type": "bearer",
					"expires_in": 3600
				}`))

				if err != nil {
					t.Errorf("impossible d'écrire le token : %v", err)
				}

				return
			}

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

			handler(w, r)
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
	}

	return NewClient(cfg), &tokenRequests
}

// writeRaceTestResponse écrit une réponse HTTP simulée.
func writeRaceTestResponse(
	t *testing.T,
	w http.ResponseWriter,
	statusCode int,
	response string,
) {
	t.Helper()

	w.WriteHeader(statusCode)

	_, err := w.Write([]byte(response))

	if err != nil {
		t.Errorf("impossible d'écrire la réponse : %v", err)
	}
}

// checkRaceTestError vérifie la présence et le contenu d'une erreur.
func checkRaceTestError(t *testing.T, err error, expected string) {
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

// validRaceJSON génère les données JSON d'une race valide.
func validRaceJSON(id int, name string) string {
	return fmt.Sprintf(`{
		"id": %d,
		"name": %q,
		"gender_name": {
			"male": %q,
			"female": %q
		},
		"faction": {
			"type": "ALLIANCE",
			"name": "Alliance"
		},
		"is_selectable": true,
		"is_allied_race": false,
		"playable_classes": [
			{
				"id": 1,
				"name": "Guerrier"
			},
			{
				"id": 8,
				"name": "Mage"
			}
		],
		"racial_spells": [
			{
				"id": 20598,
				"name": "L'esprit humain"
			}
		]
	}`, id, name, name, name)
}

// TestGetRaceIndex vérifie la récupération et la validation
// de l'index des races.
func TestGetRaceIndex(t *testing.T) {
	type testCase struct {
		name          string
		statusCode    int
		response      string
		expectedRaces []models.ResourceReference
		expectedError string
	}

	tests := []testCase{
		{
			name:       "valid_index",
			statusCode: http.StatusOK,
			response: `{
				"races": [
					{"id": 1, "name": "Humain"},
					{"id": 2, "name": "Orc"}
				]
			}`,
			expectedRaces: []models.ResourceReference{
				{ID: 1, Name: "Humain"},
				{ID: 2, Name: "Orc"},
			},
		},
		{
			name:       "duplicate_names",
			statusCode: http.StatusOK,
			response: `{
				"races": [
					{"id": 24, "name": "Pandaren"},
					{"id": 25, "name": "Pandaren"}
				]
			}`,
			expectedRaces: []models.ResourceReference{
				{ID: 24, Name: "Pandaren"},
				{ID: 25, Name: "Pandaren"},
			},
		},
		{
			name:          "empty_index",
			statusCode:    http.StatusOK,
			response:      `{"races":[]}`,
			expectedError: "index des races Battle.net est vide",
		},
		{
			name:          "missing_races",
			statusCode:    http.StatusOK,
			response:      `{}`,
			expectedError: "index des races Battle.net est vide",
		},
		{
			name:          "null_races",
			statusCode:    http.StatusOK,
			response:      `{"races":null}`,
			expectedError: "index des races Battle.net est vide",
		},
		{
			name:          "zero_id",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"id":0,"name":"Humain"}]}`,
			expectedError: "identifiant de race invalide",
		},
		{
			name:          "negative_id",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"id":-1,"name":"Humain"}]}`,
			expectedError: "identifiant de race invalide",
		},
		{
			name:          "missing_id",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"name":"Humain"}]}`,
			expectedError: "identifiant de race invalide",
		},
		{
			name:          "empty_name",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"id":1,"name":""}]}`,
			expectedError: "nom manquant",
		},
		{
			name:          "whitespace_name",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"id":1,"name":"   "}]}`,
			expectedError: "nom manquant",
		},
		{
			name:          "missing_name",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"id":1}]}`,
			expectedError: "nom manquant",
		},
		{
			name:       "duplicate_id",
			statusCode: http.StatusOK,
			response: `{
				"races": [
					{"id": 1, "name": "Humain"},
					{"id": 1, "name": "Orc"}
				]
			}`,
			expectedError: "identifiant de race dupliqué",
		},
		{
			name:          "invalid_json",
			statusCode:    http.StatusOK,
			response:      `{"races":`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "invalid_id_type",
			statusCode:    http.StatusOK,
			response:      `{"races":[{"id":"1","name":"Humain"}]}`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "not_found",
			statusCode:    http.StatusNotFound,
			response:      `{"error":"not_found"}`,
			expectedError: "statut HTTP : 404",
		},
		{
			name:          "rate_limit",
			statusCode:    http.StatusTooManyRequests,
			response:      `{"error":"rate_limit_exceeded"}`,
			expectedError: "statut HTTP : 429",
		},
		{
			name:          "service_unavailable",
			statusCode:    http.StatusServiceUnavailable,
			response:      `{"error":"service_unavailable"}`,
			expectedError: "statut HTTP : 503",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var apiRequests atomic.Int32

			client, tokenRequests := newRaceTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					apiRequests.Add(1)

					if r.URL.Path != "/data/wow/playable-race/index" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeRaceTestResponse(
						t,
						w,
						test.statusCode,
						test.response,
					)
				},
			)

			result, err := client.GetRaceIndex()

			if apiRequests.Load() != 1 {
				t.Errorf(
					"une requête API attendue, obtenu : %d",
					apiRequests.Load(),
				)
			}

			if tokenRequests.Load() != 1 {
				t.Errorf(
					"une requête OAuth attendue, obtenu : %d",
					tokenRequests.Load(),
				)
			}

			if test.expectedError != "" {
				checkRaceTestError(t, err, test.expectedError)

				if result.Races != nil {
					t.Error("une structure RaceIndex vide était attendue")
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if !slices.Equal(result.Races, test.expectedRaces) {
				t.Errorf(
					"races attendues : %+v, obtenues : %+v",
					test.expectedRaces,
					result.Races,
				)
			}
		})
	}
}

// TestGetRace vérifie le décodage complet d'une race.
func TestGetRace(t *testing.T) {
	client, tokenRequests := newRaceTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/data/wow/playable-race/1" {
				t.Errorf("endpoint incorrect : %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			response := `{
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
					{
						"id": 1,
						"name": "Guerrier"
					},
					{
						"id": 8,
						"name": "Mage"
					}
				],
				"racial_spells": [
					{
						"id": 20598,
						"name": "L'esprit humain"
					}
				]
			}`

			writeRaceTestResponse(t, w, http.StatusOK, response)
		},
	)

	result, err := client.GetRace(1)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	expected := models.Race{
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
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf(
			"race attendue : %+v, obtenue : %+v",
			expected,
			result,
		)
	}

	if tokenRequests.Load() != 1 {
		t.Error("une seule requête OAuth était attendue")
	}
}

// TestGetRaceInvalidID vérifie qu'un identifiant invalide
// ne provoque aucune requête HTTP.
func TestGetRaceInvalidID(t *testing.T) {
	ids := []int{0, -1, -100}

	for _, id := range ids {
		t.Run(fmt.Sprintf("id_%d", id), func(t *testing.T) {
			var apiRequests atomic.Int32

			client, tokenRequests := newRaceTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					apiRequests.Add(1)
					t.Error("aucune requête API ne devait être envoyée")
					http.NotFound(w, r)
				},
			)

			result, err := client.GetRace(id)

			checkRaceTestError(t, err, "identifiant de race invalide")

			if !reflect.DeepEqual(result, models.Race{}) {
				t.Error("une structure Race vide était attendue")
			}

			if apiRequests.Load() != 0 {
				t.Error("une requête API a été envoyée inutilement")
			}

			if tokenRequests.Load() != 0 {
				t.Error("une requête OAuth a été envoyée inutilement")
			}
		})
	}
}

// TestGetRaceInvalidResponses vérifie les erreurs HTTP,
// les réponses JSON invalides et les données incohérentes.
func TestGetRaceInvalidResponses(t *testing.T) {
	validResponse := validRaceJSON(1, "Humain")

	type testCase struct {
		name          string
		statusCode    int
		response      string
		expectedError string
	}

	tests := []testCase{
		{
			name:          "not_found",
			statusCode:    http.StatusNotFound,
			response:      `{"error":"not_found"}`,
			expectedError: "statut HTTP : 404",
		},
		{
			name:          "unauthorized",
			statusCode:    http.StatusUnauthorized,
			response:      `{"error":"unauthorized"}`,
			expectedError: "statut HTTP : 401",
		},
		{
			name:          "rate_limit",
			statusCode:    http.StatusTooManyRequests,
			response:      `{"error":"rate_limit_exceeded"}`,
			expectedError: "statut HTTP : 429",
		},
		{
			name:          "service_unavailable",
			statusCode:    http.StatusServiceUnavailable,
			response:      `{"error":"service_unavailable"}`,
			expectedError: "statut HTTP : 503",
		},
		{
			name:          "invalid_json",
			statusCode:    http.StatusOK,
			response:      `{"id":`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "empty_response",
			statusCode:    http.StatusOK,
			response:      "",
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "null_response",
			statusCode:    http.StatusOK,
			response:      `null`,
			expectedError: "identifiant de race incorrect",
		},
		{
			name:          "empty_object",
			statusCode:    http.StatusOK,
			response:      `{}`,
			expectedError: "identifiant de race incorrect",
		},
		{
			name:          "incorrect_id",
			statusCode:    http.StatusOK,
			response:      validRaceJSON(2, "Orc"),
			expectedError: "identifiant de race incorrect",
		},
		{
			name:       "empty_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "Humain"`,
				`"name": ""`,
				1,
			),
			expectedError: "nom manquant",
		},
		{
			name:       "whitespace_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "Humain"`,
				`"name": "   "`,
				1,
			),
			expectedError: "nom manquant",
		},
		{
			name:       "empty_faction_type",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"type": "ALLIANCE"`,
				`"type": ""`,
				1,
			),
			expectedError: "faction invalide",
		},
		{
			name:       "empty_faction_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "Alliance"`,
				`"name": ""`,
				1,
			),
			expectedError: "faction invalide",
		},
		{
			name:       "empty_male_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"male": "Humain"`,
				`"male": ""`,
				1,
			),
			expectedError: "noms masculin ou féminin manquants",
		},
		{
			name:       "empty_female_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"female": "Humain"`,
				`"female": ""`,
				1,
			),
			expectedError: "noms masculin ou féminin manquants",
		},
		{
			name:       "invalid_class_id",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"id": 8`,
				`"id": 0`,
				1,
			),
			expectedError: "classe invalide",
		},
		{
			name:       "empty_class_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "Mage"`,
				`"name": ""`,
				1,
			),
			expectedError: "classe invalide",
		},
		{
			name:       "invalid_spell_id",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"id": 20598`,
				`"id": -1`,
				1,
			),
			expectedError: "sort racial invalide",
		},
		{
			name:       "empty_spell_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "L'esprit humain"`,
				`"name": "   "`,
				1,
			),
			expectedError: "sort racial invalide",
		},
		{
			name:       "invalid_boolean_type",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"is_selectable": true`,
				`"is_selectable": "true"`,
				1,
			),
			expectedError: "décoder la réponse JSON",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _ := newRaceTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/playable-race/1" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeRaceTestResponse(
						t,
						w,
						test.statusCode,
						test.response,
					)
				},
			)

			result, err := client.GetRace(1)

			checkRaceTestError(t, err, test.expectedError)

			if !reflect.DeepEqual(result, models.Race{}) {
				t.Error("une structure Race vide était attendue")
			}
		})
	}
}

// TestGetRaceVariants vérifie les différentes factions
// ainsi que les propriétés booléennes.
func TestGetRaceVariants(t *testing.T) {
	type testCase struct {
		name         string
		id           int
		raceName     string
		factionType  string
		factionName  string
		isSelectable bool
		isAlliedRace bool
	}

	tests := []testCase{
		{
			name:         "alliance",
			id:           1,
			raceName:     "Humain",
			factionType:  "ALLIANCE",
			factionName:  "Alliance",
			isSelectable: true,
			isAlliedRace: false,
		},
		{
			name:         "horde",
			id:           2,
			raceName:     "Orc",
			factionType:  "HORDE",
			factionName:  "Horde",
			isSelectable: true,
			isAlliedRace: false,
		},
		{
			name:         "neutral",
			id:           24,
			raceName:     "Pandaren",
			factionType:  "NEUTRAL",
			factionName:  "Neutre",
			isSelectable: true,
			isAlliedRace: false,
		},
		{
			name:         "non_selectable",
			id:           25,
			raceName:     "Pandaren",
			factionType:  "ALLIANCE",
			factionName:  "Alliance",
			isSelectable: false,
			isAlliedRace: false,
		},
		{
			name:         "allied_race",
			id:           29,
			raceName:     "Elfe du Vide",
			factionType:  "ALLIANCE",
			factionName:  "Alliance",
			isSelectable: true,
			isAlliedRace: true,
		},
		{
			name:         "unknown_faction",
			id:           999,
			raceName:     "Race de test",
			factionType:  "FUTURE_FACTION",
			factionName:  "Faction de test",
			isSelectable: true,
			isAlliedRace: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _ := newRaceTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					expectedPath := fmt.Sprintf(
						"/data/wow/playable-race/%d",
						test.id,
					)

					if r.URL.Path != expectedPath {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					response := fmt.Sprintf(`{
						"id": %d,
						"name": %q,
						"gender_name": {
							"male": %q,
							"female": %q
						},
						"faction": {
							"type": %q,
							"name": %q
						},
						"is_selectable": %t,
						"is_allied_race": %t,
						"playable_classes": [],
						"racial_spells": []
					}`,
						test.id,
						test.raceName,
						test.raceName,
						test.raceName,
						test.factionType,
						test.factionName,
						test.isSelectable,
						test.isAlliedRace,
					)

					writeRaceTestResponse(
						t,
						w,
						http.StatusOK,
						response,
					)
				},
			)

			result, err := client.GetRace(test.id)

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if result.ID != test.id {
				t.Error("identifiant incorrect")
			}

			if result.Name != test.raceName {
				t.Error("nom incorrect")
			}

			if result.Faction.Type != test.factionType {
				t.Error("type de faction incorrect")
			}

			if result.Faction.Name != test.factionName {
				t.Error("nom de faction incorrect")
			}

			if result.IsSelectable != test.isSelectable {
				t.Error("IsSelectable incorrect")
			}

			if result.IsAlliedRace != test.isAlliedRace {
				t.Error("IsAlliedRace incorrect")
			}

			if len(result.PlayableClasses) != 0 {
				t.Error("une liste de classes vide était attendue")
			}

			if len(result.RacialSpells) != 0 {
				t.Error("une liste de sorts vide était attendue")
			}
		})
	}
}

// TestGetRaceDuplicateSpellNames vérifie que plusieurs sorts
// peuvent porter le même nom avec des identifiants différents.
func TestGetRaceDuplicateSpellNames(t *testing.T) {
	client, _ := newRaceTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			response := `{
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
				"playable_classes": [],
				"racial_spells": [
					{"id":20572,"name":"Fureur sanguinaire"},
					{"id":33702,"name":"Fureur sanguinaire"},
					{"id":33697,"name":"Fureur sanguinaire"}
				]
			}`

			writeRaceTestResponse(t, w, http.StatusOK, response)
		},
	)

	result, err := client.GetRace(2)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	expected := []models.ResourceReference{
		{ID: 20572, Name: "Fureur sanguinaire"},
		{ID: 33702, Name: "Fureur sanguinaire"},
		{ID: 33697, Name: "Fureur sanguinaire"},
	}

	if !slices.Equal(result.RacialSpells, expected) {
		t.Errorf(
			"sorts attendus : %+v, obtenus : %+v",
			expected,
			result.RacialSpells,
		)
	}
}

// TestGetRaceMissingOptionalLists vérifie que les listes
// de classes et de sorts peuvent être absentes.
func TestGetRaceMissingOptionalLists(t *testing.T) {
	client, _ := newRaceTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			response := `{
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
				"is_allied_race": false
			}`

			writeRaceTestResponse(t, w, http.StatusOK, response)
		},
	)

	result, err := client.GetRace(1)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if len(result.PlayableClasses) != 0 {
		t.Error("la liste des classes devait être vide")
	}

	if len(result.RacialSpells) != 0 {
		t.Error("la liste des sorts devait être vide")
	}
}

// TestGetAllRaces vérifie la récupération du catalogue complet,
// la conservation de l'ordre et la réutilisation du token OAuth.
func TestGetAllRaces(t *testing.T) {
	var apiRequests atomic.Int32
	var mutex sync.Mutex
	var requestedPaths []string

	client, tokenRequests := newRaceTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			apiRequests.Add(1)

			mutex.Lock()
			requestedPaths = append(requestedPaths, r.URL.Path)
			mutex.Unlock()

			switch r.URL.Path {
			case "/data/wow/playable-race/index":
				writeRaceTestResponse(t, w, http.StatusOK, `{
					"races": [
						{"id":25,"name":"Pandaren"},
						{"id":1,"name":"Humain"},
						{"id":24,"name":"Pandaren"}
					]
				}`)

			case "/data/wow/playable-race/25":
				response := strings.Replace(
					validRaceJSON(25, "Pandaren"),
					`"is_selectable": true`,
					`"is_selectable": false`,
					1,
				)

				writeRaceTestResponse(t, w, http.StatusOK, response)

			case "/data/wow/playable-race/1":
				writeRaceTestResponse(
					t,
					w,
					http.StatusOK,
					validRaceJSON(1, "Humain"),
				)

			case "/data/wow/playable-race/24":
				writeRaceTestResponse(
					t,
					w,
					http.StatusOK,
					validRaceJSON(24, "Pandaren"),
				)

			default:
				t.Errorf("endpoint inattendu : %s", r.URL.Path)
				http.NotFound(w, r)
			}
		},
	)

	races, err := client.GetAllRaces()

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if len(races) != 3 {
		t.Fatalf(
			"trois races attendues, obtenu : %d",
			len(races),
		)
	}

	expectedIDs := []int{25, 1, 24}
	actualIDs := make([]int, 0, len(races))

	for _, race := range races {
		actualIDs = append(actualIDs, race.ID)

		if race.Name == "" {
			t.Error("une race possède un nom vide")
		}

		if len(race.PlayableClasses) == 0 {
			t.Error("les détails des classes sont manquants")
		}

		if len(race.RacialSpells) == 0 {
			t.Error("les détails des sorts sont manquants")
		}
	}

	if !slices.Equal(actualIDs, expectedIDs) {
		t.Errorf(
			"ordre attendu : %v, obtenu : %v",
			expectedIDs,
			actualIDs,
		)
	}

	if races[0].Name != "Pandaren" || races[2].Name != "Pandaren" {
		t.Error("les races portant le même nom doivent être conservées")
	}

	if races[0].IsSelectable {
		t.Error("la race non sélectionnable doit être conservée")
	}

	if apiRequests.Load() != 4 {
		t.Errorf(
			"quatre requêtes API attendues, obtenu : %d",
			apiRequests.Load(),
		)
	}

	if tokenRequests.Load() != 1 {
		t.Errorf(
			"une requête OAuth attendue, obtenu : %d",
			tokenRequests.Load(),
		)
	}

	expectedPaths := []string{
		"/data/wow/playable-race/index",
		"/data/wow/playable-race/25",
		"/data/wow/playable-race/1",
		"/data/wow/playable-race/24",
	}

	mutex.Lock()
	defer mutex.Unlock()

	if !slices.Equal(requestedPaths, expectedPaths) {
		t.Errorf(
			"ordre des requêtes attendu : %v, obtenu : %v",
			expectedPaths,
			requestedPaths,
		)
	}
}

// TestGetAllRacesIndexFailure vérifie qu'aucune race
// n'est récupérée si l'index est invalide.
func TestGetAllRacesIndexFailure(t *testing.T) {
	type testCase struct {
		name          string
		statusCode    int
		response      string
		expectedError string
	}

	tests := []testCase{
		{
			name:          "http_error",
			statusCode:    http.StatusServiceUnavailable,
			response:      `{"error":"service_unavailable"}`,
			expectedError: "statut HTTP : 503",
		},
		{
			name:          "empty_index",
			statusCode:    http.StatusOK,
			response:      `{"races":[]}`,
			expectedError: "index des races Battle.net est vide",
		},
		{
			name:       "duplicate_id",
			statusCode: http.StatusOK,
			response: `{
				"races": [
					{"id":1,"name":"Humain"},
					{"id":1,"name":"Orc"}
				]
			}`,
			expectedError: "identifiant de race dupliqué",
		},
		{
			name:          "invalid_json",
			statusCode:    http.StatusOK,
			response:      `{"races":`,
			expectedError: "décoder la réponse JSON",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var apiRequests atomic.Int32

			client, _ := newRaceTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					apiRequests.Add(1)

					if r.URL.Path != "/data/wow/playable-race/index" {
						t.Error("aucun détail ne devait être demandé")
						http.NotFound(w, r)
						return
					}

					writeRaceTestResponse(
						t,
						w,
						test.statusCode,
						test.response,
					)
				},
			)

			races, err := client.GetAllRaces()

			checkRaceTestError(
				t,
				err,
				"impossible de récupérer la liste des races",
			)

			checkRaceTestError(t, err, test.expectedError)

			if races != nil {
				t.Error("un slice nil était attendu")
			}

			if apiRequests.Load() != 1 {
				t.Errorf(
					"une requête API attendue, obtenu : %d",
					apiRequests.Load(),
				)
			}
		})
	}
}

// TestGetAllRacesDetailsFailure vérifie que les résultats
// partiels sont rejetés lorsqu'une race est invalide.
func TestGetAllRacesDetailsFailure(t *testing.T) {
	type testCase struct {
		name          string
		statusCode    int
		response      string
		expectedError string
	}

	tests := []testCase{
		{
			name:          "http_error",
			statusCode:    http.StatusServiceUnavailable,
			response:      `{"error":"service_unavailable"}`,
			expectedError: "statut HTTP : 503",
		},
		{
			name:          "invalid_json",
			statusCode:    http.StatusOK,
			response:      `{"id":`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "incorrect_id",
			statusCode:    http.StatusOK,
			response:      validRaceJSON(999, "Race incorrecte"),
			expectedError: "identifiant de race incorrect",
		},
		{
			name:          "missing_name",
			statusCode:    http.StatusOK,
			response:      validRaceJSON(2, ""),
			expectedError: "nom manquant",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var apiRequests atomic.Int32

			client, tokenRequests := newRaceTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					apiRequests.Add(1)

					switch r.URL.Path {
					case "/data/wow/playable-race/index":
						writeRaceTestResponse(t, w, http.StatusOK, `{
							"races": [
								{"id":1,"name":"Humain"},
								{"id":2,"name":"Orc"},
								{"id":3,"name":"Nain"}
							]
						}`)

					case "/data/wow/playable-race/1":
						writeRaceTestResponse(
							t,
							w,
							http.StatusOK,
							validRaceJSON(1, "Humain"),
						)

					case "/data/wow/playable-race/2":
						writeRaceTestResponse(
							t,
							w,
							test.statusCode,
							test.response,
						)

					case "/data/wow/playable-race/3":
						t.Error("la troisième race ne devait pas être demandée")
						http.NotFound(w, r)

					default:
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
					}
				},
			)

			races, err := client.GetAllRaces()

			checkRaceTestError(
				t,
				err,
				"impossible de récupérer les détails de la race 2",
			)

			checkRaceTestError(t, err, test.expectedError)

			if races != nil {
				t.Error("aucun résultat partiel ne devait être retourné")
			}

			if apiRequests.Load() != 3 {
				t.Errorf(
					"trois requêtes API attendues, obtenu : %d",
					apiRequests.Load(),
				)
			}

			if tokenRequests.Load() != 1 {
				t.Error("une seule requête OAuth était attendue")
			}
		})
	}
}

// TestBattleNetAllRacesIntegration vérifie la récupération
// du catalogue complet auprès du véritable serveur Blizzard.
func TestBattleNetAllRacesIntegration(t *testing.T) {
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

	client := NewClient(cfg)

	races, err := client.GetAllRaces()

	if err != nil {
		t.Fatalf(
			"impossible de récupérer le catalogue des races : %v",
			err,
		)
	}

	if len(races) == 0 {
		t.Fatal("aucune race retournée")
	}

	seenIDs := make(map[int]bool)
	factionCounts := make(map[string]int)

	var selectableCount int
	var alliedCount int

	for _, race := range races {
		if race.ID <= 0 {
			t.Errorf("identifiant invalide : %d", race.ID)
		}

		if seenIDs[race.ID] {
			t.Errorf("identifiant dupliqué : %d", race.ID)
		}

		seenIDs[race.ID] = true

		if strings.TrimSpace(race.Name) == "" {
			t.Errorf("nom manquant pour la race %d", race.ID)
		}

		if strings.TrimSpace(race.Faction.Type) == "" {
			t.Errorf("faction manquante pour la race %d", race.ID)
		}

		factionCounts[race.Faction.Type]++

		if race.IsSelectable {
			selectableCount++
		}

		if race.IsAlliedRace {
			alliedCount++
		}

		t.Logf(
			"ID : %d | Nom : %s | Faction : %s | Sélectionnable : %t | Alliée : %t | Classes : %d | Sorts : %d",
			race.ID,
			race.Name,
			race.Faction.Name,
			race.IsSelectable,
			race.IsAlliedRace,
			len(race.PlayableClasses),
			len(race.RacialSpells),
		)
	}

	t.Log("========== STATISTIQUES ==========")
	t.Logf("Nombre total de races : %d", len(races))
	t.Logf("Races sélectionnables : %d", selectableCount)
	t.Logf("Races non sélectionnables : %d", len(races)-selectableCount)
	t.Logf("Races alliées : %d", alliedCount)
	t.Logf("Races non alliées : %d", len(races)-alliedCount)

	for faction, count := range factionCounts {
		t.Logf("Faction %s : %d races", faction, count)
	}
}
