package handlers

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"DataDex/models"
	"DataDex/services"
)

type classCatalogService interface {
	GetClasses() ([]models.Class, error)
	GetClass(id int) (models.Class, error)
	GetClassMedia(id int) (models.Media, error)
}

type classCatalogPageData struct {
	Title           string
	Active          string
	Query           string
	Resource        string
	Specialization  string
	Description     string
	ResultCount     int
	Classes         []models.Class
	Resources       []raceOption
	Specializations []raceOption
	PageSizes       []pageSizeOption
	CurrentPage     int
	TotalPages      int
	PreviousURL     string
	NextURL         string
	Pages           []paginationPageLink
	FavoriteIDs     map[int]bool
	ReturnURL       string
	ClassImages     map[int]string
}

type classCatalogHandler struct {
	renderer  *Renderer
	catalog   classCatalogService
	favorites favoriteStatusService
}

type classDetailHandler struct {
	renderer  *Renderer
	catalog   classCatalogService
	favorites favoriteStatusService
}

func NewClassCatalogHandler(
	renderer *Renderer,
	catalog classCatalogService,
	favorites ...favoriteStatusService,
) http.Handler {
	var favoriteService favoriteStatusService
	if len(favorites) > 0 {
		favoriteService = favorites[0]
	}
	return &classCatalogHandler{renderer: renderer, catalog: catalog, favorites: favoriteService}
}

func NewClassDetailHandler(
	renderer *Renderer,
	catalog classCatalogService,
	favorites ...favoriteStatusService,
) http.Handler {
	var favoriteService favoriteStatusService
	if len(favorites) > 0 {
		favoriteService = favorites[0]
	}
	return &classDetailHandler{renderer: renderer, catalog: catalog, favorites: favoriteService}
}

func (handler *classCatalogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue des classes est indisponible", http.StatusInternalServerError)
		return
	}

	classes, err := handler.catalog.GetClasses()
	if err != nil {
		log.Printf("load Battle.net class catalog: %v", err)
		http.Error(w, "Impossible de récupérer les classes depuis Battle.net", http.StatusBadGateway)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	resource := strings.TrimSpace(r.URL.Query().Get("resource"))
	specialization := strings.TrimSpace(r.URL.Query().Get("specialization"))
	resources, specializations := classFilterOptions(classes)
	results := filterClasses(classes, query, resource, specialization)
	pageSize := models.ValiderParPage(r.URL.Query().Get("per_page"))
	totalPages := models.CalculerNombrePages(len(results), pageSize)
	currentPage := models.ValiderPage(r.URL.Query().Get("page"), totalPages)
	filters := url.Values{
		"q":              {query},
		"resource":       {resource},
		"specialization": {specialization},
	}
	pages, previousURL, nextURL := catalogPaginationLinks(
		"/classes",
		filters,
		currentPage,
		totalPages,
		pageSize,
	)
	pageClasses := models.DecouperPage(results, currentPage, pageSize)
	classIDs := make([]int, 0, len(pageClasses))
	for _, class := range pageClasses {
		classIDs = append(classIDs, class.ID)
	}
	favoriteIDs, err := favoriteStatusByIDs(
		handler.favorites,
		models.FavoriteTypeClass,
		classIDs,
	)
	if err != nil {
		favoriteStatusError(w, err)
		return
	}
	classImages := make(map[int]string, len(pageClasses))
	for _, class := range pageClasses {
		if class.Media == nil {
			continue
		}
		media, mediaErr := handler.catalog.GetClassMedia(class.Media.ID)
		if mediaErr != nil {
			log.Printf("load Battle.net class media %d: %v", class.Media.ID, mediaErr)
			continue
		}
		if imageURL := media.ImageURL(); imageURL != "" {
			classImages[class.ID] = imageURL
		}
	}
	data := classCatalogPageData{
		Title:           "Classes",
		Active:          "classes",
		Query:           query,
		Resource:        resource,
		Specialization:  specialization,
		Description:     "Explore les classes jouables, leurs ressources et leurs spécialisations.",
		ResultCount:     len(results),
		Classes:         pageClasses,
		Resources:       selectedOptions(resources, resource),
		Specializations: selectedOptions(specializations, specialization),
		PageSizes:       selectedPageSizes(pageSize),
		CurrentPage:     currentPage,
		TotalPages:      totalPages,
		PreviousURL:     previousURL,
		NextURL:         nextURL,
		Pages:           pages,
		FavoriteIDs:     favoriteIDs,
		ReturnURL:       r.URL.RequestURI(),
		ClassImages:     classImages,
	}
	if err := handler.renderer.Render(w, "classes.html", data); err != nil {
		log.Printf("render Battle.net class catalog: %v", err)
		http.Error(w, "Impossible d’afficher les classes", http.StatusInternalServerError)
	}
}

