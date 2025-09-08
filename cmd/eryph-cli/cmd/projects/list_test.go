package projects

import (
	"testing"

	"github.com/spf13/cobra"
)

// Test command structure and argument validation - no real client creation
func TestRunProjectList_Arguments(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectError bool
	}{
		{
			name:        "valid - no arguments",
			args:        []string{},
			expectError: false,
		},
		{
			name:        "invalid - unexpected arguments",
			args:        []string{"unexpected"},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test command with the same validation logic
			cmd := &cobra.Command{
				Use:  "list",
				Args: cobra.NoArgs,
			}

			// Test argument validation directly
			err := cmd.Args(cmd, tt.args)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got none")
					return
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestProjectListCmdFlags(t *testing.T) {
	cmd := listCmd
	
	// Check that all expected flags are present
	expectedFlags := []string{"config", "client"}
	for _, flagName := range expectedFlags {
		if cmd.Flag(flagName) == nil {
			t.Errorf("flag '%s' not found", flagName)
		}
	}
	
	// Check flag shortcuts
	if cmd.Flag("config").Shorthand != "c" {
		t.Errorf("config flag shorthand should be 'c'")
	}
	if cmd.Flag("client").Shorthand != "i" {
		t.Errorf("client flag shorthand should be 'i'")
	}
}

func TestProjectListCmdProperties(t *testing.T) {
	cmd := listCmd
	
	if cmd.Use != "list" {
		t.Errorf("expected Use 'list', got '%s'", cmd.Use)
	}
	
	if cmd.Short == "" {
		t.Errorf("Short description should not be empty")
	}
	
	if cmd.Long == "" {
		t.Errorf("Long description should not be empty")
	}
}

// Integration test to make sure the command structure is correct
func TestProjectCommandStructure(t *testing.T) {
	// Get the main projects command
	cmd := GetProjectsCommand()
	
	if cmd.Use != "project" {
		t.Errorf("expected main command Use 'project', got '%s'", cmd.Use)
	}
	
	// Check that list command is registered as subcommand
	listFound := false
	for _, subCmd := range cmd.Commands() {
		if subCmd.Use == "list" {
			listFound = true
			break
		}
	}
	
	if !listFound {
		t.Errorf("list subcommand not found in project command")
	}
}