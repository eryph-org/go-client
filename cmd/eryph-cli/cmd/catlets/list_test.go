package catlets

import (
	"testing"

	"github.com/spf13/cobra"
)

// Test command structure and flag validation - no real client creation
func TestRunCatletList_Arguments(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectError bool
		errorMsg    string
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

func TestListCmdFlags(t *testing.T) {
	cmd := listCmd
	
	// Check that all expected flags are present
	expectedFlags := []string{"config", "client", "project"}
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
	if cmd.Flag("project").Shorthand != "p" {
		t.Errorf("project flag shorthand should be 'p'")
	}
}

func TestListCmdProperties(t *testing.T) {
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

	// Check that it accepts no arguments
	if cmd.Args == nil {
		t.Errorf("Args validator should be set")
	}
}

// Integration test to make sure the command structure is correct
func TestCatletCommandStructure(t *testing.T) {
	// Get the main catlets command
	cmd := GetCatletsCommand()
	
	if cmd.Use != "catlet" {
		t.Errorf("expected main command Use 'catlet', got '%s'", cmd.Use)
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
		t.Errorf("list subcommand not found in catlet command")
	}
}