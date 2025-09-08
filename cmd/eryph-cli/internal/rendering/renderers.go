package rendering

import (
	"encoding/json"
	"fmt" 
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/eryph-org/go-client/compute_api"
)

// CatletListResponse wraps the API response to implement ListResponse interface
type CatletListResponse struct {
	*compute_api.CatletList
}

func (c CatletListResponse) GetValue() []compute_api.Catlet {
	return c.Value
}

// ProjectListResponse wraps the API response to implement ListResponse interface
type ProjectListResponse struct {
	*compute_api.ProjectList
}

func (p ProjectListResponse) GetValue() []compute_api.Project {
	return p.Value
}

// VirtualNetworkListResponse wraps the API response to implement ListResponse interface
type VirtualNetworkListResponse struct {
	*compute_api.VirtualNetworkList
}

func (n VirtualNetworkListResponse) GetValue() []compute_api.VirtualNetwork {
	return n.Value
}

// CatletTableRenderer implements TableRenderer for Catlet
type CatletTableRenderer struct{}

func (r CatletTableRenderer) Headers() []string {
	return []string{"ID", "Name", "Status", "Project", "VM ID"}
}

func (r CatletTableRenderer) Row(catlet compute_api.Catlet) []string {
	name := catlet.Name
	if name == "" {
		name = "-"
	}

	projectName := catlet.Project.Name
	if projectName == "" {
		projectName = catlet.Project.Id
	}

	vmID := catlet.VmId
	if vmID == "" {
		vmID = "-"
	}

	return []string{
		catlet.Id,
		name,
		string(catlet.Status),
		projectName,
		vmID,
	}
}

func (r CatletTableRenderer) ColumnConfigs() []table.ColumnConfig {
	return []table.ColumnConfig{
		{Number: 1, WidthMax: 40},
		{Number: 2, WidthMax: 20},
		{Number: 3, WidthMax: 15},
		{Number: 4, WidthMax: 20},
		{Number: 5, WidthMax: 40},
	}
}

// ProjectTableRenderer implements TableRenderer for Project
type ProjectTableRenderer struct{}

func (r ProjectTableRenderer) Headers() []string {
	return []string{"ID", "Name", "Tenant ID"}
}

func (r ProjectTableRenderer) Row(project compute_api.Project) []string {
	name := project.Name
	if name == "" {
		name = "-"
	}

	tenantId := project.TenantId
	if tenantId == "" {
		tenantId = "-"
	}

	return []string{
		project.Id,
		name,
		tenantId,
	}
}

func (r ProjectTableRenderer) ColumnConfigs() []table.ColumnConfig {
	return []table.ColumnConfig{
		{Number: 1, WidthMax: 40},
		{Number: 2, WidthMax: 30},
		{Number: 3, WidthMax: 40},
	}
}

// Individual resource renderers

// CatletResourceRenderer implements ResourceRenderer for individual Catlet
type CatletResourceRenderer struct{}

func (r CatletResourceRenderer) RenderResource(catlet compute_api.Catlet, format string) error {
	switch format {
	case "json":
		return json.NewEncoder(os.Stdout).Encode(catlet)
	case "yaml":
		return fmt.Errorf("YAML format not supported")
	default:
		// Detailed view for single catlet
		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.SetStyle(table.StyleLight)
		
		t.AppendRow(table.Row{"ID", catlet.Id})
		t.AppendRow(table.Row{"Name", catlet.Name})
		t.AppendRow(table.Row{"Status", string(catlet.Status)})
		t.AppendRow(table.Row{"Project ID", catlet.Project.Id})
		t.AppendRow(table.Row{"Project Name", catlet.Project.Name})
		
		if catlet.VmId != "" {
			t.AppendRow(table.Row{"VM ID", catlet.VmId})
		}
		
		t.Render()
		return nil
	}
}

// ProjectResourceRenderer implements ResourceRenderer for individual Project
type ProjectResourceRenderer struct{}

