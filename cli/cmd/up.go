package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

type createEnvRequest struct {
	Template string `json:"template"`
	Username string `json:"username"`
	TTL      string `json:"ttl"`
}

type createEnvResponse struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	URL       string `json:"url"`
}

type envStatusResponse struct {
	Phase     string `json:"phase"`
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

var (
	upTemplate string
	upTimeout  string
	upUsername string
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Spin up a new development environment",
	Example: `  devctl up --template=mern
  devctl up --template=react --timeout=1h
  devctl up --template=go-api --username=alice`,
	RunE: runUp,
}

func init() {
	upCmd.Flags().StringVarP(&upTemplate, "template", "t", "", "template name (required): mern, react, go-api")
	upCmd.Flags().StringVar(&upTimeout, "timeout", "30m", "environment TTL (e.g. 30m, 1h, 2h)")
	upCmd.Flags().StringVar(&upUsername, "username", "", "username for namespace isolation (default: $USER)")
	upCmd.MarkFlagRequired("template")
}

func runUp(cmd *cobra.Command, args []string) error {
	username := upUsername
	if username == "" {
		username = os.Getenv("USER")
		if username == "" {
			username = "developer"
		}
	}

	bold := color.New(color.Bold)
	green := color.New(color.FgGreen, color.Bold)
	red := color.New(color.FgRed)

	bold.Printf("[1/4] Validating template '%s'...\n", upTemplate)

	// Validate template exists
	backendURL := getBackendURL()
	if err := validateTemplate(backendURL, upTemplate); err != nil {
		red.Fprintf(os.Stderr, "Error: %v\n", err)
		return err
	}
	fmt.Println("      ok")

	bold.Printf("[2/4] Creating namespace 'dev-%s'...\n", username)

	// Create environment
	reqBody := createEnvRequest{
		Template: upTemplate,
		Username: username,
		TTL:      upTimeout,
	}
	body, _ := json.Marshal(reqBody)

	httpReq, _ := http.NewRequest(http.MethodPost, backendURL+"/api/v1/environments", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	if t := getToken(); t != "" {
		httpReq.Header.Set("Authorization", "Bearer "+t)
	}

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		red.Fprintf(os.Stderr, "Error: failed to connect to backend: %v\n", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		var errMsg map[string]string
		json.NewDecoder(resp.Body).Decode(&errMsg)
		red.Fprintf(os.Stderr, "Error: backend returned %d\n", resp.StatusCode)
		return fmt.Errorf("backend error: HTTP %d", resp.StatusCode)
	}

	var envResp createEnvResponse
	json.NewDecoder(resp.Body).Decode(&envResp)

	bold.Printf("[3/4] Deploying services...\n")
	bold.Printf("[4/4] Waiting for environment to be ready...\n")

	// Poll for ready status
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = fmt.Sprintf(" Waiting for %s to become ready...", envResp.Name)
	s.Start()

	deadline := time.Now().Add(10 * time.Minute)
	url := envResp.URL
	for time.Now().Before(deadline) {
		status, err := getEnvStatus(backendURL, envResp.Name)
		if err == nil {
			switch status.Phase {
			case "Ready":
				s.Stop()
				if status.URL != "" {
					url = status.URL
				}
				goto ready
			case "Error":
				s.Stop()
				red.Fprintln(os.Stderr, "\nError: environment entered error state. Run 'devctl status' for details.")
				return fmt.Errorf("environment failed to start")
			}
		}
		time.Sleep(3 * time.Second)
	}

	s.Stop()
	red.Fprintln(os.Stderr, "\nTimeout: environment did not become ready in time.")
	return fmt.Errorf("timeout waiting for environment")

ready:
	fmt.Println()
	green.Println("Environment is ready!")
	fmt.Printf("  URL:      %s\n", url)
	fmt.Printf("  Namespace: %s\n", envResp.Namespace)
	fmt.Printf("  TTL:      %s\n", upTimeout)
	fmt.Println()
	fmt.Printf("  Add to /etc/hosts:  127.0.0.1 %s-%s.dev.local\n", username, upTemplate)
	fmt.Println()
	fmt.Println("  Run 'devctl status' to check health")
	fmt.Println("  Run 'devctl down' to destroy")
	return nil
}

func validateTemplate(backendURL, template string) error {
	resp, err := http.Get(backendURL + "/api/v1/templates")
	if err != nil {
		return fmt.Errorf("cannot reach backend at %s: %w", backendURL, err)
	}
	defer resp.Body.Close()

	var templates []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&templates); err != nil {
		return fmt.Errorf("failed to parse templates response: %w", err)
	}

	for _, t := range templates {
		if name, ok := t["name"].(string); ok && name == template {
			return nil
		}
	}
	return fmt.Errorf("template %q not found. Run 'devctl list-templates' to see available templates", template)
}

func getEnvStatus(backendURL, name string) (*envStatusResponse, error) {
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/environments/%s/status", backendURL, name))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var status envStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, err
	}
	return &status, nil
}
