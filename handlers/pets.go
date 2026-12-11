package handlers

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"DataDex/models"
	"DataDex/services"
)

type petCatalogService interface {
	GetPets() ([]models.ResourceReference, error)
	GetPet(id int) (models.Pet, error)
	GetPetCatalogDetails() ([]models.Pet, error)
	GetPetMedia(id int) (models.Media, error)
}

type petCatalogPageData struct {
	Title       string
	Active      string
	Query       string
	Family      string
	Source      string
	Capturable  string
	Tradable    string
	BattlePet   string
	Faction     string
	Description string
	ResultCount int
	Pets        []models.ResourceReference
	PageSizes   []pageSizeOption
	TotalPages  int
	PreviousURL string
	NextURL     string
	Pages       []paginationPageLink
	FavoriteIDs map[int]bool
	ReturnURL   string
	PetImages   map[int]string
	PetDetails  map[int]models.Pet
}

type petCatalogHandler struct {
	renderer  *Renderer
	catalog   petCatalogService
	favorites favoriteStatusService
}

type petDetailHandler struct {
	renderer  *Renderer
	catalog   petCatalogService
	favorites favoriteStatusService
}

func NewPetCatalogHandler(
	renderer *Renderer,
	catalog petCatalogService,
	favorites ...favoriteStatusService,
) http.Handler {
	var favoriteService favoriteStatusService
	if len(favorites) > 0 {
		favoriteService = favorites[0]
	}
	return &petCatalogHandler{renderer: renderer, catalog: catalog, favorites: favoriteService}
}

func NewPetDetailHandler(
	renderer *Renderer,
	catalog petCatalogService,
	favorites ...favoriteStatusService,
) http.Handler {
	var favoriteService favoriteStatusService
	if len(favorites) > 0 {
		favoriteService = favorites[0]
	}
	return &petDetailHandler{renderer: renderer, catalog: catalog, favorites: favoriteService}
}

