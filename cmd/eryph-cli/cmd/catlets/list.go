package catlets

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/rendering"
)

// listCmd represents the catlet list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List catlets",
	Long: `List all catlets in the specified configuration.

This command shows all catlets with their ID, name, status, and project information.
You can filter by project using the --project flag.`,
	Example: `  # List all catlets in default configuration
  eryph-cli catlet list --config default
  
  # List catlets in zero configuration  
  eryph-cli catlet list --config zero
  
  # List catlets using specific client ID
  eryph-cli catlet list --config default --client my-client-id
  eryph-cli catlet list -c default -i my-client-id
  
  # List catlets for specific project
  eryph-cli catlet list --config zero --project my-project
  
  # List as JSON
  eryph-cli catlet list --config zero --format json`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCatletList,
}

func init() {
	catletsCmd.AddCommand(listCmd)

	// Add common flags
	commands.AddCommonListFlags(listCmd)
	// Add catlet-specific flags
	listCmd.Flags().StringP("project", "p", "", "Project ID to filter catlets")
}

func runCatletList(cmd *cobra.Command, args []string) error {
	projectID, _ := cmd.Flags().GetString("project")

	// Create the API call - only makes API call
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		params := &compute_api.CatletsListParams{}
		if projectID != "" {
			params.ProjectId = &projectID
		}
		
		return client.API().CatletsListWithResponse(ctx, params)
	}

	// Execute using the generic command helper - handles everything!
	return commands.ExecuteCommand[compute_api.Catlet](
		cmd,
		apiCall,
		rendering.CatletTableRenderer{},
		"catlets",
		permissions.ListCatletsPermissions,
	)
}