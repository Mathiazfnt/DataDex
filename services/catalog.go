package services

import (
	"DataDex/battlenet"
	"DataDex/cache"
	"DataDex/models"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

const (
	maxPetCacheEntries          = 512
	maxClassMediaEntries        = 128
	maxPetMediaEntries          = 512
	maxConcurrentPetDetailLoads = 4
)

// ErrResourceNotFound indique qu'une ressource
// n'existe pas dans le catalogue.
var ErrResourceNotFound = errors.New(
	"ressource introuvable",
)

// CatalogService centralise la récupération
// et la mise en cache des ressources Battle.net.
type CatalogService struct {
	client          *battlenet.Client
	raceCache       *cache.Cache[[]models.Race]
	classCache      *cache.Cache[[]models.Class]
	petIndexCache   *cache.Cache[models.PetIndex]
	petDetailsCache *cache.Cache[[]models.Pet]
	petCache        *cache.KeyedCache[int, models.Pet]
	classMediaCache *cache.KeyedCache[int, models.Media]
	petMediaCache   *cache.KeyedCache[int, models.Media]
}

// NewCatalogService initialise le service du catalogue
// ainsi que l'ensemble des caches.
func NewCatalogService(client *battlenet.Client, ttl time.Duration) (*CatalogService, error) {
	if client == nil {
		return nil, fmt.Errorf(
			"le client Battle.net ne peut pas être nil",
		)
	}

	var raceCache *cache.Cache[[]models.Race]
	var classCache *cache.Cache[[]models.Class]
	var petIndexCache *cache.Cache[models.PetIndex]
	var petDetailsCache *cache.Cache[[]models.Pet]

	var petCache *cache.KeyedCache[int, models.Pet]
	var classMediaCache *cache.KeyedCache[int, models.Media]
	var petMediaCache *cache.KeyedCache[int, models.Media]

	var err error

	raceCache, err = cache.NewCache[[]models.Race](ttl)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser le cache des races : %w",
			err,
		)
	}

	classCache, err = cache.NewCache[[]models.Class](ttl)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser le cache des classes : %w",
			err,
		)
	}

	petIndexCache, err = cache.NewCache[models.PetIndex](ttl)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser l'index des mascottes : %w",
			err,
		)
	}

	petDetailsCache, err = cache.NewCache[[]models.Pet](ttl)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser le cache des détails de mascottes : %w",
			err,
		)
	}

	petCache, err = cache.NewKeyedCache[int, models.Pet](
		ttl,
		maxPetCacheEntries,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser le cache des mascottes : %w",
			err,
		)
	}

	classMediaCache, err = cache.NewKeyedCache[int, models.Media](
		ttl,
		maxClassMediaEntries,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser les médias des classes : %w",
			err,
		)
	}

	petMediaCache, err = cache.NewKeyedCache[int, models.Media](
		ttl,
		maxPetMediaEntries,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser les médias des mascottes : %w",
			err,
		)
	}

	var service *CatalogService = &CatalogService{
		client:          client,
		raceCache:       raceCache,
		classCache:      classCache,
		petIndexCache:   petIndexCache,
		petDetailsCache: petDetailsCache,
		petCache:        petCache,
		classMediaCache: classMediaCache,
		petMediaCache:   petMediaCache,
	}

	return service, nil
}

// cloneCatalogPointer copie une structure pointée.
// Les structures concernées ne contiennent que
// des champs de types simples.
func cloneCatalogPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	var result T = *value

	return &result
}

// cloneRaces réalise une copie profonde du catalogue
// des races.
func cloneRaces(races []models.Race) []models.Race {
	if races == nil {
		return nil
	}

	var result []models.Race = slices.Clone(races)

	for index := range result {
		result[index].PlayableClasses = slices.Clone(
			result[index].PlayableClasses,
		)

		result[index].RacialSpells = slices.Clone(
			result[index].RacialSpells,
		)
	}

	return result
}

// cloneClasses réalise une copie profonde du catalogue
// des classes.
func cloneClasses(classes []models.Class) []models.Class {
	if classes == nil {
		return nil
	}

	var result []models.Class = slices.Clone(classes)

	for index := range result {
		result[index].Specializations = slices.Clone(
			result[index].Specializations,
		)

		result[index].PowerType = cloneCatalogPointer(
			result[index].PowerType,
		)

		result[index].Media = cloneCatalogPointer(
			result[index].Media,
		)
	}

	return result
}

// clonePet réalise une copie indépendante
// des données détaillées d'une mascotte.
func clonePet(pet models.Pet) models.Pet {
	var result models.Pet = pet

	result.Abilities = slices.Clone(pet.Abilities)

	result.Creature = cloneCatalogPointer(pet.Creature)

	result.Media = cloneCatalogPointer(pet.Media)

	return result
}