func (handler *petCatalogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue des familiers est indisponible", http.StatusInternalServerError)
		return
	}

	pets, err := handler.catalog.GetPets()
	if err != nil {
		log.Printf("load Battle.net pet catalog: %v", err)
		http.Error(w, "Impossible de récupérer les familiers depuis Battle.net", http.StatusBadGateway)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	filters := petCatalogFilters{
		Query:      query,
		Family:     strings.TrimSpace(r.URL.Query().Get("family")),
		Source:     strings.TrimSpace(r.URL.Query().Get("source")),
		Capturable: strings.TrimSpace(r.URL.Query().Get("capturable")),
		Tradable:   strings.TrimSpace(r.URL.Query().Get("tradable")),
		BattlePet:  strings.TrimSpace(r.URL.Query().Get("battle_pet")),
		Faction:    strings.TrimSpace(r.URL.Query().Get("faction")),
	}
	if !validTriStateFilter(filters.Capturable) ||
		!validTriStateFilter(filters.Tradable) ||
		!validTriStateFilter(filters.BattlePet) ||
		!validPetFactionFilter(filters.Faction) {
		http.Error(w, "Un filtre de familier est invalide", http.StatusBadRequest)
		return
	}

	results := searchPets(pets, query)
	petDetails := make(map[int]models.Pet)
	if filters.needsDetails() {
		details, detailsErr := handler.catalog.GetPetCatalogDetails()
		if detailsErr != nil {
			log.Printf("load Battle.net pet details for catalog filters: %v", detailsErr)
			http.Error(w, "Impossible de charger les détails nécessaires aux filtres des familiers", http.StatusBadGateway)
			return
		}
		filteredDetails := filterPetDetails(details, filters)
		results = make([]models.ResourceReference, 0, len(filteredDetails))
		for _, pet := range filteredDetails {
			results = append(results, models.ResourceReference{ID: pet.ID, Name: pet.Name})
			petDetails[pet.ID] = pet
		}
	}
	pageSize := models.ValiderParPage(r.URL.Query().Get("per_page"))
	totalPages := models.CalculerNombrePages(len(results), pageSize)
	currentPage := models.ValiderPage(r.URL.Query().Get("page"), totalPages)
	paginationFilters := url.Values{}
	for key, value := range map[string]string{
		"q":          filters.Query,
		"family":     filters.Family,
		"source":     filters.Source,
		"capturable": filters.Capturable,
		"tradable":   filters.Tradable,
		"battle_pet": filters.BattlePet,
		"faction":    filters.Faction,
	} {
		if value != "" {
			paginationFilters.Set(key, value)
		}
	}
	pages, previousURL, nextURL := catalogPaginationLinks(
		"/pets",
		paginationFilters,
		currentPage,
		totalPages,
		pageSize,
	)
	pagePets := models.DecouperPage(results, currentPage, pageSize)
	petIDs := make([]int, 0, len(pagePets))
	for _, pet := range pagePets {
		petIDs = append(petIDs, pet.ID)
	}
	favoriteIDs, err := favoriteStatusByIDs(
		handler.favorites,
		models.FavoriteTypePet,
		petIDs,
	)
	if err != nil {
		favoriteStatusError(w, err)
		return
	}
	petImages := make(map[int]string, len(pagePets))
	for _, pet := range pagePets {
		details, hasDetails := petDetails[pet.ID]
		if !hasDetails {
			var detailsErr error
			details, detailsErr = handler.catalog.GetPet(pet.ID)
			if detailsErr != nil {
				log.Printf("load Battle.net pet details %d for catalog card: %v", pet.ID, detailsErr)
			} else {
				petDetails[pet.ID] = details
			}
		}
		if models.IsValidMediaURL(details.Icon) {
			petImages[pet.ID] = details.Icon
		}

		if petImages[pet.ID] != "" {
			continue
		}
		media, mediaErr := handler.catalog.GetPetMedia(pet.ID)
		if mediaErr != nil {
			log.Printf("load Battle.net pet media %d: %v", pet.ID, mediaErr)
			continue
		}
		if imageURL := media.ImageURL(); imageURL != "" {
			petImages[pet.ID] = imageURL
		}
	}
	data := petCatalogPageData{
		Title:       "Familiers",
		Active:      "pets",
		Query:       query,
		Family:      filters.Family,
		Source:      filters.Source,
		Capturable:  filters.Capturable,
		Tradable:    filters.Tradable,
		BattlePet:   filters.BattlePet,
		Faction:     filters.Faction,
		Description: "Recherche les familiers et filtre-les par famille, source d’obtention, statut et faction. Le premier filtre détaillé peut prendre plus de temps ; ses données sont ensuite mises en cache.",
		ResultCount: len(results),
		Pets:        pagePets,
		PageSizes:   selectedPageSizes(pageSize),
		TotalPages:  totalPages,
		PreviousURL: previousURL,
		NextURL:     nextURL,
		Pages:       pages,
		FavoriteIDs: favoriteIDs,
		ReturnURL:   r.URL.RequestURI(),
		PetImages:   petImages,
		PetDetails:  petDetails,
	}
	if err := handler.renderer.Render(w, "pets.html", data); err != nil {
		log.Printf("render Battle.net pet catalog: %v", err)
		http.Error(w, "Impossible d’afficher les familiers", http.StatusInternalServerError)
	}
}

type petCatalogFilters struct {
	Query      string
	Family     string
	Source     string
	Capturable string
	Tradable   string
	BattlePet  string
	Faction    string
}

func (filters petCatalogFilters) needsDetails() bool {
	return filters.Family != "" ||
		filters.Source != "" ||
		filters.Capturable != "" ||
		filters.Tradable != "" ||
		filters.BattlePet != "" ||
		filters.Faction != ""
}

func validTriStateFilter(value string) bool {
	return value == "" || value == "yes" || value == "no"
}

func validPetFactionFilter(value string) bool {
	return value == "" || value == "alliance" || value == "horde" || value == "neutral"
}

func matchesTriState(value string, actual bool) bool {
	switch value {
	case "yes":
		return actual
	case "no":
		return !actual
	default:
		return true
	}
}

