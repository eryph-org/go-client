package rendering

import (
	"testing"

	"github.com/eryph-org/go-client/compute_api"
)

func TestCatletListResponse_GetValue(t *testing.T) {
	catlets := []compute_api.Catlet{
		{Id: "catlet-1", Name: "test-catlet-1"},
		{Id: "catlet-2", Name: "test-catlet-2"},
	}
	
	response := CatletListResponse{
		CatletList: &compute_api.CatletList{
			Value: catlets,
		},
	}
	
	result := response.GetValue()
	if len(result) != 2 {
		t.Errorf("expected 2 catlets, got %d", len(result))
	}
	
	if result[0].Id != "catlet-1" {
		t.Errorf("expected first catlet ID 'catlet-1', got '%s'", result[0].Id)
	}
}

func TestProjectListResponse_GetValue(t *testing.T) {
	projects := []compute_api.Project{
		{Id: "project-1", Name: "test-project-1"},
		{Id: "project-2", Name: "test-project-2"},
	}
	
	response := ProjectListResponse{
		ProjectList: &compute_api.ProjectList{
			Value: projects,
		},
	}
	
	result := response.GetValue()
	if len(result) != 2 {
		t.Errorf("expected 2 projects, got %d", len(result))
	}
	
	if result[0].Id != "project-1" {
		t.Errorf("expected first project ID 'project-1', got '%s'", result[0].Id)
	}
}

func TestVirtualNetworkListResponse_GetValue(t *testing.T) {
	networks := []compute_api.VirtualNetwork{
		{Id: "network-1", Name: "test-network-1"},
		{Id: "network-2", Name: "test-network-2"},
	}
	
	response := VirtualNetworkListResponse{
		VirtualNetworkList: &compute_api.VirtualNetworkList{
			Value: networks,
		},
	}
	
	result := response.GetValue()
	if len(result) != 2 {
		t.Errorf("expected 2 networks, got %d", len(result))
	}
	
	if result[0].Id != "network-1" {
		t.Errorf("expected first network ID 'network-1', got '%s'", result[0].Id)
	}
}

func TestCatletTableRenderer_Headers(t *testing.T) {
	renderer := CatletTableRenderer{}
	headers := renderer.Headers()
	
	expected := []string{"ID", "Name", "Status", "Project", "VM ID"}
	if len(headers) != len(expected) {
		t.Errorf("expected %d headers, got %d", len(expected), len(headers))
		return
	}
	
	for i, header := range expected {
		if headers[i] != header {
			t.Errorf("header %d: expected '%s', got '%s'", i, header, headers[i])
		}
	}
}

func TestCatletTableRenderer_Row(t *testing.T) {
	renderer := CatletTableRenderer{}
	
	tests := []struct {
		name     string
		catlet   compute_api.Catlet
		expected []string
	}{
		{
			name: "full catlet data",
			catlet: compute_api.Catlet{
				Id:     "catlet-123",
				Name:   "test-catlet",
				Status: compute_api.CatletStatusRunning,
				VmId:   "vm-456",
				Project: compute_api.Project{
					Id:   "project-789",
					Name: "test-project",
				},
			},
			expected: []string{"catlet-123", "test-catlet", "Running", "test-project", "vm-456"},
		},
		{
			name: "catlet with missing optional fields",
			catlet: compute_api.Catlet{
				Id:     "catlet-123",
				Name:   "",
				Status: compute_api.CatletStatusStopped,
				VmId:   "",
				Project: compute_api.Project{
					Id:   "project-789",
					Name: "",
				},
			},
			expected: []string{"catlet-123", "-", "Stopped", "project-789", "-"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderer.Row(tt.catlet)
			
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d columns, got %d", len(tt.expected), len(result))
				return
			}
			
			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("column %d: expected '%s', got '%s'", i, expected, result[i])
				}
			}
		})
	}
}

func TestCatletTableRenderer_ColumnConfigs(t *testing.T) {
	renderer := CatletTableRenderer{}
	configs := renderer.ColumnConfigs()
	
	if len(configs) != 5 {
		t.Errorf("expected 5 column configs, got %d", len(configs))
	}
	
	// Check that column numbers are sequential
	for i, config := range configs {
		expectedNum := i + 1
		if config.Number != expectedNum {
			t.Errorf("column %d: expected number %d, got %d", i, expectedNum, config.Number)
		}
	}
}

func TestProjectTableRenderer_Headers(t *testing.T) {
	renderer := ProjectTableRenderer{}
	headers := renderer.Headers()
	
	expected := []string{"ID", "Name", "Tenant ID"}
	if len(headers) != len(expected) {
		t.Errorf("expected %d headers, got %d", len(expected), len(headers))
		return
	}
	
	for i, header := range expected {
		if headers[i] != header {
			t.Errorf("header %d: expected '%s', got '%s'", i, header, headers[i])
		}
	}
}

