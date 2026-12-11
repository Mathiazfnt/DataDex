package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"DataDex/models"
	"DataDex/routes"
	"DataDex/services"
)

type stubFavoriteHandlerService struct {
	favorites []models.Favorite
	contains  map[string]bool
	names     map[string]string
	addErr    error
	removeErr error
	added     []models.Favorite
	removed   []models.Favorite
}

type stubFavoriteMediaService struct {
	classMedia models.Media
	petMedia   models.Media
}

func (service stubFavoriteMediaService) GetClassMedia(int) (models.Media, error) {
	return service.classMedia, nil
}

func (service stubFavoriteMediaService) GetPetMedia(int) (models.Media, error) {
	return service.petMedia, nil
}

func favoriteHandlerKey(resourceType string, id int) string {
	return resourceType + "/" + strconv.Itoa(id)
}

func (service *stubFavoriteHandlerService) List() ([]models.Favorite, error) {
	return append([]models.Favorite(nil), service.favorites...), nil
}

func (service *stubFavoriteHandlerService) Contains(resourceType string, id int) (bool, error) {
	return service.contains[favoriteHandlerKey(resourceType, id)], nil
}

func (service *stubFavoriteHandlerService) Add(resourceType string, id int) error {
	if service.addErr != nil {
		return service.addErr
	}
	favorite := models.Favorite{
		Type: resourceType,
		ID:   id,
		Name: service.names[favoriteHandlerKey(resourceType, id)],
	}
	service.added = append(service.added, favorite)
	service.favorites = append(service.favorites, favorite)
	if service.contains == nil {
		service.contains = make(map[string]bool)
	}
	service.contains[favoriteHandlerKey(resourceType, id)] = true
	return nil
}

func (service *stubFavoriteHandlerService) Remove(resourceType string, id int) error {
	if service.removeErr != nil {
		return service.removeErr
	}
	service.removed = append(service.removed, models.Favorite{Type: resourceType, ID: id})
	delete(service.contains, favoriteHandlerKey(resourceType, id))
	remaining := service.favorites[:0]
	for _, favorite := range service.favorites {
		if favorite.Type != resourceType || favorite.ID != id {
			remaining = append(remaining, favorite)
		}
	}
	service.favorites = remaining
	return nil
}

