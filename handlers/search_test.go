package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"DataDex/models"
)

type stubRaceCatalog struct {
	races []models.Race
	err   error
	calls int
}

func (catalog *stubRaceCatalog) GetRaces() ([]models.Race, error) {
	catalog.calls++
	return catalog.races, catalog.err
}

func TestRaceCatalogHandlerSearchesAndCombinesFilters(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	catalog := &stubRaceCatalog{
		races: []models.Race{
			{
				ID:           2,
				Name:         "Orc",
				Faction:      models.Faction{Name: "Horde"},
				IsAlliedRace: true,
				PlayableClasses: []models.ResourceReference{
					{Name: "Chasseur"},
				},
			},
			{
				ID:      1,
				Name:    "Humain",
				Faction: models.Faction{Name: "Alliance"},
				PlayableClasses: []models.ResourceReference{
					{Name: "Mage"},
				},
			},
		},
	}
	handler := NewRaceCatalogHandler(renderer, catalog)
	request := httptest.NewRequest(http.MethodGet, "/races?q=orc&faction=Horde&class=Chasseur&allied=yes", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{"1 résultat(s)", `value="yes" selected`, "Orc", "Horde", "Chasseur", `value="Alliance"`} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if catalog.calls != 1 {
		t.Errorf("GetRaces() calls = %d, want 1", catalog.calls)
	}
}

func TestRaceCatalogHandlerPaginatesFilteredResults(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	races := make([]models.Race, 21)
	for index := range races {
		races[index] = models.Race{
			ID:      index + 1,
			Name:    fmt.Sprintf("Race%02d", index+1),
			Faction: models.Faction{Name: "Alliance"},
			PlayableClasses: []models.ResourceReference{
				{Name: "Mage"},
			},
		}
	}
	handler := NewRaceCatalogHandler(renderer, &stubRaceCatalog{races: races})
	request := httptest.NewRequest(
		http.MethodGet,
		"/races?q=race&faction=Alliance&class=Mage&allied=no&per_page=10&page=2",
		nil,
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"21 résultat(s)",
		"Race11",
		"Race20",
		`<option value="10" selected>10</option>`,
		`aria-current="page">2</a>`,
		`href="/races?allied=no&amp;class=Mage&amp;faction=Alliance&amp;page=1&amp;per_page=10&amp;q=race"`,
		`href="/races?allied=no&amp;class=Mage&amp;faction=Alliance&amp;page=3&amp;per_page=10&amp;q=race"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	for _, unexpected := range []string{"Race01", "Race10", "Race21"} {
		if strings.Contains(body, unexpected) {
			t.Errorf("page 2 response contains %q", unexpected)
		}
	}
}

func TestGlobalSearchReturnsBattleNetRaceMatches(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	catalog := &stubRaceCatalog{
		races: []models.Race{
			{
				ID:           2,
				Name:         "Orc",
				Faction:      models.Faction{Name: "Horde"},
				IsAlliedRace: true,
				PlayableClasses: []models.ResourceReference{
					{Name: "Chasseur"},
					{Name: "Mage"},
				},
			},
			{
				ID:      1,
				Name:    "Humain",
				Faction: models.Faction{Name: "Alliance"},
			},
		},
	}
	handler := NewSearchHandler(renderer, catalog)
	request := httptest.NewRequest(http.MethodGet, "/search?q=chasseur", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"1 résultat(s)",
		"Orc",
		"Races",
		"Faction : Horde",
		"Classes : Chasseur, Mage",
		`href="/races/detail/2"`,
		"Recherche : <strong>chasseur</strong>",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if strings.Contains(response.Body.String(), "Humain") {
		t.Error("response contains a race that does not match the query")
	}
	if catalog.calls != 1 {
		t.Errorf("GetRaces() calls = %d, want 1", catalog.calls)
	}
	if !strings.Contains(response.Body.String(), `class="global-search" action="/search" method="get"`) {
		t.Error("response does not contain the global navigation search form")
	}
	if strings.Contains(response.Body.String(), `class="search-panel" action="/search"`) {
		t.Error("search results page contains a duplicate search form")
	}
}

func TestGlobalSearchReportsCatalogFailure(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewSearchHandler(renderer, &stubRaceCatalog{err: errors.New("API unavailable")})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/search?q=orc", nil))

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
	if !strings.Contains(response.Body.String(), "Impossible de rechercher dans le catalogue Battle.net") {
		t.Fatalf("body = %q, want API error message", response.Body.String())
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
	handler := NewRaceCatalogHandler(renderer, &stubRaceCatalog{
		races: []models.Race{
			{
				ID:      1,
				Name:    "Humain",
				Faction: models.Faction{Name: "Alliance"},
			},
		},
	})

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

func TestRaceCatalogHandlerReportsCatalogFailure(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewRaceCatalogHandler(renderer, &stubRaceCatalog{err: errors.New("API unavailable")})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/races", nil))

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
	if !strings.Contains(response.Body.String(), "Impossible de récupérer les races depuis Battle.net") {
		t.Fatalf("body = %q, want API error message", response.Body.String())
	}
}
