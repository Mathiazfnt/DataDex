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

// newClassTestClient initialise un client Battle.net
// connecté à un serveur HTTP simulant OAuth et l'API.
func newClassTestClient(
	t *testing.T,
	handler http.HandlerFunc,
) (*Client, *atomic.Int32, *atomic.Int32) {
	t.Helper()

	var tokenRequests atomic.Int32
	var apiRequests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			if r.URL.Path == "/token" {
				tokenRequests.Add(1)

				if r.Method != http.MethodPost {
					t.Errorf("méthode OAuth incorrecte : %s", r.Method)
				}

				username, password, ok := r.BasicAuth()

				if !ok || username != "test_id" ||
					password != "test_secret" {
					t.Error("authentification OAuth incorrecte")
				}

				if err := r.ParseForm(); err != nil {
					t.Errorf("formulaire OAuth invalide : %v", err)
				}

				if r.Form.Get("grant_type") != "client_credentials" {
					t.Error("grant_type incorrect")
				}

				writeClassTestResponse(t, w, http.StatusOK, `{
					"access_token": "test_token",
					"token_type": "bearer",
					"expires_in": 3600
				}`)

				return
			}

			apiRequests.Add(1)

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

			if r.URL.Query().Has("access_token") {
				t.Error("le token ne doit pas apparaître dans l'URL")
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

	return NewClient(cfg), &tokenRequests, &apiRequests
}

// writeClassTestResponse écrit une réponse HTTP simulée.
func writeClassTestResponse(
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

// checkClassTestError vérifie la présence et le contenu
// d'une erreur retournée par les méthodes des classes.
func checkClassTestError(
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

// checkClassRequestCounts vérifie le nombre de requêtes.
func checkClassRequestCounts(
	t *testing.T,
	tokenRequests *atomic.Int32,
	apiRequests *atomic.Int32,
	expectedTokens int32,
	expectedAPI int32,
) {
	t.Helper()

	if tokenRequests.Load() != expectedTokens {
		t.Errorf(
			"requêtes OAuth attendues : %d, obtenues : %d",
			expectedTokens,
			tokenRequests.Load(),
		)
	}

	if apiRequests.Load() != expectedAPI {
		t.Errorf(
			"requêtes API attendues : %d, obtenues : %d",
			expectedAPI,
			apiRequests.Load(),
		)
	}
}

// validClassJSON retourne une réponse de test valide.
func validClassJSON(id int, name string) string {
	return fmt.Sprintf(`{
		"id": %d,
		"name": %q,
		"gender_name": {
			"male": %q,
			"female": %q
		},
		"power_type": {
			"id": 1,
			"name": "Rage"
		},
		"specializations": [
			{
				"id": 71,
				"name": "Armes"
			},
			{
				"id": 72,
				"name": "Fureur"
			},
			{
				"id": 73,
				"name": "Protection"
			}
		],
		"media": {
			"id": %d
		}
	}`, id, name, name, name, id)
}

// TestGetClassIndex vérifie la récupération et la validation
// de l'index des classes.
func TestGetClassIndex(t *testing.T) {
	type testCase struct {
		name          string
		statusCode    int
		response      string
		expected      []models.ResourceReference
		expectedError string
	}

	tests := []testCase{
		{
			name:       "valid_index",
			statusCode: http.StatusOK,
			response: `{
				"classes": [
					{"id":1,"name":"Guerrier"},
					{"id":2,"name":"Paladin"},
					{"id":8,"name":"Mage"}
				]
			}`,
			expected: []models.ResourceReference{
				{ID: 1, Name: "Guerrier"},
				{ID: 2, Name: "Paladin"},
				{ID: 8, Name: "Mage"},
			},
		},
		{
			name:       "duplicate_names",
			statusCode: http.StatusOK,
			response: `{
				"classes": [
					{"id":1,"name":"Classe"},
					{"id":2,"name":"Classe"}
				]
			}`,
			expected: []models.ResourceReference{
				{ID: 1, Name: "Classe"},
				{ID: 2, Name: "Classe"},
			},
		},
		{
			name:          "empty_index",
			statusCode:    http.StatusOK,
			response:      `{"classes":[]}`,
			expectedError: "index des classes Battle.net est vide",
		},
		{
			name:          "missing_classes",
			statusCode:    http.StatusOK,
			response:      `{}`,
			expectedError: "index des classes Battle.net est vide",
		},
		{
			name:          "null_classes",
			statusCode:    http.StatusOK,
			response:      `{"classes":null}`,
			expectedError: "index des classes Battle.net est vide",
		},
		{
			name:          "zero_id",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"id":0,"name":"Guerrier"}]}`,
			expectedError: "identifiant de classe invalide",
		},
		{
			name:          "negative_id",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"id":-1,"name":"Guerrier"}]}`,
			expectedError: "identifiant de classe invalide",
		},
		{
			name:          "missing_id",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"name":"Guerrier"}]}`,
			expectedError: "identifiant de classe invalide",
		},
		{
			name:          "empty_name",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"id":1,"name":""}]}`,
			expectedError: "nom manquant",
		},
		{
			name:          "whitespace_name",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"id":1,"name":"   "}]}`,
			expectedError: "nom manquant",
		},
		{
			name:          "missing_name",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"id":1}]}`,
			expectedError: "nom manquant",
		},
		{
			name:       "duplicate_id",
			statusCode: http.StatusOK,
			response: `{
				"classes": [
					{"id":1,"name":"Guerrier"},
					{"id":1,"name":"Paladin"}
				]
			}`,
			expectedError: "identifiant de classe dupliqué",
		},
		{
			name:          "invalid_json",
			statusCode:    http.StatusOK,
			response:      `{"classes":`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "invalid_id_type",
			statusCode:    http.StatusOK,
			response:      `{"classes":[{"id":"1","name":"Guerrier"}]}`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "invalid_classes_type",
			statusCode:    http.StatusOK,
			response:      `{"classes":"invalid"}`,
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
			client, tokenRequests, apiRequests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/playable-class/index" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeClassTestResponse(
						t,
						w,
						test.statusCode,
						test.response,
					)
				},
			)

			result, err := client.GetClassIndex()

			checkClassRequestCounts(
				t,
				tokenRequests,
				apiRequests,
				1,
				1,
			)

			if test.expectedError != "" {
				checkClassTestError(t, err, test.expectedError)

				if result.Classes != nil {
					t.Error("une structure ClassIndex vide était attendue")
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if !slices.Equal(result.Classes, test.expected) {
				t.Errorf(
					"classes attendues : %+v, obtenues : %+v",
					test.expected,
					result.Classes,
				)
			}
		})
	}
}

