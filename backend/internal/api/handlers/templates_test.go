package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abhaychaurasiya/devctl-backend/internal/models"
)

func TestListTemplates_Success(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/templates", nil)
	w := httptest.NewRecorder()

	h.ListTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var templates []models.Template
	if err := json.NewDecoder(w.Body).Decode(&templates); err != nil {
		t.Fatalf("failed to decode templates response: %v", err)
	}
	if len(templates) == 0 {
		t.Error("expected at least one template, got none")
	}

	// Verify known templates are present
	names := make(map[string]bool)
	for _, tmpl := range templates {
		names[tmpl.Name] = true
	}
	for _, want := range []string{"mern", "react", "go-api"} {
		if !names[want] {
			t.Errorf("expected template %q in response", want)
		}
	}
}

func TestListTemplates_ContentType(t *testing.T) {
	h := newTestHandler(&mockK8s{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/templates", nil)
	w := httptest.NewRecorder()

	h.ListTemplates(w, req)

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
}
