package main

import (
	"fmt"
	"log"
	"net/http"

	"DataDex/battlenet"
	"DataDex/config"
	"DataDex/handlers"
	"DataDex/routes"
	"DataDex/services"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	client := battlenet.NewClient(cfg)

	catalogService, err := services.NewCatalogService(client, cfg.CacheTTL)
	if err != nil {
		log.Fatal(err)
	}

	url := "http://localhost:6069"

	fmt.Printf("\033]8;;%s\033\\http://localhost:6069\033]8;;\033\\\n", url)

	renderer, err := handlers.NewRenderer("templates")
	if err != nil {
		log.Fatal(err)
	}

	staticHandler := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	notFound := handlers.NewStatusPageHandler(renderer, "error.html", map[string]any{"Title": "Page introuvable", "Code": "404", "Message": "Cette page n'existe pas."}, http.StatusNotFound)
	homeHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			notFound.ServeHTTP(w, r)
			return
		}
		handlers.NewPageHandler(renderer, "home.html", map[string]any{"Title": "Accueil", "Active": "home"}).ServeHTTP(w, r)
	})
	router := routes.NewRouter(routes.Handlers{
		Home:      homeHandler,
		About:     handlers.NewPageHandler(renderer, "about.html", map[string]any{"Title": "A propos", "Active": "about"}),
		Privacy:   handlers.NewPageHandler(renderer, "privacy.html", map[string]any{"Title": "Confidentialite", "Active": "privacy"}),
		Search:    handlers.NewSearchHandler(renderer, catalogService),
		Favorites: handlers.NewPageHandler(renderer, "favorites.html", map[string]any{"Title": "Favoris", "Active": "favorites"}),
		AddFavorite: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}),
		RemoveFavorite: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}),
		Collections: handlers.NewPageHandler(renderer, "collections.html", map[string]any{"Title": "Collections", "Active": "collections"}),
		Races:       handlers.NewRaceCatalogHandler(renderer, catalogService),
		RaceDetail:  handlers.NewRaceDetailHandler(renderer, catalogService),
		Classes:     handlers.NewPageHandler(renderer, "classes.html", map[string]any{"Title": "Classes", "Active": "classes"}),
		ClassDetail: handlers.NewPageHandler(renderer, "detail.html", map[string]any{"Title": "Detail de la classe", "Type": "Classe", "Active": "classes"}),
		Pets:        handlers.NewPageHandler(renderer, "pets.html", map[string]any{"Title": "Familiers", "Active": "pets"}),
		PetDetail:   handlers.NewPageHandler(renderer, "detail.html", map[string]any{"Title": "Detail du familier", "Type": "Familier", "Active": "pets"}),
		Static:      staticHandler,
		NotFound:    notFound,
	})
	log.Fatal(http.ListenAndServe(":6069", router))
}