func TestFavoritePageRendersLinkedFavorites(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewFavoritePageHandler(renderer, &stubFavoriteHandlerService{
		favorites: []models.Favorite{
			{Type: models.FavoriteTypeRace, ID: 2, Name: "Orc"},
			{Type: models.FavoriteTypeClass, ID: 8, Name: "Mage"},
			{Type: models.FavoriteTypePet, ID: 39, Name: "Chat"},
		},
	}, stubFavoriteMediaService{
		classMedia: models.Media{
			ID: 8,
			Assets: []models.MediaAsset{
				{Key: "icon", Value: "https://example.com/mage.png"},
			},
		},
		petMedia: models.Media{
			ID: 39,
			Assets: []models.MediaAsset{
				{Key: "portrait", Value: "https://example.com/cat.png"},
			},
		},
	})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/favorites", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"Orc",
		"Mage",
		"Chat",
		`href="/races/detail/2"`,
		`href="/classes/detail/8"`,
		`href="/pets/detail/39"`,
		`src="https://example.com/mage.png"`,
		`src="https://example.com/cat.png"`,
		`action="/favorites/remove"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
}

func TestFavoriteMutationAddsAndRemovesThenRedirectsLocally(t *testing.T) {
	service := &stubFavoriteHandlerService{}
	form := url.Values{
		"type":      {models.FavoriteTypeClass},
		"id":        {"8"},
		"return_to": {"/classes?q=arcane&per_page=10"},
	}
	addRequest := httptest.NewRequest(http.MethodPost, "/favorites/add", strings.NewReader(form.Encode()))
	addRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addResponse := httptest.NewRecorder()
	NewAddFavoriteHandler(service).ServeHTTP(addResponse, addRequest)

	if addResponse.Code != http.StatusSeeOther {
		t.Fatalf("add status = %d, want %d; body: %s", addResponse.Code, http.StatusSeeOther, addResponse.Body.String())
	}
	if got := addResponse.Header().Get("Location"); got != "/classes?q=arcane&per_page=10" {
		t.Errorf("add redirect = %q, want query-preserving local URL", got)
	}
	if len(service.added) != 1 || service.added[0].Type != models.FavoriteTypeClass || service.added[0].ID != 8 {
		t.Fatalf("added favorites = %+v, want class/8", service.added)
	}

	form.Set("return_to", "/favorites")
	removeRequest := httptest.NewRequest(http.MethodPost, "/favorites/remove", strings.NewReader(form.Encode()))
	removeRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	removeResponse := httptest.NewRecorder()
	NewRemoveFavoriteHandler(service).ServeHTTP(removeResponse, removeRequest)

	if removeResponse.Code != http.StatusSeeOther || removeResponse.Header().Get("Location") != "/favorites" {
		t.Fatalf("remove response = (%d, %q), want redirect to favorites", removeResponse.Code, removeResponse.Header().Get("Location"))
	}
	if len(service.removed) != 1 || service.removed[0].Type != models.FavoriteTypeClass || service.removed[0].ID != 8 {
		t.Fatalf("removed favorites = %+v, want class/8", service.removed)
	}
}

func TestFavoriteMutationValidatesInputAndRejectsExternalRedirect(t *testing.T) {
	service := &stubFavoriteHandlerService{}
	handler := NewAddFavoriteHandler(service)

	for _, body := range []string{
		"type=unknown&id=5",
		"type=pet&id=not-an-id",
		"type=pet&id=0",
	} {
		request := httptest.NewRequest(http.MethodPost, "/favorites/add", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("body %q status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}

	for _, returnTo := range []string{"https://example.com/", "//example.com", "/\\example.com"} {
		form := url.Values{
			"type":      {models.FavoriteTypePet},
			"id":        {"39"},
			"return_to": {returnTo},
		}
		request := httptest.NewRequest(http.MethodPost, "/favorites/add", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/favorites" {
			t.Errorf("return URL %q response = (%d, %q), want local favorites redirect", returnTo, response.Code, response.Header().Get("Location"))
		}
	}
}

func TestFavoriteMutationReportsMissingResource(t *testing.T) {
	service := &stubFavoriteHandlerService{addErr: services.ErrResourceNotFound}
	request := httptest.NewRequest(http.MethodPost, "/favorites/add", strings.NewReader("type=race&id=999"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	NewAddFavoriteHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}

func TestFavoriteMutationReportsStorageErrors(t *testing.T) {
	service := &stubFavoriteHandlerService{removeErr: errors.New("storage unavailable")}
	request := httptest.NewRequest(http.MethodPost, "/favorites/remove", strings.NewReader("type=pet&id=39"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	NewRemoveFavoriteHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}

func TestCatalogCardsShowSavedFavoriteStateForEachResourceType(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	service := &stubFavoriteHandlerService{
		contains: map[string]bool{
			favoriteHandlerKey(models.FavoriteTypeRace, 2):  true,
			favoriteHandlerKey(models.FavoriteTypeClass, 8): true,
			favoriteHandlerKey(models.FavoriteTypePet, 39):  true,
		},
	}

	tests := []struct {
		name    string
		handler http.Handler
		kind    string
	}{
		{
			name: "race",
			handler: NewRaceCatalogHandler(renderer, &stubRaceCatalog{
				races: []models.Race{{ID: 2, Name: "Orc"}},
			}, service),
			kind: models.FavoriteTypeRace,
		},
		{
			name: "class",
			handler: NewClassCatalogHandler(renderer, &stubClassCatalog{
				classes: []models.Class{{ID: 8, Name: "Mage"}},
			}, service),
			kind: models.FavoriteTypeClass,
		},
		{
			name: "pet",
			handler: NewPetCatalogHandler(renderer, &stubPetCatalog{
				pets: []models.ResourceReference{{ID: 39, Name: "Chat"}},
			}, service),
			kind: models.FavoriteTypePet,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			test.handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/catalog", nil))

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
			}
			for _, expected := range []string{
				`action="/favorites/remove"`,
				`name="type" value="` + test.kind + `"`,
				`aria-pressed="true"`,
			} {
				if !strings.Contains(response.Body.String(), expected) {
					t.Errorf("response does not contain %q", expected)
				}
			}
		})
	}
}

func TestFavoriteFlowFromCatalogCardThroughFavoritePage(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	favoriteService := &stubFavoriteHandlerService{
		names: map[string]string{
			favoriteHandlerKey(models.FavoriteTypeRace, 2): "Orc",
		},
	}
	router := routes.NewRouter(routes.Handlers{
		Races: NewRaceCatalogHandler(renderer, &stubRaceCatalog{
			races: []models.Race{{ID: 2, Name: "Orc"}},
		}, favoriteService),
		Favorites:      NewFavoritePageHandler(renderer, favoriteService),
		AddFavorite:    NewAddFavoriteHandler(favoriteService),
		RemoveFavorite: NewRemoveFavoriteHandler(favoriteService),
	})

	catalogResponse := httptest.NewRecorder()
	router.ServeHTTP(catalogResponse, httptest.NewRequest(http.MethodGet, "/races", nil))
	if catalogResponse.Code != http.StatusOK {
		t.Fatalf("catalog status = %d, want %d", catalogResponse.Code, http.StatusOK)
	}
	for _, expected := range []string{
		`action="/favorites/add"`,
		`name="type" value="race"`,
		`name="id" value="2"`,
		`name="return_to" value="/races"`,
	} {
		if !strings.Contains(catalogResponse.Body.String(), expected) {
			t.Fatalf("catalog response does not contain %q", expected)
		}
	}

	addForm := url.Values{
		"type":      {models.FavoriteTypeRace},
		"id":        {"2"},
		"return_to": {"/races"},
	}
	addRequest := httptest.NewRequest(http.MethodPost, "/favorites/add", strings.NewReader(addForm.Encode()))
	addRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addResponse := httptest.NewRecorder()
	router.ServeHTTP(addResponse, addRequest)
	if addResponse.Code != http.StatusSeeOther || addResponse.Header().Get("Location") != "/races" {
		t.Fatalf("add response = (%d, %q), want redirect to /races", addResponse.Code, addResponse.Header().Get("Location"))
	}

	savedCatalogResponse := httptest.NewRecorder()
	router.ServeHTTP(savedCatalogResponse, httptest.NewRequest(http.MethodGet, "/races", nil))
	if !strings.Contains(savedCatalogResponse.Body.String(), `action="/favorites/remove"`) ||
		!strings.Contains(savedCatalogResponse.Body.String(), `aria-pressed="true"`) {
		t.Fatal("catalog card did not show the saved favorite state")
	}

	favoritesResponse := httptest.NewRecorder()
	router.ServeHTTP(favoritesResponse, httptest.NewRequest(http.MethodGet, "/favorites", nil))
	if favoritesResponse.Code != http.StatusOK ||
		!strings.Contains(favoritesResponse.Body.String(), "Orc") ||
		!strings.Contains(favoritesResponse.Body.String(), `href="/races/detail/2"`) {
		t.Fatalf("favorites page did not show the added race: status=%d body=%s", favoritesResponse.Code, favoritesResponse.Body.String())
	}

	removeForm := url.Values{
		"type":      {models.FavoriteTypeRace},
		"id":        {"2"},
		"return_to": {"/favorites"},
	}
	removeRequest := httptest.NewRequest(http.MethodPost, "/favorites/remove", strings.NewReader(removeForm.Encode()))
	removeRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	removeResponse := httptest.NewRecorder()
	router.ServeHTTP(removeResponse, removeRequest)
	if removeResponse.Code != http.StatusSeeOther || removeResponse.Header().Get("Location") != "/favorites" {
		t.Fatalf("remove response = (%d, %q), want redirect to /favorites", removeResponse.Code, removeResponse.Header().Get("Location"))
	}

	emptyFavoritesResponse := httptest.NewRecorder()
	router.ServeHTTP(emptyFavoritesResponse, httptest.NewRequest(http.MethodGet, "/favorites", nil))
	if emptyFavoritesResponse.Code != http.StatusOK ||
		!strings.Contains(emptyFavoritesResponse.Body.String(), "Aucun favori pour le moment") {
		t.Fatalf("favorites page did not become empty after removal: status=%d body=%s", emptyFavoritesResponse.Code, emptyFavoritesResponse.Body.String())
	}
}