func (r ProjectResourceRenderer) RenderResource(project compute_api.Project, format string) error {
	switch format {
	case "json":
		return json.NewEncoder(os.Stdout).Encode(project)
	case "yaml":
		return fmt.Errorf("YAML format not supported")
	default:
		// Detailed view for single project
		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.SetStyle(table.StyleLight)
		
		t.AppendRow(table.Row{"ID", project.Id})
		t.AppendRow(table.Row{"Name", project.Name})
		t.AppendRow(table.Row{"Tenant ID", project.TenantId})
		
		t.Render()
		return nil
	}
}

// VirtualNetworkTableRenderer implements TableRenderer for VirtualNetwork
type VirtualNetworkTableRenderer struct{}

func (r VirtualNetworkTableRenderer) Headers() []string {
	return []string{"ID", "Name", "Environment", "Project", "IP Network"}
}

func (r VirtualNetworkTableRenderer) Row(network compute_api.VirtualNetwork) []string {
	name := network.Name
	if name == "" {
		name = "-"
	}

	projectName := network.Project.Name
	if projectName == "" {
		projectName = network.Project.Id
	}

	ipNetwork := ""
	if network.IpNetwork != nil {
		ipNetwork = *network.IpNetwork
	}
	if ipNetwork == "" {
		ipNetwork = "-"
	}

	return []string{
		network.Id,
		name,
		network.Environment,
		projectName,
		ipNetwork,
	}
}

func (r VirtualNetworkTableRenderer) ColumnConfigs() []table.ColumnConfig {
	return []table.ColumnConfig{
		{Number: 1, WidthMax: 40},
		{Number: 2, WidthMax: 20},
		{Number: 3, WidthMax: 15},
		{Number: 4, WidthMax: 20},
		{Number: 5, WidthMax: 20},
	}
}

// VirtualNetworkResourceRenderer implements ResourceRenderer for individual VirtualNetwork
type VirtualNetworkResourceRenderer struct{}

func (r VirtualNetworkResourceRenderer) RenderResource(network compute_api.VirtualNetwork, format string) error {
	switch format {
	case "json":
		return json.NewEncoder(os.Stdout).Encode(network)
	case "yaml":
		return fmt.Errorf("YAML format not supported")
	default:
		// Detailed view for single network
		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.SetStyle(table.StyleLight)
		
		t.AppendRow(table.Row{"ID", network.Id})
		t.AppendRow(table.Row{"Name", network.Name})
		t.AppendRow(table.Row{"Environment", network.Environment})
		t.AppendRow(table.Row{"Provider", network.ProviderName})
		t.AppendRow(table.Row{"Project ID", network.Project.Id})
		t.AppendRow(table.Row{"Project Name", network.Project.Name})
		
		if network.IpNetwork != nil && *network.IpNetwork != "" {
			t.AppendRow(table.Row{"IP Network", *network.IpNetwork})
		}
		
		t.Render()
		return nil
	}
}

// OperationTableRenderer implements TableRenderer for Operation
type OperationTableRenderer struct{}

func (r OperationTableRenderer) Headers() []string {
	return []string{"ID", "Status", "Tasks", "Message"}
}

func (r OperationTableRenderer) Row(operation compute_api.Operation) []string {
	status := string(operation.Status)
	
	// Show task count
	tasks := "0"
	if operation.Tasks != nil {
		tasks = fmt.Sprintf("%d", len(*operation.Tasks))
	}
	
	message := "-"
	if operation.StatusMessage != nil && *operation.StatusMessage != "" {
		message = *operation.StatusMessage
		// Truncate long messages
		if len(message) > 50 {
			message = message[:47] + "..."
		}
	}
	
	return []string{
		operation.Id,
		status,
		tasks,
		message,
	}
}

func (r OperationTableRenderer) ColumnConfigs() []table.ColumnConfig {
	return []table.ColumnConfig{
		{Number: 1, WidthMax: 40},
		{Number: 2, WidthMax: 15},
		{Number: 3, WidthMax: 10},
		{Number: 4, WidthMax: 50},
	}
}

// YamlResourceRenderer implements ResourceRenderer for YAML content
type YamlResourceRenderer struct{}

func (r YamlResourceRenderer) RenderResource(data interface{}, format string) error {
	switch format {
	case "json":
		return json.NewEncoder(os.Stdout).Encode(data)
	case "yaml":
		// In a real implementation, this would use yaml.Marshal
		// For now, just pretty-print as JSON
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	default:
		// Default to JSON with indentation
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	}
}