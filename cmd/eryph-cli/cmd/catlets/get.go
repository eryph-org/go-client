package catlets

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

// getCmd represents the catlet get command
var getCmd = &cobra.Command{
	Use:   "get [ID]",
	Short: "Get catlet details",
	Long: `Get detailed information about a specific catlet.

You can specify the catlet by ID (as argument) or by name using the --name flag.
If multiple catlets have the same name, you must specify the project or use the ID.`,
	Example: `  # Get catlet by ID
  eryph-cli catlet get abc-123-def

  # Get catlet by name (must be unique)
  eryph-cli catlet get --name my-catlet

  # Get catlet by name in specific project
  eryph-cli catlet get --name my-catlet --project production

  # Get as JSON
  eryph-cli catlet get abc-123-def --format json`,
	Args:         cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCatletGet,
}

func init() {
	catletsCmd.AddCommand(getCmd)

	// Add common flags
	commands.AddCommonListFlags(getCmd)
	getCmd.Flags().StringP("name", "n", "", "Get catlet by name instead of ID")
	getCmd.Flags().String("project", "", "Project name/ID (used with --name)")
}

func runCatletGet(cmd *cobra.Command, args []string) error {
	var idOrName string
	if len(args) > 0 {
		idOrName = args[0]
	}
	nameFlag, _ := cmd.Flags().GetString("name")
	projectFlag, _ := cmd.Flags().GetString("project")

	var projectPtr *string
	if projectFlag != "" {
		projectPtr = &projectFlag
	}

	// Validate that either ID or name is provided
	if idOrName == "" && nameFlag == "" {
		return fmt.Errorf("either provide catlet ID as argument or use --name flag")
	}

	// Create API call that includes catlet resolution
	apiCall := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		// Type assert to concrete client for resolver
		concreteClient, ok := client.(*compute.Client)
		if !ok {
			return nil, fmt.Errorf("expected *compute.Client, got %T", client)
		}
		
		// Resolve the catlet ID using existing resolver logic
		catletID, err := commands.ResolveResourceID(ctx, concreteClient, idOrName, nameFlag, projectPtr, commands.CatletResolver{}, "catlet")
		if err != nil {
			return nil, err
		}
		
		// Then make the actual API call
		return client.API().CatletsGetWithResponse(ctx, catletID)
	}

	// Execute using the generic command helper
	return commands.ExecuteCommand[compute_api.Catlet](
		cmd,
		apiCall,
		rendering.CatletResourceRenderer{},
		"catlet",
		permissions.GetCatletPermissions,
	)
}