// TestGetClass vérifie le décodage complet d'une classe.
func TestGetClass(t *testing.T) {
	client, tokenRequests, apiRequests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/data/wow/playable-class/1" {
				t.Errorf("endpoint incorrect : %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			writeClassTestResponse(t, w, http.StatusOK, `{
				"id": 1,
				"name": "Guerrier",
				"gender_name": {
					"male": "Guerrier",
					"female": "Guerrière"
				},
				"power_type": {
					"id": 1,
					"name": "Rage"
				},
				"specializations": [
					{"id":71,"name":"Armes"},
					{"id":72,"name":"Fureur"},
					{"id":73,"name":"Protection"}
				],
				"media": {
					"id":1
				},
				"_links": {
					"self": {
						"href":"https://example.com/class/1"
					}
				}
			}`)
		},
	)

	result, err := client.GetClass(1)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	expected := models.Class{
		ID:   1,
		Name: "Guerrier",
		GenderName: models.GenderName{
			Male:   "Guerrier",
			Female: "Guerrière",
		},
		PowerType: &models.ResourceReference{
			ID:   1,
			Name: "Rage",
		},
		Specializations: []models.ResourceReference{
			{ID: 71, Name: "Armes"},
			{ID: 72, Name: "Fureur"},
			{ID: 73, Name: "Protection"},
		},
		Media: &models.MediaReference{
			ID: 1,
		},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf(
			"classe attendue : %+v, obtenue : %+v",
			expected,
			result,
		)
	}

	checkClassRequestCounts(
		t,
		tokenRequests,
		apiRequests,
		1,
		1,
	)
}

// TestGetClassInvalidID vérifie qu'un identifiant invalide
// ne déclenche aucune requête HTTP.
func TestGetClassInvalidID(t *testing.T) {
	ids := []int{0, -1, -100}

	for _, id := range ids {
		t.Run(fmt.Sprintf("id_%d", id), func(t *testing.T) {
			client, tokenRequests, apiRequests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					t.Error("aucune requête API ne devait être envoyée")
					http.NotFound(w, r)
				},
			)

			result, err := client.GetClass(id)

			checkClassTestError(
				t,
				err,
				"identifiant de classe invalide",
			)

			if !reflect.DeepEqual(result, models.Class{}) {
				t.Error("une structure Class vide était attendue")
			}

			checkClassRequestCounts(
				t,
				tokenRequests,
				apiRequests,
				0,
				0,
			)
		})
	}
}

// TestGetClassInvalidResponses vérifie les erreurs HTTP,
// les réponses JSON invalides et les données incohérentes.
func TestGetClassInvalidResponses(t *testing.T) {
	validResponse := validClassJSON(1, "Guerrier")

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
			name:          "forbidden",
			statusCode:    http.StatusForbidden,
			response:      `{"error":"forbidden"}`,
			expectedError: "statut HTTP : 403",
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
			name:          "html_response",
			statusCode:    http.StatusOK,
			response:      `<html>Erreur</html>`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "null_response",
			statusCode:    http.StatusOK,
			response:      `null`,
			expectedError: "identifiant de classe incorrect",
		},
		{
			name:          "empty_object",
			statusCode:    http.StatusOK,
			response:      `{}`,
			expectedError: "identifiant de classe incorrect",
		},
		{
			name:          "incorrect_id",
			statusCode:    http.StatusOK,
			response:      validClassJSON(2, "Paladin"),
			expectedError: "identifiant de classe incorrect",
		},
		{
			name:          "invalid_id_type",
			statusCode:    http.StatusOK,
			response:      `{"id":"1","name":"Guerrier"}`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:          "missing_name",
			statusCode:    http.StatusOK,
			response:      `{"id":1}`,
			expectedError: "nom manquant",
		},
		{
			name:          "empty_name",
			statusCode:    http.StatusOK,
			response:      validClassJSON(1, ""),
			expectedError: "nom manquant",
		},
		{
			name:          "whitespace_name",
			statusCode:    http.StatusOK,
			response:      validClassJSON(1, "   "),
			expectedError: "nom manquant",
		},
		{
			name:       "negative_power_type_id",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"power_type":{"id":-1,"name":"Rage"}
			}`,
			expectedError: "type de puissance invalide",
		},
		{
			name:       "empty_power_type_name",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"power_type":{"id":1,"name":""}
			}`,
			expectedError: "type de puissance invalide",
		},
		{
			name:       "whitespace_power_type_name",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"power_type":{"id":1,"name":"   "}
			}`,
			expectedError: "type de puissance invalide",
		},
		{
			name:       "empty_power_type",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"power_type":{}
			}`,
			expectedError: "type de puissance invalide",
		},
		{
			name:       "zero_specialization_id",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"id": 71`,
				`"id": 0`,
				1,
			),
			expectedError: "spécialisation invalide",
		},
		{
			name:       "negative_specialization_id",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"id": 71`,
				`"id": -1`,
				1,
			),
			expectedError: "spécialisation invalide",
		},
		{
			name:       "empty_specialization_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "Armes"`,
				`"name": ""`,
				1,
			),
			expectedError: "spécialisation invalide",
		},
		{
			name:       "whitespace_specialization_name",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"name": "Armes"`,
				`"name": "   "`,
				1,
			),
			expectedError: "spécialisation invalide",
		},
		{
			name:       "duplicate_specialization_id",
			statusCode: http.StatusOK,
			response: strings.Replace(
				validResponse,
				`"id": 72`,
				`"id": 71`,
				1,
			),
			expectedError: "spécialisation dupliquée",
		},
		{
			name:       "zero_media_id",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"media":{"id":0}
			}`,
			expectedError: "identifiant de média invalide",
		},
		{
			name:       "negative_media_id",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"media":{"id":-1}
			}`,
			expectedError: "identifiant de média invalide",
		},
		{
			name:       "missing_media_id",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"media":{}
			}`,
			expectedError: "identifiant de média invalide",
		},
		{
			name:       "invalid_media_type",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"media":"invalid"
			}`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:       "invalid_power_type",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"power_type":"invalid"
			}`,
			expectedError: "décoder la réponse JSON",
		},
		{
			name:       "invalid_specializations_type",
			statusCode: http.StatusOK,
			response: `{
				"id":1,
				"name":"Guerrier",
				"specializations":"invalid"
			}`,
			expectedError: "décoder la réponse JSON",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, tokenRequests, apiRequests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/playable-class/1" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeClassTestResponse(
						t,
						w,
						test.statusCode,
						test.response,
					)
				},
			)

			result, err := client.GetClass(1)

			checkClassTestError(t, err, test.expectedError)

			if !reflect.DeepEqual(result, models.Class{}) {
				t.Error("une structure Class vide était attendue")
			}

			wantRequests := int32(1)
			if test.statusCode == http.StatusUnauthorized {
				wantRequests = 2
			}
			checkClassRequestCounts(
				t,
				tokenRequests,
				apiRequests,
				wantRequests,
				wantRequests,
			)
		})
	}
}

