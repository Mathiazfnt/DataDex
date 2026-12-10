package battlenet

import (
	"DataDex/config"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newTestAPIClient(
	t *testing.T,
	apiHandler http.HandlerFunc,
) (*Client, *atomic.Int32, *atomic.Int32) {
	t.Helper()

	var oauthCount atomic.Int32
	var apiCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/token" {
				oauthCount.Add(1)

				w.Header().Set(
					"Content-Type",
					"application/json",
				)

				w.WriteHeader(http.StatusOK)

				_, err := w.Write([]byte(`{
					"access_token": "test_access_token",
					"token_type": "bearer",
					"expires_in": 3600
				}`))

				if err != nil {
					t.Errorf("écriture OAuth impossible : %v", err)
				}

				return
			}

			apiCount.Add(1)
			apiHandler(w, r)
		},
	))

	t.Cleanup(server.Close)

	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		BaseURL:      server.URL,
		TokenURL:     server.URL + "/oauth/token",
		Namespace:    "static-eu",
		Locale:       "fr_FR",
		Port:         "6069",
		CacheTTL:     30 * time.Minute,
	}

	return NewClient(cfg), &oauthCount, &apiCount
}

func TestNewClient(t *testing.T) {
	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		BaseURL:      "https://eu.api.blizzard.com",
		TokenURL:     "https://oauth.battle.net/token",
		Namespace:    "static-eu",
		Locale:       "fr_FR",
		Port:         "6069",
		CacheTTL:     30 * time.Minute,
	}

	client := NewClient(cfg)

	if client == nil {
		t.Fatal("le client ne doit pas être nil")
	}

	if client.cfg != cfg {
		t.Error("configuration incorrecte")
	}

	if client.httpClient == nil {
		t.Fatal("le client HTTP ne doit pas être nil")
	}

	if client.httpClient.Timeout != 15*time.Second {
		t.Errorf(
			"timeout attendu : 15s, obtenu : %v",
			client.httpClient.Timeout,
		)
	}

	if client.tokenManager == nil {
		t.Fatal("le TokenManager ne doit pas être nil")
	}

	if client.tokenManager.cfg != cfg {
		t.Error("configuration du TokenManager incorrecte")
	}

	if client.tokenManager.accessToken != "" {
		t.Error("aucun token ne doit être enregistré initialement")
	}

	if client.httpClient.CheckRedirect == nil {
		t.Fatal("CheckRedirect doit être configuré")
	}

	err := client.httpClient.CheckRedirect(nil, nil)

	if !errors.Is(err, http.ErrUseLastResponse) {
		t.Error("les redirections HTTP doivent être bloquées")
	}
}

