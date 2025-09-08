package catlets

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// stopCmd represents the catlet stop command
var stopCmd = &cobra.Command{
	Use:   "stop [ID]",
	Short: "Stop a catlet",
	Long: `Stop a running catlet.

You can specify the catlet by ID (as argument) or by name using the --name flag.
If multiple catlets have the same name, you must specify the project or use the ID.

Stop modes:
- shutdown (default): Graceful shutdown
- hard: Force stop without graceful shutdown
- kill: Immediate termination`,
	Example: `  # Stop catlet gracefully (default)
  eryph-cli catlet stop abc-123-def

  # Force stop catlet
  eryph-cli catlet stop abc-123-def --mode hard

  # Kill catlet immediately
  eryph-cli catlet stop abc-123-def --mode kill

  # Stop without waiting for completion
  eryph-cli catlet stop abc-123-def --no-wait`,
	Args:          cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCatletStop,
}

func init() {
	catletsCmd.AddCommand(stopCmd)

	// Add common async flags
	commands.AddCommonAsyncFlags(stopCmd)
	stopCmd.Flags().String("name", "", "Stop catlet by name instead of ID")
	stopCmd.Flags().String("project", "", "Project name/ID (used with --name)")
	stopCmd.Flags().String("mode", "shutdown", "Stop mode: shutdown, hard, kill")
}

func runCatletStop(cmd *cobra.Command, args []string) error {
	// Extract options
	opts := commands.ExtractCommonAsyncOptions(cmd)
	nameFlag, _ := cmd.Flags().GetString("name")
	projectFlag, _ := cmd.Flags().GetString("project")
	modeFlag, _ := cmd.Flags().GetString("mode")

	var idOrName string
	if len(args) > 0 {
		idOrName = args[0]
	}

	var projectPtr *string
	if projectFlag != "" {
		projectPtr = &projectFlag
	}

	// Map mode string to API enum
	var stopMode compute_api.CatletStopMode
	switch modeFlag {
	case "shutdown":
		stopMode = compute_api.Shutdown
	case "hard":
		stopMode = compute_api.Hard
	case "kill":
		stopMode = compute_api.Kill
	default:
		stopMode = compute_api.Shutdown
	}

	// Create the stop API call - returns raw response
	stopApiCall := func(ctx context.Context, client compute.ClientInterface, id string) (interface{}, error) {
		body := compute_api.StopCatletRequestBody{
			Mode: stopMode,
		}
		return client.API().CatletsStopWithResponse(ctx, id, body)
	}

	// Execute using generic helper
	return commands.ExecuteAsyncCommand(
		cmd,
		idOrName,
		nameFlag,
		projectPtr,
		opts,
		permissions.StopCatletPermissions,
		stopApiCall,
		commands.CatletResolver{},
		"catlet",
	)
}