func searchClasses(classes []models.Class, query string) []models.Class {
	return filterClasses(classes, query, "", "")
}

func filterClasses(classes []models.Class, query, resource, specialization string) []models.Class {
	query = services.NormalizeSearch(query)
	resource = services.NormalizeSearch(resource)
	specialization = services.NormalizeSearch(specialization)

	results := make([]models.Class, 0, len(classes))
	for _, class := range classes {
		matchesQuery := query == "" || strings.Contains(services.NormalizeSearch(class.Name), query)
		if !matchesQuery && class.PowerType != nil {
			matchesQuery = strings.Contains(services.NormalizeSearch(class.PowerType.Name), query)
		}
		if !matchesQuery {
			for _, specialization := range class.Specializations {
				if strings.Contains(services.NormalizeSearch(specialization.Name), query) {
					matchesQuery = true
					break
				}
			}
		}
		if !matchesQuery {
			continue
		}

		if resource != "" && (class.PowerType == nil ||
			services.NormalizeSearch(class.PowerType.Name) != resource) {
			continue
		}

		if specialization != "" && !hasClassSpecialization(class, specialization) {
			continue
		}

		results = append(results, class)
	}
	return results
}

func hasClassSpecialization(class models.Class, specialization string) bool {
	for _, entry := range class.Specializations {
		if services.NormalizeSearch(entry.Name) == specialization {
			return true
		}
	}
	return false
}

func classFilterOptions(classes []models.Class) ([]string, []string) {
	resourceSet := make(map[string]struct{})
	specializationSet := make(map[string]struct{})
	for _, class := range classes {
		if class.PowerType != nil && strings.TrimSpace(class.PowerType.Name) != "" {
			resourceSet[class.PowerType.Name] = struct{}{}
		}
		for _, specialization := range class.Specializations {
			if strings.TrimSpace(specialization.Name) != "" {
				specializationSet[specialization.Name] = struct{}{}
			}
		}
	}

	resources := make([]string, 0, len(resourceSet))
	for value := range resourceSet {
		resources = append(resources, value)
	}
	specializations := make([]string, 0, len(specializationSet))
	for value := range specializationSet {
		specializations = append(specializations, value)
	}
	sort.Strings(resources)
	sort.Strings(specializations)
	return resources, specializations
}

func (handler *classDetailHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if handler == nil || handler.renderer == nil || handler.catalog == nil {
		http.Error(w, "Le catalogue des classes est indisponible", http.StatusInternalServerError)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		handler.renderError(w, http.StatusNotFound, "Classe introuvable", "L’identifiant de cette classe est invalide.")
		return
	}

	class, err := handler.catalog.GetClass(id)
	if errors.Is(err, services.ErrResourceNotFound) {
		handler.renderError(w, http.StatusNotFound, "Classe introuvable", "Cette classe n’existe pas dans le catalogue Battle.net.")
		return
	}
	if err != nil {
		log.Printf("load Battle.net class %d: %v", id, err)
		handler.renderError(w, http.StatusBadGateway, "Catalogue indisponible", "Impossible de récupérer les données de Battle.net.")
		return
	}

	classImageURL := ""
	classMediaUnavailable := false
	if class.Media != nil {
		media, mediaErr := handler.catalog.GetClassMedia(class.Media.ID)
		if mediaErr != nil {
			log.Printf("load Battle.net class media %d: %v", class.Media.ID, mediaErr)
			classMediaUnavailable = true
		} else {
			classImageURL = media.ImageURL()
			classMediaUnavailable = classImageURL == ""
		}
	}

	favoriteIDs, err := favoriteStatusByIDs(
		handler.favorites,
		models.FavoriteTypeClass,
		[]int{class.ID},
	)
	if err != nil {
		favoriteStatusError(w, err)
		return
	}

	data := detailPageData{
		Title:                 class.Name,
		Type:                  "Classe",
		Active:                "classes",
		Class:                 &class,
		IsFavorite:            favoriteIDs[class.ID],
		FavoriteType:          models.FavoriteTypeClass,
		FavoriteID:            class.ID,
		ReturnURL:             r.URL.RequestURI(),
		ClassImageURL:         classImageURL,
		ClassMediaUnavailable: classMediaUnavailable,
	}
	if err := handler.renderer.Render(w, "detail.html", data); err != nil {
		log.Printf("render Battle.net class detail %d: %v", id, err)
		http.Error(w, "Impossible d’afficher la classe", http.StatusInternalServerError)
	}
}

func (handler *classDetailHandler) renderError(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := handler.renderer.Render(w, "error.html", map[string]string{
		"Title":   title,
		"Code":    strconv.Itoa(status),
		"Message": message,
	}); err != nil {
		log.Printf("render class detail error page: %v", err)
	}
}