func TestBuildURL(t *testing.T) {
	cfg := config.Config{
		BaseURL:   "https://eu.api.blizzard.com",
		Namespace: "static-eu",
		Locale:    "fr_FR",
	}

	client := NewClient(cfg)

	const baseURL string = "https://eu.api.blizzard.com"
	const query string = "?locale=fr_FR&namespace=static-eu"

	type testCase struct {
		name          string
		endpoint      string
		expectedURL   string
		expectedError bool
	}

	tests := []testCase{
		{
			name:        "valid_race_index",
			endpoint:    "/data/wow/playable-race/index",
			expectedURL: baseURL + "/data/wow/playable-race/index" + query,
		},
		{
			name:        "valid_race_details",
			endpoint:    "/data/wow/playable-race/1",
			expectedURL: baseURL + "/data/wow/playable-race/1" + query,
		},
		{
			name:        "valid_class_index",
			endpoint:    "/data/wow/playable-class/index",
			expectedURL: baseURL + "/data/wow/playable-class/index" + query,
		},
		{
			name:        "valid_class_details",
			endpoint:    "/data/wow/playable-class/1",
			expectedURL: baseURL + "/data/wow/playable-class/1" + query,
		},
		{
			name:        "valid_pet_index",
			endpoint:    "/data/wow/pet/index",
			expectedURL: baseURL + "/data/wow/pet/index" + query,
		},
		{
			name:        "valid_pet_details",
			endpoint:    "/data/wow/pet/39",
			expectedURL: baseURL + "/data/wow/pet/39" + query,
		},
		{
			name:        "valid_media",
			endpoint:    "/data/wow/media/pet/39",
			expectedURL: baseURL + "/data/wow/media/pet/39" + query,
		},
		{
			name:        "whitespace_endpoint",
			endpoint:    "  /data/wow/pet/index  ",
			expectedURL: baseURL + "/data/wow/pet/index" + query,
		},
		{
			name:          "empty_endpoint",
			endpoint:      "",
			expectedError: true,
		},
		{
			name:          "whitespace_only",
			endpoint:      "   ",
			expectedError: true,
		},
		{
			name:          "absolute_url",
			endpoint:      "https://example.com",
			expectedError: true,
		},
		{
			name:          "absolute_blizzard_url",
			endpoint:      baseURL + "/data/wow/pet/index",
			expectedError: true,
		},
		{
			name:          "external_host",
			endpoint:      "//example.com",
			expectedError: true,
		},
		{
			name:          "invalid_path",
			endpoint:      "/invalid/path",
			expectedError: true,
		},
		{
			name:          "relative_path",
			endpoint:      "data/wow/pet/index",
			expectedError: true,
		},
		{
			name:          "path_traversal",
			endpoint:      "/data/wow/../../../admin",
			expectedError: true,
		},
		{
			name:          "encoded_traversal",
			endpoint:      "/data/wow/%2e%2e/admin",
			expectedError: true,
		},
		{
			name:          "double_encoded_traversal",
			endpoint:      "/data/wow/%252e%252e/admin",
			expectedError: true,
		},
		{
			name:          "encoded_separator",
			endpoint:      "/data/wow/%2fpet/index",
			expectedError: true,
		},
		{
			name:          "invalid_encoding",
			endpoint:      "/data/wow/%ZZ",
			expectedError: true,
		},
		{
			name:          "query_injection",
			endpoint:      "/data/wow/pet/index?locale=en_US",
			expectedError: true,
		},
		{
			name:          "token_injection",
			endpoint:      "/data/wow/pet/index?access_token=test",
			expectedError: true,
		},
		{
			name:          "empty_query",
			endpoint:      "/data/wow/pet/index?",
			expectedError: true,
		},
		{
			name:          "fragment",
			endpoint:      "/data/wow/pet/index#test",
			expectedError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := client.buildURL(test.endpoint)

			if test.expectedError {
				if err == nil {
					t.Error("une erreur était attendue")
				}

				if result != "" {
					t.Errorf(
						"une URL vide était attendue, obtenu : %s",
						result,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if result != test.expectedURL {
				t.Errorf(
					"URL attendue : %s, obtenue : %s",
					test.expectedURL,
					result,
				)
			}
		})
	}
}

func TestBuildURLInvalidBaseURL(t *testing.T) {
	type testCase struct {
		name    string
		baseURL string
	}

	tests := []testCase{
		{
			name:    "empty_url",
			baseURL: "",
		},
		{
			name:    "invalid_url",
			baseURL: "://invalid-url",
		},
		{
			name:    "missing_scheme",
			baseURL: "eu.api.blizzard.com",
		},
		{
			name:    "unsupported_scheme",
			baseURL: "ftp://eu.api.blizzard.com",
		},
		{
			name:    "missing_host",
			baseURL: "https:///data/wow/",
		},
		{
			name:    "url_with_credentials",
			baseURL: "https://user:password@example.com",
		},
		{
			name:    "invalid_encoding",
			baseURL: "https://example.com/%ZZ",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := config.Config{
				BaseURL:   test.baseURL,
				Namespace: "static-eu",
				Locale:    "fr_FR",
			}

			client := NewClient(cfg)

			result, err := client.buildURL("/data/wow/pet/index")

			if err == nil {
				t.Error("une erreur était attendue")
			}

			if result != "" {
				t.Errorf(
					"une URL vide était attendue, obtenu : %s",
					result,
				)
			}
		})
	}
}

func TestBuildURLCustomConfiguration(t *testing.T) {
	cfg := config.Config{
		BaseURL:   "https://eu.api.blizzard.com/",
		Namespace: "dynamic-eu",
		Locale:    "en_GB",
	}

	client := NewClient(cfg)

	result, err := client.buildURL("/data/wow/pet/index")

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	expected := "https://eu.api.blizzard.com/data/wow/pet/index?locale=en_GB&namespace=dynamic-eu"

	if result != expected {
		t.Errorf("URL attendue : %s, obtenue : %s", expected, result)
	}
}

func TestGetJSON(t *testing.T) {
	type resource struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	client, oauthCount, apiCount := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("méthode HTTP incorrecte : %s", r.Method)
			}

			if r.URL.Path != "/data/wow/playable-race/1" {
				t.Errorf("chemin incorrect : %s", r.URL.Path)
			}

			if r.Header.Get("Authorization") != "Bearer test_access_token" {
				t.Error("header Authorization incorrect")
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

			if len(r.URL.Query()) != 2 {
				t.Error("nombre de paramètres HTTP incorrect")
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			_, err := w.Write([]byte(`{
				"id": 1,
				"name": "Humain"
			}`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	var result resource

	err := client.GetJSON("/data/wow/playable-race/1", &result)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if result.ID != 1 {
		t.Errorf("identifiant attendu : 1, obtenu : %d", result.ID)
	}

	if result.Name != "Humain" {
		t.Errorf("nom attendu : Humain, obtenu : %s", result.Name)
	}

	if oauthCount.Load() != 1 {
		t.Errorf(
			"une requête OAuth attendue, obtenu : %d",
			oauthCount.Load(),
		)
	}

	if apiCount.Load() != 1 {
		t.Errorf(
			"une requête API attendue, obtenu : %d",
			apiCount.Load(),
		)
	}
}

func TestGetJSONReuseToken(t *testing.T) {
	client, oauthCount, apiCount := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer test_access_token" {
				t.Error("token incorrect")
			}

			w.Header().Set("Content-Type", "application/json")

			_, err := w.Write([]byte(`{"id":1}`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	const requestCount int = 5

	for i := 0; i < requestCount; i++ {
		var result struct {
			ID int `json:"id"`
		}

		err := client.GetJSON("/data/wow/pet/1", &result)

		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}

		if result.ID != 1 {
			t.Error("identifiant incorrect")
		}
	}

	if oauthCount.Load() != 1 {
		t.Errorf(
			"une seule requête OAuth attendue, obtenu : %d",
			oauthCount.Load(),
		)
	}

	if apiCount.Load() != int32(requestCount) {
		t.Errorf(
			"%d requêtes API attendues, obtenu : %d",
			requestCount,
			apiCount.Load(),
		)
	}
}

func TestGetJSONTokenRenewal(t *testing.T) {
	client, oauthCount, apiCount := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			_, err := w.Write([]byte(`{"id":1}`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	var result map[string]any

	err := client.GetJSON("/data/wow/pet/1", &result)

	if err != nil {
		t.Fatal(err)
	}

	client.tokenManager.mutex.Lock()

	client.tokenManager.expiresAt = time.Now().Add(-time.Minute)
	client.tokenManager.refreshAt = client.tokenManager.expiresAt.Add(
		-30 * time.Second,
	)

	client.tokenManager.mutex.Unlock()

	err = client.GetJSON("/data/wow/pet/1", &result)

	if err != nil {
		t.Fatalf("le renouvellement aurait dû réussir : %v", err)
	}

	if oauthCount.Load() != 2 {
		t.Errorf(
			"deux requêtes OAuth attendues, obtenu : %d",
			oauthCount.Load(),
		)
	}

	if apiCount.Load() != 2 {
		t.Errorf(
			"deux requêtes API attendues, obtenu : %d",
			apiCount.Load(),
		)
	}
}

func TestGetJSONInvalidEndpoint(t *testing.T) {
	client, oauthCount, apiCount := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("aucune requête API ne devait être effectuée")
		},
	)

	var result map[string]any

	err := client.GetJSON("https://example.com", &result)

	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	if !strings.Contains(
		strings.ToLower(err.Error()),
		"construire l'url",
	) {
		t.Errorf("erreur inattendue : %v", err)
	}

	if oauthCount.Load() != 0 {
		t.Error("aucune requête OAuth ne devait être effectuée")
	}

	if apiCount.Load() != 0 {
		t.Error("aucune requête API ne devait être effectuée")
	}
}

func TestGetJSONNilTarget(t *testing.T) {
	client, oauthCount, apiCount := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("aucune requête API ne devait être effectuée")
		},
	)

	err := client.GetJSON("/data/wow/pet/index", nil)

	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	if !strings.Contains(strings.ToLower(err.Error()), "nil") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if oauthCount.Load() != 0 || apiCount.Load() != 0 {
		t.Error("aucune requête HTTP ne devait être effectuée")
	}
}

func TestGetJSONInvalidTarget(t *testing.T) {
	client, _, _ := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			_, err := w.Write([]byte(`{"id":1}`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	var nilPointer *map[string]any

	type testCase struct {
		name   string
		target any
	}

	tests := []testCase{
		{
			name:   "non_pointer",
			target: map[string]any{},
		},
		{
			name:   "typed_nil_pointer",
			target: nilPointer,
		},
		{
			name:   "incompatible_type",
			target: new(int),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := client.GetJSON("/data/wow/pet/1", test.target)

			if err == nil {
				t.Fatal("une erreur de décodage était attendue")
			}

			if !strings.Contains(
				strings.ToLower(err.Error()),
				"décoder la réponse json",
			) {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}

func TestGetJSONAuthenticationFailure(t *testing.T) {
	var oauthCount atomic.Int32
	var apiCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/token" {
				oauthCount.Add(1)

				http.Error(
					w,
					"invalid_client",
					http.StatusUnauthorized,
				)

				return
			}

			apiCount.Add(1)
			t.Error("aucune requête API ne devait être effectuée")
		},
	))

	defer server.Close()

	cfg := config.Config{
		ClientID:     "invalid_id",
		ClientSecret: "invalid_secret",
		BaseURL:      server.URL,
		TokenURL:     server.URL + "/oauth/token",
		Namespace:    "static-eu",
		Locale:       "fr_FR",
	}

	client := NewClient(cfg)

	var result map[string]any

	err := client.GetJSON("/data/wow/pet/index", &result)

	if err == nil {
		t.Fatal("une erreur d'authentification était attendue")
	}

	if !strings.Contains(
		strings.ToLower(err.Error()),
		"récupérer le token",
	) {
		t.Errorf("erreur inattendue : %v", err)
	}

	if !strings.Contains(err.Error(), "401") {
		t.Errorf("le statut HTTP 401 était attendu : %v", err)
	}

	if oauthCount.Load() != 1 {
		t.Error("une seule requête OAuth était attendue")
	}

	if apiCount.Load() != 0 {
		t.Error("aucune requête API ne devait être effectuée")
	}
}

func TestGetJSONHTTPStatusErrors(t *testing.T) {
	type testCase struct {
		name       string
		statusCode int
	}

	tests := []testCase{
		{"created", http.StatusCreated},
		{"no_content", http.StatusNoContent},
		{"bad_request", http.StatusBadRequest},
		{"unauthorized", http.StatusUnauthorized},
		{"forbidden", http.StatusForbidden},
		{"not_found", http.StatusNotFound},
		{"method_not_allowed", http.StatusMethodNotAllowed},
		{"request_timeout", http.StatusRequestTimeout},
		{"too_many_requests", http.StatusTooManyRequests},
		{"internal_server_error", http.StatusInternalServerError},
		{"bad_gateway", http.StatusBadGateway},
		{"service_unavailable", http.StatusServiceUnavailable},
		{"gateway_timeout", http.StatusGatewayTimeout},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, oauthCount, apiCount := newTestAPIClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(test.statusCode)
				},
			)

			var result map[string]any

			err := client.GetJSON("/data/wow/pet/index", &result)

			if err == nil {
				t.Fatal("une erreur HTTP était attendue")
			}

			expectedError := fmt.Sprintf(
				"statut HTTP : %d",
				test.statusCode,
			)

			if !strings.Contains(err.Error(), expectedError) {
				t.Errorf(
					"erreur attendue : %s, obtenue : %v",
					expectedError,
					err,
				)
			}

			if result != nil {
				t.Error("la destination ne devait pas être modifiée")
			}

			wantRequests := int32(1)
			if test.statusCode == http.StatusUnauthorized {
				wantRequests = 2
			}
			if oauthCount.Load() != wantRequests || apiCount.Load() != wantRequests {
				t.Error("nombre de requêtes incorrect")
			}
		})
	}
}

