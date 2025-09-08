package projects

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// destroyCmd represents the project destroy command
var destroyCmd = &cobra.Command{
	Use:   "destroy [ID]",
	Short: "Destroy a project",
	Long: `Destroy (delete) a project permanently.

You can specify the project by ID (as argument) or by name using the --name flag.
Project names are unique within a tenant, so no additional disambiguation is needed.

WARNING: This operation will delete the project and ALL resources within it,
including catlets, networks, virtual disks, and other associated resources.
This operation is irreversible.`,
	Example: `  # Destroy project by ID (with confirmation)
  eryph-cli project destroy abc-123-def

  # Destroy project by name
  eryph-cli project destroy --name old-project

  # Destroy project without waiting for completion
  eryph-cli project destroy abc-123-def --no-wait

  # Skip confirmation prompt
  eryph-cli project destroy abc-123-def --yes

  # Force destroy even if project has resources
  eryph-cli project destroy abc-123-def --force --yes`,
	Args:         cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runProjectDestroy,
}

func init() {
	projectsCmd.AddCommand(destroyCmd)

	// Add common destroy flags
	commands.AddCommonDestroyFlags(destroyCmd)
	destroyCmd.Flags().String("name", "", "Destroy project by name instead of ID")
}

func runProjectDestroy(cmd *cobra.Command, args []string) error {
	// Extract options
	opts := commands.ExtractCommonAsyncOptions(cmd)
	nameFlag, _ := cmd.Flags().GetString("name")
	
	var idOrName string
	if len(args) > 0 {
		idOrName = args[0]
	}

	// Create the destroy API call - returns raw response
	destroyApiCall := func(ctx context.Context, client compute.ClientInterface, id string) (interface{}, error) {
		return client.API().ProjectsDeleteWithResponse(ctx, id)
	}

	// Execute using generic helper
	return commands.ExecuteAsyncCommand(
		cmd,
		idOrName,
		nameFlag,
		nil, // Projects don't use project filtering
		opts,
		permissions.DeleteProjectPermissions,
		destroyApiCall,
		commands.ProjectResolver{},
		"project",
	)
}