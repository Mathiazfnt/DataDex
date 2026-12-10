package handlers

import (
	"log"
	"net/http"
	"strconv"

	"DataDex/models"
)

type raceDetailHandler struct {
	renderer *Renderer
	catalog  raceCatalogService
}

type raceDetailPageData struct {
	Title  string
	Type   string
	Active string
	Race   models.Race
}

func NewRaceDetailHandler(renderer *Renderer, catalog raceCatalogService) http.Handler {
	return &raceDetailHandler{
		renderer: renderer,
		catalog:  catalog,
	}
}

func (handler *raceDetailHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue des races est indisponible", http.StatusInternalServerError)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		handler.renderError(w, http.StatusNotFound, "Race introuvable", "L'identifiant de cette race est invalide.")
		return
	}

	races, err := handler.catalog.GetRaces()
	if err != nil {
		log.Printf("load Battle.net race %d: %v", id, err)
		handler.renderError(w, http.StatusBadGateway, "Catalogue indisponible", "Impossible de récupérer les données de Battle.net.")
		return
	}

	for _, race := range races {
		if race.ID == id {
			data := raceDetailPageData{
				Title:  race.Name,
				Type:   "Race",
				Active: "races",
				Race:   race,
			}
			if err := handler.renderer.Render(w, "detail.html", data); err != nil {
				log.Printf("render Battle.net race detail %d: %v", id, err)
				http.Error(w, "Impossible d’afficher la page", http.StatusInternalServerError)
			}
			return
		}
	}

	handler.renderError(w, http.StatusNotFound, "Race introuvable", "Cette race n'existe pas dans le catalogue Battle.net.")
}

func (handler *raceDetailHandler) renderError(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := handler.renderer.Render(w, "error.html", map[string]string{
		"Title":   title,
		"Code":    strconv.Itoa(status),
		"Message": message,
	}); err != nil {
		log.Printf("render race detail error page: %v", err)
	}
}
