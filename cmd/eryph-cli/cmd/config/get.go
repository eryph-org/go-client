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

// getCmd represents the config get command
var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get client configuration",
	Long: `Get client configuration information.

This command shows details about a specific client or the default client
in a configuration. It supports automatic discovery and fallback to
system-client for special configurations like 'zero' and 'local'.`,
	Example: `  # Get default client
  eryph-cli config get --config default
  
  # Get specific client
  eryph-cli config get --config default --client my-client
  
  # Get as JSON
  eryph-cli config get --config default --format json`,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE: runConfigGet,
}

func init() {
	configCmd.AddCommand(getCmd)

	// config get flags
	getCmd.Flags().StringP("config", "c", "", "Configuration name")
	getCmd.Flags().String("client", "", "Client ID")
	getCmd.Flags().Bool("default", false, "Get default client")
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	configName, _ := cmd.Flags().GetString("config")
	clientID, _ := cmd.Flags().GetString("client")
	format, _ := cmd.Root().PersistentFlags().GetString("format")

	// Create environment and logger
	env := environment.NewDefaultEnvironment()
	logger := commands.GetLogger(cmd)
	
	if clientID != "" {
		// Get specific client by ID
		if configName == "" {
			configName = config.ConfigurationDefault
		}
		lookup := config.NewClientCredentialsLookup(env, logger)
		creds := lookup.GetCredentialsByClientId(clientID, configName)
		if creds == nil {
			return fmt.Errorf("client credentials not found for client ID: %s", clientID)
		}
		return printClientCredentials(creds, format, cmd)
	}

	// Get default client for configuration
	if configName == "" {
		configName = config.ConfigurationDefault
	}
	
	lookup := config.NewClientCredentialsLookup(env, logger)
	creds := lookup.GetDefaultCredentials(configName)
	if creds == nil {
		return fmt.Errorf("no default client found for configuration: %s", configName)
	}
	
	return printClientCredentials(creds, format, cmd)
}

func printClientCredentials(creds *config.ClientCredentials, format string, cmd *cobra.Command) error {
	// Get token endpoint from identity provider
	tokenEndpoint := creds.IdentityProvider.String() + "/connect/token"

	switch format {
	case "json":
		output := map[string]interface{}{
			"id":               creds.ID,
			"configuration":    creds.Configuration,
			"identityProvider": creds.IdentityProvider.String(),
			"tokenEndpoint":    tokenEndpoint,
		}

		return json.NewEncoder(cmd.OutOrStdout()).Encode(output)

	case "yaml":
		return fmt.Errorf("YAML format not supported")

	default: // table format
		t := table.NewWriter()
		t.SetOutputMirror(cmd.OutOrStdout())
		t.SetStyle(table.StyleLight)

		t.AppendRow(table.Row{"ID", creds.ID})
		t.AppendRow(table.Row{"Configuration", creds.Configuration})
		t.AppendRow(table.Row{"Identity Provider", creds.IdentityProvider.String()})
		t.AppendRow(table.Row{"Token Endpoint", tokenEndpoint})
		t.AppendRow(table.Row{"Private Key", "Available"})

		t.Render()
		return nil
	}
}

