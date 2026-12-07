package battlenet

import (
	"DataDex/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestAccessToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("méthode HTTP incorrecte : %s", r.Method)
		}

		contentType := r.Header.Get("Content-Type")

		if contentType != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type incorrect : %s", contentType)
		}

		if r.Header.Get("Accept") != "application/json" {
			t.Error("header Accept incorrect")
		}

		username, password, ok := r.BasicAuth()

		if !ok || username != "test_id" || password != "test_secret" {
			t.Error("authentification Basic Auth incorrecte")
		}

		err := r.ParseForm()

		if err != nil {
			t.Errorf("impossible de décoder le formulaire : %v", err)
			http.Error(w, "formulaire invalide", http.StatusBadRequest)
			return
		}

		grantType := r.PostForm.Get("grant_type")

		if grantType != "client_credentials" {
			t.Errorf("grant_type incorrect : %s", grantType)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := `{
			"access_token": "test_access_token",
			"token_type": "bearer",
			"expires_in": 3600
		}`

		_, err = w.Write([]byte(response))

		if err != nil {
			t.Errorf("impossible d'écrire la réponse HTTP : %v", err)
		}
	}))

	defer server.Close()

	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		TokenURL:     server.URL,
	}

	token, err := RequestAccessToken(cfg)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if token.AccessToken != "test_access_token" {
		t.Error("AccessToken incorrect")
	}

	if token.TokenType != "bearer" {
		t.Error("TokenType incorrect")
	}

	if token.ExpiresIn != 3600 {
		t.Errorf("ExpiresIn attendu : 3600, obtenu : %d", token.ExpiresIn)
	}
}

func TestRequestAccessTokenInvalidResponses(t *testing.T) {
	type testCase struct {
		name          string
		statusCode    int
		response      string
		expectedError string
	}

	tests := []testCase{
		{
			name:          "unauthorized",
			statusCode:    http.StatusUnauthorized,
			response:      `{"error":"invalid_client"}`,
			expectedError: "statut HTTP : 401",
		},
		{
			name:          "forbidden",
			statusCode:    http.StatusForbidden,
			response:      `{"error":"forbidden"}`,
			expectedError: "statut HTTP : 403",
		},
		{
			name:          "too_many_requests",
			statusCode:    http.StatusTooManyRequests,
			response:      `{"error":"rate_limit_exceeded"}`,
			expectedError: "statut HTTP : 429",
		},
		{
			name:          "internal_server_error",
			statusCode:    http.StatusInternalServerError,
			response:      `{"error":"internal_server_error"}`,
			expectedError: "statut HTTP : 500",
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
			response:      `{"invalid_json":`,
			expectedError: "impossible de décoder",
		},
		{
			name:          "empty_response",
			statusCode:    http.StatusOK,
			response:      "",
			expectedError: "impossible de décoder",
		},
		{
			name:          "invalid_json_type",
			statusCode:    http.StatusOK,
			response:      `{"access_token":123,"token_type":"bearer","expires_in":3600}`,
			expectedError: "impossible de décoder",
		},
		{
			name:          "missing_access_token",
			statusCode:    http.StatusOK,
			response:      `{"token_type":"bearer","expires_in":3600}`,
			expectedError: "token vide",
		},
		{
			name:          "empty_access_token",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"","token_type":"bearer","expires_in":3600}`,
			expectedError: "token vide",
		},
		{
			name:          "whitespace_access_token",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"   ","token_type":"bearer","expires_in":3600}`,
			expectedError: "token vide",
		},
		{
			name:          "invalid_token_type",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"test_token","token_type":"basic","expires_in":3600}`,
			expectedError: "type de token",
		},
		{
			name:          "missing_token_type",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"test_token","expires_in":3600}`,
			expectedError: "type de token",
		},
		{
			name:          "zero_expiration",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"test_token","token_type":"bearer","expires_in":0}`,
			expectedError: "durée de validité",
		},
		{
			name:          "negative_expiration",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"test_token","token_type":"bearer","expires_in":-3600}`,
			expectedError: "durée de validité",
		},
		{
			name:          "missing_expiration",
			statusCode:    http.StatusOK,
			response:      `{"access_token":"test_token","token_type":"bearer"}`,
			expectedError: "durée de validité",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.statusCode)

				_, err := w.Write([]byte(test.response))

				if err != nil {
					t.Errorf("impossible d'écrire la réponse : %v", err)
				}
			}))

			defer server.Close()

			cfg := config.Config{
				ClientID:     "test_id",
				ClientSecret: "test_secret",
				TokenURL:     server.URL,
			}

			token, err := RequestAccessToken(cfg)

			if err == nil {
				t.Fatal("une erreur était attendue")
			}

			if !strings.Contains(
				strings.ToLower(err.Error()),
				strings.ToLower(test.expectedError),
			) {
				t.Errorf(
					"erreur attendue : %s, obtenue : %v",
					test.expectedError,
					err,
				)
			}

			if token.AccessToken != "" || token.TokenType != "" || token.ExpiresIn != 0 {
				t.Error("une structure TokenResponse vide était attendue")
			}
		})
	}
}

func TestRequestAccessTokenInvalidURL(t *testing.T) {
	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		TokenURL:     "://invalid-url",
	}

	token, err := RequestAccessToken(cfg)

	if err == nil {
		t.Fatal("une erreur était attendue pour une URL invalide")
	}

	if !strings.Contains(strings.ToLower(err.Error()), "créer la requête oauth") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if token.AccessToken != "" || token.TokenType != "" || token.ExpiresIn != 0 {
		t.Error("une structure TokenResponse vide était attendue")
	}
}

func TestRequestAccessTokenUnavailableServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	server.Close()

	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		TokenURL:     server.URL,
	}

	token, err := RequestAccessToken(cfg)

	if err == nil {
		t.Fatal("une erreur était attendue pour un serveur indisponible")
	}

	if !strings.Contains(strings.ToLower(err.Error()), "échec de la requête oauth") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if token.AccessToken != "" || token.TokenType != "" || token.ExpiresIn != 0 {
		t.Error("une structure TokenResponse vide était attendue")
	}
}

func TestRequestAccessTokenBearerCaseInsensitive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := `{
			"access_token": "test_access_token",
			"token_type": "Bearer",
			"expires_in": 3600
		}`

		_, err := w.Write([]byte(response))

		if err != nil {
			t.Errorf("impossible d'écrire la réponse : %v", err)
		}
	}))

	defer server.Close()

	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		TokenURL:     server.URL,
	}

	token, err := RequestAccessToken(cfg)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if token.TokenType != "Bearer" {
		t.Errorf("TokenType incorrect : %s", token.TokenType)
	}
}
