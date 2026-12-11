package handlers

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"DataDex/models"
	"DataDex/services"
)

type raceOption struct {
	Value    string
	Selected bool
}

type pageSizeOption struct {
	Value    int
	Selected bool
}

type paginationPageLink struct {
	Number  int
	URL     string
	Current bool
}

type raceCatalogPageData struct {
	Title       string
	Active      string
	Action      string
	Heading     string
	Description string
	Query       string
	Faction     string
	Class       string
	Allied      string
	Selectable  string
	Factions    []raceOption
	Classes     []raceOption
	PageSizes   []pageSizeOption
	ResultCount int
	CurrentPage int
	TotalPages  int
	PreviousURL string
	NextURL     string
	Pages       []paginationPageLink
	Races       []services.Race
	FavoriteIDs map[int]bool
	ReturnURL   string
}

type catalogSearchPageData struct {
	Title       string
	Active      string
	Query       string
	Description string
	ResultCount int
	Entries     []services.SearchEntry
	TotalPages  int
	PreviousURL string
	NextURL     string
	Pages       []paginationPageLink
}

type raceCatalogHandler struct {
	renderer  *Renderer
	catalog   raceCatalogService
	favorites favoriteStatusService
	page      string
	title     string
	active    string
	action    string
	heading   string
}

type raceCatalogService interface {
	GetRaces() ([]models.Race, error)
}

type catalogSearchService interface {
	GetRaces() ([]models.Race, error)
	GetClasses() ([]models.Class, error)
	GetPets() ([]models.ResourceReference, error)
	GetClassMedia(id int) (models.Media, error)
	GetPetMedia(id int) (models.Media, error)
}

type catalogSearchHandler struct {
	renderer *Renderer
	catalog  catalogSearchService
}

func NewRaceCatalogHandler(
	renderer *Renderer,
	catalog raceCatalogService,
	favorites ...favoriteStatusService,
) http.Handler {
	var favoriteService favoriteStatusService
	if len(favorites) > 0 {
		favoriteService = favorites[0]
	}
	return &raceCatalogHandler{
		renderer:  renderer,
		catalog:   catalog,
		favorites: favoriteService,
		page:      "races.html",
		title:     "Races",
		active:    "races",
		action:    "/races",
		heading:   "Catalogue des races",
	}
}

func NewSearchHandler(renderer *Renderer, catalog catalogSearchService) http.Handler {
	return &catalogSearchHandler{renderer: renderer, catalog: catalog}
}

func (handler *catalogSearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue de recherche est indisponible", http.StatusInternalServerError)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	var entries []services.SearchEntry
	if query != "" {
		races, err := handler.catalog.GetRaces()
		if err != nil {
			log.Printf("load Battle.net races for search: %v", err)
			http.Error(w, "Impossible de rechercher dans le catalogue Battle.net", http.StatusBadGateway)
			return
		}
		classes, err := handler.catalog.GetClasses()
		if err != nil {
			log.Printf("load Battle.net classes for search: %v", err)
			http.Error(w, "Impossible de rechercher dans le catalogue Battle.net", http.StatusBadGateway)
			return
		}
		pets, err := handler.catalog.GetPets()
		if err != nil {
			log.Printf("load Battle.net pets for search: %v", err)
			http.Error(w, "Impossible de rechercher dans le catalogue Battle.net", http.StatusBadGateway)
			return
		}

		entries = append(entries, raceSearchEntries(races)...)
		entries = append(entries, classSearchEntries(classes)...)
		entries = append(entries, petSearchEntries(pets)...)
		entries = services.SearchCatalog(entries, query)
	}

	description := "Recherche parmi les races, classes et familiers de Battle.net."
	if query == "" {
		description = "Saisis un nom ou un terme pour rechercher dans les races, classes et familiers."
	}
	pageSize := models.ValiderParPage(r.URL.Query().Get("per_page"))
	totalPages := models.CalculerNombrePages(len(entries), pageSize)
	currentPage := models.ValiderPage(r.URL.Query().Get("page"), totalPages)
	pages, previousURL, nextURL := catalogPaginationLinks(
		"/search",
		url.Values{"q": {query}},
		currentPage,
		totalPages,
		pageSize,
	)
	pageEntries := models.DecouperPage(entries, currentPage, pageSize)
	for index := range pageEntries {
		entry := &pageEntries[index]
		var media models.Media
		var mediaErr error
		switch entry.ResourceType {
		case models.FavoriteTypeClass:
			if entry.MediaID > 0 {
				media, mediaErr = handler.catalog.GetClassMedia(entry.MediaID)
			}
		case models.FavoriteTypePet:
			if entry.MediaID > 0 {
				media, mediaErr = handler.catalog.GetPetMedia(entry.MediaID)
			}
		}
		if mediaErr != nil {
			log.Printf("load Battle.net search image for %s/%d: %v", entry.ResourceType, entry.ResourceID, mediaErr)
			continue
		}
		entry.ImageURL = media.ImageURL()
	}
	data := catalogSearchPageData{
		Title:       "Recherche",
		Active:      "search",
		Query:       query,
		Description: description,
		ResultCount: len(entries),
		Entries:     pageEntries,
		TotalPages:  totalPages,
		PreviousURL: previousURL,
		NextURL:     nextURL,
		Pages:       pages,
	}
	if err := handler.renderer.Render(w, "search.html", data); err != nil {
		log.Printf("render catalog search page: %v", err)
		http.Error(w, "Impossible d’afficher la page", http.StatusInternalServerError)
	}
}

