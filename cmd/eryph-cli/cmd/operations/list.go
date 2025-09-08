package operations

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/rendering"
)

// listCmd represents the operation list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List operations",
	Long: `List all operations in the specified configuration.

Operations track the progress of asynchronous tasks like creating, destroying,
or controlling resources. This command shows all operations with their ID, 
status, progress, and related information.`,
	Example: `  # List all operations in default configuration
  eryph-cli operation list --config default
  
  # List operations in zero configuration  
  eryph-cli operation list --config zero
  
  # List operations for specific project
  eryph-cli operation list --config zero --project my-project
  
  # List as JSON
  eryph-cli operation list --config zero --format json`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runOperationList,
}

func init() {
	operationsCmd.AddCommand(listCmd)

	// Add common flags
	commands.AddCommonListFlags(listCmd)
	// Add operation-specific flags
	listCmd.Flags().StringP("project", "p", "", "Project ID to filter operations")
	listCmd.Flags().String("status", "", "Filter by operation status (running, completed, failed)")
}

func runOperationList(cmd *cobra.Command, args []string) error {
	// Operations API doesn't support filtering by project or status yet
	// These flags are reserved for future use

	// Create the API call
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		params := &compute_api.OperationsListParams{}
		return client.API().OperationsListWithResponse(ctx, params)
	}

	// Execute using the generic command helper
	return commands.ExecuteCommand[compute_api.Operation](
		cmd,
		apiCall,
		rendering.OperationTableRenderer{},
		"operations",
		permissions.ListOperationsPermissions,
	)
}