package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	statusName  string
	statusWatch bool
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the status of a development environment",
	Example: `  devctl status
  devctl status --name=alice-mern
  devctl status --watch`,
	RunE: runStatus,
}

func init() {
	statusCmd.Flags().StringVar(&statusName, "name", "", "environment name (default: dev-$USER)")
	statusCmd.Flags().BoolVarP(&statusWatch, "watch", "w", false, "continuously watch status (refresh every 5s)")
}

type fullStatusResponse struct {
	Phase     string          `json:"phase"`
	Services  []serviceStatus `json:"services"`
	URL       string          `json:"url"`
	CreatedAt time.Time       `json:"createdAt"`
	ExpiresAt time.Time       `json:"expiresAt"`
}

type serviceStatus struct {
	Name    string `json:"name"`
	Phase   string `json:"phase"`
	Ready   bool   `json:"ready"`
	Message string `json:"message"`
}

func runStatus(cmd *cobra.Command, args []string) error {
	name := statusName
	if name == "" {
		user := os.Getenv("USER")
		if user == "" {
			user = "developer"
		}
		name = "dev-" + user
	}

	if statusWatch {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			printStatus(name)
			<-ticker.C
		}
	}

	return printStatus(name)
}

func printStatus(name string) error {
	backendURL := getBackendURL()
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/environments/%s/status", backendURL, name))
	if err != nil {
		color.Red("Error: cannot reach backend: %v\n", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		color.Yellow("Environment '%s' not found.\n", name)
		return nil
	}

	var status fullStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return fmt.Errorf("failed to parse status: %w", err)
	}

	phaseColor := color.New(color.FgYellow)
	switch status.Phase {
	case "Ready":
		phaseColor = color.New(color.FgGreen, color.Bold)
	case "Error":
		phaseColor = color.New(color.FgRed, color.Bold)
	}

	fmt.Printf("Environment: %s\n", name)
	fmt.Printf("Phase:       ")
	phaseColor.Println(status.Phase)

	if status.URL != "" {
		fmt.Printf("URL:         %s\n", status.URL)
	}
	if !status.ExpiresAt.IsZero() {
		remaining := time.Until(status.ExpiresAt)
		fmt.Printf("Expires:     %s (in %s)\n", status.ExpiresAt.Format(time.RFC3339), remaining.Round(time.Minute))
	}

	if len(status.Services) > 0 {
		fmt.Println("\nServices:")
		for _, svc := range status.Services {
			icon := "?"
			if svc.Ready {
				icon = color.GreenString("✓")
			} else if svc.Phase == "Running" {
				icon = color.YellowString("~")
			} else {
				icon = color.RedString("✗")
			}
			msg := ""
			if svc.Message != "" {
				msg = "  (" + svc.Message + ")"
			}
			fmt.Printf("  %s %-20s %s%s\n", icon, svc.Name, svc.Phase, msg)
		}
	}

	return nil
}