func TestProjectTableRenderer_Row(t *testing.T) {
	renderer := ProjectTableRenderer{}
	
	project := compute_api.Project{
		Id:       "project-123",
		Name:     "test-project",
		TenantId: "tenant-456",
	}
	
	expected := []string{"project-123", "test-project", "tenant-456"}
	result := renderer.Row(project)
	
	if len(result) != len(expected) {
		t.Errorf("expected %d columns, got %d", len(expected), len(result))
		return
	}
	
	for i, expected := range expected {
		if result[i] != expected {
			t.Errorf("column %d: expected '%s', got '%s'", i, expected, result[i])
		}
	}
}

func TestVirtualNetworkTableRenderer_Headers(t *testing.T) {
	renderer := VirtualNetworkTableRenderer{}
	headers := renderer.Headers()
	
	expected := []string{"ID", "Name", "Environment", "Project", "IP Network"}
	if len(headers) != len(expected) {
		t.Errorf("expected %d headers, got %d", len(expected), len(headers))
		return
	}
	
	for i, header := range expected {
		if headers[i] != header {
			t.Errorf("header %d: expected '%s', got '%s'", i, header, headers[i])
		}
	}
}

func TestVirtualNetworkTableRenderer_Row(t *testing.T) {
	renderer := VirtualNetworkTableRenderer{}
	
	ipNetwork := "192.168.1.0/24"
	network := compute_api.VirtualNetwork{
		Id:          "network-123",
		Name:        "test-network",
		Environment: "default",
		IpNetwork:   &ipNetwork,
		Project: compute_api.Project{
			Id:   "project-456",
			Name: "test-project",
		},
	}
	
	expected := []string{"network-123", "test-network", "default", "test-project", "192.168.1.0/24"}
	result := renderer.Row(network)
	
	if len(result) != len(expected) {
		t.Errorf("expected %d columns, got %d", len(expected), len(result))
		return
	}
	
	for i, expected := range expected {
		if result[i] != expected {
			t.Errorf("column %d: expected '%s', got '%s'", i, expected, result[i])
		}
	}
}

func TestCatletResourceRenderer_RenderResource(t *testing.T) {
	renderer := CatletResourceRenderer{}
	catlet := compute_api.Catlet{
		Id:     "catlet-123",
		Name:   "test-catlet",
		Status: compute_api.CatletStatusRunning,
		VmId:   "vm-456",
		Project: compute_api.Project{
			Id:   "project-789",
			Name: "test-project",
		},
	}
	
	tests := []struct {
		name        string
		format      string
		expectError bool
	}{
		{
			name:        "json format",
			format:      "json",
			expectError: false,
		},
		{
			name:        "yaml format - not supported",
			format:      "yaml",
			expectError: true,
		},
		{
			name:        "table format (default)",
			format:      "table",
			expectError: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := renderer.RenderResource(catlet, tt.format)
			
			if tt.expectError && err == nil {
				t.Errorf("expected error for format '%s', got none", tt.format)
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error for format '%s': %v", tt.format, err)
			}
		})
	}
}

func TestProjectResourceRenderer_RenderResource(t *testing.T) {
	renderer := ProjectResourceRenderer{}
	project := compute_api.Project{
		Id:       "project-123",
		Name:     "test-project",
		TenantId: "tenant-456",
	}
	
	// Test JSON format
	err := renderer.RenderResource(project, "json")
	if err != nil {
		t.Errorf("unexpected error for JSON format: %v", err)
	}
	
	// Test YAML format (should error)
	err = renderer.RenderResource(project, "yaml")
	if err == nil {
		t.Errorf("expected error for YAML format, got none")
	}
	
	// Test table format
	err = renderer.RenderResource(project, "table")
	if err != nil {
		t.Errorf("unexpected error for table format: %v", err)
	}
}

func TestVirtualNetworkResourceRenderer_RenderResource(t *testing.T) {
	renderer := VirtualNetworkResourceRenderer{}
	ipNetwork := "192.168.1.0/24"
	network := compute_api.VirtualNetwork{
		Id:          "network-123",
		Name:        "test-network",
		Environment: "default",
		IpNetwork:   &ipNetwork,
		Project: compute_api.Project{
			Id:   "project-456",
			Name: "test-project",
		},
	}
	
	// Test JSON format
	err := renderer.RenderResource(network, "json")
	if err != nil {
		t.Errorf("unexpected error for JSON format: %v", err)
	}
	
	// Test table format
	err = renderer.RenderResource(network, "table")
	if err != nil {
		t.Errorf("unexpected error for table format: %v", err)
	}
}

func TestYamlResourceRenderer_RenderResource(t *testing.T) {
	renderer := YamlResourceRenderer{}
	data := map[string]interface{}{
		"key": "value",
		"nested": map[string]interface{}{
			"inner": "data",
		},
	}
	
	// Test JSON format
	err := renderer.RenderResource(data, "json")
	if err != nil {
		t.Errorf("unexpected error for JSON format: %v", err)
	}
	
	// Test YAML format (currently falls back to JSON)
	err = renderer.RenderResource(data, "yaml")
	if err != nil {
		t.Errorf("unexpected error for YAML format: %v", err)
	}
	
	// Test default format
	err = renderer.RenderResource(data, "")
	if err != nil {
		t.Errorf("unexpected error for default format: %v", err)
	}
}