package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestRaceCatalogHandlerSearchesAndCombinesFilters(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	handler := NewRaceCatalogHandler(renderer)
	request := httptest.NewRequest(http.MethodGet, "/races?q=orc&faction=Horde&class=Chasseur&allied=yes", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{"0 résultat(s)", `value="yes" selected`, "Les données du catalogue ne sont pas disponibles"} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
}

func TestGlobalSearchReturnsMatchesFromAllCollections(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	handler := NewSearchHandler(renderer)
	request := httptest.NewRequest(http.MethodGet, "/search?q=familier", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{"0 résultat(s)", "Aucun résultat", "Les données du catalogue ne sont pas disponibles", "Recherche : <strong>familier</strong>"} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	for _, localEntry := range []string{"Lapin", "Hibou", "Hippogriffe"} {
		if strings.Contains(response.Body.String(), localEntry) {
			t.Errorf("response contains local sample entry %q", localEntry)
		}
	}
	if !strings.Contains(response.Body.String(), `class="global-search" action="/search" method="get"`) {
		t.Error("response does not contain the global navigation search form")
	}
	if strings.Contains(response.Body.String(), `class="search-panel" action="/search"`) {
		t.Error("search results page contains a duplicate search form")
	}
}

func TestCollectionPagesDoNotShowLocalSampleEntries(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	for _, page := range []struct {
		name    string
		samples []string
	}{
		{name: "classes.html", samples: []string{"Guerrier", "Chasseur", "Mage"}},
		{name: "pets.html", samples: []string{"Lapin", "Hibou", "Hippogriffe"}},
	} {
		t.Run(page.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			if err := renderer.Render(response, page.name, map[string]string{"Title": page.name}); err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, sample := range page.samples {
				if strings.Contains(response.Body.String(), sample) {
					t.Errorf("page contains local sample entry %q", sample)
				}
			}
		})
	}
}

func TestRaceCatalogHandlerShowsEmptyStateAndValidatesFilters(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewRaceCatalogHandler(renderer)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/races?q=not-a-race", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Aucun résultat") {
		t.Fatalf("empty search response = (%d, %q), want empty state", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/races?allied=maybe", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid allied filter status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/races", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
