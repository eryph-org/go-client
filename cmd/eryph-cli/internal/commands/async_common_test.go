package commands

import (
	"net/http"
	"testing"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute_api"
)

func TestExtractCommonAsyncOptions(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("config", "test-config", "")
	cmd.Flags().String("client", "test-client", "")
	cmd.Flags().Bool("no-wait", true, "")
	cmd.Flags().Bool("logs", true, "")
	
	root := &cobra.Command{}
	root.PersistentFlags().String("format", "json", "")
	root.AddCommand(cmd) // Add cmd as child of root

	opts := ExtractCommonAsyncOptions(cmd)

	expected := CommonAsyncOptions{
		CommonListOptions: CommonListOptions{
			ConfigName: "test-config",
			ClientID:   "test-client",
			Format:     "json",
		},
		NoWait: true,
		Logs:   true,
	}

	if opts.ConfigName != expected.ConfigName {
		t.Errorf("ConfigName: expected '%s', got '%s'", expected.ConfigName, opts.ConfigName)
	}
	if opts.ClientID != expected.ClientID {
		t.Errorf("ClientID: expected '%s', got '%s'", expected.ClientID, opts.ClientID)
	}
	if opts.Format != expected.Format {
		t.Errorf("Format: expected '%s', got '%s'", expected.Format, opts.Format)
	}
	if opts.NoWait != expected.NoWait {
		t.Errorf("NoWait: expected %v, got %v", expected.NoWait, opts.NoWait)
	}
	if opts.Logs != expected.Logs {
		t.Errorf("Logs: expected %v, got %v", expected.Logs, opts.Logs)
	}
}

