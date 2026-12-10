package cache

import (
	"fmt"
	"sync"
	"time"
	"weak"
)

type Cache[T any] struct {
	value       T
	ttl         time.Duration
	expiresAt   time.Time
	expiration  *time.Timer
	initialized bool
	mutex       sync.Mutex
}

func NewCache[T any](ttl time.Duration) (*Cache[T], error) {
	if ttl <= 0 {
		return nil, fmt.Errorf("la durée de validité du cache doit être positive")
	}

	var cache *Cache[T] = &Cache[T]{
		ttl: ttl,
	}

	return cache, nil
}

func (cache *Cache[T]) GetOrLoad(loader func() (T, error)) (T, error) {
	var zero T

	if loader == nil {
		return zero, fmt.Errorf("la fonction de chargement du cache ne peut pas être nil")
	}

	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	var now time.Time = time.Now()

	if cache.initialized && now.Before(cache.expiresAt) {
		return cache.value, nil
	}
	cache.clearLocked()

	var value T
	var err error

	value, err = loader()

	if err != nil {
		return zero, fmt.Errorf("impossible de charger les données du cache : %w", err)
	}

	cache.value = value

	now = time.Now()

	cache.expiresAt = now.Add(cache.ttl)
	cache.initialized = true
	// Le minuteur ne doit pas garder en mémoire une entrée évincée.
	entry := weak.Make(cache)
	cache.expiration = time.AfterFunc(cache.ttl, func() {
		if current := entry.Value(); current != nil {
			current.purgeExpired()
		}
	})

	return cache.value, nil
}

func (cache *Cache[T]) Invalidate() {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	cache.clearLocked()
}

func (cache *Cache[T]) purgeExpired() {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	if cache.initialized && !time.Now().Before(cache.expiresAt) {
		cache.clearLocked()
	}
}

func (cache *Cache[T]) clearLocked() {
	if cache.expiration != nil {
		cache.expiration.Stop()
		cache.expiration = nil
	}
	var zero T

	cache.value = zero
	cache.expiresAt = time.Time{}
	cache.initialized = false
}
