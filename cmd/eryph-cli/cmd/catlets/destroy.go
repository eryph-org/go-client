package catlets

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// destroyCmd represents the catlet destroy command
var destroyCmd = &cobra.Command{
	Use:   "destroy [ID]",
	Short: "Destroy a catlet",
	Long: `Destroy (delete) a catlet permanently.

You can specify the catlet by ID (as argument) or by name using the --name flag.
If multiple catlets have the same name, you must specify the project or use the ID.

This operation is irreversible and will delete the catlet and its associated resources.`,
	Example: `  # Destroy catlet by ID
  eryph-cli catlet destroy abc-123-def

  # Destroy catlet by name (must be unique)
  eryph-cli catlet destroy --name my-catlet

  # Destroy catlet by name in specific project
  eryph-cli catlet destroy --name my-catlet --project production

  # Destroy without waiting for completion
  eryph-cli catlet destroy abc-123-def --no-wait

  # Skip confirmation prompt
  eryph-cli catlet destroy abc-123-def --yes`,
	Args:         cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCatletDestroy,
}

func init() {
	catletsCmd.AddCommand(destroyCmd)

	// Add common destroy flags
	commands.AddCommonDestroyFlags(destroyCmd)
	destroyCmd.Flags().String("name", "", "Destroy catlet by name instead of ID")
	destroyCmd.Flags().String("project", "", "Project name/ID (used with --name)")
}

func runCatletDestroy(cmd *cobra.Command, args []string) error {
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

	// Create the destroy API call - returns raw response
	destroyApiCall := func(ctx context.Context, client compute.ClientInterface, id string) (interface{}, error) {
		return client.API().CatletsDeleteWithResponse(ctx, id)
	}

	// Execute using generic helper
	return commands.ExecuteAsyncCommand(
		cmd,
		idOrName,
		nameFlag,
		projectPtr,
		opts,
		permissions.DeleteCatletPermissions,
		destroyApiCall,
		commands.CatletResolver{},
		"catlet",
	)
}