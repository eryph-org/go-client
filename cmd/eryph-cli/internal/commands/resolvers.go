package commands

import (
	"context"
	"fmt"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// ResolveResult represents a resolved resource
type ResolveResult struct {
	ID          string
	Name        string
	ProjectID   string
	ProjectName string
}

// ResourceResolver defines the interface for resource-specific resolvers
// Each resolver knows about its specific API methods but uses unified framework
type ResourceResolver interface {
	ResolveByName(ctx context.Context, executor *compute.Executor, name string, projectID *string) ([]ResolveResult, error)
	GetResourceType() string
}

// CatletResolver handles catlet name resolution using unified framework
type CatletResolver struct{}

func (r CatletResolver) ResolveByName(ctx context.Context, executor *compute.Executor, name string, projectID *string) ([]ResolveResult, error) {
	// Use executor's Call method - proper separation of concerns
	response, err := executor.Call(ctx, &runtime.ClientOptions{}, 
		func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
			params := &compute_api.CatletsListParams{}
			if projectID != nil {
				params.ProjectId = projectID
			}
			return client.API().CatletsListWithResponse(ctx, params)
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list catlets: %w", err)
	}
	
	// Resource-specific extraction (but framework handled the response)
	return r.extractResults(response.(*compute_api.CatletsListResponse), name)
}

func (r CatletResolver) extractResults(resp *compute_api.CatletsListResponse, targetName string) ([]ResolveResult, error) {
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("no catlets data in response")
	}

	var results []ResolveResult
	for _, catlet := range resp.JSON200.Value {
		if catlet.Name == targetName {
			results = append(results, ResolveResult{
				ID:          catlet.Id,
				Name:        catlet.Name,
				ProjectID:   catlet.Project.Id,
				ProjectName: catlet.Project.Name,
			})
		}
	}
	return results, nil
}

func (r CatletResolver) GetResourceType() string {
	return "catlet"
}

// ProjectResolver handles project name resolution using unified framework
type ProjectResolver struct{}

func (r ProjectResolver) ResolveByName(ctx context.Context, executor *compute.Executor, name string, projectID *string) ([]ResolveResult, error) {
	// Use executor's Call method - proper separation of concerns
	response, err := executor.Call(ctx, &runtime.ClientOptions{}, 
		func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
			return client.API().ProjectsListWithResponse(ctx)
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	
	// Resource-specific extraction (but framework handled the response)
	return r.extractResults(response.(*compute_api.ProjectsListResponse), name)
}

func (r ProjectResolver) extractResults(resp *compute_api.ProjectsListResponse, targetName string) ([]ResolveResult, error) {
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("no projects data in response")
	}

	var results []ResolveResult
	for _, project := range resp.JSON200.Value {
		if project.Name == targetName {
			results = append(results, ResolveResult{
				ID:          project.Id,
				Name:        project.Name,
				ProjectID:   project.Id, // Projects reference themselves
				ProjectName: project.Name,
			})
		}
	}
	return results, nil
}

func (r ProjectResolver) GetResourceType() string {
	return "project"
}

// VirtualNetworkResolver handles network name resolution using unified framework
type VirtualNetworkResolver struct{}

func (r VirtualNetworkResolver) ResolveByName(ctx context.Context, executor *compute.Executor, name string, projectID *string) ([]ResolveResult, error) {
	// Use executor's Call method - proper separation of concerns
	response, err := executor.Call(ctx, &runtime.ClientOptions{}, 
		func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
			params := &compute_api.VirtualNetworksListParams{}
			if projectID != nil {
				params.ProjectId = projectID
			}
			return client.API().VirtualNetworksListWithResponse(ctx, params)
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list networks: %w", err)
	}
	
	// Resource-specific extraction (but framework handled the response)
	return r.extractResults(response.(*compute_api.VirtualNetworksListResponse), name)
}

func (r VirtualNetworkResolver) extractResults(resp *compute_api.VirtualNetworksListResponse, targetName string) ([]ResolveResult, error) {
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("no networks data in response")
	}

	var results []ResolveResult
	for _, network := range resp.JSON200.Value {
		if network.Name == targetName {
			results = append(results, ResolveResult{
				ID:          network.Id,
				Name:        network.Name,
				ProjectID:   network.Project.Id,
				ProjectName: network.Project.Name,
			})
		}
	}
	return results, nil
}

func (r VirtualNetworkResolver) GetResourceType() string {
	return "virtual network"
}

// ResolveResourceName provides generic resolution logic while using resource-specific resolvers
// This is the clean separation: generic logic here, resource-specific API calls in resolvers
func ResolveResourceName(
	ctx context.Context,
	executor *compute.Executor,
	resolver ResourceResolver,
	name string,
	projectID *string,
) (string, error) {
	// Call the resource-specific resolver (which uses unified framework)
	results, err := resolver.ResolveByName(ctx, executor, name, projectID)
	if err != nil {
		return "", err
	}

	resourceType := resolver.GetResourceType()

	// Generic resolution logic - handles all disambiguation, error cases
	switch len(results) {
	case 0:
		if projectID != nil && *projectID != "" {
			return "", fmt.Errorf("no %s found with name '%s' in project '%s'", resourceType, name, *projectID)
		}
		return "", fmt.Errorf("no %s found with name '%s'", resourceType, name)

	case 1:
		return results[0].ID, nil

	default:
		// Multiple matches - show all and require disambiguation
		fmt.Printf("Multiple %ss found with name '%s':\n", resourceType, name)
		for i, r := range results {
			fmt.Printf("%d. %s (Project: %s) - ID: %s\n", i+1, r.Name, r.ProjectName, r.ID)
		}
		return "", fmt.Errorf("multiple %ss named '%s' found, specify --project or use ID directly", resourceType, name)
	}
}

// ResolveResourceID is the main function used by commands
// It handles both ID and name resolution with clean separation of concerns
func ResolveResourceID(
	ctx context.Context,
	client *compute.Client,
	idOrName string,
	nameFlag string,
	projectFlag *string,
	resolver ResourceResolver,
	resourceType string,
) (string, error) {
	// If nameFlag is provided, use name resolution
	if nameFlag != "" {
		// Create executor for unified framework usage
		executor := compute.NewExecutor()
		
		// Use the generic resolution function
		return ResolveResourceName(ctx, executor, resolver, nameFlag, projectFlag)
	}

	// If idOrName is provided as positional argument, assume it's an ID
	if idOrName != "" {
		return idOrName, nil
	}

	// No ID or name provided
	return "", fmt.Errorf("either provide ID as argument or use --name flag")
}