func classSearchEntries(classes []models.Class) []services.SearchEntry {
	entries := make([]services.SearchEntry, 0, len(classes))
	for _, class := range classes {
		details := []string{"Classe jouable"}
		if class.PowerType != nil && class.PowerType.Name != "" {
			details = append(details, "Ressource : "+class.PowerType.Name)
		}
		specializations := make([]string, 0, len(class.Specializations))
		for _, specialization := range class.Specializations {
			specializations = append(specializations, specialization.Name)
		}
		if len(specializations) > 0 {
			details = append(details, "Spécialisations : "+strings.Join(specializations, ", "))
		}
		entries = append(entries, services.SearchEntry{
			Name:         class.Name,
			Collection:   "Classes",
			Description:  strings.Join(details, " · "),
			URL:          fmt.Sprintf("/classes/detail/%d", class.ID),
			ResourceType: models.FavoriteTypeClass,
			ResourceID:   class.ID,
		})
		if class.Media != nil {
			entries[len(entries)-1].MediaID = class.Media.ID
		}
	}
	return entries
}

func petSearchEntries(pets []models.ResourceReference) []services.SearchEntry {
	entries := make([]services.SearchEntry, 0, len(pets))
	for _, pet := range pets {
		entries = append(entries, services.SearchEntry{
			Name:         pet.Name,
			Collection:   "Familiers",
			Description:  fmt.Sprintf("Familier (pet) Battle.net · ID %d", pet.ID),
			URL:          fmt.Sprintf("/pets/detail/%d", pet.ID),
			ResourceType: models.FavoriteTypePet,
			ResourceID:   pet.ID,
			MediaID:      pet.ID,
		})
	}
	return entries
}

func raceSearchEntries(races []models.Race) []services.SearchEntry {
	entries := make([]services.SearchEntry, 0, len(races))
	for _, race := range races {
		details := make([]string, 0, 4)
		if race.Faction.Name != "" {
			details = append(details, "Faction : "+race.Faction.Name)
		}

		playableClasses := make([]string, 0, len(race.PlayableClasses))
		for _, playableClass := range race.PlayableClasses {
			playableClasses = append(playableClasses, playableClass.Name)
		}
		if len(playableClasses) > 0 {
			details = append(details, "Classes : "+strings.Join(playableClasses, ", "))
		}
		if race.IsAlliedRace {
			details = append(details, "Race alliée")
		}
		if race.IsSelectable {
			details = append(details, "Sélectionnable")
		}

		entries = append(entries, services.SearchEntry{
			Name:         race.Name,
			Collection:   "Races",
			Description:  strings.Join(details, " · "),
			URL:          fmt.Sprintf("/races/detail/%d", race.ID),
			ResourceType: models.FavoriteTypeRace,
			ResourceID:   race.ID,
		})
	}
	return entries
}

