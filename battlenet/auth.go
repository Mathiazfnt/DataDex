package battlenet

import (
	"DataDex/config"
	"DataDex/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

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
