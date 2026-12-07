package routes

import "net/http"

// Handlers groups the HTTP handlers used by the application.
type Handlers struct {
	Home           http.Handler
	About          http.Handler
	Privacy        http.Handler
	Search         http.Handler
	Favorites      http.Handler
	AddFavorite    http.Handler
	RemoveFavorite http.Handler
	Collections    http.Handler
	Races          http.Handler
	RaceDetail     http.Handler
	Classes        http.Handler
	ClassDetail    http.Handler
	Pets           http.Handler
	PetDetail      http.Handler
	Static         http.Handler
	NotFound       http.Handler
}

// NewRouter builds the application's HTTP router.
func NewRouter(handlers Handlers) *http.ServeMux {
	mux := http.NewServeMux()
	registerRoutes(mux, handlers)
	return mux
}

// RegisterRoutes registers the application routes on an existing mux.
func RegisterRoutes(mux *http.ServeMux, handlers Handlers) {
	if mux == nil {
		return
	}
	registerRoutes(mux, handlers)
}

func registerRoutes(mux *http.ServeMux, handlers Handlers) {
	register := func(pattern string, handler http.Handler) {
		if handler == nil {
			handler = methodNotAllowedOrNotFound(handlers.NotFound)
		}
		mux.Handle(pattern, handler)
	}

	register("/", handlers.Home)
	register("/about", handlers.About)
	register("/privacy", handlers.Privacy)
	register("/search", handlers.Search)
	register("/favorites", handlers.Favorites)
	register("/favorites/add", handlers.AddFavorite)
	register("/favorites/remove", handlers.RemoveFavorite)
	register("/collections", handlers.Collections)
	register("/races", handlers.Races)
	register("/races/", handlers.Races)
	register("/races/{id}", handlers.RaceDetail)
	register("/races/detail/{id}", handlers.RaceDetail)
	register("/classes", handlers.Classes)
	register("/classes/", handlers.Classes)
	register("/classes/{id}", handlers.ClassDetail)
	register("/classes/detail/{id}", handlers.ClassDetail)
	register("/pets", handlers.Pets)
	register("/pets/", handlers.Pets)
	register("/pets/{id}", handlers.PetDetail)
	register("/pets/detail/{id}", handlers.PetDetail)
	register("/static/", handlers.Static)
}

func methodNotAllowedOrNotFound(notFound http.Handler) http.Handler {
	if notFound == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.NotFound(w, nil)
		})
	}
	return notFound
}
