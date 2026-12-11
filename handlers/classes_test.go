package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"DataDex/models"
	"DataDex/services"
)

type stubClassCatalog struct {
	classes    []models.Class
	classesErr error
	classErr   error
	media      models.Media
	mediaErr   error
	mediaCalls int
}

func (catalog *stubClassCatalog) GetClasses() ([]models.Class, error) {
	return catalog.classes, catalog.classesErr
}

func (catalog *stubClassCatalog) GetClass(id int) (models.Class, error) {
	if catalog.classErr != nil {
		return models.Class{}, catalog.classErr
	}
	for _, class := range catalog.classes {
		if class.ID == id {
			return class, nil
		}
	}
	return models.Class{}, services.ErrResourceNotFound
}

func (catalog *stubClassCatalog) GetClassMedia(id int) (models.Media, error) {
	catalog.mediaCalls++
	if catalog.mediaErr != nil {
		return models.Media{}, catalog.mediaErr
	}
	if catalog.media.ID == 0 {
		return models.Media{ID: id}, nil
	}
	if catalog.media.ID != id {
		return models.Media{}, errors.New("media id mismatch")
	}
	return catalog.media, nil
}

func TestClassCatalogHandlerSearchesClassSpecializations(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	catalog := &stubClassCatalog{
		media: models.Media{
			ID: 8,
			Assets: []models.MediaAsset{
				{Key: "icon", Value: "https://example.com/mage.png"},
			},
		},
		classes: []models.Class{
			{
				ID:    8,
				Name:  "Mage",
				Media: &models.MediaReference{ID: 8},
				PowerType: &models.ResourceReference{
					Name: "Mana",
				},
				Specializations: []models.ResourceReference{
					{ID: 62, Name: "Arcane"},
					{ID: 63, Name: "Fire"},
				},
			},
			{ID: 1, Name: "Warrior"},
		},
	}
	handler := NewClassCatalogHandler(renderer, catalog)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/classes?q=arcane", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"1 classe(s)",
		"Mage",
		"Mana",
		"Arcane",
		`src="https://example.com/mage.png"`,
		`href="/classes/detail/8"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if strings.Contains(response.Body.String(), "Warrior") {
		t.Error("response contains a class that does not match the query")
	}
	if catalog.mediaCalls != 1 {
		t.Errorf("GetClassMedia() calls = %d, want 1", catalog.mediaCalls)
	}
}

func TestClassCatalogHandlerAppliesResourceAndSpecializationFilters(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewClassCatalogHandler(renderer, &stubClassCatalog{
		classes: []models.Class{
			{
				ID:   8,
				Name: "Mage",
				PowerType: &models.ResourceReference{
					Name: "Mana",
				},
				Specializations: []models.ResourceReference{
					{ID: 62, Name: "Arcane"},
					{ID: 63, Name: "Fire"},
				},
			},
			{
				ID:   1,
				Name: "Warrior",
				PowerType: &models.ResourceReference{
					Name: "Rage",
				},
				Specializations: []models.ResourceReference{
					{ID: 71, Name: "Arms"},
				},
			},
		},
	})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/classes?resource=Mana&specialization=Arcane",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"1 classe(s)",
		"Mage",
		`name="resource"`,
		`name="specialization"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if strings.Contains(response.Body.String(), "Warrior") {
		t.Error("response contains a class that does not match the filters")
	}
}

func TestClassCatalogHandlerPreservesFiltersAcrossPages(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	classes := make([]models.Class, 0, 11)
	for id := 1; id <= 11; id++ {
		classes = append(classes, models.Class{
			ID:   id,
			Name: "Warrior " + strconv.Itoa(id),
			PowerType: &models.ResourceReference{
				Name: "Rage",
			},
			Specializations: []models.ResourceReference{
				{ID: id, Name: "Arms"},
			},
		})
	}
	handler := NewClassCatalogHandler(renderer, &stubClassCatalog{classes: classes})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/classes?q=warrior&resource=Rage&specialization=Arms&per_page=10",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"11 classe(s)",
		`rel="next"`,
		"q=warrior",
		"resource=Rage",
		"specialization=Arms",
		"per_page=10",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if strings.Contains(body, "Warrior 11</h2>") {
		t.Error("response contains the class from the next page")
	}
}

func TestClassDetailHandlerDisplaysClassData(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewClassDetailHandler(renderer, &stubClassCatalog{
		media: models.Media{
			ID: 8,
			Assets: []models.MediaAsset{
				{Key: "icon", Value: "https://example.com/mage.png"},
			},
		},
		classes: []models.Class{
			{
				ID:         8,
				Name:       "Mage",
				Media:      &models.MediaReference{ID: 8},
				GenderName: models.GenderName{Male: "Mage", Female: "Magicienne"},
				PowerType: &models.ResourceReference{
					ID:   0,
					Name: "Mana",
				},
				Specializations: []models.ResourceReference{
					{ID: 62, Name: "Arcane"},
					{ID: 63, Name: "Fire"},
				},
			},
		},
	})

	request := httptest.NewRequest(http.MethodGet, "/classes/detail/8", nil)
	request.SetPathValue("id", "8")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"<h1>Mage</h1>",
		"Ressource",
		"Mana",
		"Magicienne",
		"2 spécialisations",
		"Arcane",
		"Fire",
		"#62",
		`src="https://example.com/mage.png"`,
		`name="type" value="class"`,
		`name="id" value="8"`,
		`href="/classes"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if strings.Contains(response.Body.String(), "Cette ressource sera enrichie") {
		t.Error("class detail response still shows the placeholder")
	}
}

func TestClassDetailHandlerHandlesMissingClassAndCatalogFailure(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	tests := []struct {
		name       string
		catalog    *stubClassCatalog
		wantStatus int
		wantBody   string
	}{
		{
			name:       "missing class",
			catalog:    &stubClassCatalog{},
			wantStatus: http.StatusNotFound,
			wantBody:   "Classe introuvable",
		},
		{
			name:       "catalog failure",
			catalog:    &stubClassCatalog{classErr: errors.New("API unavailable")},
			wantStatus: http.StatusBadGateway,
			wantBody:   "Impossible de récupérer les données de Battle.net",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewClassDetailHandler(renderer, test.catalog)
			request := httptest.NewRequest(http.MethodGet, "/classes/detail/8", nil)
			request.SetPathValue("id", "8")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, test.wantStatus, response.Body.String())
			}
			if !strings.Contains(response.Body.String(), test.wantBody) {
				t.Errorf("body does not contain %q: %s", test.wantBody, response.Body.String())
			}
		})
	}
}
