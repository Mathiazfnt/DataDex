package main

import (
	"log"
	"net/http"

	"DataDex/battlenet"
	"DataDex/config"
	"DataDex/handlers"
	"DataDex/routes"
	"DataDex/services"
	"DataDex/storage"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Erreur de configuration : %v", err)
	}

	client := battlenet.NewClient(cfg)
	catalogService, err := services.NewCatalogService(client, cfg.CacheTTL)
	if err != nil {
		log.Fatalf("Erreur du catalogue : %v", err)
	}

	favoriteStore, err := storage.NewFavoriteStore("data/favorites.json")
	if err != nil {
		log.Fatalf("Erreur du stockage : %v", err)
	}

	favoriteService, err := services.NewFavoriteService(catalogService, favoriteStore)
	if err != nil {
		log.Fatalf("Erreur des favoris : %v", err)
	}
	renderer, err := handlers.NewRenderer("templates")
	if err != nil {
		log.Fatalf("Erreur du rendu HTML : %v", err)
	}

	staticHandler := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	notFound := handlers.NewStatusPageHandler(renderer, "error.html", map[string]any{
		"Title":   "Page introuvable",
		"Code":    "404",
		"Message": "Cette page n'existe pas.",
	}, http.StatusNotFound)
	homeHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			notFound.ServeHTTP(w, r)
			return
		}
		handlers.NewPageHandler(renderer, "home.html", map[string]any{
			"Title":  "Accueil",
			"Active": "home",
		}).ServeHTTP(w, r)
	})

	router := routes.NewRouter(routes.Handlers{
		Home:           homeHandler,
		About:          handlers.NewPageHandler(renderer, "about.html", map[string]any{"Title": "À propos", "Active": "about"}),
		Privacy:        handlers.NewPageHandler(renderer, "privacy.html", map[string]any{"Title": "Confidentialite", "Active": "privacy"}),
		Search:         handlers.NewSearchHandler(renderer, catalogService),
		Favorites:      handlers.NewFavoritePageHandler(renderer, favoriteService, catalogService),
		AddFavorite:    handlers.NewAddFavoriteHandler(favoriteService),
		RemoveFavorite: handlers.NewRemoveFavoriteHandler(favoriteService),
		Collections:    handlers.NewPageHandler(renderer, "collections.html", map[string]any{"Title": "Collections", "Active": "collections"}),
		Races:          handlers.NewRaceCatalogHandler(renderer, catalogService, favoriteService),
		RaceDetail:     handlers.NewRaceDetailHandler(renderer, catalogService, favoriteService),
		Classes:        handlers.NewClassCatalogHandler(renderer, catalogService, favoriteService),
		ClassDetail:    handlers.NewClassDetailHandler(renderer, catalogService, favoriteService),
		Pets:           handlers.NewPetCatalogHandler(renderer, catalogService, favoriteService),
		PetDetail:      handlers.NewPetDetailHandler(renderer, catalogService, favoriteService),
		Static:         staticHandler,
		NotFound:       notFound,
	})

	address := ":" + cfg.Port
	log.Printf(" ")
	log.Printf("http://localhost:%s/", cfg.Port)
	log.Fatal(http.ListenAndServe(address, router))
}
