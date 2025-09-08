package commands

import (
	"context"
	"testing"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
)

// Test the extraction logic directly - this is the core functionality we want to test
func TestCatletResolver_ExtractResults(t *testing.T) {
	resolver := CatletResolver{}
	
	tests := []struct {
		name        string
		response    *compute_api.CatletsListResponse
		targetName  string
		expected    []ResolveResult
		expectError bool
	}{
		{
			name:       "successful extraction - single match",
			targetName: "test-catlet",
			response: &compute_api.CatletsListResponse{
				JSON200: &compute_api.CatletList{
					Value: []compute_api.Catlet{
						{
							Id:   "catlet-123",
							Name: "test-catlet",
							Project: compute_api.Project{
								Id:   "project-456",
								Name: "test-project",
							},
						},
					},
				},
			},
			expected: []ResolveResult{
				{
					ID:          "catlet-123",
					Name:        "test-catlet",
					ProjectID:   "project-456",
					ProjectName: "test-project",
				},
			},
		},
		{
			name:       "no matches",
			targetName: "nonexistent-catlet",
			response: &compute_api.CatletsListResponse{
				JSON200: &compute_api.CatletList{
					Value: []compute_api.Catlet{
						{
							Id:   "catlet-123",
							Name: "other-catlet",
							Project: compute_api.Project{
								Id:   "project-456",
								Name: "test-project",
							},
						},
					},
				},
			},
			expected: []ResolveResult{},
		},
		{
			name:       "nil JSON200",
			targetName: "test-catlet",
			response: &compute_api.CatletsListResponse{
				JSON200: nil,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := resolver.extractResults(tt.response, tt.targetName)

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

			if len(results) != len(tt.expected) {
				t.Errorf("expected %d results, got %d", len(tt.expected), len(results))
				return
			}

			for i, expected := range tt.expected {
				if results[i] != expected {
					t.Errorf("result %d: expected %+v, got %+v", i, expected, results[i])
				}
			}
		})
	}
}

func TestCatletResolver_GetResourceType(t *testing.T) {
	resolver := CatletResolver{}
	if got := resolver.GetResourceType(); got != "catlet" {
		t.Errorf("expected 'catlet', got '%s'", got)
	}
}

func TestProjectResolver_ExtractResults(t *testing.T) {
	resolver := ProjectResolver{}
	
	tests := []struct {
		name        string
		response    *compute_api.ProjectsListResponse
		targetName  string
		expected    []ResolveResult
		expectError bool
	}{
		{
			name:       "successful extraction - single match",
			targetName: "test-project",
			response: &compute_api.ProjectsListResponse{
				JSON200: &compute_api.ProjectList{
					Value: []compute_api.Project{
						{
							Id:   "project-123",
							Name: "test-project",
						},
					},
				},
			},
			expected: []ResolveResult{
				{
					ID:          "project-123",
					Name:        "test-project",
					ProjectID:   "project-123", // Projects reference themselves
					ProjectName: "test-project",
				},
			},
		},
		{
			name:       "no matches",
			targetName: "nonexistent-project",
			response: &compute_api.ProjectsListResponse{
				JSON200: &compute_api.ProjectList{
					Value: []compute_api.Project{
						{
							Id:   "project-123",
							Name: "other-project",
						},
					},
				},
			},
			expected: []ResolveResult{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := resolver.extractResults(tt.response, tt.targetName)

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

			if len(results) != len(tt.expected) {
				t.Errorf("expected %d results, got %d", len(tt.expected), len(results))
				return
			}

			for i, expected := range tt.expected {
				if results[i] != expected {
					t.Errorf("result %d: expected %+v, got %+v", i, expected, results[i])
				}
			}
		})
	}
}

func TestVirtualNetworkResolver_ExtractResults(t *testing.T) {
	resolver := VirtualNetworkResolver{}
	
	response := &compute_api.VirtualNetworksListResponse{
		JSON200: &compute_api.VirtualNetworkList{
			Value: []compute_api.VirtualNetwork{
				{
					Id:   "network-123",
					Name: "test-network",
					Project: compute_api.Project{
						Id:   "project-456",
						Name: "test-project",
					},
				},
			},
		},
	}

	results, err := resolver.extractResults(response, "test-network")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	expected := []ResolveResult{
		{
			ID:          "network-123",
			Name:        "test-network",
			ProjectID:   "project-456",
			ProjectName: "test-project",
		},
	}

	if len(results) != 1 || results[0] != expected[0] {
		t.Errorf("expected %+v, got %+v", expected, results)
	}
}

func TestResolveResourceName(t *testing.T) {
	tests := []struct {
		name        string
		mockResults []ResolveResult
		mockErr     error
		expectedID  string
		expectError bool
		errorMsg    string
	}{
		{
			name: "single match returns ID",
			mockResults: []ResolveResult{
				{ID: "catlet-123", Name: "test-catlet"},
			},
			expectedID: "catlet-123",
		},
		{
			name:        "no matches - error",
			mockResults: []ResolveResult{},
			expectError: true,
			errorMsg:    "no catlet found with name 'nonexistent'",
		},
		{
			name: "multiple matches - error",
			mockResults: []ResolveResult{
				{ID: "catlet-1", Name: "duplicate-name", ProjectName: "project-1"},
				{ID: "catlet-2", Name: "duplicate-name", ProjectName: "project-2"},
			},
			expectError: true,
			errorMsg:    "multiple catlets named 'duplicate-name' found, specify --project or use ID directly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock resolver
			mockResolver := &mockResolver{
				results: tt.mockResults,
				err:     tt.mockErr,
				resourceType: "catlet",
			}

			testName := "test-name"
			if tt.name == "no matches - error" {
				testName = "nonexistent"
			} else if tt.name == "multiple matches - error" {
				testName = "duplicate-name"
			}
			result, err := ResolveResourceName(nil, nil, mockResolver, testName, nil)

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
				return
			}

			if result != tt.expectedID {
				t.Errorf("expected ID '%s', got '%s'", tt.expectedID, result)
			}
		})
	}
}

// Mock resolver for testing ResolveResourceName
type mockResolver struct {
	results      []ResolveResult
	err          error
	resourceType string
}

func (m *mockResolver) ResolveByName(ctx context.Context, executor *compute.Executor, name string, projectID *string) ([]ResolveResult, error) {
	return m.results, m.err
}

func (m *mockResolver) GetResourceType() string {
	return m.resourceType
}

func TestResolveResourceID(t *testing.T) {
	tests := []struct {
		name        string
		idOrName    string
		nameFlag    string
		expected    string
		expectError bool
	}{
		{
			name:     "ID provided as argument",
			idOrName: "catlet-123",
			nameFlag: "",
			expected: "catlet-123",
		},
		{
			name:        "no ID or name provided",
			idOrName:    "",
			nameFlag:    "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ResolveResourceID(
				nil, // context not used when ID is provided
				nil, // client not used when ID is provided
				tt.idOrName,
				tt.nameFlag,
				nil,
				CatletResolver{},
				"catlet",
			)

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

			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}