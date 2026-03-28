package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abhaychaurasiya/devctl-backend/internal/models"
	"github.com/abhaychaurasiya/devctl-backend/internal/templates"
)

func newTestHandler(k8s K8sBackend) *Handler {
	loader := templates.NewLoader()
	return &Handler{
		K8s:      k8s,
		Loader:   loader,
		Renderer: templates.NewRenderer(loader),
	}
}

func TestCreateEnvironment_Success(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	body, _ := json.Marshal(map[string]string{
		"template": "react",
		"username": "alice",
		"ttl":      "30m",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/environments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateEnvironment(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("expected 202, got %d: %s", w.Code, w.Body.String())
	}

	var resp models.CreateEnvResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Namespace != "dev-alice" {
		t.Errorf("expected namespace dev-alice, got %s", resp.Namespace)
	}
	if resp.URL != "http://alice-react.dev.local" {
		t.Errorf("expected URL http://alice-react.dev.local, got %s", resp.URL)
	}
	if resp.Status != string(models.StatusProvisioning) {
		t.Errorf("expected status Provisioning, got %s", resp.Status)
	}
}

func TestCreateEnvironment_InvalidUsername(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	body, _ := json.Marshal(map[string]string{
		"template": "react",
		"username": "Alice_INVALID!",
		"ttl":      "30m",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/environments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateEnvironment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateEnvironment_UnknownTemplate(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	body, _ := json.Marshal(map[string]string{
		"template": "nonexistent",
		"username": "bob",
		"ttl":      "30m",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/environments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateEnvironment(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestCreateEnvironment_InvalidTTL(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	body, _ := json.Marshal(map[string]string{
		"template": "react",
		"username": "alice",
		"ttl":      "notaduration",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/environments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateEnvironment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateEnvironment_DefaultTTL(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	// No TTL field — should default to "30m" without error
	body, _ := json.Marshal(map[string]string{
		"template": "react",
		"username": "alice",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/environments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateEnvironment(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("expected 202 with default TTL, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateEnvironment_InvalidBody(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/environments", bytes.NewReader([]byte("notjson{")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateEnvironment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestDeleteEnvironment_Success(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	r := chi.NewRouter()
	r.Delete("/api/v1/environments/{name}", h.DeleteEnvironment)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/environments/dev-alice", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestGetEnvironmentStatus_Success(t *testing.T) {
	now := time.Now()
	statusResp := &models.EnvironmentStatusResponse{
		Phase: models.StatusReady,
		Services: []models.ServiceStatus{
			{Name: "react", Phase: "Running", Ready: true},
		},
		URL:       "http://alice-react.dev.local",
		CreatedAt: now,
		ExpiresAt: now.Add(30 * time.Minute),
	}
	h := newTestHandler(&mockK8s{statusResp: statusResp})

	r := chi.NewRouter()
	r.Get("/api/v1/environments/{name}/status", h.GetEnvironmentStatus)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/environments/alice-react/status", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp models.EnvironmentStatusResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Phase != models.StatusReady {
		t.Errorf("expected phase Ready, got %s", resp.Phase)
	}
	if resp.URL != "http://alice-react.dev.local" {
		t.Errorf("unexpected URL: %s", resp.URL)
	}
}

func TestNameToNamespace(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"dev-alice", "dev-alice"},
		{"alice-mern", "dev-alice"},
		{"bob-go-api", "dev-bob"},
	}
	for _, c := range cases {
		got := nameToNamespace(c.input)
		if got != c.expected {
			t.Errorf("nameToNamespace(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

func TestOrderedKeys(t *testing.T) {
	m := map[string][]byte{
		"templates/mern/ingress.yaml.tmpl":              {},
		"templates/mern/mongodb/deployment.yaml.tmpl":   {},
		"templates/mern/mongodb/pvc.yaml.tmpl":          {},
		"templates/mern/resourcequota.yaml.tmpl":        {},
		"templates/mern/express/configmap.yaml.tmpl":    {},
		"templates/mern/express/service.yaml.tmpl":      {},
	}

	keys := orderedKeys(m)

	// Build an index map for position lookup
	pos := make(map[string]int, len(keys))
	for i, k := range keys {
		pos[k] = i
	}

	checks := []struct{ before, after string }{
		{"templates/mern/mongodb/pvc.yaml.tmpl", "templates/mern/resourcequota.yaml.tmpl"},
		{"templates/mern/resourcequota.yaml.tmpl", "templates/mern/express/configmap.yaml.tmpl"},
		{"templates/mern/express/configmap.yaml.tmpl", "templates/mern/express/service.yaml.tmpl"},
		{"templates/mern/express/service.yaml.tmpl", "templates/mern/mongodb/deployment.yaml.tmpl"},
		{"templates/mern/mongodb/deployment.yaml.tmpl", "templates/mern/ingress.yaml.tmpl"},
	}
	for _, c := range checks {
		if pos[c.before] >= pos[c.after] {
			t.Errorf("%q should come before %q in ordered keys", c.before, c.after)
		}
	}
}