func clonePets(pets []models.Pet) []models.Pet {
	if pets == nil {
		return nil
	}

	result := make([]models.Pet, len(pets))
	for index, pet := range pets {
		result[index] = clonePet(pet)
	}

	return result
}

// cloneMedia réalise une copie indépendante
// des illustrations d'une ressource.
func cloneMedia(media models.Media) models.Media {
	var result models.Media = media

	result.Assets = slices.Clone(media.Assets)

	return result
}

// ======================================================
// RACES
// ======================================================

// GetRaces retourne le catalogue complet des races.
func (service *CatalogService) GetRaces() ([]models.Race, error) {
	var races []models.Race
	var err error

	races, err = service.raceCache.GetOrLoad(
		service.client.GetAllRaces,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de récupérer le catalogue des races : %w",
			err,
		)
	}

	return cloneRaces(races), nil
}

// GetRace retourne une race depuis le catalogue
// sans déclencher de requête individuelle supplémentaire.
func (service *CatalogService) GetRace(id int) (models.Race, error) {
	if id <= 0 {
		return models.Race{}, fmt.Errorf(
			"identifiant de race invalide : %d",
			id,
		)
	}

	var races []models.Race
	var err error

	races, err = service.GetRaces()

	if err != nil {
		return models.Race{}, err
	}

	for _, race := range races {
		if race.ID == id {
			return race, nil
		}
	}

	return models.Race{}, fmt.Errorf(
		"race %d : %w",
		id,
		ErrResourceNotFound,
	)
}

// InvalidateRaces supprime le catalogue mis en cache.
func (service *CatalogService) InvalidateRaces() {
	service.raceCache.Invalidate()
}

// ======================================================
// CLASSES
// ======================================================

// GetClasses retourne le catalogue complet des classes.
func (service *CatalogService) GetClasses() ([]models.Class, error) {
	var classes []models.Class
	var err error

	classes, err = service.classCache.GetOrLoad(
		service.client.GetAllClasses,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de récupérer le catalogue des classes : %w",
			err,
		)
	}

	return cloneClasses(classes), nil
}

// GetClass retourne une classe depuis le catalogue.
func (service *CatalogService) GetClass(id int) (models.Class, error) {
	if id <= 0 {
		return models.Class{}, fmt.Errorf(
			"identifiant de classe invalide : %d",
			id,
		)
	}

	var classes []models.Class
	var err error

	classes, err = service.GetClasses()

	if err != nil {
		return models.Class{}, err
	}

	for _, class := range classes {
		if class.ID == id {
			return class, nil
		}
	}

	return models.Class{}, fmt.Errorf(
		"classe %d : %w",
		id,
		ErrResourceNotFound,
	)
}

// InvalidateClasses supprime le catalogue des classes.
func (service *CatalogService) InvalidateClasses() {
	service.classCache.Invalidate()
}

// ======================================================
// MASCOTTES
// ======================================================

// GetPetIndex retourne l'index complet des mascottes.
func (service *CatalogService) GetPetIndex() (models.PetIndex, error) {
	var result models.PetIndex
	var err error

	result, err = service.petIndexCache.GetOrLoad(
		service.client.GetPetIndex,
	)

	if err != nil {
		return models.PetIndex{}, fmt.Errorf(
			"impossible de récupérer l'index des mascottes : %w",
			err,
		)
	}

	result.Pets = slices.Clone(result.Pets)

	return result, nil
}

// GetPets retourne les références de toutes les mascottes.
// Le front peut rechercher et paginer ces références
// sans effectuer de nouvelles requêtes Battle.net.
func (service *CatalogService) GetPets() ([]models.ResourceReference, error) {
	var result models.PetIndex
	var err error

	result, err = service.GetPetIndex()

	if err != nil {
		return nil, err
	}

	return result.Pets, nil
}

// GetPetReference retrouve une mascotte dans l'index
// sans récupérer ses informations détaillées.
func (service *CatalogService) GetPetReference(id int) (models.ResourceReference, error) {
	if id <= 0 {
		return models.ResourceReference{}, fmt.Errorf(
			"identifiant de mascotte invalide : %d",
			id,
		)
	}

	var pets []models.ResourceReference
	var err error

	pets, err = service.GetPets()

	if err != nil {
		return models.ResourceReference{}, err
	}

	for _, pet := range pets {
		if pet.ID == id {
			return pet, nil
		}
	}

	return models.ResourceReference{}, fmt.Errorf(
		"mascotte %d : %w",
		id,
		ErrResourceNotFound,
	)
}

