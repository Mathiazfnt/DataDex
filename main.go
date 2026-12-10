package main

import (
	"DataDex/battlenet"
	"DataDex/config"
	"DataDex/services"
	"DataDex/storage"
	"log"
)

func main() {
	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatalf("Erreur de configuration : %v", err)
	}

	client := battlenet.NewClient(cfg)

	catalogService, err := services.NewCatalogService(
		client,
		cfg.CacheTTL,
	)

	if err != nil {
		log.Fatalf("Erreur du catalogue : %v", err)
	}

	favoriteStore, err := storage.NewFavoriteStore(
		"data/favorites.json",
	)

	if err != nil {
		log.Fatalf("Erreur du stockage : %v", err)
	}

	favoriteService, err := services.NewFavoriteService(
		catalogService,
		favoriteStore,
	)

	if err != nil {
		log.Fatalf("Erreur des favoris : %v", err)
	}

	_ = favoriteService
}
