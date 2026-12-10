package battlenet

import (
	"DataDex/config"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGetJSONRetryAfterUnauthorized(t *testing.T) {
	tests := []struct {
		name        string
		oauthStatus int
		retryStatus int
		wantError   string
		wantCalls   int32
	}{
		{"nouveau_jeton_accepte", 200, 200, "", 2},
		{"second_401", 200, 401, "statut HTTP : 401", 2},
		{"erreur_du_second_appel", 200, 503, "statut HTTP : 503", 2},
		{"renouvellement_oauth_refuse", 503, 200, "statut HTTP : 503", 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var oauthCalls, apiCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/token" {
					call := oauthCalls.Add(1)
					if call == 2 && test.oauthStatus != http.StatusOK {
						w.WriteHeader(test.oauthStatus)
						return
					}
					fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"bearer","expires_in":3600}`, call)
					return
				}

				call := apiCalls.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/data/wow/pet/index" ||
					r.URL.Query().Get("namespace") != "static-eu" || r.URL.Query().Get("locale") != "fr_FR" ||
					r.Header.Get("Accept") != "application/json" {
					t.Errorf("requête API incorrecte : %s %s", r.Method, r.URL)
				}
				if r.Header.Get("Authorization") != fmt.Sprintf("Bearer token-%d", call) {
					t.Errorf("jeton inattendu pour l'appel API %d", call)
				}
				if call == 1 {
					w.WriteHeader(http.StatusUnauthorized)
					fmt.Fprint(w, `{"ok":false}`)
					return
				}
				w.WriteHeader(test.retryStatus)
				fmt.Fprint(w, `{"ok":true}`)
			}))
			defer server.Close()

			client := NewClient(config.Config{
				ClientID: "test_id", ClientSecret: "test_secret",
				BaseURL: server.URL, TokenURL: server.URL + "/token",
				Namespace: "static-eu", Locale: "fr_FR",
			})
			var result map[string]bool
			err := client.GetJSON("/data/wow/pet/index", &result)
			if test.wantError == "" {
				if err != nil || !result["ok"] {
					t.Errorf("la seconde réponse devait être décodée, résultat %v, erreur %v", result, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantError) || result != nil {
				t.Errorf("erreur attendue %q et aucun résultat, obtenu %v, erreur %v", test.wantError, result, err)
			}
			if gotOAuth, gotAPI := oauthCalls.Load(), apiCalls.Load(); gotOAuth != 2 || gotAPI != test.wantCalls {
				t.Errorf("appels OAuth/API attendus : 2/%d, obtenus : %d/%d", test.wantCalls, gotOAuth, gotAPI)
			}
		})
	}
}

func TestGetJSONConcurrentUnauthorizedSharesRenewedToken(t *testing.T) {
	const requests = 8
	var oauthCalls, rejectedCalls, successfulCalls atomic.Int32
	allFirstRequests := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"bearer","expires_in":3600}`, oauthCalls.Add(1))
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer token-1":
			if rejectedCalls.Add(1) == requests {
				close(allFirstRequests)
			}
			select {
			case <-allFirstRequests:
				w.WriteHeader(http.StatusUnauthorized)
			case <-r.Context().Done():
			}
		case "Bearer token-2":
			successfulCalls.Add(1)
			fmt.Fprint(w, `{}`)
		default:
			t.Error("un renouvellement superflu a été effectué")
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer server.Close()

	client := NewClient(config.Config{
		ClientID: "test_id", ClientSecret: "test_secret",
		BaseURL: server.URL, TokenURL: server.URL + "/token",
	})
	var group sync.WaitGroup
	for range requests {
		group.Go(func() {
			var result map[string]any
			if err := client.GetJSON("/data/wow/pet/index", &result); err != nil {
				t.Errorf("échec de la tentative après renouvellement : %v", err)
			}
		})
	}
	group.Wait()
	if got := oauthCalls.Load(); got != 2 {
		t.Errorf("deux appels OAuth (initial et renouvellement) attendus, obtenus : %d", got)
	}
	if rejectedCalls.Load() != requests || successfulCalls.Load() != requests {
		t.Errorf("appels API attendus : %d refus et %d réussites, obtenus : %d et %d",
			requests, requests, rejectedCalls.Load(), successfulCalls.Load())
	}
}
