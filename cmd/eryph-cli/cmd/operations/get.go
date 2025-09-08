package operations

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// getCmd represents the operation get command
var getCmd = &cobra.Command{
	Use:   "get [ID]",
	Short: "Get operation details",
	Long: `Get detailed information about a specific operation.

Operations track the progress of asynchronous tasks like creating, destroying,
or controlling resources. Use this command to check the status and details
of a specific operation.`,
	Example: `  # Get operation by ID
  eryph-cli operation get abc-123-def

  # Get as JSON
  eryph-cli operation get abc-123-def --format json`,
	Args:         cobra.ExactArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runOperationGet,
}

func init() {
	operationsCmd.AddCommand(getCmd)

	// Add common flags
	commands.AddCommonListFlags(getCmd)
	
	// Enhanced display options
	getCmd.Flags().Bool("tasks", false, "Show full task details")
	getCmd.Flags().Bool("logs", false, "Show operation logs")
	getCmd.Flags().String("expand", "", "Expand details (logs,tasks)")
}

func runOperationGet(cmd *cobra.Command, args []string) error {
	operationID := args[0]

	// Create API call for getting operation with expanded details
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		expand := "projects,resources,tasks,logEntries"
		params := &compute_api.OperationsGetParams{
			Expand: &expand,
		}
		return client.API().OperationsGetWithResponse(ctx, operationID, params)
	}

	// Create custom renderer that uses the original sophisticated display
	renderer := &OperationDetailRenderer{
		showTasks: getFlagBool(cmd, "tasks"),
		showLogs:  getFlagBool(cmd, "logs"),
	}
	
	// Handle expand flag
	expand, _ := cmd.Flags().GetString("expand")
	if strings.Contains(expand, "tasks") {
		renderer.showTasks = true
	}
	if strings.Contains(expand, "logs") {
		renderer.showLogs = true
	}

	// Execute using the generic command helper
	return commands.ExecuteCommand[compute_api.Operation](
		cmd,
		apiCall,
		renderer,
		"operation",
		permissions.GetOperationPermissions,
	)
}

type OperationDetailRenderer struct {
	showTasks bool
	showLogs  bool
}

func (r *OperationDetailRenderer) RenderResource(operation compute_api.Operation, format string) error {
	return commands.DisplayFullOperationResults(&operation, format, r.showTasks, r.showLogs)
}

func getFlagBool(cmd *cobra.Command, name string) bool {
	val, _ := cmd.Flags().GetBool(name)
	return val
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}