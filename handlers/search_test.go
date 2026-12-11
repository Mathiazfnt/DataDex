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
	races      []models.Race
	classes    []models.Class
	pets       []models.ResourceReference
	classMedia map[int]models.Media
	petMedia   map[int]models.Media
	err        error
	classesErr error
	petsErr    error
	calls      int
}

func (catalog *stubRaceCatalog) GetRaces() ([]models.Race, error) {
	catalog.calls++
	return catalog.races, catalog.err
}

func (catalog *stubRaceCatalog) GetClasses() ([]models.Class, error) {
	return catalog.classes, catalog.classesErr
}

func (catalog *stubRaceCatalog) GetPets() ([]models.ResourceReference, error) {
	return catalog.pets, catalog.petsErr
}

func (catalog *stubRaceCatalog) GetClassMedia(id int) (models.Media, error) {
	if media, ok := catalog.classMedia[id]; ok {
		return media, nil
	}
	return models.Media{ID: id}, nil
}

func (catalog *stubRaceCatalog) GetPetMedia(id int) (models.Media, error) {
	if media, ok := catalog.petMedia[id]; ok {
		return media, nil
	}
	return models.Media{ID: id}, nil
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
				IsSelectable: true,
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
	request := httptest.NewRequest(http.MethodGet, "/races?q=orc&faction=Horde&class=Chasseur&allied=yes&selectable=yes", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{"1 résultat(s)", `id="selectable"`, `value="yes" selected`, "Orc", "Horde", "Chasseur", `value="Alliance"`, "Sélectionnable"} {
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
			ID:           index + 1,
			Name:         fmt.Sprintf("Race%02d", index+1),
			Faction:      models.Faction{Name: "Alliance"},
			IsSelectable: true,
			PlayableClasses: []models.ResourceReference{
				{Name: "Mage"},
			},
		}
	}
	handler := NewRaceCatalogHandler(renderer, &stubRaceCatalog{races: races})
	request := httptest.NewRequest(
		http.MethodGet,
		"/races?q=race&faction=Alliance&class=Mage&allied=no&selectable=yes&per_page=10&page=2",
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
		`href="/races?allied=no&amp;class=Mage&amp;faction=Alliance&amp;page=1&amp;per_page=10&amp;q=race&amp;selectable=yes"`,
		`href="/races?allied=no&amp;class=Mage&amp;faction=Alliance&amp;page=3&amp;per_page=10&amp;q=race&amp;selectable=yes"`,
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
		classes: []models.Class{
			{
				ID:   3,
				Name: "Chasseur",
				Media: &models.MediaReference{
					ID: 3,
				},
				PowerType: &models.ResourceReference{
					Name: "Concentration",
				},
				Specializations: []models.ResourceReference{
					{Name: "Maîtrise des bêtes"},
				},
			},
		},
		pets: []models.ResourceReference{
			{ID: 39, Name: "Chasseur de dragon"},
		},
		classMedia: map[int]models.Media{
			3: {
				ID: 3,
				Assets: []models.MediaAsset{
					{Key: "icon", Value: "https://example.com/hunter.png"},
				},
			},
		},
		petMedia: map[int]models.Media{
			39: {
				ID: 39,
				Assets: []models.MediaAsset{
					{Key: "portrait", Value: "https://example.com/dragon.png"},
				},
			},
		},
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
		"3 résultat(s)",
		"Orc",
		"Races",
		"Faction : Horde",
		"Classes : Chasseur, Mage",
		`href="/races/detail/2"`,
		"Chasseur",
		"Concentration",
		"Maîtrise des bêtes",
		`href="/classes/detail/3"`,
		`src="https://example.com/hunter.png"`,
		"Familiers",
		"Chasseur de dragon",
		`href="/pets/detail/39"`,
		`src="https://example.com/dragon.png"`,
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

func TestGlobalSearchShowsPromptWithoutLoadingCatalogs(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	catalog := &stubRaceCatalog{}
	handler := NewSearchHandler(renderer, catalog)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/search", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "Recherche dans tout Azeroth") {
		t.Fatalf("response does not show the search prompt: %s", response.Body.String())
	}
	if catalog.calls != 0 {
		t.Errorf("GetRaces() calls = %d, want 0 for an empty query", catalog.calls)
	}
}

func TestGlobalSearchFindsPetsByCollectionTerm(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	pets := make([]models.ResourceReference, 0, 21)
	for id := 1; id <= 21; id++ {
		pets = append(pets, models.ResourceReference{
			ID:   id,
			Name: fmt.Sprintf("Compagnon %d", id),
		})
	}
	catalog := &stubRaceCatalog{
		pets: pets,
	}

	response := httptest.NewRecorder()
	NewSearchHandler(renderer, catalog).ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/search?q=pet", nil),
	)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"21 résultat(s)",
		"Compagnon 1",
		"Familiers",
		`href="/pets/detail/1"`,
		`rel="next"`,
		`href="/search?page=2&amp;per_page=20&amp;q=pet"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
}

func TestGlobalSearchReportsClassAndPetCatalogFailures(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	for _, test := range []struct {
		name    string
		catalog *stubRaceCatalog
	}{
		{name: "classes", catalog: &stubRaceCatalog{classesErr: errors.New("classes unavailable")}},
		{name: "pets", catalog: &stubRaceCatalog{petsErr: errors.New("pets unavailable")}},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			NewSearchHandler(renderer, test.catalog).ServeHTTP(
				response,
				httptest.NewRequest(http.MethodGet, "/search?q=pet", nil),
			)
			if response.Code != http.StatusBadGateway {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
			}
		})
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
		data    map[string]any
	}{
		{name: "classes.html", samples: []string{"Guerrier", "Chasseur", "Mage"}, data: map[string]any{"TotalPages": 0}},
		{name: "pets.html", samples: []string{"Lapin", "Hibou", "Hippogriffe"}, data: map[string]any{"TotalPages": 0}},
	} {
		t.Run(page.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			page.data["Title"] = page.name
			if err := renderer.Render(response, page.name, page.data); err != nil {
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
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/races?selectable=maybe", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid selectable filter status = %d, want %d", response.Code, http.StatusBadRequest)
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