func TestGetJSONInvalidResponses(t *testing.T) {
	type testCase struct {
		name     string
		response string
	}

	tests := []testCase{
		{
			name:     "empty_response",
			response: "",
		},
		{
			name:     "whitespace_response",
			response: "   ",
		},
		{
			name:     "invalid_json",
			response: `{"id":`,
		},
		{
			name:     "invalid_json_type",
			response: `{"id":"invalid"}`,
		},
		{
			name:     "html_response",
			response: `<html><body>Erreur</body></html>`,
		},
		{
			name:     "plain_text",
			response: "Service unavailable",
		},
		{
			name:     "multiple_json_objects",
			response: `{"id":1}{"id":2}`,
		},
		{
			name:     "trailing_data",
			response: `{"id":1}invalid`,
		},
		{
			name:     "invalid_array",
			response: `[1,2,3]`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _, _ := newTestAPIClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					w.WriteHeader(http.StatusOK)

					_, err := w.Write([]byte(test.response))

					if err != nil {
						t.Errorf("écriture impossible : %v", err)
					}
				},
			)

			var result struct {
				ID int `json:"id"`
			}

			err := client.GetJSON("/data/wow/pet/1", &result)

			if err == nil {
				t.Fatal("une erreur de décodage était attendue")
			}

			if !strings.Contains(
				strings.ToLower(err.Error()),
				"décoder la réponse json",
			) {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}

func TestGetJSONValidArray(t *testing.T) {
	type resource struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	client, _, _ := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			_, err := w.Write([]byte(`[
				{"id":1,"name":"Humain"},
				{"id":2,"name":"Orc"},
				{"id":3,"name":"Nain"}
			]`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	var result []resource

	err := client.GetJSON("/data/wow/playable-race/index", &result)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("trois ressources attendues, obtenu : %d", len(result))
	}

	expectedNames := []string{"Humain", "Orc", "Nain"}

	for i, item := range result {
		if item.ID != i+1 {
			t.Errorf("identifiant incorrect à l'index %d", i)
		}

		if item.Name != expectedNames[i] {
			t.Errorf("nom incorrect à l'index %d", i)
		}
	}
}

func TestGetJSONRedirectBlocked(t *testing.T) {
	type testCase struct {
		name       string
		statusCode int
	}

	tests := []testCase{
		{"moved_permanently", http.StatusMovedPermanently},
		{"found", http.StatusFound},
		{"see_other", http.StatusSeeOther},
		{"temporary_redirect", http.StatusTemporaryRedirect},
		{"permanent_redirect", http.StatusPermanentRedirect},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var redirectCount atomic.Int32

			redirectServer := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					redirectCount.Add(1)

					if r.Header.Get("Authorization") != "" {
						t.Error("le token a été transmis au serveur externe")
					}

					w.WriteHeader(http.StatusOK)
				},
			))

			defer redirectServer.Close()

			client, _, apiCount := newTestAPIClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(
						w,
						r,
						redirectServer.URL,
						test.statusCode,
					)
				},
			)

			var result map[string]any

			err := client.GetJSON("/data/wow/pet/index", &result)

			if err == nil {
				t.Fatal("une erreur de redirection était attendue")
			}

			expectedError := fmt.Sprintf(
				"statut HTTP : %d",
				test.statusCode,
			)

			if !strings.Contains(err.Error(), expectedError) {
				t.Errorf("erreur inattendue : %v", err)
			}

			if redirectCount.Load() != 0 {
				t.Error("la redirection HTTP a été suivie")
			}

			if apiCount.Load() != 1 {
				t.Error("une seule requête API était attendue")
			}
		})
	}
}

