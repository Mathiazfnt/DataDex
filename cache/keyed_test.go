package cache

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewKeyedCache(t *testing.T) {
	tests := []struct {
		name     string
		ttl      time.Duration
		capacity int
		valid    bool
	}{
		{"valid", time.Minute, 512, true},
		{"minimum_capacity", time.Minute, 1, true},
		{"minimum_ttl", time.Nanosecond, 1, true},
		{"zero_ttl", 0, 10, false},
		{"negative_ttl", -time.Minute, 10, false},
		{"zero_capacity", time.Minute, 0, false},
		{"negative_capacity", time.Minute, -1, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cache, err := NewKeyedCache[int, string](
				test.ttl,
				test.capacity,
			)

			if !test.valid {
				if err == nil || cache != nil {
					t.Error("la configuration devait être refusée")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if cache == nil {
				t.Fatal("le cache devait être créé")
			}

			if cache.ttl != test.ttl ||
				cache.maxEntries != test.capacity {
				t.Error("configuration incorrecte")
			}

			if len(cache.entries) != 0 || len(cache.order) != 0 {
				t.Error("le cache doit initialement être vide")
			}
		})
	}
}

func TestKeyedCacheGetOrLoad(t *testing.T) {
	cache, err := NewKeyedCache[int, string](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount int

	load := func(key int) func() (string, error) {
		return func() (string, error) {
			loadCount++
			return fmt.Sprintf("data_%d", key), nil
		}
	}

	for _, key := range []int{1, 2, 1, 3, 2, 3} {
		result, err := cache.GetOrLoad(key, load(key))

		if err != nil {
			t.Fatal(err)
		}

		expected := fmt.Sprintf("data_%d", key)

		if result != expected {
			t.Errorf("attendu : %s, obtenu : %s", expected, result)
		}
	}

	if loadCount != 3 {
		t.Errorf("3 chargements attendus, obtenu : %d", loadCount)
	}

	if len(cache.entries) != 3 {
		t.Error("trois entrées étaient attendues")
	}
}

func TestKeyedCacheStringKeys(t *testing.T) {
	cache, err := NewKeyedCache[string, int](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	first, err := cache.GetOrLoad("race", func() (int, error) {
		return 1, nil
	})

	if err != nil {
		t.Fatal(err)
	}

	second, err := cache.GetOrLoad("class", func() (int, error) {
		return 2, nil
	})

	if err != nil {
		t.Fatal(err)
	}

	if first != 1 || second != 2 {
		t.Error("les clés doivent être indépendantes")
	}
}

func TestKeyedCacheNilLoader(t *testing.T) {
	cache, err := NewKeyedCache[int, string](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	result, err := cache.GetOrLoad(1, nil)

	if err == nil || result != "" {
		t.Error("un loader nil devait être refusé")
	}

	if len(cache.entries) != 0 {
		t.Error("aucune entrée ne devait être créée")
	}

	_, err = cache.GetOrLoad(1, func() (string, error) {
		return "valid", nil
	})

	if err != nil {
		t.Fatal(err)
	}

	result, err = cache.GetOrLoad(1, nil)

	if err == nil || result != "" {
		t.Error("le loader nil doit rester interdit")
	}
}

func TestKeyedCacheEvictionFIFO(t *testing.T) {
	cache, err := NewKeyedCache[int, int](time.Minute, 2)

	if err != nil {
		t.Fatal(err)
	}

	var loads int

	load := func(key int) func() (int, error) {
		return func() (int, error) {
			loads++
			return key, nil
		}
	}

	for _, key := range []int{1, 2, 1, 3} {
		result, err := cache.GetOrLoad(key, load(key))

		if err != nil || result != key {
			t.Fatalf("chargement incorrect : %d, %v", result, err)
		}
	}

	if loads != 3 {
		t.Errorf("3 chargements attendus, obtenu : %d", loads)
	}

	if len(cache.entries) != 2 {
		t.Error("la capacité maximale doit être respectée")
	}

	if _, exists := cache.entries[1]; exists {
		t.Error("la première clé devait être évincée")
	}

	if _, exists := cache.entries[2]; !exists {
		t.Error("la deuxième clé devait être conservée")
	}

	if _, exists := cache.entries[3]; !exists {
		t.Error("la troisième clé devait être présente")
	}

	_, err = cache.GetOrLoad(2, load(2))

	if err != nil {
		t.Fatal(err)
	}

	if loads != 3 {
		t.Error("la deuxième clé devait utiliser le cache")
	}

	_, err = cache.GetOrLoad(1, load(1))

	if err != nil {
		t.Fatal(err)
	}

	if loads != 4 {
		t.Error("la clé évincée devait être rechargée")
	}

	if _, exists := cache.entries[2]; exists {
		t.Error("la deuxième clé devait maintenant être évincée")
	}
}

func TestKeyedCacheCapacityOne(t *testing.T) {
	cache, err := NewKeyedCache[int, int](time.Minute, 1)

	if err != nil {
		t.Fatal(err)
	}

	for i := 1; i <= 100; i++ {
		result, err := cache.GetOrLoad(i, func() (int, error) {
			return i, nil
		})

		if err != nil || result != i {
			t.Fatalf("résultat incorrect : %d, %v", result, err)
		}

		if len(cache.entries) != 1 || len(cache.order) != 1 {
			t.Fatal("la capacité maximale est dépassée")
		}
	}
}

func TestKeyedCacheExpiration(t *testing.T) {
	cache, err := NewKeyedCache[int, int](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	var loads int

	loader := func() (int, error) {
		loads++
		return loads, nil
	}

	first, err := cache.GetOrLoad(1, loader)

	if err != nil || first != 1 {
		t.Fatalf("premier chargement incorrect : %d, %v", first, err)
	}

	second, err := cache.GetOrLoad(2, loader)

	if err != nil || second != 2 {
		t.Fatalf("deuxième chargement incorrect : %d, %v", second, err)
	}

	// Expiration forcée uniquement pour la première clé.
	entry := cache.entries[1]

	entry.mutex.Lock()
	entry.expiresAt = time.Now().Add(-time.Minute)
	entry.mutex.Unlock()

	result, err := cache.GetOrLoad(1, loader)

	if err != nil || result != 3 {
		t.Fatalf("renouvellement incorrect : %d, %v", result, err)
	}

	result, err = cache.GetOrLoad(2, loader)

	if err != nil || result != 2 {
		t.Fatalf("la deuxième clé devait rester valide : %d, %v", result, err)
	}

	if loads != 3 {
		t.Errorf("3 chargements attendus, obtenu : %d", loads)
	}
}

func TestKeyedCacheLoaderFailure(t *testing.T) {
	cache, err := NewKeyedCache[int, string](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	expectedError := errors.New("API indisponible")

	result, err := cache.GetOrLoad(1, func() (string, error) {
		return "partial", expectedError
	})

	if !errors.Is(err, expectedError) || result != "" {
		t.Error("l'erreur du loader doit être conservée")
	}

	result, err = cache.GetOrLoad(1, func() (string, error) {
		return "recovered", nil
	})

	if err != nil || result != "recovered" {
		t.Fatalf("nouvelle tentative incorrecte : %s, %v", result, err)
	}

	result, err = cache.GetOrLoad(1, func() (string, error) {
		return "unexpected", nil
	})

	if err != nil || result != "recovered" {
		t.Error("la donnée récupérée devait être mise en cache")
	}
}

func TestKeyedCacheInvalidate(t *testing.T) {
	cache, err := NewKeyedCache[int, int](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	var loads int

	loader := func() (int, error) {
		loads++
		return loads, nil
	}

	for _, key := range []int{1, 2, 3} {
		_, err := cache.GetOrLoad(key, loader)

		if err != nil {
			t.Fatal(err)
		}
	}

	cache.Invalidate()

	if len(cache.entries) != 0 || len(cache.order) != 0 {
		t.Error("toutes les entrées devaient être supprimées")
	}

	if cache.ttl != time.Minute || cache.maxEntries != 10 {
		t.Error("la configuration ne doit pas être modifiée")
	}

	for _, key := range []int{1, 2, 3} {
		_, err := cache.GetOrLoad(key, loader)

		if err != nil {
			t.Fatal(err)
		}
	}

	if loads != 6 {
		t.Errorf("6 chargements attendus, obtenu : %d", loads)
	}

	cache.Invalidate()
	cache.Invalidate()

	if len(cache.entries) != 0 {
		t.Error("le cache devait rester vide")
	}
}

func TestKeyedCacheConcurrentSameKey(t *testing.T) {
	cache, err := NewKeyedCache[int, string](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	var loads atomic.Int32
	var wg sync.WaitGroup

	const count = 50

	start := make(chan struct{})

	loader := func() (string, error) {
		loads.Add(1)
		time.Sleep(10 * time.Millisecond)
		return "data", nil
	}

	wg.Add(count)

	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()

			<-start

			result, err := cache.GetOrLoad(1, loader)

			if err != nil || result != "data" {
				t.Errorf("résultat concurrent incorrect : %s, %v", result, err)
			}
		}()
	}

	close(start)
	wg.Wait()

	if loads.Load() != 1 {
		t.Errorf("un chargement attendu, obtenu : %d", loads.Load())
	}
}

func TestKeyedCacheConcurrentDifferentKeys(t *testing.T) {
	cache, err := NewKeyedCache[int, int](time.Minute, 10)

	if err != nil {
		t.Fatal(err)
	}

	started := make(chan int, 2)
	release := make(chan struct{})

	var wg sync.WaitGroup

	wg.Add(2)

	for _, key := range []int{1, 2} {
		go func(key int) {
			defer wg.Done()

			result, err := cache.GetOrLoad(key, func() (int, error) {
				started <- key
				<-release
				return key, nil
			})

			if err != nil || result != key {
				t.Errorf("résultat incorrect : %d, %v", result, err)
			}
		}(key)
	}

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-timer.C:
			close(release)
			wg.Wait()
			t.Fatal("les clés différentes doivent pouvoir charger simultanément")
		}
	}

	close(release)
	wg.Wait()
}

func TestKeyedCacheConcurrentInvalidation(t *testing.T) {
	cache, err := NewKeyedCache[int, int](time.Minute, 20)

	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	const count = 25
	const iterations = 50

	start := make(chan struct{})

	wg.Add(count + 1)

	for i := 0; i < count; i++ {
		go func(key int) {
			defer wg.Done()

			<-start

			for j := 0; j < iterations; j++ {
				result, err := cache.GetOrLoad(key, func() (int, error) {
					return key, nil
				})

				if err != nil || result != key {
					t.Errorf("résultat incorrect : %d, %v", result, err)
					return
				}
			}
		}(i)
	}

	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < iterations; i++ {
			cache.Invalidate()
		}
	}()

	close(start)
	wg.Wait()

	cache.Invalidate()

	if len(cache.entries) != 0 || len(cache.order) != 0 {
		t.Error("le cache devait être vide")
	}
}