// GetPet récupère les détails d'une mascotte.
// Chaque mascotte dispose de son propre cache.
func (service *CatalogService) GetPet(id int) (models.Pet, error) {
	if id <= 0 {
		return models.Pet{}, fmt.Errorf(
			"identifiant de mascotte invalide : %d",
			id,
		)
	}

	// Vérification de l'existence de la mascotte
	// avant toute requête vers son endpoint détaillé.
	var err error

	_, err = service.GetPetReference(id)

	if err != nil {
		return models.Pet{}, err
	}

	var result models.Pet

	result, err = service.petCache.GetOrLoad(
		id,
		func() (models.Pet, error) {
			return service.client.GetPet(id)
		},
	)

	if err != nil {
		return models.Pet{}, fmt.Errorf(
			"impossible de récupérer la mascotte %d : %w",
			id,
			err,
		)
	}

	return clonePet(result), nil
}

// GetPetCatalogDetails charge les détails des mascottes à la demande
// et les conserve en cache pour les filtres du catalogue.
func (service *CatalogService) GetPetCatalogDetails() ([]models.Pet, error) {
	var result []models.Pet
	var err error

	result, err = service.petDetailsCache.GetOrLoad(service.loadPetCatalogDetails)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de récupérer les détails du catalogue des mascottes : %w",
			err,
		)
	}

	return clonePets(result), nil
}

func (service *CatalogService) loadPetCatalogDetails() ([]models.Pet, error) {
	references, err := service.GetPets()
	if err != nil {
		return nil, fmt.Errorf("impossible de récupérer l'index des mascottes : %w", err)
	}

	if len(references) == 0 {
		return []models.Pet{}, nil
	}

	type petDetailJob struct {
		index int
		id    int
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan petDetailJob)
	loadErrors := make(chan error, 1)
	details := make([]models.Pet, len(references))
	workerCount := min(maxConcurrentPetDetailLoads, len(references))

	var workers sync.WaitGroup
	workers.Add(workerCount)
	for worker := 0; worker < workerCount; worker++ {
		go func() {
			defer workers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, open := <-jobs:
					if !open {
						return
					}

					pet, loadErr := service.GetPet(job.id)
					if loadErr != nil {
						select {
						case loadErrors <- fmt.Errorf("impossible de charger la mascotte %d : %w", job.id, loadErr):
						default:
						}
						cancel()
						return
					}
					details[job.index] = pet
				}
			}
		}()
	}

dispatch:
	for index, reference := range references {
		select {
		case <-ctx.Done():
			break dispatch
		case jobs <- petDetailJob{index: index, id: reference.ID}:
		}
	}
	close(jobs)
	workers.Wait()

	select {
	case err = <-loadErrors:
		return nil, err
	default:
	}

	return details, nil
}

// InvalidatePets supprime l'index et les informations
// détaillées des mascottes.
func (service *CatalogService) InvalidatePets() {
	service.petIndexCache.Invalidate()
	service.petDetailsCache.Invalidate()
	service.petCache.Invalidate()
}

// ======================================================
// MÉDIAS
// ======================================================

// GetClassMedia récupère les illustrations d'une classe.
func (service *CatalogService) GetClassMedia(id int) (models.Media, error) {
	if id <= 0 {
		return models.Media{}, fmt.Errorf(
			"identifiant de média invalide : %d",
			id,
		)
	}

	var result models.Media
	var err error

	result, err = service.classMediaCache.GetOrLoad(
		id,
		func() (models.Media, error) {
			return service.client.GetClassMedia(id)
		},
	)

	if err != nil {
		return models.Media{}, fmt.Errorf(
			"impossible de récupérer le média de classe %d : %w",
			id,
			err,
		)
	}

	return cloneMedia(result), nil
}

// GetPetMedia récupère les illustrations d'une mascotte.
func (service *CatalogService) GetPetMedia(id int) (models.Media, error) {
	if id <= 0 {
		return models.Media{}, fmt.Errorf(
			"identifiant de média invalide : %d",
			id,
		)
	}

	var result models.Media
	var err error

	result, err = service.petMediaCache.GetOrLoad(
		id,
		func() (models.Media, error) {
			return service.client.GetPetMedia(id)
		},
	)

	if err != nil {
		return models.Media{}, fmt.Errorf(
			"impossible de récupérer le média de mascotte %d : %w",
			id,
			err,
		)
	}

	return cloneMedia(result), nil
}

// InvalidateMedia supprime tous les médias mis en cache.
func (service *CatalogService) InvalidateMedia() {
	service.classMediaCache.Invalidate()
	service.petMediaCache.Invalidate()
}

// InvalidateAll supprime l'ensemble des données
// mises en cache par le service.
func (service *CatalogService) InvalidateAll() {
	service.InvalidateRaces()
	service.InvalidateClasses()
	service.InvalidatePets()
	service.InvalidateMedia()
}
