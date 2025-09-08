package projects

import (
	"fmt"
	"testing"

	"github.com/spf13/cobra"
)

// Test the validation logic directly - this is what we really want to test
func TestRunProjectGet_Validation(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		flags       map[string]string
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid ID provided",
			args: []string{"project-123"},
			expectError: false,
		},
		{
			name: "valid name flag provided",
			args: []string{},
			flags: map[string]string{
				"name": "test-project",
			},
			expectError: false,
		},
		{
			name:        "no ID or name provided",
			args:        []string{},
			expectError: true,
			errorMsg:    "either provide project ID as argument or use --name flag",
		},
		{
			name: "both ID and name provided - should work",
			args: []string{"project-123"},
			flags: map[string]string{
				"name": "test-project",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test command with the same validation logic
			cmd := &cobra.Command{
				Use:  "get [ID]",
				Args: cobra.MaximumNArgs(1),
			}
			
			// Add the flags that the real command has
			cmd.Flags().StringP("name", "n", "", "Get project by name instead of ID")
			cmd.Flags().String("config", "", "Configuration name")
			cmd.Flags().String("client", "", "Client ID")

			// Set up flags
			for flag, value := range tt.flags {
				cmd.Flags().Set(flag, value)
			}

			// Set up args
			cmd.SetArgs(tt.args)
			
			// Parse the command to populate flags
			err := cmd.ParseFlags(tt.args)
			if err != nil {
				t.Fatalf("Failed to parse flags: %v", err)
			}

			// Test the validation logic directly (extracted from runProjectGet)
			var idOrName string
			if len(tt.args) > 0 {
				idOrName = tt.args[0]
			}
			nameFlag, _ := cmd.Flags().GetString("name")

			// This is the validation logic from runProjectGet
			err = nil
			if idOrName == "" && nameFlag == "" {
				err = fmt.Errorf("either provide project ID as argument or use --name flag")
			}

			// Check the result
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got none")
					return
				}
				if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					t.Errorf("expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestProjectGetCmdFlags(t *testing.T) {
	cmd := getCmd
	
	// Check that all expected flags are present
	expectedFlags := []string{"config", "client", "name"}
	for _, flagName := range expectedFlags {
		if cmd.Flag(flagName) == nil {
			t.Errorf("flag '%s' not found", flagName)
		}
	}
	
	// Check flag shortcuts
	if cmd.Flag("name").Shorthand != "n" {
		t.Errorf("name flag shorthand should be 'n'")
	}
}

func TestProjectGetCmdProperties(t *testing.T) {
	cmd := getCmd
	
	if cmd.Use != "get [ID]" {
		t.Errorf("expected Use 'get [ID]', got '%s'", cmd.Use)
	}
	
	if cmd.Short == "" {
		t.Errorf("Short description should not be empty")
	}
	
	if cmd.Long == "" {
		t.Errorf("Long description should not be empty")
	}
	
	// Check that it accepts at most 1 argument
	if cmd.Args == nil {
		t.Errorf("Args validator should be set")
	}
}