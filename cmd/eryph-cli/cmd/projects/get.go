package projects

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/rendering"
)

// getCmd represents the project get command
var getCmd = &cobra.Command{
	Use:   "get [ID]",
	Short: "Get project details",
	Long: `Get detailed information about a specific project.

You can specify the project by ID (as argument) or by name using the --name flag.
Project names are unique within a tenant, so no additional disambiguation is needed.`,
	Example: `  # Get project by ID
  eryph-cli project get abc-123-def

  # Get project by name
  eryph-cli project get --name production

  # Get as JSON
  eryph-cli project get abc-123-def --format json`,
	Args:         cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runProjectGet,
}

func init() {
	projectsCmd.AddCommand(getCmd)

	// Add common flags
	commands.AddCommonListFlags(getCmd)
	getCmd.Flags().StringP("name", "n", "", "Get project by name instead of ID")
}

func runProjectGet(cmd *cobra.Command, args []string) error {
	var idOrName string
	if len(args) > 0 {
		idOrName = args[0]
	}

	nameFlag, _ := cmd.Flags().GetString("name")

	// Validate that either ID or name is provided
	if idOrName == "" && nameFlag == "" {
		return fmt.Errorf("either provide project ID as argument or use --name flag")
	}

	// Create API call that includes project resolution
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		// Type assert to concrete client for resolver
		concreteClient, ok := client.(*compute.Client)
		if !ok {
			return nil, fmt.Errorf("expected *compute.Client, got %T", client)
		}
		
		// Resolve the project ID using existing resolver logic
		projectID, err := commands.ResolveResourceID(ctx, concreteClient, idOrName, nameFlag, nil, commands.ProjectResolver{}, "project")
		if err != nil {
			return nil, err
		}
		
		// Then make the actual API call
		return client.API().ProjectsGetWithResponse(ctx, projectID)
	}

	// Execute using the generic command helper - handles everything!
	return commands.ExecuteCommand[compute_api.Project](
		cmd,
		apiCall,
		rendering.ProjectResourceRenderer{},
		"project",
		permissions.GetProjectPermissions,
	)
}