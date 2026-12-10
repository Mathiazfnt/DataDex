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
}

type catalogSearchPageData struct {
	Title       string
	Active      string
	Query       string
	Description string
	ResultCount int
	Entries     []services.SearchEntry
}

type raceCatalogHandler struct {
	renderer *Renderer
	catalog  raceCatalogService
	page     string
	title    string
	active   string
	action   string
	heading  string
}

type raceCatalogService interface {
	GetRaces() ([]models.Race, error)
}

type catalogSearchHandler struct {
	renderer *Renderer
	catalog  raceCatalogService
}

func NewRaceCatalogHandler(renderer *Renderer, catalog raceCatalogService) http.Handler {
	return &raceCatalogHandler{
		renderer: renderer,
		catalog:  catalog,
		page:     "races.html",
		title:    "Races",
		active:   "races",
		action:   "/races",
		heading:  "Catalogue des races",
	}
}

func NewSearchHandler(renderer *Renderer, catalog raceCatalogService) http.Handler {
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
	races, err := handler.catalog.GetRaces()
	if err != nil {
		log.Printf("load Battle.net catalog for search: %v", err)
		http.Error(w, "Impossible de rechercher dans le catalogue Battle.net", http.StatusBadGateway)
		return
	}

	entries := services.SearchCatalog(raceSearchEntries(races), query)
	data := catalogSearchPageData{
		Title:       "Recherche",
		Active:      "search",
		Query:       query,
		Description: "Recherche dans les races de Battle.net. Les classes et les familiers ne sont pas encore reliés à l’API.",
		ResultCount: len(entries),
		Entries:     entries,
	}
	if err := handler.renderer.Render(w, "search.html", data); err != nil {
		log.Printf("render catalog search page: %v", err)
		http.Error(w, "Impossible d’afficher la page", http.StatusInternalServerError)
	}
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
			Name:        race.Name,
			Collection:  "Races",
			Description: strings.Join(details, " · "),
			URL:         fmt.Sprintf("/races/detail/%d", race.ID),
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
	if allied != "" && allied != "yes" && allied != "no" {
		http.Error(w, "Le filtre de race alliée est invalide", http.StatusBadRequest)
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
		currentPage,
		totalPages,
		pageSize,
	)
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
		Factions:    selectedOptions(factions, faction),
		Classes:     selectedOptions(classes, playableClass),
		PageSizes:   selectedPageSizes(pageSize),
		ResultCount: len(results),
		CurrentPage: currentPage,
		TotalPages:  totalPages,
		PreviousURL: previousURL,
		NextURL:     nextURL,
		Pages:       pageLinks,
		Races:       models.DecouperPage(results, currentPage, pageSize),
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
	action, query, faction, playableClass, allied string,
	currentPage, totalPages, pageSize int,
) ([]paginationPageLink, string, string) {
	if totalPages <= 1 {
		return nil, "", ""
	}

	buildURL := func(page int) string {
		values := url.Values{}
		values.Set("q", query)
		values.Set("faction", faction)
		values.Set("class", playableClass)
		values.Set("allied", allied)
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