func filterPetDetails(pets []models.Pet, filters petCatalogFilters) []models.Pet {
	query := services.NormalizeSearch(filters.Query)
	family := services.NormalizeSearch(filters.Family)
	source := services.NormalizeSearch(filters.Source)

	results := make([]models.Pet, 0, len(pets))
	for _, pet := range pets {
		if query != "" && !strings.Contains(services.NormalizeSearch(pet.Name), query) {
			continue
		}
		if family != "" &&
			!strings.Contains(services.NormalizeSearch(pet.BattlePetType.Name), family) &&
			!strings.Contains(services.NormalizeSearch(pet.BattlePetType.Type), family) {
			continue
		}
		if source != "" &&
			!strings.Contains(services.NormalizeSearch(pet.Source.Name), source) &&
			!strings.Contains(services.NormalizeSearch(pet.Source.Type), source) {
			continue
		}
		if !matchesTriState(filters.Capturable, pet.IsCapturable) ||
			!matchesTriState(filters.Tradable, pet.IsTradable) ||
			!matchesTriState(filters.BattlePet, pet.IsBattlePet) {
			continue
		}
		switch filters.Faction {
		case "alliance":
			if !pet.IsAllianceOnly {
				continue
			}
		case "horde":
			if !pet.IsHordeOnly {
				continue
			}
		case "neutral":
			if pet.IsAllianceOnly || pet.IsHordeOnly {
				continue
			}
		}
		results = append(results, pet)
	}

	return results
}

func searchPets(pets []models.ResourceReference, query string) []models.ResourceReference {
	query = services.NormalizeSearch(query)
	if query == "" {
		return append([]models.ResourceReference(nil), pets...)
	}

	results := make([]models.ResourceReference, 0, len(pets))
	for _, pet := range pets {
		if strings.Contains(services.NormalizeSearch(pet.Name), query) {
			results = append(results, pet)
		}
	}
	return results
}

func (handler *petDetailHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue des familiers est indisponible", http.StatusInternalServerError)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		handler.renderError(w, http.StatusNotFound, "Familier introuvable", "L’identifiant de ce familier est invalide.")
		return
	}

	pet, err := handler.catalog.GetPet(id)
	if errors.Is(err, services.ErrResourceNotFound) {
		handler.renderError(w, http.StatusNotFound, "Familier introuvable", "Ce familier n’existe pas dans le catalogue Battle.net.")
		return
	}
	if err != nil {
		log.Printf("load Battle.net pet %d: %v", id, err)
		handler.renderError(w, http.StatusBadGateway, "Catalogue indisponible", "Impossible de récupérer les données de Battle.net.")
		return
	}
	isFavorite, err := favoriteStatusByIDs(
		handler.favorites,
		models.FavoriteTypePet,
		[]int{pet.ID},
	)
	if err != nil {
		favoriteStatusError(w, err)
		return
	}

	imageURL := ""
	mediaUnavailable := false
	if models.IsValidMediaURL(pet.Icon) {
		imageURL = pet.Icon
	} else {
		mediaID := pet.ID
		if pet.Media != nil {
			mediaID = pet.Media.ID
		}
		media, mediaErr := handler.catalog.GetPetMedia(mediaID)
		if mediaErr != nil {
			log.Printf("load Battle.net pet media %d: %v", mediaID, mediaErr)
			mediaUnavailable = true
		} else {
			imageURL = media.ImageURL()
			mediaUnavailable = imageURL == ""
		}
	}

	data := detailPageData{
		Title:               pet.Name,
		Type:                "Familier",
		Active:              "pets",
		Pet:                 &pet,
		PetImageURL:         imageURL,
		PetMediaUnavailable: mediaUnavailable,
		IsFavorite:          isFavorite[pet.ID],
		FavoriteType:        models.FavoriteTypePet,
		FavoriteID:          pet.ID,
		ReturnURL:           r.URL.RequestURI(),
	}
	if err := handler.renderer.Render(w, "detail.html", data); err != nil {
		log.Printf("render Battle.net pet detail %d: %v", id, err)
		http.Error(w, "Impossible d’afficher le familier", http.StatusInternalServerError)
	}
}

func (handler *petDetailHandler) renderError(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := handler.renderer.Render(w, "error.html", map[string]string{
		"Title":   title,
		"Code":    strconv.Itoa(status),
		"Message": message,
	}); err != nil {
		log.Printf("render pet detail error page: %v", err)
	}
}
