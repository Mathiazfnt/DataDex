package cache

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestNewCache vérifie la création du cache
// et la validation de sa durée de validité.
func TestNewCache(t *testing.T) {
	type testCase struct {
		name          string
		ttl           time.Duration
		expectedError bool
	}

	tests := []testCase{
		{"valid_ttl", 30 * time.Minute, false},
		{"short_ttl", time.Second, false},
		{"minimum_ttl", time.Nanosecond, false},
		{"zero_ttl", 0, true},
		{"negative_ttl", -time.Minute, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cache, err := NewCache[string](test.ttl)

			if test.expectedError {
				if err == nil {
					t.Error("une erreur était attendue")
				}

				if cache != nil {
					t.Error("aucun cache ne devait être créé")
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if cache == nil {
				t.Fatal("le cache aurait dû être créé")
			}

			if cache.ttl != test.ttl {
				t.Errorf(
					"TTL attendu : %v, obtenu : %v",
					test.ttl,
					cache.ttl,
				)
			}

			if cache.initialized {
				t.Error("le cache ne doit pas être initialisé")
			}

			if !cache.expiresAt.IsZero() {
				t.Error("la date d'expiration doit être vide")
			}

			if cache.value != "" {
				t.Error("la valeur initiale doit être vide")
			}
		})
	}
}

// TestCacheGetOrLoad vérifie le premier chargement,
// la réutilisation et le renouvellement des données.
func TestCacheGetOrLoad(t *testing.T) {
	cache, err := NewCache[string](30 * time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount int

	loader := func() (string, error) {
		loadCount++

		return fmt.Sprintf("data_%d", loadCount), nil
	}

	// Premier chargement.
	before := time.Now()

	firstValue, err := cache.GetOrLoad(loader)

	after := time.Now()

	if err != nil {
		t.Fatalf("échec du premier chargement : %v", err)
	}

	if firstValue != "data_1" {
		t.Errorf("valeur incorrecte : %s", firstValue)
	}

	if loadCount != 1 {
		t.Errorf("un chargement attendu, obtenu : %d", loadCount)
	}

	if !cache.initialized {
		t.Error("le cache devrait être initialisé")
	}

	if cache.value != firstValue {
		t.Error("la valeur enregistrée est incorrecte")
	}

	minExpiration := before.Add(cache.ttl)
	maxExpiration := after.Add(cache.ttl)

	if cache.expiresAt.Before(minExpiration) ||
		cache.expiresAt.After(maxExpiration) {
		t.Error("date d'expiration incorrecte")
	}

	previousExpiration := cache.expiresAt

	// Réutilisation du cache.
	secondValue, err := cache.GetOrLoad(loader)

	if err != nil {
		t.Fatalf("échec de la réutilisation : %v", err)
	}

	if secondValue != firstValue {
		t.Error("la valeur existante devait être réutilisée")
	}

	if loadCount != 1 {
		t.Error("le loader a été exécuté inutilement")
	}

	if !cache.expiresAt.Equal(previousExpiration) {
		t.Error("la réutilisation ne doit pas prolonger le TTL")
	}

	// Simulation de l'expiration.
	cache.expiresAt = time.Now().Add(-time.Minute)

	thirdValue, err := cache.GetOrLoad(loader)

	if err != nil {
		t.Fatalf("échec du renouvellement : %v", err)
	}

	if thirdValue != "data_2" {
		t.Errorf("valeur attendue : data_2, obtenue : %s", thirdValue)
	}

	if loadCount != 2 {
		t.Errorf("deux chargements attendus, obtenu : %d", loadCount)
	}

	if cache.value != thirdValue {
		t.Error("la nouvelle valeur n'a pas été enregistrée")
	}

	if !cache.expiresAt.After(time.Now()) {
		t.Error("la date d'expiration devait être renouvelée")
	}
}

// TestCacheNilLoader vérifie qu'un loader nil est refusé,
// même lorsque le cache contient déjà des données.
func TestCacheNilLoader(t *testing.T) {
	cache, err := NewCache[string](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	value, err := cache.GetOrLoad(nil)

	if err == nil {
		t.Fatal("une erreur était attendue")
	}

	if value != "" {
		t.Error("une valeur vide était attendue")
	}

	if cache.initialized {
		t.Error("le cache ne devait pas être initialisé")
	}

	value, err = cache.GetOrLoad(func() (string, error) {
		return "valid_data", nil
	})

	if err != nil {
		t.Fatal(err)
	}

	previousExpiration := cache.expiresAt

	value, err = cache.GetOrLoad(nil)

	if err == nil {
		t.Fatal("un loader nil devait être refusé")
	}

	if value != "" {
		t.Error("une valeur vide était attendue")
	}

	if cache.value != "valid_data" {
		t.Error("les données existantes ne doivent pas être modifiées")
	}

	if !cache.expiresAt.Equal(previousExpiration) {
		t.Error("la date d'expiration ne doit pas être modifiée")
	}
}

// TestCacheInitialLoadFailure vérifie qu'un premier
// chargement échoué ne modifie pas le cache.
func TestCacheInitialLoadFailure(t *testing.T) {
	cache, err := NewCache[string](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	expectedError := errors.New("serveur indisponible")

	value, err := cache.GetOrLoad(func() (string, error) {
		return "partial_data", expectedError
	})

	if !errors.Is(err, expectedError) {
		t.Errorf("erreur inattendue : %v", err)
	}

	if value != "" {
		t.Error("aucune donnée ne devait être retournée")
	}

	if cache.value != "" {
		t.Error("les données partielles ne doivent pas être enregistrées")
	}

	if cache.initialized {
		t.Error("le cache ne devait pas être initialisé")
	}

	if !cache.expiresAt.IsZero() {
		t.Error("la date d'expiration devait rester vide")
	}

	// Nouvelle tentative après l'échec.
	value, err = cache.GetOrLoad(func() (string, error) {
		return "recovered_data", nil
	})

	if err != nil {
		t.Fatalf("la nouvelle tentative devait réussir : %v", err)
	}

	if value != "recovered_data" {
		t.Errorf("valeur incorrecte : %s", value)
	}

	if !cache.initialized {
		t.Error("le cache devrait être initialisé")
	}
}

// TestCacheRefreshFailure vérifie la purge même si le rechargement échoue.
func TestCacheRefreshFailure(t *testing.T) {
	cache, err := NewCache[string](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	_, err = cache.GetOrLoad(func() (string, error) {
		return "initial_data", nil
	})

	if err != nil {
		t.Fatal(err)
	}

	cache.expiresAt = time.Now().Add(-time.Minute)

	expectedError := errors.New("API indisponible")

	value, err := cache.GetOrLoad(func() (string, error) {
		return "partial_data", expectedError
	})

	if !errors.Is(err, expectedError) {
		t.Errorf("erreur inattendue : %v", err)
	}

	if value != "" {
		t.Error("les données expirées ne doivent pas être retournées")
	}

	if cache.value != "" || !cache.expiresAt.IsZero() || cache.initialized {
		t.Error("l'ancienne valeur expirée devait être libérée")
	}

	// Nouvelle tentative de renouvellement.
	value, err = cache.GetOrLoad(func() (string, error) {
		return "new_data", nil
	})

	if err != nil {
		t.Fatalf("le renouvellement devait réussir : %v", err)
	}

	if value != "new_data" {
		t.Errorf("valeur incorrecte : %s", value)
	}

	if cache.value != "new_data" {
		t.Error("les nouvelles données doivent être enregistrées")
	}

	if !cache.expiresAt.After(time.Now()) {
		t.Error("la date d'expiration devait être renouvelée")
	}
}

// TestCacheInvalidate vérifie la suppression des données
// et le rechargement après invalidation.
func TestCacheInvalidate(t *testing.T) {
	const ttl = 30 * time.Minute

	cache, err := NewCache[string](ttl)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount int

	loader := func() (string, error) {
		loadCount++

		return fmt.Sprintf("data_%d", loadCount), nil
	}

	_, err = cache.GetOrLoad(loader)

	if err != nil {
		t.Fatal(err)
	}

	cache.Invalidate()

	if cache.initialized {
		t.Error("le cache ne doit plus être initialisé")
	}

	if cache.value != "" {
		t.Error("la valeur du cache devait être supprimée")
	}

	if !cache.expiresAt.IsZero() {
		t.Error("la date d'expiration devait être supprimée")
	}

	if cache.ttl != ttl {
		t.Error("le TTL ne doit pas être modifié")
	}

	value, err := cache.GetOrLoad(loader)

	if err != nil {
		t.Fatal(err)
	}

	if value != "data_2" {
		t.Errorf("valeur attendue : data_2, obtenue : %s", value)
	}

	if loadCount != 2 {
		t.Errorf("deux chargements attendus, obtenu : %d", loadCount)
	}
}

// TestCacheInvalidateEmpty vérifie qu'il est possible
// d'invalider plusieurs fois un cache vide.
func TestCacheInvalidateEmpty(t *testing.T) {
	cache, err := NewCache[int](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	cache.Invalidate()
	cache.Invalidate()

	if cache.initialized {
		t.Error("le cache doit rester non initialisé")
	}

	if cache.value != 0 {
		t.Error("la valeur doit rester égale à zéro")
	}

	if !cache.expiresAt.IsZero() {
		t.Error("la date d'expiration doit rester vide")
	}

	if cache.ttl != time.Minute {
		t.Error("le TTL ne doit pas être modifié")
	}
}

// TestCacheZeroValue vérifie qu'une valeur zéro
// constitue une donnée valide pouvant être mise en cache.
func TestCacheZeroValue(t *testing.T) {
	cache, err := NewCache[int](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount int

	loader := func() (int, error) {
		loadCount++

		return 0, nil
	}

	for i := 0; i < 5; i++ {
		value, err := cache.GetOrLoad(loader)

		if err != nil {
			t.Fatal(err)
		}

		if value != 0 {
			t.Errorf("valeur attendue : 0, obtenue : %d", value)
		}
	}

	if loadCount != 1 {
		t.Errorf("un chargement attendu, obtenu : %d", loadCount)
	}

	if !cache.initialized {
		t.Error("une valeur zéro doit pouvoir être mise en cache")
	}
}

// TestCacheNilSlice vérifie qu'un slice nil
// peut être enregistré comme une valeur valide.
func TestCacheNilSlice(t *testing.T) {
	cache, err := NewCache[[]string](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount int

	loader := func() ([]string, error) {
		loadCount++

		return nil, nil
	}

	for i := 0; i < 5; i++ {
		value, err := cache.GetOrLoad(loader)

		if err != nil {
			t.Fatal(err)
		}

		if value != nil {
			t.Error("un slice nil était attendu")
		}
	}

	if loadCount != 1 {
		t.Errorf("un chargement attendu, obtenu : %d", loadCount)
	}

	if !cache.initialized {
		t.Error("le cache devrait être initialisé")
	}
}

// TestCacheSlice vérifie la compatibilité du cache
// avec un slice de structures.
func TestCacheSlice(t *testing.T) {
	type resource struct {
		ID   int
		Name string
	}

	cache, err := NewCache[[]resource](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	expected := []resource{
		{ID: 1, Name: "Humain"},
		{ID: 2, Name: "Orc"},
		{ID: 24, Name: "Pandaren"},
	}

	var loadCount int

	loader := func() ([]resource, error) {
		loadCount++

		return expected, nil
	}

	for i := 0; i < 5; i++ {
		result, err := cache.GetOrLoad(loader)

		if err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(result, expected) {
			t.Errorf(
				"données attendues : %+v, obtenues : %+v",
				expected,
				result,
			)
		}
	}

	if loadCount != 1 {
		t.Errorf("un chargement attendu, obtenu : %d", loadCount)
	}
}

// TestCacheTTLAfterLoading vérifie que le TTL commence
// après la récupération complète des données.
func TestCacheTTLAfterLoading(t *testing.T) {
	const ttl = 30 * time.Minute

	cache, err := NewCache[string](ttl)

	if err != nil {
		t.Fatal(err)
	}

	var loadingFinishedAt time.Time

	loader := func() (string, error) {
		time.Sleep(50 * time.Millisecond)

		loadingFinishedAt = time.Now()

		return "loaded_data", nil
	}

	value, err := cache.GetOrLoad(loader)

	after := time.Now()

	if err != nil {
		t.Fatal(err)
	}

	if value != "loaded_data" {
		t.Error("valeur incorrecte")
	}

	minExpiration := loadingFinishedAt.Add(ttl)
	maxExpiration := after.Add(ttl)

	if cache.expiresAt.Before(minExpiration) {
		t.Error("le TTL ne doit pas commencer avant la fin du chargement")
	}

	if cache.expiresAt.After(maxExpiration) {
		t.Error("la date d'expiration dépasse le TTL attendu")
	}
}

// TestCacheIndependentInstances vérifie que plusieurs
// instances de cache ne partagent pas leurs données.
func TestCacheIndependentInstances(t *testing.T) {
	firstCache, err := NewCache[string](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	secondCache, err := NewCache[string](time.Hour)

	if err != nil {
		t.Fatal(err)
	}

	firstValue, err := firstCache.GetOrLoad(func() (string, error) {
		return "races", nil
	})

	if err != nil {
		t.Fatal(err)
	}

	secondValue, err := secondCache.GetOrLoad(func() (string, error) {
		return "classes", nil
	})

	if err != nil {
		t.Fatal(err)
	}

	if firstValue != "races" || secondValue != "classes" {
		t.Error("les valeurs des deux caches sont incorrectes")
	}

	firstCache.Invalidate()

	if firstCache.initialized {
		t.Error("le premier cache devait être invalidé")
	}

	if !secondCache.initialized {
		t.Error("le second cache ne devait pas être invalidé")
	}

	if secondCache.value != "classes" {
		t.Error("les données du second cache ont été modifiées")
	}

	if firstCache.ttl != time.Minute {
		t.Error("TTL du premier cache incorrect")
	}

	if secondCache.ttl != time.Hour {
		t.Error("TTL du second cache incorrect")
	}
}

// TestCacheConcurrentAccess vérifie que 25 appels
// concurrents ne déclenchent qu'un seul chargement.
func TestCacheConcurrentAccess(t *testing.T) {
	cache, err := NewCache[string](30 * time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount atomic.Int32

	loader := func() (string, error) {
		count := loadCount.Add(1)

		time.Sleep(10 * time.Millisecond)

		return fmt.Sprintf("data_%d", count), nil
	}

	const goroutineCount = 25

	runConcurrent := func(expectedValue string, expectedCount int32) {
		t.Helper()

		var wg sync.WaitGroup

		start := make(chan struct{})

		wg.Add(goroutineCount)

		for i := 0; i < goroutineCount; i++ {
			go func() {
				defer wg.Done()

				<-start

				value, err := cache.GetOrLoad(loader)

				if err != nil {
					t.Errorf("erreur concurrente : %v", err)
					return
				}

				if value != expectedValue {
					t.Errorf(
						"valeur attendue : %s, obtenue : %s",
						expectedValue,
						value,
					)
				}
			}()
		}

		close(start)

		wg.Wait()

		if loadCount.Load() != expectedCount {
			t.Errorf(
				"chargements attendus : %d, obtenus : %d",
				expectedCount,
				loadCount.Load(),
			)
		}
	}

	// Premier chargement concurrent.
	runConcurrent("data_1", 1)

	// Réutilisation concurrente du cache.
	runConcurrent("data_1", 1)

	// Expiration simulée.
	cache.mutex.Lock()

	cache.expiresAt = time.Now().Add(-time.Minute)

	cache.mutex.Unlock()

	// Renouvellement concurrent.
	runConcurrent("data_2", 2)

	// Invalidation puis nouveau chargement.
	cache.Invalidate()

	runConcurrent("data_3", 3)
}

// TestCacheConcurrentInvalidation vérifie que les accès
// concurrents et les invalidations ne provoquent pas de data race.
func TestCacheConcurrentInvalidation(t *testing.T) {
	cache, err := NewCache[int](time.Minute)

	if err != nil {
		t.Fatal(err)
	}

	var loadCount atomic.Int32
	var wg sync.WaitGroup

	loader := func() (int, error) {
		return int(loadCount.Add(1)), nil
	}

	const goroutineCount = 25
	const iterations = 50

	start := make(chan struct{})

	wg.Add(goroutineCount * 2)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			<-start

			for j := 0; j < iterations; j++ {
				value, err := cache.GetOrLoad(loader)

				if err != nil {
					t.Errorf("erreur inattendue : %v", err)
					return
				}

				if value <= 0 {
					t.Error("une valeur positive était attendue")
				}
			}
		}()

		go func() {
			defer wg.Done()

			<-start

			for j := 0; j < iterations; j++ {
				cache.Invalidate()
			}
		}()
	}

	close(start)

	wg.Wait()

	// Vérification du fonctionnement après les accès concurrents.
	cache.Invalidate()

	value, err := cache.GetOrLoad(loader)

	if err != nil {
		t.Fatal(err)
	}

	if value <= 0 {
		t.Error("le cache ne fonctionne plus correctement")
	}

	if !cache.initialized {
		t.Error("le cache devrait être initialisé")
	}

	if cache.value != value {
		t.Error("la valeur enregistrée est incorrecte")
	}

	if !cache.expiresAt.After(time.Now()) {
		t.Error("la date d'expiration est incorrecte")
	}
}

func TestCachePurgesExpiredValueWithoutRead(t *testing.T) {
	cache, err := NewCache[string](10 * time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Invalidate)
	if _, err := cache.GetOrLoad(func() (string, error) { return "donnée", nil }); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		cache.mutex.Lock()
		purged := !cache.initialized && cache.value == ""
		cache.mutex.Unlock()
		if purged {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("le cache devait libérer la valeur sans nouvelle lecture")
}