// TestGetClassOptionalFields vérifie que les propriétés
// facultatives peuvent être absentes ou nulles.
func TestGetClassOptionalFields(t *testing.T) {
	type testCase struct {
		name     string
		response string
		expected models.Class
	}

	tests := []testCase{
		{
			name: "missing_optional_fields",
			response: `{
				"id":14,
				"name":"Aventurier"
			}`,
			expected: models.Class{
				ID:   14,
				Name: "Aventurier",
			},
		},
		{
			name: "null_optional_fields",
			response: `{
				"id":14,
				"name":"Aventurier",
				"power_type":null,
				"media":null,
				"specializations":null,
				"gender_name":null
			}`,
			expected: models.Class{
				ID:   14,
				Name: "Aventurier",
			},
		},
		{
			name: "empty_specializations",
			response: `{
				"id":14,
				"name":"Aventurier",
				"specializations":[]
			}`,
			expected: models.Class{
				ID:              14,
				Name:            "Aventurier",
				Specializations: []models.ResourceReference{},
			},
		},
		{
			name: "power_type_id_zero",
			response: `{
				"id":14,
				"name":"Aventurier",
				"power_type":{
					"id":0,
					"name":"Mana"
				}
			}`,
			expected: models.Class{
				ID:   14,
				Name: "Aventurier",
				PowerType: &models.ResourceReference{
					ID:   0,
					Name: "Mana",
				},
			},
		},
		{
			name: "valid_media",
			response: `{
				"id":14,
				"name":"Aventurier",
				"media":{"id":14}
			}`,
			expected: models.Class{
				ID:   14,
				Name: "Aventurier",
				Media: &models.MediaReference{
					ID: 14,
				},
			},
		},
		{
			name: "unknown_json_fields",
			response: `{
				"id":14,
				"name":"Aventurier",
				"unknown_field":true,
				"future_property":{
					"id":100,
					"name":"Test"
				}
			}`,
			expected: models.Class{
				ID:   14,
				Name: "Aventurier",
			},
		},
		{
			name: "duplicate_specialization_names",
			response: `{
				"id":14,
				"name":"Aventurier",
				"specializations":[
					{"id":100,"name":"Spécialisation"},
					{"id":101,"name":"Spécialisation"}
				]
			}`,
			expected: models.Class{
				ID:   14,
				Name: "Aventurier",
				Specializations: []models.ResourceReference{
					{ID: 100, Name: "Spécialisation"},
					{ID: 101, Name: "Spécialisation"},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _, _ := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/playable-class/14" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeClassTestResponse(
						t,
						w,
						http.StatusOK,
						test.response,
					)
				},
			)

			result, err := client.GetClass(14)

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf(
					"classe attendue : %+v, obtenue : %+v",
					test.expected,
					result,
				)
			}
		})
	}
}

