package networks

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/rendering"
)

// listCmd represents the network list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List virtual networks",
	Long: `List all virtual networks in the specified configuration.

This command shows all virtual networks with their ID, name, environment, project, and IP network information.
You can filter by project using the --project flag.`,
	Example: `  # List all networks in default configuration
  eryph-cli network list --config default
  
  # List networks in zero configuration  
  eryph-cli network list --config zero
  
  # List networks in specific project
  eryph-cli network list --project my-project-id`,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runList,
}

func init() {
	networksCmd.AddCommand(listCmd)
	
	// Add common flags
	commands.AddCommonListFlags(listCmd)
	
	// Add project flag for filtering
	listCmd.Flags().StringP("project", "p", "", "Filter networks by project ID or name")
}

func runList(cmd *cobra.Command, args []string) error {
	// Define the API call - only returns raw response
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		projectFlag, _ := cmd.Flags().GetString("project")
		
		params := &compute_api.VirtualNetworksListParams{}
		if projectFlag != "" {
			params.ProjectId = &projectFlag
		}
		
		return client.API().VirtualNetworksListWithResponse(ctx, params)
	}

	// Execute using the generic command helper
	return commands.ExecuteCommand[compute_api.VirtualNetwork](
		cmd,
		apiCall,
		rendering.VirtualNetworkTableRenderer{},
		"networks",
		permissions.ListVirtualNetworksPermissions,
	)
}