package config

import (
	"encoding/json"
	"fmt"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/runtime/config"
	"github.com/eryph-org/go-client/runtime/environment"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// listCmd represents the config list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all clients in configuration", 
	Long: `List all clients in a configuration.

This command shows all available clients with their IDs, names, and endpoints.
It does not attempt system-client fallback and only shows explicitly
configured clients.`,
	Example: `  # List clients in default configuration
  eryph-cli config list --config default
  
  # List as JSON
  eryph-cli config list --config default --format json`,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE: runConfigList,
}

func init() {
	configCmd.AddCommand(listCmd)

	// config list flags  
	listCmd.Flags().StringP("config", "c", "", "Configuration name (required)")
	listCmd.MarkFlagRequired("config")
}

func runConfigList(cmd *cobra.Command, args []string) error {
	configName, _ := cmd.Flags().GetString("config")
	format, _ := cmd.Root().PersistentFlags().GetString("format")

	// Create environment and logger
	env := environment.NewDefaultEnvironment()
	logger := commands.GetLogger(cmd)
	
	// Get all clients for configuration  
	reader := config.NewConfigStoresReader(env, logger, configName)
	clients := reader.GetClients()
	
	if len(clients) == 0 {
		return fmt.Errorf("no clients found in configuration: %s", configName)
	}
	
	switch format {
	case "json":
		output := map[string]interface{}{
			"configuration": configName,
			"clients":       make([]map[string]interface{}, 0, len(clients)),
		}

		for _, client := range clients {
			clientInfo := map[string]interface{}{
				"id":   client.ID,
				"name": client.Name,
			}
			output["clients"] = append(output["clients"].([]map[string]interface{}), clientInfo)
		}

		return json.NewEncoder(cmd.OutOrStdout()).Encode(output)
	case "yaml":
		// YAML output can be added if needed
		return fmt.Errorf("YAML format not implemented for config list")
	default:
		// Table format
		t := table.NewWriter()
		t.SetOutputMirror(cmd.OutOrStdout())
		t.AppendHeader(table.Row{"ID", "Name", "Status"})
		
		for _, client := range clients {
			name := client.Name
			if name == "" {
				name = "-"
			}
			
			t.AppendRow(table.Row{
				client.ID,
				name,
				"", // Status placeholder
			})
		}
		
		t.Render()
		return nil
	}
}