// TestGetClassReuseToken vérifie que plusieurs appels
// réutilisent le même token OAuth.
func TestGetClassReuseToken(t *testing.T) {
	client, tokenRequests, apiRequests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/data/wow/playable-class/1" {
				t.Errorf("endpoint inattendu : %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			writeClassTestResponse(
				t,
				w,
				http.StatusOK,
				validClassJSON(1, "Guerrier"),
			)
		},
	)

	const requestCount = 10

	for i := 0; i < requestCount; i++ {
		result, err := client.GetClass(1)

		if err != nil {
			t.Fatalf("échec de l'appel %d : %v", i, err)
		}

		if result.ID != 1 || result.Name != "Guerrier" {
			t.Error("classe incorrecte")
		}
	}

	checkClassRequestCounts(
		t,
		tokenRequests,
		apiRequests,
		1,
		requestCount,
	)
}

// TestGetAllClasses vérifie la récupération complète,
// la conservation de l'ordre et la réutilisation du token.
func TestGetAllClasses(t *testing.T) {
	var mutex sync.Mutex
	var requestedPaths []string

	client, tokenRequests, apiRequests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			mutex.Lock()
			requestedPaths = append(requestedPaths, r.URL.Path)
			mutex.Unlock()

			switch r.URL.Path {
			case "/data/wow/playable-class/index":
				writeClassTestResponse(t, w, http.StatusOK, `{
					"classes": [
						{"id":8,"name":"Mage"},
						{"id":1,"name":"Guerrier"},
						{"id":14,"name":"Aventurier"}
					]
				}`)

			case "/data/wow/playable-class/8":
				writeClassTestResponse(
					t,
					w,
					http.StatusOK,
					validClassJSON(8, "Mage"),
				)

			case "/data/wow/playable-class/1":
				writeClassTestResponse(
					t,
					w,
					http.StatusOK,
					validClassJSON(1, "Guerrier"),
				)

			case "/data/wow/playable-class/14":
				writeClassTestResponse(t, w, http.StatusOK, `{
					"id":14,
					"name":"Aventurier"
				}`)

			default:
				t.Errorf("endpoint inattendu : %s", r.URL.Path)
				http.NotFound(w, r)
			}
		},
	)

	classes, err := client.GetAllClasses()

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if len(classes) != 3 {
		t.Fatalf(
			"trois classes attendues, obtenu : %d",
			len(classes),
		)
	}

	expectedIDs := []int{8, 1, 14}
	actualIDs := make([]int, 0, len(classes))

	for _, class := range classes {
		actualIDs = append(actualIDs, class.ID)

		if strings.TrimSpace(class.Name) == "" {
			t.Error("une classe possède un nom vide")
		}
	}

	if !slices.Equal(actualIDs, expectedIDs) {
		t.Errorf(
			"ordre attendu : %v, obtenu : %v",
			expectedIDs,
			actualIDs,
		)
	}

	if classes[0].Name != "Mage" ||
		classes[1].Name != "Guerrier" ||
		classes[2].Name != "Aventurier" {
		t.Error("les noms des classes sont incorrects")
	}

	if classes[0].PowerType == nil {
		t.Error("le type de puissance est manquant")
	}

	if len(classes[1].Specializations) != 3 {
		t.Error("les spécialisations sont manquantes")
	}

	if classes[1].Media == nil {
		t.Error("le média est manquant")
	}

	if classes[2].PowerType != nil {
		t.Error("le type de puissance devait être nil")
	}

	if classes[2].Media != nil {
		t.Error("le média devait être nil")
	}

	checkClassRequestCounts(
		t,
		tokenRequests,
		apiRequests,
		1,
		4,
	)

	expectedPaths := []string{
		"/data/wow/playable-class/index",
		"/data/wow/playable-class/8",
		"/data/wow/playable-class/1",
		"/data/wow/playable-class/14",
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

// TestGetAllClassesIndexFailure vérifie qu'aucun détail
// n'est demandé lorsque la récupération de l'index échoue.
func TestGetAllClassesIndexFailure(t *testing.T) {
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
			response:      `{"classes":[]}`,
			expectedError: "index des classes Battle.net est vide",
		},
		{
			name:       "duplicate_id",
			statusCode: http.StatusOK,
			response: `{
				"classes":[
					{"id":1,"name":"Guerrier"},
					{"id":1,"name":"Paladin"}
				]
			}`,
			expectedError: "identifiant de classe dupliqué",
		},
		{
			name:          "invalid_json",
			statusCode:    http.StatusOK,
			response:      `{"classes":`,
			expectedError: "décoder la réponse JSON",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, tokenRequests, apiRequests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/playable-class/index" {
						t.Error("aucun détail ne devait être demandé")
						http.NotFound(w, r)
						return
					}

					writeClassTestResponse(
						t,
						w,
						test.statusCode,
						test.response,
					)
				},
			)

			classes, err := client.GetAllClasses()

			checkClassTestError(
				t,
				err,
				"impossible de récupérer la liste des classes",
			)

			checkClassTestError(
				t,
				err,
				test.expectedError,
			)

			if classes != nil {
				t.Error("un slice nil était attendu")
			}

			checkClassRequestCounts(
				t,
				tokenRequests,
				apiRequests,
				1,
				1,
			)
		})
	}
}

