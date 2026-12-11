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

type stubPetCatalog struct {
	pets            []models.ResourceReference
	pet             models.Pet
	petByID         map[int]models.Pet
	petDetails      []models.Pet
	media           models.Media
	petsErr         error
	petErr          error
	petDetailsErr   error
	mediaErr        error
	petCalls        int
	petDetailsCalls int
	mediaCalls      int
}

func (catalog *stubPetCatalog) GetPets() ([]models.ResourceReference, error) {
	return catalog.pets, catalog.petsErr
}

func (catalog *stubPetCatalog) GetPet(id int) (models.Pet, error) {
	catalog.petCalls++
	if catalog.petErr != nil {
		return models.Pet{}, catalog.petErr
	}
	if pet, ok := catalog.petByID[id]; ok {
		return pet, nil
	}
	if catalog.pet.ID != id {
		return models.Pet{}, services.ErrResourceNotFound
	}
	return catalog.pet, nil
}

func (catalog *stubPetCatalog) GetPetCatalogDetails() ([]models.Pet, error) {
	catalog.petDetailsCalls++
	if catalog.petDetailsErr != nil {
		return nil, catalog.petDetailsErr
	}
	return append([]models.Pet(nil), catalog.petDetails...), nil
}

func (catalog *stubPetCatalog) GetPetMedia(id int) (models.Media, error) {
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

func TestPetCatalogDisplaysAvailableMediaImage(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	catalog := &stubPetCatalog{
		pets: []models.ResourceReference{{ID: 39, Name: "Chat tigré"}},
		pet: models.Pet{
			ID:   39,
			Name: "Chat tigré",
			BattlePetType: models.PetType{
				Name: "Bête",
			},
			Source: models.PetSource{
				Name: "Quête",
			},
			IsCapturable: true,
			IsTradable:   true,
		},
		media: models.Media{
			ID: 39,
			Assets: []models.MediaAsset{
				{Key: "portrait", Value: "https://example.com/cat.png"},
			},
		},
	}
	response := httptest.NewRecorder()
	NewPetCatalogHandler(renderer, catalog).ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/pets", nil),
	)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `src="https://example.com/cat.png"`) {
		t.Fatal("pet catalog did not render the available media URL")
	}
	for _, expected := range []string{"Bête", "Obtention : Quête", "Capturable", "Échangeable"} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("pet catalog response does not contain %q", expected)
		}
	}
	if catalog.mediaCalls != 1 {
		t.Errorf("GetPetMedia() calls = %d, want 1", catalog.mediaCalls)
	}
	if catalog.petCalls != 1 {
		t.Errorf("GetPet() calls = %d, want 1", catalog.petCalls)
	}
}

func TestPetCatalogHandlerSearchesAndPaginates(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	pets := make([]models.ResourceReference, 0, 12)
	for id := 1; id <= 11; id++ {
		pets = append(pets, models.ResourceReference{
			ID:   id,
			Name: "Chat " + strconv.Itoa(id),
		})
	}
	pets = append(pets, models.ResourceReference{ID: 12, Name: "Chien"})
	details := make(map[int]models.Pet, len(pets))
	for _, pet := range pets {
		details[pet.ID] = models.Pet{
			ID:   pet.ID,
			Name: pet.Name,
			BattlePetType: models.PetType{
				Name: "Bête",
			},
		}
	}
	handler := NewPetCatalogHandler(renderer, &stubPetCatalog{pets: pets, petByID: details})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/pets?q=chat&per_page=10",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, "11 familier(s)") ||
		!strings.Contains(body, "Chat 1") ||
		!strings.Contains(body, `rel="next"`) ||
		!strings.Contains(body, "per_page=10") ||
		!strings.Contains(body, "q=chat") {
		t.Errorf("response is missing search or pagination data: %s", body)
	}
	if strings.Contains(body, "Chien") || strings.Contains(body, "Chat 11</h2>") {
		t.Error("response contains an out-of-page pet")
	}
}

