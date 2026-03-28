package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateTemplate_Found(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/templates" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode([]map[string]any{
			{"name": "mern"},
			{"name": "react"},
			{"name": "go-api"},
		})
	}))
	defer srv.Close()

	if err := validateTemplate(srv.URL, "react"); err != nil {
		t.Errorf("expected nil error for known template, got: %v", err)
	}
}

func TestValidateTemplate_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{
			{"name": "mern"},
		})
	}))
	defer srv.Close()

	if err := validateTemplate(srv.URL, "unknown-template"); err == nil {
		t.Error("expected error for unknown template, got nil")
	}
}

func TestValidateTemplate_BackendDown(t *testing.T) {
	err := validateTemplate("http://127.0.0.1:19999", "react")
	if err == nil {
		t.Error("expected error when backend is unreachable")
	}
}

func TestValidateTemplate_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	if err := validateTemplate(srv.URL, "react"); err == nil {
		t.Error("expected error on bad JSON response")
	}
}

func TestGetEnvStatus_Ready(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"phase": "Ready",
			"url":   "http://alice-react.dev.local",
		})
	}))
	defer srv.Close()

	status, err := getEnvStatus(srv.URL, "alice-react")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Phase != "Ready" {
		t.Errorf("expected phase Ready, got %s", status.Phase)
	}
	if status.URL != "http://alice-react.dev.local" {
		t.Errorf("unexpected URL: %s", status.URL)
	}
}

func TestGetEnvStatus_Provisioning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"phase": "Provisioning",
		})
	}))
	defer srv.Close()

	status, err := getEnvStatus(srv.URL, "alice-react")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Phase != "Provisioning" {
		t.Errorf("expected phase Provisioning, got %s", status.Phase)
	}
}

func TestGetEnvStatus_BackendDown(t *testing.T) {
	_, err := getEnvStatus("http://127.0.0.1:19999", "alice-react")
	if err == nil {
		t.Error("expected error when backend is unreachable")
	}
}