// TestGetAllClassesDetailsFailure vérifie que les résultats
// partiels sont rejetés en cas d'échec.
func TestGetAllClassesDetailsFailure(t *testing.T) {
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
			response:      validClassJSON(999, "Classe incorrecte"),
			expectedError: "identifiant de classe incorrect",
		},
		{
			name:          "missing_name",
			statusCode:    http.StatusOK,
			response:      validClassJSON(2, ""),
			expectedError: "nom manquant",
		},
		{
			name:       "invalid_power_type",
			statusCode: http.StatusOK,
			response: `{
				"id":2,
				"name":"Paladin",
				"power_type":{
					"id":-1,
					"name":"Mana"
				}
			}`,
			expectedError: "type de puissance invalide",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, tokenRequests, apiRequests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					switch r.URL.Path {
					case "/data/wow/playable-class/index":
						writeClassTestResponse(t, w, http.StatusOK, `{
							"classes":[
								{"id":1,"name":"Guerrier"},
								{"id":2,"name":"Paladin"},
								{"id":8,"name":"Mage"}
							]
						}`)

					case "/data/wow/playable-class/1":
						writeClassTestResponse(
							t,
							w,
							http.StatusOK,
							validClassJSON(1, "Guerrier"),
						)

					case "/data/wow/playable-class/2":
						writeClassTestResponse(
							t,
							w,
							test.statusCode,
							test.response,
						)

					case "/data/wow/playable-class/8":
						t.Error("la troisième classe ne devait pas être demandée")
						http.NotFound(w, r)

					default:
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
					}
				},
			)

			classes, err := client.GetAllClasses()

			checkClassTestError(
				t,
				err,
				"impossible de récupérer les détails de la classe 2",
			)

			checkClassTestError(
				t,
				err,
				test.expectedError,
			)

			if classes != nil {
				t.Error("aucun résultat partiel ne devait être retourné")
			}

			checkClassRequestCounts(
				t,
				tokenRequests,
				apiRequests,
				1,
				3,
			)
		})
	}
}