func TestGetJSONUnavailableServer(t *testing.T) {
	client, _, _ := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("aucune requête API valide n'était attendue")
		},
	)

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))

	server.Close()

	client.cfg.BaseURL = server.URL

	var result map[string]any

	err := client.GetJSON("/data/wow/pet/index", &result)

	if err == nil {
		t.Fatal("une erreur réseau était attendue")
	}

	if !strings.Contains(
		strings.ToLower(err.Error()),
		"échec de la requête",
	) {
		t.Errorf("erreur inattendue : %v", err)
	}
}

func TestGetJSONTruncatedResponse(t *testing.T) {
	client, _, _ := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Length", "1000")

			w.WriteHeader(http.StatusOK)

			_, err := w.Write([]byte(`{"id":1}`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	var result map[string]any

	err := client.GetJSON("/data/wow/pet/1", &result)

	if err == nil {
		t.Fatal("une erreur de lecture était attendue")
	}

	if !strings.Contains(
		strings.ToLower(err.Error()),
		"lire la réponse",
	) {
		t.Errorf("erreur inattendue : %v", err)
	}
}

func TestGetJSONBodySizeLimit(t *testing.T) {
	const maxBodySize int = 8 * 1024 * 1024

	type testCase struct {
		name          string
		size          int
		expectedError bool
	}

	tests := []testCase{
		{
			name: "below_limit",
			size: maxBodySize - 1,
		},
		{
			name: "exact_limit",
			size: maxBodySize,
		},
		{
			name:          "above_limit",
			size:          maxBodySize + 1,
			expectedError: true,
		},
		{
			name:          "large_response",
			size:          maxBodySize + 1024,
			expectedError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _, _ := newTestAPIClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					response := `"` +
						strings.Repeat("a", test.size-2) +
						`"`

					// Le client peut fermer la connexion après
					// avoir atteint sa limite de lecture.
					_, _ = w.Write([]byte(response))
				},
			)

			var result string

			err := client.GetJSON("/data/wow/pet/index", &result)

			if test.expectedError {
				if err == nil {
					t.Fatal("une erreur de taille était attendue")
				}

				if !strings.Contains(
					strings.ToLower(err.Error()),
					"taille maximale",
				) {
					t.Errorf("erreur inattendue : %v", err)
				}

				if result != "" {
					t.Error("la destination ne devait pas être modifiée")
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if len(result) != test.size-2 {
				t.Errorf(
					"taille attendue : %d, obtenue : %d",
					test.size-2,
					len(result),
				)
			}
		})
	}
}

func TestGetJSONTimeout(t *testing.T) {
	client, _, _ := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				return

			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		},
	)

	// Réduction du timeout uniquement pour accélérer le test.
	client.httpClient.Timeout = 100 * time.Millisecond

	var result map[string]any

	err := client.GetJSON("/data/wow/pet/index", &result)

	if err == nil {
		t.Fatal("une erreur de timeout était attendue")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf(
			"une erreur DeadlineExceeded était attendue : %v",
			err,
		)
	}
}

func TestGetJSONConcurrentAccess(t *testing.T) {
	client, oauthCount, apiCount := newTestAPIClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer test_access_token" {
				t.Error("token incorrect")
			}

			w.Header().Set("Content-Type", "application/json")

			_, err := w.Write([]byte(`{
				"id": 1,
				"name": "Humain"
			}`))

			if err != nil {
				t.Errorf("écriture impossible : %v", err)
			}
		},
	)

	const goroutineCount int = 25

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			<-start

			var result struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			}

			err := client.GetJSON(
				"/data/wow/playable-race/1",
				&result,
			)

			if err != nil {
				t.Errorf("erreur concurrente : %v", err)
				return
			}

			if result.ID != 1 {
				t.Error("identifiant incorrect")
			}

			if result.Name != "Humain" {
				t.Error("nom incorrect")
			}
		}()
	}

	close(start)

	wg.Wait()

	if oauthCount.Load() != 1 {
		t.Errorf(
			"une seule requête OAuth attendue, obtenu : %d",
			oauthCount.Load(),
		)
	}

	if apiCount.Load() != int32(goroutineCount) {
		t.Errorf(
			"%d requêtes API attendues, obtenu : %d",
			goroutineCount,
			apiCount.Load(),
		)
	}
}
