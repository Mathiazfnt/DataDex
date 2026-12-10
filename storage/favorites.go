package storage

import (
	"DataDex/models"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxFavoritesFileSize int64 = 4 * 1024 * 1024

// FavoriteStore gère le stockage persistant
// des favoris dans un fichier JSON.
type FavoriteStore struct {
	path  string
	mutex sync.Mutex
}

// NewFavoriteStore initialise le stockage des favoris.
func NewFavoriteStore(path string) (*FavoriteStore, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf(
			"le chemin du fichier des favoris ne peut pas être vide",
		)
	}

	var store *FavoriteStore = &FavoriteStore{
		path: filepath.Clean(path),
	}

	return store, nil
}

// validateFavoriteIdentity vérifie le type
// et l'identifiant d'une ressource.
func validateFavoriteIdentity(resourceType string, id int) error {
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

	return nil
}

// validateFavorite vérifie l'intégrité d'un favori.
func validateFavorite(favorite models.Favorite) error {
	var err error = validateFavoriteIdentity(
		favorite.Type,
		favorite.ID,
	)

	if err != nil {
		return err
	}

	if strings.TrimSpace(favorite.Name) == "" {
		return fmt.Errorf(
			"le nom du favori ne peut pas être vide",
		)
	}

	return nil
}

// readLocked lit le fichier JSON des favoris.
// Le mutex doit être verrouillé avant son appel.
func (store *FavoriteStore) readLocked() ([]models.Favorite, error) {
	var file *os.File
	var err error

	file, err = os.Open(store.path)

	if os.IsNotExist(err) {
		return []models.Favorite{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'ouvrir le fichier des favoris : %w",
			err,
		)
	}

	defer file.Close()

	var reader io.Reader = io.LimitReader(
		file,
		maxFavoritesFileSize+1,
	)

	var data []byte

	data, err = io.ReadAll(reader)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de lire le fichier des favoris : %w",
			err,
		)
	}

	if int64(len(data)) > maxFavoritesFileSize {
		return nil, fmt.Errorf(
			"le fichier des favoris dépasse la taille maximale autorisée",
		)
	}

	var favorites []models.Favorite

	err = json.Unmarshal(data, &favorites)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de décoder le fichier des favoris : %w",
			err,
		)
	}

	if favorites == nil {
		return nil, fmt.Errorf(
			"le fichier des favoris doit contenir un tableau JSON",
		)
	}

	type favoriteKey struct {
		resourceType string
		id           int
	}

	var seenKeys map[favoriteKey]bool = make(
		map[favoriteKey]bool,
		len(favorites),
	)

	for index, favorite := range favorites {
		err = validateFavorite(favorite)

		if err != nil {
			return nil, fmt.Errorf(
				"favori invalide à l'index %d : %w",
				index,
				err,
			)
		}

		var key favoriteKey = favoriteKey{
			resourceType: favorite.Type,
			id:           favorite.ID,
		}

		if seenKeys[key] {
			return nil, fmt.Errorf(
				"favori dupliqué dans le fichier : %s/%d",
				favorite.Type,
				favorite.ID,
			)
		}

		seenKeys[key] = true
	}

	return favorites, nil
}

// writeLocked enregistre les favoris dans un fichier
// temporaire avant de remplacer le fichier principal.
// Le mutex doit être verrouillé avant son appel.
func (store *FavoriteStore) writeLocked(favorites []models.Favorite) error {
	if favorites == nil {
		favorites = []models.Favorite{}
	}

	var data []byte
	var err error

	data, err = json.MarshalIndent(
		favorites,
		"",
		"    ",
	)

	if err != nil {
		return fmt.Errorf(
			"impossible d'encoder les favoris : %w",
			err,
		)
	}

	data = append(data, '\n')

	if int64(len(data)) > maxFavoritesFileSize {
		return fmt.Errorf(
			"le fichier des favoris dépasserait la taille maximale autorisée",
		)
	}

	var directory string = filepath.Dir(store.path)

	err = os.MkdirAll(directory, 0700)

	if err != nil {
		return fmt.Errorf(
			"impossible de créer le dossier des favoris : %w",
			err,
		)
	}

	var tempFile *os.File

	tempFile, err = os.CreateTemp(
		directory,
		".favorites-*.tmp",
	)

	if err != nil {
		return fmt.Errorf(
			"impossible de créer le fichier temporaire : %w",
			err,
		)
	}

	var tempPath string = tempFile.Name()

	// Nettoyage du fichier temporaire en cas d'erreur.
	defer os.Remove(tempPath)
	defer tempFile.Close()

	var written int

	written, err = tempFile.Write(data)

	if err != nil {
		return fmt.Errorf(
			"impossible d'écrire les favoris : %w",
			err,
		)
	}

	if written != len(data) {
		return fmt.Errorf(
			"écriture incomplète du fichier des favoris",
		)
	}

	err = tempFile.Sync()

	if err != nil {
		return fmt.Errorf(
			"impossible de synchroniser les favoris : %w",
			err,
		)
	}

	err = tempFile.Close()

	if err != nil {
		return fmt.Errorf(
			"impossible de fermer le fichier temporaire : %w",
			err,
		)
	}

	err = os.Rename(tempPath, store.path)

	if err != nil {
		return fmt.Errorf(
			"impossible de remplacer le fichier des favoris : %w",
			err,
		)
	}

	return nil
}

// List retourne l'ensemble des favoris enregistrés.
func (store *FavoriteStore) List() ([]models.Favorite, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	return store.readLocked()
}

// Contains vérifie si une ressource est déjà enregistrée.
func (store *FavoriteStore) Contains(resourceType string, id int) (bool, error) {
	var err error = validateFavoriteIdentity(
		resourceType,
		id,
	)

	if err != nil {
		return false, err
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	var favorites []models.Favorite

	favorites, err = store.readLocked()

	if err != nil {
		return false, err
	}

	for _, favorite := range favorites {
		if favorite.Type == resourceType &&
			favorite.ID == id {
			return true, nil
		}
	}

	return false, nil
}

// Add ajoute un favori.
// Un favori déjà présent n'est pas ajouté une deuxième fois.
func (store *FavoriteStore) Add(favorite models.Favorite) error {
	var err error = validateFavorite(favorite)

	if err != nil {
		return err
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	var favorites []models.Favorite

	favorites, err = store.readLocked()

	if err != nil {
		return err
	}

	for _, existing := range favorites {
		if existing.Type == favorite.Type &&
			existing.ID == favorite.ID {
			return nil
		}
	}

	if favorite.AddedAt.IsZero() {
		favorite.AddedAt = time.Now().UTC()
	}

	favorites = append(favorites, favorite)

	return store.writeLocked(favorites)
}

// Remove supprime un favori.
// Une ressource absente ne provoque pas d'erreur.
func (store *FavoriteStore) Remove(resourceType string, id int) error {
	var err error = validateFavoriteIdentity(
		resourceType,
		id,
	)

	if err != nil {
		return err
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	var favorites []models.Favorite

	favorites, err = store.readLocked()

	if err != nil {
		return err
	}

	for index, favorite := range favorites {
		if favorite.Type == resourceType &&
			favorite.ID == id {
			favorites = append(
				favorites[:index],
				favorites[index+1:]...,
			)

			return store.writeLocked(favorites)
		}
	}

	return nil
}
