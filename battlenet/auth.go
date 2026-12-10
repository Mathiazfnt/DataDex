package battlenet

import (
	"DataDex/config"
	"DataDex/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type TokenManager struct {
	cfg         config.Config
	accessToken string
	expiresAt   time.Time
	refreshAt   time.Time
	generation  uint64
	mutex       sync.Mutex
}

type accessToken struct {
	value      string
	generation uint64
}

func RequestAccessToken(cfg config.Config) (models.TokenResponse, error) {
	var form url.Values = make(url.Values)
	form.Set("grant_type", "client_credentials")

	var body string = form.Encode()
	var reader *strings.Reader = strings.NewReader(body)
	var req *http.Request
	var err error
	req, err = http.NewRequest(http.MethodPost, cfg.TokenURL, reader)

	if err != nil {
		return models.TokenResponse{}, fmt.Errorf("Impossible de créer la requête OAuth : %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)

	var client http.Client = http.Client{
		Timeout: 10 * time.Second,
	}
	var resp *http.Response
	resp, err = client.Do(req)

	if err != nil {
		return models.TokenResponse{}, fmt.Errorf("échec de la requête OAuth : %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return models.TokenResponse{}, fmt.Errorf("Authentification OAuth refusée, statut HTTP : %d", resp.StatusCode)
	}

	var token models.TokenResponse
	var decoder *json.Decoder = json.NewDecoder(resp.Body)
	err = decoder.Decode(&token)

	if err != nil {
		return models.TokenResponse{}, fmt.Errorf("Impossible de décoder la réponse OAuth : %w", err)
	}

	if strings.TrimSpace(token.AccessToken) == "" {
		return models.TokenResponse{}, fmt.Errorf("Le serveur OAuth a retourné un token vide")
	}

	if !strings.EqualFold(token.TokenType, "bearer") {
		return models.TokenResponse{}, fmt.Errorf("Type de token OAuth non pris en charge")
	}

	if token.ExpiresIn <= 0 {
		return models.TokenResponse{}, fmt.Errorf("Durée de validité du token OAuth incorrecte")
	}

	return token, nil
}

func NewTokenManager(cfg config.Config) *TokenManager {
	var manager *TokenManager = &TokenManager{
		cfg:         cfg,
		accessToken: "",
		expiresAt:   time.Time{},
		refreshAt:   time.Time{},
		mutex:       sync.Mutex{},
	}

	return manager
}

func (manager *TokenManager) GetAccessToken() (string, error) {
	token, err := manager.getAccessToken()
	return token.value, err
}

func (manager *TokenManager) getAccessToken() (accessToken, error) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()

	var now time.Time = time.Now()

	if manager.accessToken != "" && now.Before(manager.refreshAt) {
		return accessToken{value: manager.accessToken, generation: manager.generation}, nil
	}

	var token models.TokenResponse
	var err error
	token, err = RequestAccessToken(manager.cfg)

	if err != nil {
		return accessToken{}, fmt.Errorf("Impossible d'obtenir un token OAuth : %w", err)
	}

	var duration time.Duration = time.Duration(token.ExpiresIn) * time.Second

	if duration <= 0 || int64(duration/time.Second) != int64(token.ExpiresIn) {
		return accessToken{}, fmt.Errorf("Durée du token OAuth invalide")
	}

	var expiresAt time.Time = now.Add(duration)

	if !expiresAt.After(time.Now()) {
		return accessToken{}, fmt.Errorf("Le token OAuth est déjà expiré")
	}

	var margin time.Duration = 30 * time.Second

	if margin > duration/2 {
		margin = duration / 2
	}

	manager.accessToken = token.AccessToken
	manager.expiresAt = expiresAt
	manager.refreshAt = expiresAt.Add(-margin)
	manager.generation++

	return accessToken{value: manager.accessToken, generation: manager.generation}, nil
}

func (manager *TokenManager) rejectAccessToken(token accessToken) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()

	// Un 401 tardif ne doit pas invalider un jeton obtenu entre-temps.
	if manager.generation == token.generation {
		manager.refreshAt = time.Time{}
	}
}
