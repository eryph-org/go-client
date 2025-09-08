package networks

import (
	"github.com/spf13/cobra"
)

// networksCmd represents the network command
var networksCmd = &cobra.Command{
	Use:   "network",
	Short: "Manage networks",
	Long: `Network management commands for Eryph.

Networks provide virtual networking infrastructure for catlets and projects.
Use these commands to list and manage network configurations.`,
}

// GetNetworksCommand returns the networks command for registration with root
func GetNetworksCommand() *cobra.Command {
	return networksCmd
}