// TestGetAllClassesConcurrentAccess vérifie que le client
// peut récupérer plusieurs catalogues simultanément.
func TestGetAllClassesConcurrentAccess(t *testing.T) {
	client, tokenRequests, apiRequests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/data/wow/playable-class/index":
				writeClassTestResponse(t, w, http.StatusOK, `{
					"classes":[
						{"id":1,"name":"Guerrier"},
						{"id":8,"name":"Mage"}
					]
				}`)

			case "/data/wow/playable-class/1":
				writeClassTestResponse(
					t,
					w,
					http.StatusOK,
					validClassJSON(1, "Guerrier"),
				)

			case "/data/wow/playable-class/8":
				writeClassTestResponse(
					t,
					w,
					http.StatusOK,
					validClassJSON(8, "Mage"),
				)

			default:
				t.Errorf("endpoint inattendu : %s", r.URL.Path)
				http.NotFound(w, r)
			}
		},
	)

	const goroutineCount = 25

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			<-start

			classes, err := client.GetAllClasses()

			if err != nil {
				t.Errorf("erreur concurrente : %v", err)
				return
			}

			if len(classes) != 2 {
				t.Error("deux classes étaient attendues")
				return
			}

			if classes[0].ID != 1 || classes[1].ID != 8 {
				t.Error("ordre des classes incorrect")
			}
		}()
	}

	close(start)

	wg.Wait()

	// Chaque catalogue nécessite trois requêtes API.
	// Le token OAuth doit néanmoins rester partagé.
	checkClassRequestCounts(
		t,
		tokenRequests,
		apiRequests,
		1,
		goroutineCount*3,
	)
}

