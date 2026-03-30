package registry

import (
	"encoding/json"
	"net/http"

	"github.com/DeveshB-1/mcpx/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type API struct {
	store *store.Store
}

func New(s *store.Store) *API {
	return &API{store: s}
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			next.ServeHTTP(w, r)
		})
	})

	r.Get("/v1/servers", a.listServers)
	r.Get("/v1/servers/{name}", a.getServer)
	r.Post("/v1/servers", a.publishServer)
	r.Post("/v1/servers/{name}/star", a.starServer)
	r.Get("/v1/search", a.searchServers)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	return r
}

func (a *API) listServers(w http.ResponseWriter, r *http.Request) {
	servers, err := a.store.List()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(servers)
}

func (a *API) getServer(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	sv, err := a.store.Get(name)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if sv == nil {
		http.Error(w, "not found", 404)
		return
	}
	json.NewEncoder(w).Encode(sv)
}

func (a *API) publishServer(w http.ResponseWriter, r *http.Request) {
	var sv store.Server
	if err := json.NewDecoder(r.Body).Decode(&sv); err != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	if sv.Name == "" || sv.Image == "" {
		http.Error(w, "name and image are required", 400)
		return
	}
	if err := a.store.Publish(&sv); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sv)
}

func (a *API) starServer(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if err := a.store.Star(name); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) searchServers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	servers, err := a.store.Search(q)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if servers == nil {
		servers = []store.Server{}
	}
	json.NewEncoder(w).Encode(servers)
}