func TestGetTaskDisplayName(t *testing.T) {
	tests := []struct {
		name     string
		task     compute_api.OperationTask
		expected string
	}{
		{
			name: "task with display name",
			task: compute_api.OperationTask{
				Name:        "task-name",
				DisplayName: stringPtr("Custom Display Name"),
			},
			expected: "Custom Display Name",
		},
		{
			name: "task without display name",
			task: compute_api.OperationTask{
				Name: "task-name",
			},
			expected: "task-name",
		},
		{
			name: "task with empty display name",
			task: compute_api.OperationTask{
				Name:        "task-name",
				DisplayName: stringPtr(""),
			},
			expected: "task-name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getTaskDisplayName(tt.task)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestGetTaskStatusIcon(t *testing.T) {
	tests := []struct {
		name     string
		status   compute_api.OperationTaskStatus
		expected string
	}{
		{
			name:     "queued",
			status:   compute_api.OperationTaskStatusQueued,
			expected: "⏳",
		},
		{
			name:     "running",
			status:   compute_api.OperationTaskStatusRunning,
			expected: "▶",
		},
		{
			name:     "completed",
			status:   compute_api.OperationTaskStatusCompleted,
			expected: "✓",
		},
		{
			name:     "failed",
			status:   compute_api.OperationTaskStatusFailed,
			expected: "✗",
		},
		{
			name:     "unknown status",
			status:   compute_api.OperationTaskStatus("unknown"),
			expected: "○",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getTaskStatusIcon(tt.status)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestShouldUseLogsMode(t *testing.T) {
	tests := []struct {
		name     string
		logs     bool
		expected bool
	}{
		{
			name:     "logs enabled",
			logs:     true,
			expected: true,
		},
		{
			name:     "logs disabled",
			logs:     false,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shouldUseLogsMode(tt.logs)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestConfirmDestroy(t *testing.T) {
	tests := []struct {
		name         string
		resourceType string
		resourceName string
		resourceID   string
		force        bool
		expectError  bool
	}{
		{
			name:         "force enabled - no confirmation needed",
			resourceType: "catlet",
			resourceName: "test-catlet",
			resourceID:   "catlet-123",
			force:        true,
			expectError:  false,
		},
		// Note: Testing interactive confirmation would require mocking stdin
		// which is complex in unit tests. In a real scenario, you'd mock the input.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ConfirmDestroy(tt.resourceType, tt.resourceName, tt.resourceID, tt.force)
			
			if tt.expectError && err == nil {
				t.Errorf("expected error, got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestAddCommonAsyncFlags(t *testing.T) {
	cmd := &cobra.Command{}
	
	AddCommonAsyncFlags(cmd)
	
	// Check that flags were added
	flags := []string{"config", "client", "no-wait", "logs"}
	for _, flagName := range flags {
		if cmd.Flag(flagName) == nil {
			t.Errorf("%s flag not added", flagName)
		}
	}
	
	// Check flag properties
	configFlag := cmd.Flag("config")
	if configFlag.Shorthand != "c" {
		t.Errorf("config flag shorthand: expected 'c', got '%s'", configFlag.Shorthand)
	}
	
	clientFlag := cmd.Flag("client")
	if clientFlag.Shorthand != "i" {
		t.Errorf("client flag shorthand: expected 'i', got '%s'", clientFlag.Shorthand)
	}
}

func TestAddCommonDestroyFlags(t *testing.T) {
	cmd := &cobra.Command{}
	
	AddCommonDestroyFlags(cmd)
	
	// Check that async flags were added
	asyncFlags := []string{"config", "client", "no-wait", "logs"}
	for _, flagName := range asyncFlags {
		if cmd.Flag(flagName) == nil {
			t.Errorf("%s flag not added", flagName)
		}
	}
	
	// Check that force flag was added
	if cmd.Flag("force") == nil {
		t.Errorf("force flag not added")
	}
	
	forceFlag := cmd.Flag("force")
	if forceFlag.Shorthand != "f" {
		t.Errorf("force flag shorthand: expected 'f', got '%s'", forceFlag.Shorthand)
	}
}

func TestExtractOperationFromResponse(t *testing.T) {
	tests := []struct {
		name        string
		response    interface{}
		expectError bool
		expectedID  string
	}{
		{
			name: "catlet create response",
			response: &compute_api.CatletsCreateResponse{
				HTTPResponse: &http.Response{
					StatusCode: 202,
				},
				JSON202: &compute_api.Operation{
					Id: "operation-123",
				},
			},
			expectedID: "operation-123",
		},
		{
			name:        "unsupported response type",
			response:    "invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extractOperationFromResponse(tt.response)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got none")
				}
				return
			}
			
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			if result.Id != tt.expectedID {
				t.Errorf("expected operation ID '%s', got '%s'", tt.expectedID, result.Id)
			}
		})
	}
}

// Test helper function
func stringPtr(s string) *string {
	return &s
}

// Mock operation for testing
func createMockOperation() *compute_api.Operation {
	return &compute_api.Operation{
		Id:     "test-operation-123",
		Status: compute_api.OperationStatusRunning,
		Tasks: &[]compute_api.OperationTask{
			{
				Id:     "task-1",
				Name:   "test-task",
				Status: compute_api.OperationTaskStatusRunning,
			},
		},
	}
}

func TestDisplayOperationResults(t *testing.T) {
	operation := createMockOperation()
	
	// Test table format - should not error
	err := DisplayOperationResults(operation, "table", false)
	if err != nil {
		t.Errorf("unexpected error for table format: %v", err)
	}
	
	// Test JSON format - should not error
	err = DisplayOperationResults(operation, "json", false)
	if err != nil {
		t.Errorf("unexpected error for JSON format: %v", err)
	}
}

func TestDisplayFullOperationResults(t *testing.T) {
	operation := createMockOperation()
	
	// Test table format
	err := DisplayFullOperationResults(operation, "table", true, false)
	if err != nil {
		t.Errorf("unexpected error for table format: %v", err)
	}
	
	// Test JSON format
	err = DisplayFullOperationResults(operation, "json", true, false)
	if err != nil {
		t.Errorf("unexpected error for JSON format: %v", err)
	}
}