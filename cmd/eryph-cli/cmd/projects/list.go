package projects

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/rendering"
)

// listCmd represents the project list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List projects",
	Long: `List all projects in the specified configuration.

This command shows all projects with their ID, name, and tenant information.`,
	Example: `  # List all projects in default configuration
  eryph-cli project list --config default
  
  # List projects in zero configuration  
  eryph-cli project list --config zero
  
  # List projects using specific client ID
  eryph-cli project list --config default --client my-client-id`,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runList,
}

func init() {
	projectsCmd.AddCommand(listCmd)
	
	// Add common flags
	commands.AddCommonListFlags(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	// Define the API call - only returns raw response
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		return client.API().ProjectsListWithResponse(ctx)
	}

	// Execute using the generic command helper
	return commands.ExecuteCommand[compute_api.Project](
		cmd,
		apiCall,
		rendering.ProjectTableRenderer{},
		"projects",
		permissions.ListProjectsPermissions,
	)
}