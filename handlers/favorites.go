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

type favoriteStatusService interface {
	Contains(resourceType string, id int) (bool, error)
}

type favoriteHandlerService interface {
	favoriteStatusService
	List() ([]models.Favorite, error)
	Add(resourceType string, id int) error
	Remove(resourceType string, id int) error
}

type favoriteMediaService interface {
	GetClassMedia(id int) (models.Media, error)
	GetPetMedia(id int) (models.Media, error)
}

type favoritePageEntry struct {
	models.Favorite
	TypeLabel string
	URL       string
	ImageURL  string
}

type favoritePageData struct {
	Title     string
	Active    string
	Favorites []favoritePageEntry
}

type favoritePageHandler struct {
	renderer  *Renderer
	favorites favoriteHandlerService
	media     favoriteMediaService
}

type favoriteMutationHandler struct {
	favorites favoriteHandlerService
	remove    bool
}

func NewFavoritePageHandler(
	renderer *Renderer,
	favorites favoriteHandlerService,
	media ...favoriteMediaService,
) http.Handler {
	var mediaService favoriteMediaService
	if len(media) > 0 {
		mediaService = media[0]
	}
	return &favoritePageHandler{renderer: renderer, favorites: favorites, media: mediaService}
}

func NewAddFavoriteHandler(favorites favoriteHandlerService) http.Handler {
	return &favoriteMutationHandler{favorites: favorites}
}

func NewRemoveFavoriteHandler(favorites favoriteHandlerService) http.Handler {
	return &favoriteMutationHandler{favorites: favorites, remove: true}
}

func (handler *favoritePageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.favorites == nil {
		http.Error(w, "Le service des favoris est indisponible", http.StatusInternalServerError)
		return
	}

	favorites, err := handler.favorites.List()
	if err != nil {
		log.Printf("load favorites page: %v", err)
		http.Error(w, "Impossible de récupérer les favoris", http.StatusInternalServerError)
		return
	}

	entries := make([]favoritePageEntry, 0, len(favorites))
	for _, favorite := range favorites {
		typeLabel, resourceURL, ok := favoritePresentation(favorite.Type, favorite.ID)
		if !ok {
			log.Printf("skip unsupported favorite type %q for id %d", favorite.Type, favorite.ID)
			continue
		}
		entry := favoritePageEntry{
			Favorite:  favorite,
			TypeLabel: typeLabel,
			URL:       resourceURL,
		}
		if handler.media != nil {
			var image models.Media
			var mediaErr error
			switch favorite.Type {
			case models.FavoriteTypeClass:
				image, mediaErr = handler.media.GetClassMedia(favorite.ID)
			case models.FavoriteTypePet:
				image, mediaErr = handler.media.GetPetMedia(favorite.ID)
			}
			if mediaErr != nil {
				log.Printf("load favorite image for %s/%d: %v", favorite.Type, favorite.ID, mediaErr)
			} else {
				entry.ImageURL = image.ImageURL()
			}
		}
		entries = append(entries, entry)
	}

	if err := handler.renderer.Render(w, "favorites.html", favoritePageData{
		Title:     "Favoris",
		Active:    "favorites",
		Favorites: entries,
	}); err != nil {
		log.Printf("render favorites page: %v", err)
		http.Error(w, "Impossible d’afficher les favoris", http.StatusInternalServerError)
	}
}

func (handler *favoriteMutationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.favorites == nil {
		http.Error(w, "Le service des favoris est indisponible", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulaire de favori invalide", http.StatusBadRequest)
		return
	}

	resourceType := strings.TrimSpace(r.FormValue("type"))
	id, err := strconv.Atoi(r.FormValue("id"))
	if !models.IsFavoriteType(resourceType) || err != nil || id <= 0 {
		http.Error(w, "Type ou identifiant de favori invalide", http.StatusBadRequest)
		return
	}

	if handler.remove {
		err = handler.favorites.Remove(resourceType, id)
	} else {
		err = handler.favorites.Add(resourceType, id)
	}
	if errors.Is(err, services.ErrResourceNotFound) {
		http.Error(w, "La ressource demandée est introuvable", http.StatusNotFound)
		return
	}
	if err != nil {
		operation := "add"
		if handler.remove {
			operation = "remove"
		}
		log.Printf("%s favorite %s/%d: %v", operation, resourceType, id, err)
		http.Error(w, "Impossible de mettre à jour ce favori", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, favoriteReturnPath(r), http.StatusSeeOther)
}

func favoriteStatusByIDs(
	favorites favoriteStatusService,
	resourceType string,
	ids []int,
) (map[int]bool, error) {
	result := make(map[int]bool, len(ids))
	if favorites == nil {
		return result, nil
	}
	for _, id := range ids {
		isFavorite, err := favorites.Contains(resourceType, id)
		if err != nil {
			return nil, err
		}
		if isFavorite {
			result[id] = true
		}
	}
	return result, nil
}

func favoriteReturnPath(r *http.Request) string {
	candidate := strings.TrimSpace(r.FormValue("return_to"))
	if candidate == "" {
		return "/favorites"
	}

	parsed, err := url.ParseRequestURI(candidate)
	if err != nil || parsed.IsAbs() || parsed.Host != "" ||
		!strings.HasPrefix(parsed.Path, "/") ||
		strings.HasPrefix(parsed.Path, "//") ||
		strings.Contains(candidate, "\\") {
		return "/favorites"
	}
	return parsed.RequestURI()
}

func favoritePresentation(resourceType string, id int) (string, string, bool) {
	switch resourceType {
	case models.FavoriteTypeRace:
		return "Race", "/races/detail/" + strconv.Itoa(id), true
	case models.FavoriteTypeClass:
		return "Classe", "/classes/detail/" + strconv.Itoa(id), true
	case models.FavoriteTypePet:
		return "Familier", "/pets/detail/" + strconv.Itoa(id), true
	default:
		return "", "", false
	}
}

func favoriteStatusError(w http.ResponseWriter, err error) {
	log.Printf("check favorite status: %v", err)
	http.Error(w, "Impossible de vérifier les favoris", http.StatusInternalServerError)
}
