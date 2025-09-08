package catlets

import (
	"github.com/spf13/cobra"
)

// catletsCmd represents the catlet command
var catletsCmd = &cobra.Command{
	Use:   "catlet",
	Short: "Manage catlets",
	Long: `Catlet management commands for Eryph.

Catlets are virtual machines managed by Eryph. Use these commands to 
list, create, start, stop, and manage catlets in your Eryph environment.`,
}

// GetCatletsCommand returns the catlets command for registration with root
func GetCatletsCommand() *cobra.Command {
	return catletsCmd
}


