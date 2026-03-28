package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	backendURL string
	token      string
	output     string
)

var rootCmd = &cobra.Command{
	Use:   "devctl",
	Short: "One-click developer environment management",
	Long: `devctl spins up full development environments with a single command.

Examples:
  devctl up --template=mern
  devctl status
  devctl down
  devctl list-templates`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&backendURL, "backend-url", "http://localhost:8080",
		"devctl backend API URL (env: DEVCTL_BACKEND_URL)")
	rootCmd.PersistentFlags().StringVar(&token, "token", "",
		"authentication token (env: DEVCTL_TOKEN)")
	rootCmd.PersistentFlags().StringVar(&output, "output", "table",
		"output format: table or json")

	viper.BindPFlag("backend_url", rootCmd.PersistentFlags().Lookup("backend-url"))
	viper.BindPFlag("token", rootCmd.PersistentFlags().Lookup("token"))
	viper.BindEnv("backend_url", "DEVCTL_BACKEND_URL")
	viper.BindEnv("token", "DEVCTL_TOKEN")

	rootCmd.AddCommand(upCmd)
	rootCmd.AddCommand(downCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(listTemplatesCmd)
	rootCmd.AddCommand(versionCmd)
}

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME/.devctl")
	viper.AutomaticEnv()
	viper.ReadInConfig() // ignore error if config file doesn't exist
}

// getBackendURL returns the resolved backend URL from flag or env.
func getBackendURL() string {
	if url := viper.GetString("backend_url"); url != "" {
		return url
	}
	return backendURL
}

// getToken returns the resolved auth token from flag or env.
func getToken() string {
	if t := viper.GetString("token"); t != "" {
		return t
	}
	return token
}
