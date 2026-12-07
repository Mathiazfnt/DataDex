package battlenet

import (
	"DataDex/config"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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

func TestTokenManager(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := fmt.Sprintf(`{
			"access_token": "test_token_%d",
			"token_type": "bearer",
			"expires_in": 3600
		}`, count)

		_, err := w.Write([]byte(response))

		if err != nil {
			t.Errorf("impossible d'écrire la réponse OAuth : %v", err)
		}
	}))

	defer server.Close()

	cfg := config.Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		TokenURL:     server.URL,
	}

	manager := NewTokenManager(cfg)

	// Récupération du premier token.
	firstToken, err := manager.GetAccessToken()

	if err != nil {
		t.Fatalf("impossible de récupérer le premier token : %v", err)
	}

	if firstToken != "test_token_1" {
		t.Errorf("premier token incorrect : %s", firstToken)
	}

	if requestCount.Load() != 1 {
		t.Errorf("une requête attendue, obtenu : %d", requestCount.Load())
	}

	// Réutilisation du token existant.
	secondToken, err := manager.GetAccessToken()

	if err != nil {
		t.Fatalf("impossible de réutiliser le token : %v", err)
	}

	if secondToken != firstToken {
		t.Error("le token existant aurait dû être réutilisé")
	}

	if requestCount.Load() != 1 {
		t.Error("une requête OAuth supplémentaire a été envoyée inutilement")
	}

	// Simulation d'un renouvellement anticipé.
	now := time.Now()

	manager.refreshAt = now.Add(-time.Second)
	manager.expiresAt = now.Add(29 * time.Second)

	thirdToken, err := manager.GetAccessToken()

	if err != nil {
		t.Fatalf("impossible de renouveler le token : %v", err)
	}

	if thirdToken != "test_token_2" {
		t.Errorf("token renouvelé incorrect : %s", thirdToken)
	}

	if requestCount.Load() != 2 {
		t.Errorf("deux requêtes attendues, obtenu : %d", requestCount.Load())
	}

	// Simulation d'un token complètement expiré.
	now = time.Now()

	manager.expiresAt = now.Add(-time.Minute)
	manager.refreshAt = manager.expiresAt.Add(-30 * time.Second)

	fourthToken, err := manager.GetAccessToken()

	if err != nil {
		t.Fatalf("impossible de remplacer le token expiré : %v", err)
	}

	if fourthToken != "test_token_3" {
		t.Errorf("nouveau token incorrect : %s", fourthToken)
	}

	if requestCount.Load() != 3 {
		t.Errorf("trois requêtes attendues, obtenu : %d", requestCount.Load())
	}
}
func TestTokenManagerConcurrentAccess(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := fmt.Sprintf(`{
			"access_token": "concurrent_token_%d",
			"token_type": "bearer",
			"expires_in": 3600
		}`, count)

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

	manager := NewTokenManager(cfg)

	const goroutineCount int = 25

	runConcurrent := func(expectedToken string, expectedCount int32) {
		t.Helper()

		var wg sync.WaitGroup

		start := make(chan struct{})

		wg.Add(goroutineCount)

		for i := 0; i < goroutineCount; i++ {
			go func() {
				defer wg.Done()

				<-start

				token, err := manager.GetAccessToken()

				if err != nil {
					t.Errorf("erreur lors de la récupération concurrente : %v", err)
					return
				}

				if token != expectedToken {
					t.Errorf("token attendu : %s, obtenu : %s", expectedToken, token)
				}
			}()
		}

		close(start)

		wg.Wait()

		if requestCount.Load() != expectedCount {
			t.Errorf(
				"nombre de requêtes attendu : %d, obtenu : %d",
				expectedCount,
				requestCount.Load(),
			)
		}
	}

	// 25 appels simultanés sans token initial.
	runConcurrent("concurrent_token_1", 1)

	// 25 appels simultanés avec un token valide.
	runConcurrent("concurrent_token_1", 1)

	// Simulation de l'expiration.
	manager.mutex.Lock()

	manager.expiresAt = time.Now().Add(-time.Minute)
	manager.refreshAt = manager.expiresAt.Add(-30 * time.Second)

	manager.mutex.Unlock()

	// 25 appels simultanés nécessitant un renouvellement.
	runConcurrent("concurrent_token_2", 2)
}
func TestTokenManagerRequestFailure(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)

		w.Header().Set("Content-Type", "application/json")

		if count == 1 || count == 3 {
			w.WriteHeader(http.StatusServiceUnavailable)

			_, err := w.Write([]byte(`{
				"error": "service_unavailable"
			}`))

			if err != nil {
				t.Errorf("impossible d'écrire la réponse : %v", err)
			}

			return
		}

		w.WriteHeader(http.StatusOK)

		response := fmt.Sprintf(`{
			"access_token": "test_token_%d",
			"token_type": "bearer",
			"expires_in": 3600
		}`, count)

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

	manager := NewTokenManager(cfg)

	// Échec de la première récupération.
	token, err := manager.GetAccessToken()

	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	if token != "" {
		t.Error("aucun token ne devait être retourné")
	}

	if !strings.Contains(err.Error(), "503") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if manager.accessToken != "" {
		t.Error("aucun token ne devait être enregistré")
	}

	if !manager.expiresAt.IsZero() || !manager.refreshAt.IsZero() {
		t.Error("les dates d'expiration ne devaient pas être initialisées")
	}

	// Nouvelle tentative après l'échec.
	token, err = manager.GetAccessToken()

	if err != nil {
		t.Fatalf("la nouvelle tentative aurait dû réussir : %v", err)
	}

	if token != "test_token_2" {
		t.Errorf("token incorrect : %s", token)
	}

	// Simulation d'un token expiré.
	manager.expiresAt = time.Now().Add(-time.Minute)
	manager.refreshAt = manager.expiresAt.Add(-30 * time.Second)

	previousToken := manager.accessToken
	previousExpiration := manager.expiresAt
	previousRefresh := manager.refreshAt

	// Échec du renouvellement.
	token, err = manager.GetAccessToken()

	if err == nil {
		t.Fatal("une erreur de renouvellement était attendue")
	}

	if token != "" {
		t.Error("un token expiré ne devait pas être retourné")
	}

	if !strings.Contains(err.Error(), "503") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if manager.accessToken != previousToken {
		t.Error("le token enregistré a été modifié après un échec")
	}

	if !manager.expiresAt.Equal(previousExpiration) {
		t.Error("la date d'expiration a été modifiée après un échec")
	}

	if !manager.refreshAt.Equal(previousRefresh) {
		t.Error("la date de renouvellement a été modifiée après un échec")
	}

	// Nouvelle tentative de renouvellement.
	token, err = manager.GetAccessToken()

	if err != nil {
		t.Fatalf("le renouvellement aurait dû réussir : %v", err)
	}

	if token != "test_token_4" {
		t.Errorf("token renouvelé incorrect : %s", token)
	}

	if requestCount.Load() != 4 {
		t.Errorf(
			"quatre requêtes attendues, obtenu : %d",
			requestCount.Load(),
		)
	}
}
func TestTokenManagerRefreshMargin(t *testing.T) {
	type testCase struct {
		name           string
		expiresIn      int
		expectedMargin time.Duration
	}

	tests := []testCase{
		{
			name:           "very_short_duration",
			expiresIn:      10,
			expectedMargin: 5 * time.Second,
		},
		{
			name:           "short_duration",
			expiresIn:      20,
			expectedMargin: 10 * time.Second,
		},
		{
			name:           "odd_duration",
			expiresIn:      21,
			expectedMargin: 10500 * time.Millisecond,
		},
		{
			name:           "below_standard_margin",
			expiresIn:      59,
			expectedMargin: 29500 * time.Millisecond,
		},
		{
			name:           "margin_limit",
			expiresIn:      60,
			expectedMargin: 30 * time.Second,
		},
		{
			name:           "above_margin_limit",
			expiresIn:      61,
			expectedMargin: 30 * time.Second,
		},
		{
			name:           "one_hour",
			expiresIn:      3600,
			expectedMargin: 30 * time.Second,
		},
		{
			name:           "one_day",
			expiresIn:      86400,
			expectedMargin: 30 * time.Second,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)

				response := fmt.Sprintf(`{
					"access_token": "test_token",
					"token_type": "bearer",
					"expires_in": %d
				}`, test.expiresIn)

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

			manager := NewTokenManager(cfg)

			before := time.Now()

			token, err := manager.GetAccessToken()

			after := time.Now()

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if token != "test_token" {
				t.Error("token incorrect")
			}

			margin := manager.expiresAt.Sub(manager.refreshAt)

			if margin != test.expectedMargin {
				t.Errorf(
					"marge attendue : %v, obtenue : %v",
					test.expectedMargin,
					margin,
				)
			}

			duration := time.Duration(test.expiresIn) * time.Second

			minExpiration := before.Add(duration)
			maxExpiration := after.Add(duration)

			if manager.expiresAt.Before(minExpiration) ||
				manager.expiresAt.After(maxExpiration) {
				t.Error("date d'expiration incorrecte")
			}

			if !manager.refreshAt.Before(manager.expiresAt) {
				t.Error("le renouvellement doit précéder l'expiration")
			}

			if !manager.refreshAt.After(before) {
				t.Error("la date de renouvellement doit être postérieure au début de la requête")
			}
		})
	}
}
func TestTokenManagerDurationOverflow(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("ce test nécessite un entier Go de 64 bits")
	}

	const maxDuration int64 = 1<<63 - 1

	expiresIn := maxDuration/int64(time.Second) + 1

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := fmt.Sprintf(`{
			"access_token": "test_token",
			"token_type": "bearer",
			"expires_in": %d
		}`, expiresIn)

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

	manager := NewTokenManager(cfg)

	token, err := manager.GetAccessToken()

	if err == nil {
		t.Fatal("une erreur de dépassement numérique était attendue")
	}

	if !strings.Contains(strings.ToLower(err.Error()), "durée du token oauth invalide") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if token != "" {
		t.Error("aucun token ne devait être retourné")
	}

	if manager.accessToken != "" {
		t.Error("un token avec une durée invalide ne doit pas être enregistré")
	}

	if !manager.expiresAt.IsZero() || !manager.refreshAt.IsZero() {
		t.Error("les dates ne doivent pas être initialisées")
	}
}
func TestTokenManagerAlreadyExpired(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1100 * time.Millisecond)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := `{
			"access_token": "expired_token",
			"token_type": "bearer",
			"expires_in": 1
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

	manager := NewTokenManager(cfg)

	token, err := manager.GetAccessToken()

	if err == nil {
		t.Fatal("une erreur d'expiration était attendue")
	}

	if !strings.Contains(strings.ToLower(err.Error()), "déjà expiré") {
		t.Errorf("erreur inattendue : %v", err)
	}

	if token != "" {
		t.Error("un token déjà expiré ne doit pas être retourné")
	}

	if manager.accessToken != "" {
		t.Error("un token déjà expiré ne doit pas être enregistré")
	}

	if !manager.expiresAt.IsZero() || !manager.refreshAt.IsZero() {
		t.Error("les dates ne doivent pas être initialisées")
	}
}
func TestRequestAccessTokenTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("test du timeout HTTP ignoré en mode court")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()

		if err != nil {
			http.Error(w, "formulaire invalide", http.StatusBadRequest)
			return
		}

		select {
		case <-r.Context().Done():
			return

		case <-time.After(12 * time.Second):
			w.WriteHeader(http.StatusServiceUnavailable)
			return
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
		t.Fatal("une erreur de timeout était attendue")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("une erreur DeadlineExceeded était attendue : %v", err)
	}

	if token.AccessToken != "" ||
		token.TokenType != "" ||
		token.ExpiresIn != 0 {
		t.Error("une structure TokenResponse vide était attendue")
	}
}