func TestPetCatalogHandlerFiltersByFamilySourceAndStatuses(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	pets := []models.ResourceReference{
		{ID: 39, Name: "Chat tigré"},
		{ID: 40, Name: "Chat sauvage"},
		{ID: 41, Name: "Dragonnet"},
	}
	details := []models.Pet{
		{
			ID:   39,
			Name: "Chat tigré",
			BattlePetType: models.PetType{
				Name: "Bête",
				Type: "BEAST",
			},
			Source:       models.PetSource{Name: "Quête", Type: "QUEST"},
			IsCapturable: true,
			IsTradable:   true,
			IsBattlePet:  true,
		},
		{
			ID:   40,
			Name: "Chat sauvage",
			BattlePetType: models.PetType{
				Name: "Bête",
				Type: "BEAST",
			},
			Source:       models.PetSource{Name: "Vendeur", Type: "VENDOR"},
			IsCapturable: false,
			IsTradable:   true,
			IsBattlePet:  true,
		},
		{
			ID:            41,
			Name:          "Dragonnet",
			BattlePetType: models.PetType{Name: "Dragon", Type: "DRAGONKIN"},
			Source:        models.PetSource{Name: "Quête", Type: "QUEST"},
			IsCapturable:  true,
			IsTradable:    false,
			IsBattlePet:   true,
			IsHordeOnly:   true,
		},
	}
	catalog := &stubPetCatalog{pets: pets, petDetails: details}
	handler := NewPetCatalogHandler(renderer, catalog)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/pets?family=b%C3%AAte&source=quest&capturable=yes&tradable=yes&battle_pet=yes&faction=neutral",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"1 familier(s)",
		"Chat tigré",
		`value="bête"`,
		`value="quest"`,
		`value="yes" selected`,
		`value="neutral" selected`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	for _, unexpected := range []string{"Chat sauvage", "Dragonnet"} {
		if strings.Contains(body, unexpected) {
			t.Errorf("response contains filtered-out pet %q", unexpected)
		}
	}
	if catalog.petDetailsCalls != 1 || catalog.petCalls != 0 {
		t.Errorf("GetPetCatalogDetails() calls = %d, GetPet() calls = %d, want 1 and 0", catalog.petDetailsCalls, catalog.petCalls)
	}
}

func TestPetCatalogLoadsAllDetailsOnlyForAdvancedFiltersAndPreservesThemInPagination(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	pets := make([]models.ResourceReference, 0, 11)
	details := make([]models.Pet, 0, 11)
	for id := 1; id <= 11; id++ {
		name := "Pet " + strconv.Itoa(id)
		pets = append(pets, models.ResourceReference{ID: id, Name: name})
		details = append(details, models.Pet{
			ID:   id,
			Name: name,
			BattlePetType: models.PetType{
				Name: "Bête",
			},
			IsCapturable: true,
		})
	}
	catalog := &stubPetCatalog{pets: pets, petDetails: details}
	handler := NewPetCatalogHandler(renderer, catalog)

	plainResponse := httptest.NewRecorder()
	handler.ServeHTTP(plainResponse, httptest.NewRequest(http.MethodGet, "/pets", nil))
	if plainResponse.Code != http.StatusOK {
		t.Fatalf("plain catalog status = %d, want %d", plainResponse.Code, http.StatusOK)
	}
	if catalog.petDetailsCalls != 0 {
		t.Fatalf("GetPetCatalogDetails() calls = %d, want 0 without advanced filters", catalog.petDetailsCalls)
	}

	filteredResponse := httptest.NewRecorder()
	handler.ServeHTTP(filteredResponse, httptest.NewRequest(http.MethodGet, "/pets?family=Bête&capturable=yes&per_page=10", nil))
	if filteredResponse.Code != http.StatusOK {
		t.Fatalf("filtered catalog status = %d, want %d; body: %s", filteredResponse.Code, http.StatusOK, filteredResponse.Body.String())
	}
	if catalog.petDetailsCalls != 1 {
		t.Fatalf("GetPetCatalogDetails() calls = %d, want 1 with advanced filters", catalog.petDetailsCalls)
	}
	for _, expected := range []string{
		`href="/pets?capturable=yes&amp;family=B%C3%AAte&amp;page=2&amp;per_page=10"`,
	} {
		if !strings.Contains(filteredResponse.Body.String(), expected) {
			t.Errorf("response does not preserve filters in pagination: missing %q", expected)
		}
	}
}

