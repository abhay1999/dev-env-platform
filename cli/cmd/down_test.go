package cmd

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func TestRunDown_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "expected DELETE", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	viper.Set("backend_url", srv.URL)
	t.Cleanup(func() { viper.Set("backend_url", "") })

	downName = "dev-alice"
	err := runDown(&cobra.Command{}, []string{})
	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
}

func TestRunDown_BackendError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	viper.Set("backend_url", srv.URL)
	t.Cleanup(func() { viper.Set("backend_url", "") })

	downName = "dev-alice"
	err := runDown(&cobra.Command{}, []string{})
	if err == nil {
		t.Error("expected error on backend 500, got nil")
	}
}

func TestRunDown_DefaultNameFromEnv(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	viper.Set("backend_url", srv.URL)
	t.Cleanup(func() { viper.Set("backend_url", "") })

	downName = "" // reset so it falls back to $USER
	t.Setenv("USER", "testuser")

	err := runDown(&cobra.Command{}, []string{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !called {
		t.Error("expected backend to be called")
	}
}
