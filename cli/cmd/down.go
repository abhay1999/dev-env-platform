package cmd

import (
	"fmt"
	"net/http"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var downName string

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Tear down a development environment",
	Example: `  devctl down
  devctl down --name=alice-mern`,
	RunE: runDown,
}

func init() {
	downCmd.Flags().StringVar(&downName, "name", "", "environment name to destroy (default: dev-$USER)")
}

func runDown(cmd *cobra.Command, args []string) error {
	name := downName
	if name == "" {
		user := os.Getenv("USER")
		if user == "" {
			user = "developer"
		}
		name = "dev-" + user
	}

	green := color.New(color.FgGreen)
	red := color.New(color.FgRed)

	fmt.Printf("Tearing down environment '%s'...\n", name)

	backendURL := getBackendURL()
	req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/v1/environments/%s", backendURL, name), nil)
	if t := getToken(); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		red.Fprintf(os.Stderr, "Error: failed to connect to backend: %v\n", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		red.Fprintf(os.Stderr, "Error: backend returned %d\n", resp.StatusCode)
		return fmt.Errorf("teardown failed: HTTP %d", resp.StatusCode)
	}

	green.Printf("Environment '%s' has been destroyed.\n", name)
	return nil
}
