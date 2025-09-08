package operations

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// waitCmd represents the operation wait command
var waitCmd = &cobra.Command{
	Use:   "wait [ID]",
	Short: "Wait for operation completion",
	Long: `Wait for an operation to complete and show progress.

This command will monitor the operation and display real-time status updates
until the operation completes (successfully or with failure).`,
	Example: `  # Wait for operation to complete
  eryph operation wait abc-123-def

  # Wait with custom timeout
  eryph operation wait abc-123-def --timeout 10m`,
	Args:         cobra.ExactArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runOperationWait,
}

func init() {
	operationsCmd.AddCommand(waitCmd)

	// Add common flags
	commands.AddCommonAsyncFlags(waitCmd)
	
	// Wait-specific flags
	waitCmd.Flags().Duration("timeout", 10*time.Minute, "Maximum time to wait for completion")
	waitCmd.Flags().Duration("interval", 2*time.Second, "Polling interval for status checks")
}

func runOperationWait(cmd *cobra.Command, args []string) error {
	operationID := args[0]

	// Create API call for getting operation
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		params := &compute_api.OperationsGetParams{}
		return client.API().OperationsGetWithResponse(ctx, operationID, params)
	}

	// Use async renderer that handles waiting
	renderer := &OperationAsyncRenderer{
		cmd: cmd,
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

// OperationAsyncRenderer handles async operation waiting
type OperationAsyncRenderer struct {
	cmd *cobra.Command
}

func (r *OperationAsyncRenderer) RenderResource(operation compute_api.Operation, format string) error {
	// Extract async options and executor from command context
	opts := commands.ExtractCommonAsyncOptions(r.cmd)
	executor := commands.GetExecutor(r.cmd)
	
	ctx := context.Background()
	clientOpts := &runtime.ClientOptions{
		ConfigName: opts.ConfigName,
		ClientID:   opts.ClientID,
		Scopes:     permissions.GetOperationPermissions,
	}
	
	client, err := executor.GetClient(ctx, clientOpts)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	
	computeClient := client.(*compute.Client)
	return commands.HandleAsyncOperationWithDisplay(&operation, opts, computeClient)
}