package services

import (
	"DataDex/models"
	"DataDex/storage"
	"fmt"
	"time"
)

// FavoriteService centralise les opérations
// liées aux favoris de l'application.
type FavoriteService struct {
	catalog *CatalogService
	store   *storage.FavoriteStore
}

// NewFavoriteService initialise le service des favoris.
func NewFavoriteService(catalog *CatalogService, store *storage.FavoriteStore) (*FavoriteService, error) {
	if catalog == nil {
		return nil, fmt.Errorf(
			"le service du catalogue ne peut pas être nil",
		)
	}

	if store == nil {
		return nil, fmt.Errorf(
			"le stockage des favoris ne peut pas être nil",
		)
	}

	// Le premier accès retire aussi les noms de l'ancien format.
	if _, err := store.List(); err != nil {
		return nil, fmt.Errorf("impossible d'initialiser les favoris : %w", err)
	}

	var service *FavoriteService = &FavoriteService{
		catalog: catalog,
		store:   store,
	}

	return service, nil
}

// List retourne tous les favoris enregistrés.
func (service *FavoriteService) List() ([]models.Favorite, error) {
	favorites, err := service.store.List()
	if err != nil {
		return nil, err
	}
	service.fillNames(favorites)
	return favorites, nil
}

// Contains vérifie si une ressource est enregistrée.
func (service *FavoriteService) Contains(resourceType string, id int) (bool, error) {
	return service.store.Contains(resourceType, id)
}

// getResourceName récupère le véritable nom
// d'une ressource à partir du catalogue.
func (service *FavoriteService) getResourceName(resourceType string, id int) (string, error) {
	switch resourceType {
	case models.FavoriteTypeRace:
		var race models.Race
		var err error

		race, err = service.catalog.GetRace(id)

		if err != nil {
			return "", err
		}

		return race.Name, nil

	case models.FavoriteTypeClass:
		var class models.Class
		var err error

		class, err = service.catalog.GetClass(id)

		if err != nil {
			return "", err
		}

		return class.Name, nil

	case models.FavoriteTypePet:
		var pet models.ResourceReference
		var err error

		pet, err = service.catalog.GetPetReference(id)

		if err != nil {
			return "", err
		}

		return pet.Name, nil

	default:
		return "", fmt.Errorf(
			"type de ressource invalide : %s",
			resourceType,
		)
	}
}

// Add ajoute une ressource existante aux favoris.
func (service *FavoriteService) Add(resourceType string, id int) error {
	if !models.IsFavoriteType(resourceType) {
		return fmt.Errorf(
			"type de favori invalide : %s",
			resourceType,
		)
	}

	if id <= 0 {
		return fmt.Errorf(
			"identifiant de favori invalide : %d",
			id,
		)
	}

	var exists bool
	var err error

	exists, err = service.store.Contains(
		resourceType,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"impossible de vérifier le favori : %w",
			err,
		)
	}

	if exists {
		return nil
	}

	_, err = service.getResourceName(resourceType, id)
	if err != nil {
		return fmt.Errorf(
			"impossible de récupérer la ressource %s/%d : %w",
			resourceType,
			id,
			err,
		)
	}

	var favorite models.Favorite = models.Favorite{
		Type:    resourceType,
		ID:      id,
		AddedAt: time.Now().UTC(),
	}

	err = service.store.Add(favorite)

	if err != nil {
		return fmt.Errorf(
			"impossible d'ajouter le favori : %w",
			err,
		)
	}

	return nil
}

// Remove supprime une ressource des favoris.
func (service *FavoriteService) Remove(resourceType string, id int) error {
	var err error = service.store.Remove(
		resourceType,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"impossible de supprimer le favori : %w",
			err,
		)
	}

	return nil
}

// ListByType retourne les favoris d'une catégorie.
func (service *FavoriteService) ListByType(resourceType string) ([]models.Favorite, error) {
	if !models.IsFavoriteType(resourceType) {
		return nil, fmt.Errorf(
			"type de favori invalide : %s",
			resourceType,
		)
	}

	var favorites []models.Favorite
	var err error

	favorites, err = service.store.List()

	if err != nil {
		return nil, err
	}

	var result []models.Favorite = make(
		[]models.Favorite,
		0,
	)

	for _, favorite := range favorites {
		if favorite.Type == resourceType {
			result = append(result, favorite)
		}
	}

	service.fillNames(result)
	return result, nil
}

// fillNames résout les noms depuis le catalogue une fois par catégorie.
// Une panne du catalogue laisse les références utilisables sans le nom.
func (service *FavoriteService) fillNames(favorites []models.Favorite) {
	namesByType := make(map[string]map[int]string)
	for i, favorite := range favorites {
		names, loaded := namesByType[favorite.Type]
		if !loaded {
			names = service.resourceNames(favorite.Type)
			namesByType[favorite.Type] = names
		}
		favorites[i].Name = names[favorite.ID]
	}
}

func (service *FavoriteService) resourceNames(resourceType string) map[int]string {
	names := make(map[int]string)
	switch resourceType {
	case models.FavoriteTypeRace:
		races, err := service.catalog.GetRaces()
		if err == nil {
			for _, race := range races {
				names[race.ID] = race.Name
			}
		}
	case models.FavoriteTypeClass:
		classes, err := service.catalog.GetClasses()
		if err == nil {
			for _, class := range classes {
				names[class.ID] = class.Name
			}
		}
	case models.FavoriteTypePet:
		pets, err := service.catalog.GetPets()
		if err == nil {
			for _, pet := range pets {
				names[pet.ID] = pet.Name
			}
		}
	}
	return names
}
