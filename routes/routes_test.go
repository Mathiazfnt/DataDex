package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRouterRegistersPublicRoutes(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		method string
		marker string
	}{
		{name: "home", path: "/", method: http.MethodGet, marker: "home"},
		{name: "races index", path: "/races", method: http.MethodGet, marker: "races"},
		{name: "race detail", path: "/races/detail/123", method: http.MethodGet, marker: "race-detail"},
		{name: "classes index", path: "/classes", method: http.MethodGet, marker: "classes"},
		{name: "class detail", path: "/classes/detail/4", method: http.MethodGet, marker: "class-detail"},
		{name: "pets index", path: "/pets", method: http.MethodGet, marker: "pets"},
		{name: "pet detail", path: "/pets/detail/42", method: http.MethodGet, marker: "pet-detail"},
		{name: "search", path: "/search?q=human", method: http.MethodGet, marker: "search"},
		{name: "favorites", path: "/favorites", method: http.MethodGet, marker: "favorites"},
		{name: "about", path: "/about", method: http.MethodGet, marker: "about"},
		{name: "privacy", path: "/privacy", method: http.MethodGet, marker: "privacy"},
	}

	markerHandler := func(marker string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(marker))
		})
	}

	handlers := Handlers{
		Home:        markerHandler("home"),
		Races:       markerHandler("races"),
		RaceDetail:  markerHandler("race-detail"),
		Classes:     markerHandler("classes"),
		ClassDetail: markerHandler("class-detail"),
		Pets:        markerHandler("pets"),
		PetDetail:   markerHandler("pet-detail"),
		Search:      markerHandler("search"),
		Favorites:   markerHandler("favorites"),
		About:       markerHandler("about"),
		Privacy:     markerHandler("privacy"),
		NotFound: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.NotFound(w, nil)
		}),
	}

	mux := NewRouter(handlers)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if rec.Body.String() != tt.marker {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tt.marker)
			}
		})
	}
}

func TestNewRouterRegisterFavoritePostRoutes(t *testing.T) {
	mux := NewRouter(Handlers{
		Home: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.NotFound(w, nil)
		}),
		AddFavorite: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Fatalf("method = %s, want POST", r.Method)
			}
			w.WriteHeader(http.StatusCreated)
		}),
		RemoveFavorite: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Fatalf("method = %s, want POST", r.Method)
			}
			w.WriteHeader(http.StatusNoContent)
		}),
	})

	tests := []struct {
		path   string
		status int
	}{
		{path: "/favorites/add", status: http.StatusCreated},
		{path: "/favorites/remove", status: http.StatusNoContent},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodPost, tt.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tt.status {
			t.Errorf("POST %s status = %d, want %d", tt.path, rec.Code, tt.status)
		}
	}
}

func TestNewRouterRegistersStaticAndNotFoundRoutes(t *testing.T) {
	mux := NewRouter(Handlers{
		Static: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(r.URL.Path))
		}),
		NotFound: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("not-found"))
		}),
	})

	staticRequest := httptest.NewRequest(http.MethodGet, "/static/css/style.css", nil)
	staticResponse := httptest.NewRecorder()
	mux.ServeHTTP(staticResponse, staticRequest)
	if staticResponse.Code != http.StatusOK {
		t.Fatalf("GET /static/css/style.css status = %d, want %d", staticResponse.Code, http.StatusOK)
	}

	missingRequest := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	missingResponse := httptest.NewRecorder()
	mux.ServeHTTP(missingResponse, missingRequest)
	if missingResponse.Code != http.StatusNotFound {
		t.Fatalf("GET /does-not-exist status = %d, want %d", missingResponse.Code, http.StatusNotFound)
	}
}
