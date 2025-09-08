package config

import (
	"github.com/spf13/cobra"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage client configuration",
	Long: `Configuration commands for managing Eryph client settings.

The config commands help you discover and manage client configurations,
including credential lookup and endpoint configuration.`,
}

// GetConfigCommand returns the config command for registration with root
func GetConfigCommand() *cobra.Command {
	return configCmd
}