func TestPetCatalogRejectsInvalidStatusFilters(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewPetCatalogHandler(renderer, &stubPetCatalog{})

	for _, target := range []string{
		"/pets?capturable=maybe",
		"/pets?tradable=maybe",
		"/pets?battle_pet=maybe",
		"/pets?faction=both",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET %s status = %d, want %d", target, response.Code, http.StatusBadRequest)
		}
	}
}

func TestPetCatalogReportsDetailedCatalogFailureForAdvancedFilters(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	handler := NewPetCatalogHandler(renderer, &stubPetCatalog{
		pets:          []models.ResourceReference{{ID: 39, Name: "Chat"}},
		petDetailsErr: errors.New("Battle.net unavailable"),
	})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/pets?family=Bête", nil))

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusBadGateway, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "Impossible de charger les détails nécessaires aux filtres") {
		t.Fatalf("body = %q, want explicit detail catalog error", response.Body.String())
	}
}

func TestPetDetailHandlerDisplaysBattleNetPetData(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	catalog := &stubPetCatalog{
		pet: models.Pet{
			ID:          39,
			Name:        "Chat tigré",
			Description: "Une mascotte de test.",
			BattlePetType: models.PetType{
				ID:   8,
				Type: "BEAST",
				Name: "Bête",
			},
			Source: models.PetSource{
				Type: "VENDOR",
				Name: "Vendeur",
			},
			Abilities: []models.PetAbility{
				{
					Ability:       models.ResourceReference{ID: 110, Name: "Morsure"},
					Slot:          1,
					RequiredLevel: 2,
				},
			},
			IsCapturable:            true,
			IsTradable:              true,
			IsBattlePet:             true,
			IsAllianceOnly:          true,
			IsRandomCreatureDisplay: true,
			Icon:                    "inv_pet_cat",
			Creature:                &models.ResourceReference{ID: 7385, Name: "Chat"},
			Media:                   &models.MediaReference{ID: 39},
		},
		media: models.Media{
			ID: 39,
			Assets: []models.MediaAsset{
				{Key: "icon", Value: "https://example.com/pet.png"},
			},
		},
	}
	handler := NewPetDetailHandler(renderer, catalog)

	request := httptest.NewRequest(http.MethodGet, "/pets/detail/39", nil)
	request.SetPathValue("id", "39")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		"<h1>Chat tigré</h1>",
		"Une mascotte de test.",
		"Bête",
		"Vendeur",
		"Capturable",
		"Alliance uniquement",
		"Affichage aléatoire",
		"inv_pet_cat",
		"Chat · #7385",
		"Morsure",
		"Emplacement 1 · Niveau requis 2",
		`src="https://example.com/pet.png"`,
		`name="type" value="pet"`,
		`name="id" value="39"`,
		`href="/pets"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response does not contain %q", expected)
		}
	}
	if catalog.petCalls != 1 || catalog.mediaCalls != 1 {
		t.Errorf("GetPet() calls = %d, GetPetMedia() calls = %d, want 1 each", catalog.petCalls, catalog.mediaCalls)
	}
}

func TestPetDetailHandlerHandlesMissingPetAndMediaFailure(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	notFound := NewPetDetailHandler(renderer, &stubPetCatalog{})
	request := httptest.NewRequest(http.MethodGet, "/pets/detail/999", nil)
	request.SetPathValue("id", "999")
	response := httptest.NewRecorder()
	notFound.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing pet status = %d, want %d", response.Code, http.StatusNotFound)
	}

	catalog := &stubPetCatalog{
		pet: models.Pet{
			ID:    39,
			Name:  "Chat",
			Media: &models.MediaReference{ID: 39},
		},
		mediaErr: errors.New("media unavailable"),
	}
	handler := NewPetDetailHandler(renderer, catalog)
	request = httptest.NewRequest(http.MethodGet, "/pets/detail/39", nil)
	request.SetPathValue("id", "39")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("media failure status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "illustration de ce familier est temporairement indisponible") {
		t.Fatal("response does not explain that the image is unavailable")
	}
	if strings.Contains(response.Body.String(), "resource-detail-pet-image") {
		t.Fatal("response contains an image URL after media lookup failed")
	}
}
