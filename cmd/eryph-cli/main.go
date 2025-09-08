package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/eryph-org/go-client/cmd/eryph-cli/cmd"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	// Set version info for the CLI
	cmd.SetVersionInfo(version, commit, date)
	
	// Execute the root command
	if err := cmd.Execute(); err != nil {
		// Handle JSON error formatting
		format := cmd.GetFormat()
		if format == "json" {
			errorOutput := map[string]interface{}{
				"error": err.Error(),
			}
			if jsonData, jsonErr := json.Marshal(errorOutput); jsonErr == nil {
				fmt.Fprintf(os.Stderr, "%s\n", string(jsonData))
			} else {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(1)
	}
}