package projects

import (
	"github.com/spf13/cobra"
)

// projectsCmd represents the project command
var projectsCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage projects",
	Long: `Project management commands for Eryph.

Projects organize resources and provide access control boundaries in Eryph.
Use these commands to create, list, and manage projects.`,
}

// GetProjectsCommand returns the projects command for registration with root
func GetProjectsCommand() *cobra.Command {
	return projectsCmd
}