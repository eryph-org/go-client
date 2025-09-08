package operations

import (
	"github.com/spf13/cobra"
)

// operationsCmd represents the operation command
var operationsCmd = &cobra.Command{
	Use:   "operation",
	Short: "Manage operations",
	Long: `Operation management commands for Eryph.

Operations track the progress of asynchronous tasks like creating, destroying,
or controlling resources. Use these commands to monitor and manage operations.`,
}

// GetOperationsCommand returns the operations command for registration with root
func GetOperationsCommand() *cobra.Command {
	return operationsCmd
}