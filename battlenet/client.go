package battlenet

import (
	"DataDex/config"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	cfg          config.Config
	httpClient   *http.Client
	tokenManager *TokenManager
}

func NewClient(cfg config.Config) *Client {
	var httpClient *http.Client = &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	var tokenManager *TokenManager = NewTokenManager(cfg)
	var client *Client = &Client{
		cfg:          cfg,
		httpClient:   httpClient,
		tokenManager: tokenManager,
	}

	return client
}

func (client *Client) buildURL(endpoint string) (string, error) {
	endpoint = strings.TrimSpace(endpoint)

	if endpoint == "" {
		return "", fmt.Errorf("L'endpoint ne peut pas être vide")
	}

	var baseURL *url.URL
	var err error
	baseURL, err = url.Parse(client.cfg.BaseURL)

	if err != nil {
		return "", fmt.Errorf("URL de base invalide : %w", err)
	}

	if (baseURL.Scheme != "https" && baseURL.Scheme != "http") || baseURL.Hostname() == "" || baseURL.User != nil {
		return "", fmt.Errorf("URL de base non autorisée")
	}

	var endpointURL *url.URL
	endpointURL, err = url.Parse(endpoint)

	if err != nil {
		return "", fmt.Errorf("Endpoint invalide : %w", err)
	}

	if endpointURL.IsAbs() || endpointURL.Host != "" || endpointURL.User != nil || endpointURL.RawQuery != "" || endpointURL.ForceQuery || endpointURL.Fragment != "" || !strings.HasPrefix(endpointURL.Path, "/data/wow/") || strings.Contains(endpoint, "%") {
		return "", fmt.Errorf("Endpoint Battle.net non autorisé")
	}

	var requestURL *url.URL = baseURL.ResolveReference(endpointURL)

	if !strings.HasPrefix(requestURL.Path, "/data/wow/") {
		return "", fmt.Errorf("Chemin Battle.net non autorisé")
	}

	var query url.Values = requestURL.Query()

	query.Set("namespace", client.cfg.Namespace)
	query.Set("locale", client.cfg.Locale)

	requestURL.RawQuery = query.Encode()

	return requestURL.String(), nil
}

func (client *Client) GetJSON(endpoint string, target any) error {
	if target == nil {
		return fmt.Errorf("La destination du décodage JSON ne peut pas être nil")
	}

	var requestURL string
	var err error
	requestURL, err = client.buildURL(endpoint)

	if err != nil {
		return fmt.Errorf("Impossible de construire l'URL Battle.net : %w", err)
	}

	resp, err := client.getResponse(requestURL)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Erreur API Battle.net, statut HTTP : %d", resp.StatusCode)
	}

	const maxBodySize int64 = 8 * 1024 * 1024
	var reader io.Reader = io.LimitReader(resp.Body, maxBodySize+1)
	var body []byte
	body, err = io.ReadAll(reader)

	if err != nil {
		return fmt.Errorf("Impossible de lire la réponse Battle.net : %w", err)
	}

	if int64(len(body)) > maxBodySize {
		return fmt.Errorf("La réponse Battle.net dépasse la taille maximale de %d octets", maxBodySize)
	}

	err = json.Unmarshal(body, target)

	if err != nil {
		return fmt.Errorf("Impossible de décoder la réponse JSON Battle.net : %w", err)
	}

	return nil
}

func (client *Client) getResponse(requestURL string) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		token, err := client.tokenManager.getAccessToken()
		if err != nil {
			if attempt > 0 {
				return nil, fmt.Errorf("Échec du renouvellement OAuth après une réponse API 401 : %w", err)
			}
			return nil, fmt.Errorf("Impossible de récupérer le token Battle.net : %w", err)
		}

		req, err := http.NewRequest(http.MethodGet, requestURL, nil)
		if err != nil {
			return nil, fmt.Errorf("Impossible de créer la requête Battle.net : %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token.value)
		req.Header.Set("Accept", "application/json")

		resp, err := client.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("échec de la requête Battle.net : %w", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			return resp, nil
		}

		client.tokenManager.rejectAccessToken(token)
		if attempt == 1 {
			return resp, nil
		}
		resp.Body.Close()
	}
}
