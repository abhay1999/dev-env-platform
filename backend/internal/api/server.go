package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/abhaychaurasiya/devctl-backend/internal/api/handlers"
	"github.com/abhaychaurasiya/devctl-backend/internal/api/middleware"
	k8sclient "github.com/abhaychaurasiya/devctl-backend/internal/k8s"
	"github.com/abhaychaurasiya/devctl-backend/internal/templates"
)

// NewRouter wires up all routes and returns the http.Handler.
func NewRouter(k8s *k8sclient.Client) http.Handler {
	loader := templates.NewLoader()
	renderer := templates.NewRenderer(loader)
	h := &handlers.Handler{
		K8s:      k8s,
		Loader:   loader,
		Renderer: renderer,
	}

	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.Auth)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/templates", h.ListTemplates)
		r.Post("/environments", h.CreateEnvironment)
		r.Delete("/environments/{name}", h.DeleteEnvironment)
		r.Get("/environments/{name}/status", h.GetEnvironmentStatus)
	})

	return r
}
