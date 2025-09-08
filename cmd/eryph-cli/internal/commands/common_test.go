package commands

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
	"github.com/jedib0t/go-pretty/v6/table"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
)

func TestExtractCommonListOptions(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("config", "test-config", "")
	cmd.Flags().String("client", "test-client", "")
	
	root := &cobra.Command{}
	root.PersistentFlags().String("format", "json", "")
	root.AddCommand(cmd) // Add cmd as child of root

	opts := ExtractCommonListOptions(cmd)

	expected := CommonListOptions{
		ConfigName: "test-config",
		ClientID:   "test-client", 
		Format:     "json",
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
}

func TestSetupComputeClient(t *testing.T) {
	opts := CommonListOptions{
		ConfigName: "test-config",
		ClientID:   "test-client",
		Format:     "table",
	}
	permissions := []string{"read:catlets"}

	// This test will fail in the actual setup due to missing config,
	// but we can test that the function signature and basic structure work
	client, err := SetupComputeClient(opts, permissions)
	
	// Expect an error since we don't have real config
	if err == nil {
		t.Errorf("expected error due to missing configuration, got success")
	}
	
	// Client should be nil when error occurs
	if client != nil {
		t.Errorf("expected nil client on error, got %v", client)
	}
}

func TestAddCommonListFlags(t *testing.T) {
	cmd := &cobra.Command{}
	
	AddCommonListFlags(cmd)
	
	// Check that flags were added
	if cmd.Flag("config") == nil {
		t.Errorf("config flag not added")
	}
	if cmd.Flag("client") == nil {
		t.Errorf("client flag not added")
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

func TestListResponseProcessor_ProcessResponse(t *testing.T) {
	processor := ListResponseProcessor[compute_api.Catlet]{}
	
	tests := []struct {
		name        string
		response    interface{}
		expectError bool
		expectCount int
	}{
		{
			name: "catlets list response",
			response: &compute_api.CatletsListResponse{
				JSON200: &compute_api.CatletList{
					Value: []compute_api.Catlet{
						{Id: "catlet-1", Name: "test-catlet-1"},
						{Id: "catlet-2", Name: "test-catlet-2"},
					},
				},
			},
			expectCount: 2,
		},
		{
			name: "catlets list response - nil JSON200",
			response: &compute_api.CatletsListResponse{
				JSON200: nil,
			},
			expectError: true,
		},
		{
			name:        "unsupported response type",
			response:    "invalid",
			expectError: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := processor.ProcessResponse(tt.response)
			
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
			
			if len(result) != tt.expectCount {
				t.Errorf("expected %d items, got %d", tt.expectCount, len(result))
			}
		})
	}
}

func TestListResponseProcessor_ProcessSingleResponse(t *testing.T) {
	processor := ListResponseProcessor[compute_api.Catlet]{}
	
	_, err := processor.ProcessSingleResponse(&compute_api.CatletsGetResponse{})
	
	if err == nil {
		t.Errorf("expected error for single response processing, got none")
	}
}

func TestGetResponseProcessor_ProcessSingleResponse(t *testing.T) {
	processor := GetResponseProcessor[compute_api.Catlet]{}
	
	tests := []struct {
		name        string
		response    interface{}
		expectError bool
		expectedID  string
	}{
		{
			name: "catlet get response",
			response: &compute_api.CatletsGetResponse{
				JSON200: &compute_api.Catlet{
					Id:   "catlet-123",
					Name: "test-catlet",
				},
			},
			expectedID: "catlet-123",
		},
		{
			name: "catlet get response - nil JSON200",
			response: &compute_api.CatletsGetResponse{
				JSON200: nil,
			},
			expectError: true,
		},
		{
			name:        "unsupported response type",
			response:    "invalid",
			expectError: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := processor.ProcessSingleResponse(tt.response)
			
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
				t.Errorf("expected ID '%s', got '%s'", tt.expectedID, result.Id)
			}
		})
	}
}

func TestGetResponseProcessor_ProcessResponse(t *testing.T) {
	processor := GetResponseProcessor[compute_api.Catlet]{}
	
	_, err := processor.ProcessResponse(&compute_api.CatletsListResponse{})
	
	if err == nil {
		t.Errorf("expected error for list response processing, got none")
	}
}

func TestGetOperationVerb(t *testing.T) {
	tests := []struct {
		name     string
		renderer interface{}
		expected string
	}{
		{
			name:     "table renderer",
			renderer: TestTableRenderer{},
			expected: "list",
		},
		{
			name:     "resource renderer", 
			renderer: TestResourceRenderer{},
			expected: "get",
		},
		{
			name:     "unknown renderer",
			renderer: "unknown",
			expected: "process",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getOperationVerb(tt.renderer)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestGetExecutor(t *testing.T) {
	// Test with executor in context
	executor := compute.NewExecutor()
	ctx := context.WithValue(context.Background(), "executor", executor)
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	
	result := GetExecutor(cmd)
	if result != executor {
		t.Errorf("expected executor from context, got different instance")
	}
	
	// Test without executor in context (should return default)
	cmd2 := &cobra.Command{}
	cmd2.SetContext(context.Background())
	
	result2 := GetExecutor(cmd2)
	if result2 == nil {
		t.Errorf("expected default executor, got nil")
	}
}

// Test helper types
type TestTableRenderer struct{}

func (r TestTableRenderer) Headers() []string {
	return []string{"ID", "Name"}
}

func (r TestTableRenderer) Row(item interface{}) []string {
	return []string{"test-id", "test-name"}
}

func (r TestTableRenderer) ColumnConfigs() []table.ColumnConfig {
	return []table.ColumnConfig{}
}

type TestResourceRenderer struct{}

func (r TestResourceRenderer) RenderResource(item interface{}, format string) error {
	return nil
}

// Test with concrete implementations to match the actual type checking
func TestGetOperationVerbWithSpecificTypes(t *testing.T) {
	// Create mock implementations that satisfy the interfaces
	tableRenderer := mockTableRenderer{}
	resourceRenderer := mockResourceRenderer{}
	
	if getOperationVerb(tableRenderer) != "list" {
		t.Errorf("table renderer should return 'list'")
	}
	
	if getOperationVerb(resourceRenderer) != "get" {
		t.Errorf("resource renderer should return 'get'")
	}
}

// Mock implementations for testing
type mockTableRenderer struct{}
func (m mockTableRenderer) Headers() []string { return []string{} }
func (m mockTableRenderer) Row(item interface{}) []string { return []string{} }
func (m mockTableRenderer) ColumnConfigs() []table.ColumnConfig { return []table.ColumnConfig{} }

type mockResourceRenderer struct{}  
func (m mockResourceRenderer) RenderResource(item interface{}, format string) error { return nil }