func (handler *raceCatalogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue des races est indisponible", http.StatusInternalServerError)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	faction := strings.TrimSpace(r.URL.Query().Get("faction"))
	playableClass := strings.TrimSpace(r.URL.Query().Get("class"))
	allied := strings.TrimSpace(r.URL.Query().Get("allied"))
	selectable := strings.TrimSpace(r.URL.Query().Get("selectable"))
	if allied != "" && allied != "yes" && allied != "no" {
		http.Error(w, "Le filtre de race alliée est invalide", http.StatusBadRequest)
		return
	}
	if selectable != "" && selectable != "yes" && selectable != "no" {
		http.Error(w, "Le filtre de sélection de race est invalide", http.StatusBadRequest)
		return
	}

	battleNetRaces, err := handler.catalog.GetRaces()
	if err != nil {
		log.Printf("load Battle.net race catalog: %v", err)
		http.Error(w, "Impossible de récupérer les races depuis Battle.net", http.StatusBadGateway)
		return
	}

	races := convertBattleNetRaces(battleNetRaces)
	factions, classes := services.RaceFilterOptions(races)
	results := services.SearchAndFilterRaces(races, query, services.RaceFilters{
		Faction:       faction,
		PlayableClass: playableClass,
		Allied:        allied,
		Selectable:    selectable,
	})
	pageSize := models.ValiderParPage(r.URL.Query().Get("per_page"))
	totalPages := models.CalculerNombrePages(len(results), pageSize)
	currentPage := models.ValiderPage(r.URL.Query().Get("page"), totalPages)
	pageLinks, previousURL, nextURL := racePaginationLinks(
		handler.action,
		query,
		faction,
		playableClass,
		allied,
		selectable,
		currentPage,
		totalPages,
		pageSize,
	)
	pageRaces := models.DecouperPage(results, currentPage, pageSize)
	raceIDs := make([]int, 0, len(pageRaces))
	for _, race := range pageRaces {
		raceIDs = append(raceIDs, race.ID)
	}
	favoriteIDs, err := favoriteStatusByIDs(
		handler.favorites,
		models.FavoriteTypeRace,
		raceIDs,
	)
	if err != nil {
		favoriteStatusError(w, err)
		return
	}
	data := raceCatalogPageData{
		Title:       handler.title,
		Active:      handler.active,
		Action:      handler.action,
		Heading:     handler.heading,
		Description: "Catalogue des races récupéré depuis Battle.net.",
		Query:       query,
		Faction:     faction,
		Class:       playableClass,
		Allied:      allied,
		Selectable:  selectable,
		Factions:    selectedOptions(factions, faction),
		Classes:     selectedOptions(classes, playableClass),
		PageSizes:   selectedPageSizes(pageSize),
		ResultCount: len(results),
		CurrentPage: currentPage,
		TotalPages:  totalPages,
		PreviousURL: previousURL,
		NextURL:     nextURL,
		Pages:       pageLinks,
		Races:       pageRaces,
		FavoriteIDs: favoriteIDs,
		ReturnURL:   r.URL.RequestURI(),
	}
	if err := handler.renderer.Render(w, handler.page, data); err != nil {
		log.Printf("render race catalog page %q: %v", handler.page, err)
		http.Error(w, "Impossible d’afficher la page", http.StatusInternalServerError)
	}
}

func selectedPageSizes(selected int) []pageSizeOption {
	values := models.ValeursAutoriseesParPage()
	options := make([]pageSizeOption, 0, len(values))
	for _, value := range values {
		options = append(options, pageSizeOption{
			Value:    value,
			Selected: value == selected,
		})
	}
	return options
}

func racePaginationLinks(
	action, query, faction, playableClass, allied, selectable string,
	currentPage, totalPages, pageSize int,
) ([]paginationPageLink, string, string) {
	filters := url.Values{
		"q":       {query},
		"faction": {faction},
		"class":   {playableClass},
		"allied":  {allied},
	}
	if selectable != "" {
		filters.Set("selectable", selectable)
	}
	return catalogPaginationLinks(action, filters, currentPage, totalPages, pageSize)
}

func catalogPaginationLinks(
	action string,
	filters url.Values,
	currentPage, totalPages, pageSize int,
) ([]paginationPageLink, string, string) {
	if totalPages <= 1 {
		return nil, "", ""
	}

	buildURL := func(page int) string {
		values := make(url.Values, len(filters)+2)
		for key, entries := range filters {
			values[key] = append([]string(nil), entries...)
		}
		values.Set("page", strconv.Itoa(page))
		values.Set("per_page", strconv.Itoa(pageSize))
		return action + "?" + values.Encode()
	}

	pages := make([]paginationPageLink, 0, totalPages)
	for page := 1; page <= totalPages; page++ {
		pages = append(pages, paginationPageLink{
			Number:  page,
			URL:     buildURL(page),
			Current: page == currentPage,
		})
	}

	previousURL := ""
	if currentPage > 1 {
		previousURL = buildURL(currentPage - 1)
	}
	nextURL := ""
	if currentPage < totalPages {
		nextURL = buildURL(currentPage + 1)
	}
	return pages, previousURL, nextURL
}

func convertBattleNetRaces(races []models.Race) []services.Race {
	converted := make([]services.Race, 0, len(races))
	for _, race := range races {
		playableClasses := make([]string, 0, len(race.PlayableClasses))
		for _, playableClass := range race.PlayableClasses {
			playableClasses = append(playableClasses, playableClass.Name)
		}

		converted = append(converted, services.Race{
			ID:              race.ID,
			Name:            race.Name,
			Faction:         race.Faction.Name,
			IsAllied:        race.IsAlliedRace,
			IsSelectable:    race.IsSelectable,
			PlayableClasses: playableClasses,
		})
	}
	return converted
}

func selectedOptions(values []string, selected string) []raceOption {
	options := make([]raceOption, 0, len(values))
	for _, value := range values {
		options = append(options, raceOption{
			Value:    value,
			Selected: services.NormalizeSearch(value) == services.NormalizeSearch(selected),
		})
	}
	return options
}
