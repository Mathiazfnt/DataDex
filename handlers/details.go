package handlers

import (
	"log"
	"net/http"
	"strconv"

	"DataDex/models"
)

type raceDetailHandler struct {
	renderer  *Renderer
	catalog   raceCatalogService
	favorites favoriteStatusService
}

type detailPageData struct {
	Title                 string
	Type                  string
	Active                string
	Race                  *models.Race
	Class                 *models.Class
	Pet                   *models.Pet
	ClassImageURL         string
	ClassMediaUnavailable bool
	PetImageURL           string
	PetMediaUnavailable   bool
	IsFavorite            bool
	FavoriteType          string
	FavoriteID            int
	ReturnURL             string
}

func NewRaceDetailHandler(
	renderer *Renderer,
	catalog raceCatalogService,
	favorites ...favoriteStatusService,
) http.Handler {
	var favoriteService favoriteStatusService
	if len(favorites) > 0 {
		favoriteService = favorites[0]
	}
	return &raceDetailHandler{
		renderer:  renderer,
		catalog:   catalog,
		favorites: favoriteService,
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
			favoriteIDs, err := favoriteStatusByIDs(
				handler.favorites,
				models.FavoriteTypeRace,
				[]int{race.ID},
			)
			if err != nil {
				favoriteStatusError(w, err)
				return
			}
			data := detailPageData{
				Title:        race.Name,
				Type:         "Race",
				Active:       "races",
				Race:         &race,
				IsFavorite:   favoriteIDs[race.ID],
				FavoriteType: models.FavoriteTypeRace,
				FavoriteID:   race.ID,
				ReturnURL:    r.URL.RequestURI(),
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
