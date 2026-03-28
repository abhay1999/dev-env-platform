package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"text/tabwriter"
	"os"

	"github.com/spf13/cobra"
)

var listTemplatesCmd = &cobra.Command{
	Use:     "list-templates",
	Aliases: []string{"templates", "ls"},
	Short:   "List available environment templates",
	RunE:    runListTemplates,
}

type templateInfo struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Services    []serviceInfo `json:"services"`
}

type serviceInfo struct {
	Name string `json:"name"`
}

func runListTemplates(cmd *cobra.Command, args []string) error {
	backendURL := getBackendURL()
	resp, err := http.Get(backendURL + "/api/v1/templates")
	if err != nil {
		return fmt.Errorf("cannot reach backend at %s: %w", backendURL, err)
	}
	defer resp.Body.Close()

	var templates []templateInfo
	if err := json.NewDecoder(resp.Body).Decode(&templates); err != nil {
		return fmt.Errorf("failed to parse templates: %w", err)
	}

	if output == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(templates)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "NAME\tSERVICES\tDESCRIPTION")
	fmt.Fprintln(w, "----\t--------\t-----------")
	for _, t := range templates {
		services := make([]string, 0, len(t.Services))
		for _, s := range t.Services {
			services = append(services, s.Name)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", t.Name, strings.Join(services, ", "), t.Description)
	}
	w.Flush()
	return nil
}