// TestBattleNetAllClassesIntegration vérifie la récupération
// du catalogue auprès du véritable serveur Blizzard.
func TestBattleNetAllClassesIntegration(t *testing.T) {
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

	classes, err := client.GetAllClasses()

	if err != nil {
		t.Fatalf(
			"impossible de récupérer le catalogue des classes : %v",
			err,
		)
	}

	if len(classes) == 0 {
		t.Fatal("aucune classe retournée")
	}

	seenIDs := make(map[int]bool)
	powerTypeCounts := make(map[string]int)

	var specializationCount int
	var mediaCount int
	var missingPowerTypeCount int
	var missingMediaCount int

	for _, class := range classes {
		if class.ID <= 0 {
			t.Errorf("identifiant invalide : %d", class.ID)
		}

		if seenIDs[class.ID] {
			t.Errorf("identifiant dupliqué : %d", class.ID)
		}

		seenIDs[class.ID] = true

		if strings.TrimSpace(class.Name) == "" {
			t.Errorf(
				"nom manquant pour la classe %d",
				class.ID,
			)
		}

		powerTypeName := "Non renseigné"
		mediaID := 0

		if class.PowerType != nil {
			powerTypeName = class.PowerType.Name
			powerTypeCounts[powerTypeName]++
		} else {
			missingPowerTypeCount++
		}

		if class.Media != nil {
			mediaID = class.Media.ID
			mediaCount++
		} else {
			missingMediaCount++
		}

		specializationCount += len(class.Specializations)

		t.Logf(
			"ID : %d | Nom : %s | Puissance : %s | Spécialisations : %d | Média : %d",
			class.ID,
			class.Name,
			powerTypeName,
			len(class.Specializations),
			mediaID,
		)

		for _, specialization := range class.Specializations {
			t.Logf(
				"    Spécialisation %d : %s",
				specialization.ID,
				specialization.Name,
			)
		}
	}

	t.Log("========== STATISTIQUES ==========")

	t.Logf(
		"Nombre total de classes : %d",
		len(classes),
	)

	t.Logf(
		"Nombre total de références de spécialisations : %d",
		specializationCount,
	)

	t.Logf(
		"Classes avec média : %d",
		mediaCount,
	)

	t.Logf(
		"Classes sans média : %d",
		missingMediaCount,
	)

	t.Logf(
		"Classes sans type de puissance : %d",
		missingPowerTypeCount,
	)

	var powerTypes []string

	for powerType := range powerTypeCounts {
		powerTypes = append(powerTypes, powerType)
	}

	slices.Sort(powerTypes)

	for _, powerType := range powerTypes {
		t.Logf(
			"Type de puissance %s : %d classes",
			powerType,
			powerTypeCounts[powerType],
		)
	}
}
