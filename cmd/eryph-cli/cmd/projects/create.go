package projects

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/flags/common"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
)

// createCmd represents the project create command
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new project",
	Long: `Create a new project in Eryph.

A project is a container for resources like catlets, networks, and virtual disks.
You can organize resources by placing them in different projects for access control
and resource management.`,
	Example: `  # Create a project by name
  eryph-cli project create --name production
  
  # Create project and don't wait for completion
  eryph-cli project create --name staging --no-wait`,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runProjectCreate,
}

func init() {
	projectsCmd.AddCommand(createCmd)

	// Add common flags
	commands.AddCommonAsyncFlags(createCmd)
	createCmd.Flags().String("name", "", "Name of the project (required)")
	createCmd.MarkFlagRequired("name")
}

func runProjectCreate(cmd *cobra.Command, args []string) error {
	// Extract options
	opts := commands.ExtractCommonAsyncOptions(cmd)
	projectName, _ := cmd.Flags().GetString("name")

	if projectName == "" {
		return fmt.Errorf("project name is required")
	}

	// Define the create operation function
	createOperation := func(ctx context.Context, client compute.ClientInterface) (*compute_api.ProjectsCreateResponse, error) {
		createReq := compute_api.NewProjectRequest{
			Name:          projectName,
			CorrelationId: common.GenerateCorrelationID(),
		}

		return client.API().ProjectsCreateWithResponse(ctx, createReq)
	}

	// Use generic async command handler  
	return commands.ExecuteAsyncCommand(
		cmd,
		"", // No ID or name for create
		"", // No name flag for create  
		nil, // No project filter for project creation
		opts,
		permissions.CreateProjectPermissions,
		func(ctx context.Context, client compute.ClientInterface, _ string) (interface{}, error) {
			return createOperation(ctx, client)
		},
		commands.ProjectResolver{},
		"project",
	)
}