package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is set at build time via ldflags: -X github.com/abhaychaurasiya/devctl/cmd.Version=v0.1.0
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the devctl version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("devctl %s\n", Version)
	},
}
