package handlers

import (
	"log"
	"net/http"
	"strings"

	"DataDex/services"
)

type raceOption struct {
	Value    string
	Selected bool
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
	ResultCount int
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
	page     string
	title    string
	active   string
	action   string
	heading  string
}

type catalogSearchHandler struct {
	renderer *Renderer
}

func NewRaceCatalogHandler(renderer *Renderer) http.Handler {
	return &raceCatalogHandler{
		renderer: renderer,
		page:     "races.html",
		title:    "Races",
		active:   "races",
		action:   "/races",
		heading:  "Catalogue des races",
	}
}

func NewSearchHandler(renderer *Renderer) http.Handler {
	return &catalogSearchHandler{renderer: renderer}
}

func (handler *catalogSearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil {
		http.Error(w, "Le rendu de page est indisponible", http.StatusInternalServerError)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	entries := services.SearchCatalog(nil, query)
	data := catalogSearchPageData{
		Title:       "Recherche",
		Active:      "search",
		Query:       query,
		Description: "Les données du catalogue ne sont pas disponibles pour le moment. La connexion à l’API Battle.net n’est pas encore intégrée.",
		ResultCount: len(entries),
		Entries:     entries,
	}
	if err := handler.renderer.Render(w, "search.html", data); err != nil {
		log.Printf("render catalog search page: %v", err)
		http.Error(w, "Impossible d’afficher la page", http.StatusInternalServerError)
	}
}

func (handler *raceCatalogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil {
		http.Error(w, "Le rendu de page est indisponible", http.StatusInternalServerError)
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

	var races []services.Race
	factions, classes := services.RaceFilterOptions(races)
	results := services.SearchAndFilterRaces(races, query, services.RaceFilters{
		Faction:       faction,
		PlayableClass: playableClass,
		Allied:        allied,
	})
	data := raceCatalogPageData{
		Title:       handler.title,
		Active:      handler.active,
		Action:      handler.action,
		Heading:     handler.heading,
		Description: "Les données du catalogue ne sont pas disponibles pour le moment. La connexion à l’API Battle.net n’est pas encore intégrée.",
		Query:       query,
		Faction:     faction,
		Class:       playableClass,
		Allied:      allied,
		Factions:    selectedOptions(factions, faction),
		Classes:     selectedOptions(classes, playableClass),
		ResultCount: len(results),
		Races:       results,
	}
	if err := handler.renderer.Render(w, handler.page, data); err != nil {
		log.Printf("render race catalog page %q: %v", handler.page, err)
		http.Error(w, "Impossible d’afficher la page", http.StatusInternalServerError)
	}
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
