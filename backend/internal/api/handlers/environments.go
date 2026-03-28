package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abhaychaurasiya/devctl-backend/internal/models"
	"github.com/abhaychaurasiya/devctl-backend/internal/templates"
)

// K8sBackend abstracts the Kubernetes operations used by handlers.
type K8sBackend interface {
	CreateNamespace(ctx context.Context, name, username, template string, expiresAt time.Time) error
	DeleteNamespace(ctx context.Context, name string) error
	GetEnvironmentStatus(ctx context.Context, namespace string) (*models.EnvironmentStatusResponse, error)
	ApplyResourceQuota(ctx context.Context, namespace string, manifest []byte) error
	ApplyConfigMap(ctx context.Context, namespace string, manifest []byte) error
	ApplyService(ctx context.Context, namespace string, manifest []byte) error
	ApplyDeployment(ctx context.Context, namespace string, manifest []byte) error
	ApplyIngress(ctx context.Context, namespace string, manifest []byte) error
	ApplyPVC(ctx context.Context, namespace string, manifest []byte) error
}

// Handler holds shared dependencies for all HTTP handlers.
type Handler struct {
	K8s      K8sBackend
	Loader   *templates.Loader
	Renderer *templates.Renderer
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}$`)

// CreateEnvironment handles POST /api/v1/environments.
// Returns 202 Accepted immediately; provisioning happens in-request (sync for simplicity).
func (h *Handler) CreateEnvironment(w http.ResponseWriter, r *http.Request) {
	var req models.CreateEnvRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate inputs
	if !validName.MatchString(req.Username) {
		http.Error(w, "username must be lowercase alphanumeric (max 30 chars)", http.StatusBadRequest)
		return
	}
	if !h.Loader.TemplateExists(req.Template) {
		http.Error(w, fmt.Sprintf("template %q not found", req.Template), http.StatusNotFound)
		return
	}
	if req.TTL == "" {
		req.TTL = "30m"
	}

	vars, err := templates.BuildVars(req.Username, req.Template, req.TTL)
	if err != nil {
		http.Error(w, "invalid TTL: "+err.Error(), http.StatusBadRequest)
		return
	}

	expiresAt, err := parseExpiry(req.TTL)
	if err != nil {
		http.Error(w, "invalid TTL: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	// Create namespace with TTL annotation
	if err := h.K8s.CreateNamespace(ctx, vars.Namespace, req.Username, req.Template, expiresAt); err != nil {
		http.Error(w, "failed to create namespace: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Render all template manifests
	rendered, err := h.Renderer.RenderTemplate(req.Template, vars)
	if err != nil {
		http.Error(w, "failed to render templates: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Apply rendered manifests in dependency order:
	// pvc -> resourcequota -> configmaps -> services -> deployments -> ingress
	for _, path := range orderedKeys(rendered) {
		manifest := rendered[path]
		base := filepath.Base(path)
		switch {
		case strings.Contains(base, "pvc"):
			if err := h.K8s.ApplyPVC(ctx, vars.Namespace, manifest); err != nil {
				http.Error(w, "failed to apply pvc: "+err.Error(), http.StatusInternalServerError)
				return
			}
		case strings.Contains(base, "resourcequota"):
			if err := h.K8s.ApplyResourceQuota(ctx, vars.Namespace, manifest); err != nil {
				http.Error(w, "failed to apply resourcequota: "+err.Error(), http.StatusInternalServerError)
				return
			}
		case strings.Contains(base, "configmap"):
			if err := h.K8s.ApplyConfigMap(ctx, vars.Namespace, manifest); err != nil {
				http.Error(w, "failed to apply configmap: "+err.Error(), http.StatusInternalServerError)
				return
			}
		case strings.Contains(base, "service"):
			if err := h.K8s.ApplyService(ctx, vars.Namespace, manifest); err != nil {
				http.Error(w, "failed to apply service: "+err.Error(), http.StatusInternalServerError)
				return
			}
		case strings.Contains(base, "deployment"):
			if err := h.K8s.ApplyDeployment(ctx, vars.Namespace, manifest); err != nil {
				http.Error(w, "failed to apply deployment: "+err.Error(), http.StatusInternalServerError)
				return
			}
		case strings.Contains(base, "ingress"):
			if err := h.K8s.ApplyIngress(ctx, vars.Namespace, manifest); err != nil {
				http.Error(w, "failed to apply ingress: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}

	resp := models.CreateEnvResponse{
		Name:      vars.EnvName,
		Namespace: vars.Namespace,
		Status:    string(models.StatusProvisioning),
		URL:       "http://" + vars.IngressHost,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(resp)
}

// DeleteEnvironment handles DELETE /api/v1/environments/{name}.
func (h *Handler) DeleteEnvironment(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if name == "" {
		http.Error(w, "missing environment name", http.StatusBadRequest)
		return
	}

	namespace := nameToNamespace(name)
	if err := h.K8s.DeleteNamespace(r.Context(), namespace); err != nil {
		http.Error(w, "failed to delete environment: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetEnvironmentStatus handles GET /api/v1/environments/{name}/status.
func (h *Handler) GetEnvironmentStatus(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if name == "" {
		http.Error(w, "missing environment name", http.StatusBadRequest)
		return
	}

	namespace := nameToNamespace(name)
	status, err := h.K8s.GetEnvironmentStatus(r.Context(), namespace)
	if err != nil {
		http.Error(w, "failed to get status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// nameToNamespace derives the k8s namespace from an environment name.
// Accepts both "dev-username" and "username-template" forms.
func nameToNamespace(name string) string {
	if strings.HasPrefix(name, "dev-") {
		return name
	}
	// username-template form: take first segment as username
	parts := strings.SplitN(name, "-", 2)
	return "dev-" + parts[0]
}

// parseExpiry returns the absolute expiry time for a TTL string.
func parseExpiry(ttl string) (time.Time, error) {
	dur, err := time.ParseDuration(ttl)
	if err != nil {
		return time.Time{}, err
	}
	return time.Now().Add(dur), nil
}

// orderedKeys returns manifest paths sorted so pvcs and resourcequotas are
// applied before configmaps, services, deployments, and ingresses.
func orderedKeys(m map[string][]byte) []string {
	order := []string{"pvc", "resourcequota", "configmap", "service", "deployment", "ingress"}
	var sorted []string
	for _, kind := range order {
		for k := range m {
			if strings.Contains(filepath.Base(k), kind) {
				sorted = append(sorted, k)
			}
		}
	}
	// Append any remaining keys not matched above
	matched := map[string]bool{}
	for _, k := range sorted {
		matched[k] = true
	}
	for k := range m {
		if !matched[k] {
			sorted = append(sorted, k)
		}
	}
	return sorted
}
