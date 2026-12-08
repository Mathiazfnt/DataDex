package services

import (
	"DataDex/battlenet"
	"DataDex/cache"
	"DataDex/models"
	"fmt"
	"slices"
	"time"
)

type CatalogService struct {
	client    *battlenet.Client
	raceCache *cache.Cache[[]models.Race]
}

// NewCatalogService initialise le service du catalogue
// ainsi que les caches associés.
func NewCatalogService(client *battlenet.Client, ttl time.Duration) (*CatalogService, error) {
	if client == nil {
		return nil, fmt.Errorf("le client Battle.net ne peut pas être nil")
	}

	var raceCache *cache.Cache[[]models.Race]
	var err error

	raceCache, err = cache.NewCache[[]models.Race](ttl)

	if err != nil {
		return nil, fmt.Errorf("impossible d'initialiser le cache des races : %w", err)
	}

	var service *CatalogService = &CatalogService{
		client:    client,
		raceCache: raceCache,
	}

	return service, nil
}

// cloneRaces réalise une copie profonde du catalogue
// afin de protéger les données enregistrées dans le cache.
func cloneRaces(races []models.Race) []models.Race {
	if races == nil {
		return nil
	}

	var clonedRaces []models.Race = slices.Clone(races)

	for index := range clonedRaces {
		clonedRaces[index].PlayableClasses = slices.Clone(
			clonedRaces[index].PlayableClasses,
		)

		clonedRaces[index].RacialSpells = slices.Clone(
			clonedRaces[index].RacialSpells,
		)
	}

	return clonedRaces
}

// GetRaces retourne le catalogue complet des races.
// Les données sont récupérées depuis Battle.net uniquement
// lorsque le cache est vide ou expiré.
func (service *CatalogService) GetRaces() ([]models.Race, error) {
	var races []models.Race
	var err error

	races, err = service.raceCache.GetOrLoad(service.client.GetAllRaces)

	if err != nil {
		return nil, fmt.Errorf("impossible de récupérer le catalogue des races : %w", err)
	}

	var result []models.Race = cloneRaces(races)

	return result, nil
}

// InvalidateRaces supprime les données du cache des races.
// Le prochain appel à GetRaces déclenchera un nouveau chargement.
func (service *CatalogService) InvalidateRaces() {
	service.raceCache.Invalidate()
}
