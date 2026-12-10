package cache

import (
	"fmt"
	"sync"
	"time"
)

// KeyedCache associe une clé unique à une instance
// du cache générique.
type KeyedCache[K comparable, T any] struct {
	entries    map[K]*Cache[T]
	order      []K
	ttl        time.Duration
	maxEntries int
	mutex      sync.Mutex
}

// NewKeyedCache initialise un cache indexé
// avec une capacité maximale.
func NewKeyedCache[K comparable, T any](
	ttl time.Duration,
	maxEntries int,
) (*KeyedCache[K, T], error) {
	if ttl <= 0 {
		return nil, fmt.Errorf(
			"la durée de validité du cache doit être positive",
		)
	}

	if maxEntries <= 0 {
		return nil, fmt.Errorf(
			"la capacité maximale du cache doit être positive",
		)
	}

	var result *KeyedCache[K, T] = &KeyedCache[K, T]{
		entries:    make(map[K]*Cache[T]),
		order:      make([]K, 0, maxEntries),
		ttl:        ttl,
		maxEntries: maxEntries,
	}

	return result, nil
}

// getEntry retourne le cache associé à une clé.
// Si la clé n'existe pas, une nouvelle entrée est créée.
func (cache *KeyedCache[K, T]) getEntry(key K) (*Cache[T], error) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	var entry *Cache[T]
	var exists bool

	entry, exists = cache.entries[key]

	if exists {
		return entry, nil
	}

	var err error

	entry, err = NewCache[T](cache.ttl)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible d'initialiser une entrée du cache : %w",
			err,
		)
	}

	// Suppression de l'entrée la plus ancienne
	// lorsque la capacité maximale est atteinte.
	if len(cache.entries) >= cache.maxEntries {
		var oldestKey K = cache.order[0]

		delete(cache.entries, oldestKey)

		copy(cache.order, cache.order[1:])

		var zero K

		cache.order[len(cache.order)-1] = zero

		cache.order = cache.order[:len(cache.order)-1]
	}

	cache.entries[key] = entry
	cache.order = append(cache.order, key)

	return entry, nil
}

// GetOrLoad récupère les données associées à une clé
// ou exécute le loader lorsque le cache est indisponible.
func (cache *KeyedCache[K, T]) GetOrLoad(key K, loader func() (T, error)) (T, error) {
	var zero T

	if loader == nil {
		return zero, fmt.Errorf(
			"la fonction de chargement du cache ne peut pas être nil",
		)
	}

	var entry *Cache[T]
	var err error

	entry, err = cache.getEntry(key)

	if err != nil {
		return zero, err
	}

	return entry.GetOrLoad(loader)
}

// Invalidate supprime toutes les entrées du cache.
func (cache *KeyedCache[K, T]) Invalidate() {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	cache.entries = make(map[K]*Cache[T])
	cache.order = make([]K, 0, cache.maxEntries)
}
