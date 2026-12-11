package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"DataDex/models"
)

func TestRaceDetailHandlerRendersBattleNetRace(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	catalog := &stubRaceCatalog{
		races: []models.Race{
			{
				ID:           2,
				Name:         "Orc",
				GenderName:   models.GenderName{Male: "Orc", Female: "Orque"},
				Faction:      models.Faction{Name: "Horde"},
				IsSelectable: true,
				IsAlliedRace: true,
				PlayableClasses: []models.ResourceReference{
					{Name: "Chasseur"},
				},
				RacialSpells: []models.ResourceReference{
					{Name: "Fureur sanguinaire"},
				},
			},
		},
	}
	handler := NewRaceDetailHandler(renderer, catalog)

	request := httptest.NewRequest(http.MethodGet, "/races/detail/2", nil)
	request.SetPathValue("id", "2")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"<h1>Orc</h1>",
		`class="resource-detail-hero"`,
		`class="detail-info-grid"`,
		`class="detail-chip-grid"`,
		`class="detail-spell-grid"`,
		"Horde",
		"Orque",
		"Race alliée",
		"Sélectionnable",
		"Chasseur",
		"Fureur sanguinaire",
		`name="type" value="race"`,
		`name="id" value="2"`,
		`href="/races"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if catalog.calls != 1 {
		t.Errorf("GetRaces() calls = %d, want 1", catalog.calls)
	}
}

func TestRaceDetailHandlerReturnsNotFoundForInvalidOrUnknownRace(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	catalog := &stubRaceCatalog{
		races: []models.Race{{ID: 2, Name: "Orc"}},
	}
	handler := NewRaceDetailHandler(renderer, catalog)

	for _, id := range []string{"abc", "0", "999"} {
		t.Run(id, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/races/detail/"+id, nil)
			request.SetPathValue("id", id)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusNotFound, response.Body.String())
			}
			if !strings.Contains(response.Body.String(), "Race introuvable") {
				t.Errorf("response does not show the not-found page: %s", response.Body.String())
			}
		})
	}
}

func TestRaceDetailHandlerReportsCatalogFailure(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewRaceDetailHandler(renderer, &stubRaceCatalog{err: errors.New("API unavailable")})

	request := httptest.NewRequest(http.MethodGet, "/races/detail/2", nil)
	request.SetPathValue("id", "2")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
	if !strings.Contains(response.Body.String(), "Impossible de récupérer les données de Battle.net") {
		t.Fatalf("body = %q, want API error message", response.Body.String())
	}
}

func TestDetailTemplateKeepsPlaceholderForOtherCollections(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	response := httptest.NewRecorder()
	err = renderer.Render(response, "detail.html", map[string]string{
		"Title":  "Mage",
		"Type":   "Classe",
		"Active": "classes",
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if !strings.Contains(response.Body.String(), "Cette ressource sera enrichie") {
		t.Fatalf("body = %q, want placeholder for non-race detail", response.Body.String())
	}
}
