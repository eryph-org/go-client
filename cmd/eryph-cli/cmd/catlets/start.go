package catlets

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// startCmd represents the catlet start command
var startCmd = &cobra.Command{
	Use:   "start [ID]",
	Short: "Start a catlet",
	Long: `Start a stopped catlet.

You can specify the catlet by ID (as argument) or by name using the --name flag.
If multiple catlets have the same name, you must specify the project or use the ID.`,
	Example: `  # Start catlet by ID
  eryph-cli catlet start abc-123-def

  # Start catlet by name in project
  eryph-cli catlet start --name my-catlet --project production

  # Start without waiting for completion
  eryph-cli catlet start abc-123-def --no-wait`,
	Args:          cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCatletStart,
}

func init() {
	catletsCmd.AddCommand(startCmd)

	// Add common async flags
	commands.AddCommonAsyncFlags(startCmd)
	startCmd.Flags().String("name", "", "Start catlet by name instead of ID")
	startCmd.Flags().String("project", "", "Project name/ID (used with --name)")
}

func runCatletStart(cmd *cobra.Command, args []string) error {
	// Extract options
	opts := commands.ExtractCommonAsyncOptions(cmd)
	nameFlag, _ := cmd.Flags().GetString("name")
	projectFlag, _ := cmd.Flags().GetString("project")

	var idOrName string
	if len(args) > 0 {
		idOrName = args[0]
	}

	var projectPtr *string
	if projectFlag != "" {
		projectPtr = &projectFlag
	}

	// Create the start API call - returns raw response
	startApiCall := func(ctx context.Context, client compute.ClientInterface, id string) (interface{}, error) {
		return client.API().CatletsStartWithResponse(ctx, id)
	}

	// Execute using generic helper
	return commands.ExecuteAsyncCommand(
		cmd,
		idOrName,
		nameFlag,
		projectPtr,
		opts,
		permissions.StartCatletPermissions,
		startApiCall,
		commands.CatletResolver{},
		"catlet",
	)
}