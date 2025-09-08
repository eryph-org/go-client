package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// ListResponse represents a generic API list response
type ListResponse[T any] interface {
	GetValue() []T
}

// TableRenderer defines how to render items in table format
type TableRenderer[T any] interface {
	Headers() []string
	Row(item T) []string
	ColumnConfigs() []table.ColumnConfig
}

// ListOperation defines a generic list operation
type ListOperation[T any, ListT ListResponse[T]] func(ctx context.Context, client compute.ClientInterface) (ListT, error)

// CommonListOptions holds common options for list commands
type CommonListOptions struct {
	ConfigName string
	ClientID   string
	Format     string
}

// ExtractCommonListOptions extracts common options from cobra command
func ExtractCommonListOptions(cmd *cobra.Command) CommonListOptions {
	configName, _ := cmd.Flags().GetString("config")
	clientID, _ := cmd.Flags().GetString("client")
	format, _ := cmd.Root().PersistentFlags().GetString("format")

	return CommonListOptions{
		ConfigName: configName,
		ClientID:   clientID,
		Format:     format,
	}
}

// SetupComputeClient handles the common compute client setup pattern
func SetupComputeClient(opts CommonListOptions, permissions []string) (*compute.Client, error) {
	clientOptions := &runtime.ClientOptions{
		ConfigName: opts.ConfigName,
		ClientID:   opts.ClientID,
		Scopes:     permissions,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return compute.NewClient(ctx, clientOptions)
}

// ExecuteListCommand handles the generic list command pattern

// AddCommonListFlags adds common flags to list commands
func AddCommonListFlags(cmd *cobra.Command) {
	cmd.Flags().StringP("config", "c", "", "Configuration name")
	cmd.Flags().StringP("client", "i", "", "Client ID (overrides default client in configuration)")
}

// ResponseProcessor defines how to extract data from different response types
type ResponseProcessor[T any] interface {
	ProcessResponse(response interface{}) ([]T, error)      // For list operations
	ProcessSingleResponse(response interface{}) (T, error) // For get operations
}

// ListResponseProcessor handles list response processing
type ListResponseProcessor[T any] struct{}

func (p ListResponseProcessor[T]) ProcessResponse(response interface{}) ([]T, error) {
	// Use type assertion to extract list data from different response types
	switch resp := response.(type) {
	case *compute_api.CatletsListResponse:
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("unexpected response")
		}
		// Extract the actual slice from the response
		if catlets, ok := any(resp.JSON200.Value).([]T); ok {
			return catlets, nil
		}
		return nil, fmt.Errorf("unexpected response data type")
	case *compute_api.VirtualNetworksListResponse:
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("unexpected response")
		}
		if networks, ok := any(resp.JSON200.Value).([]T); ok {
			return networks, nil
		}
		return nil, fmt.Errorf("unexpected response data type")
	case *compute_api.ProjectsListResponse:
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("unexpected response")
		}
		if projects, ok := any(resp.JSON200.Value).([]T); ok {
			return projects, nil
		}
		return nil, fmt.Errorf("unexpected response data type")
	case *compute_api.OperationsListResponse:
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("unexpected response")
		}
		if operations, ok := any(resp.JSON200.Value).([]T); ok {
			return operations, nil
		}
		return nil, fmt.Errorf("unexpected response data type")
	default:
		return nil, fmt.Errorf("unsupported response type: %T", response)
	}
}

func (p ListResponseProcessor[T]) ProcessSingleResponse(response interface{}) (T, error) {
	var zero T
	return zero, fmt.Errorf("list processor cannot handle single responses")
}

// GetResponseProcessor handles get response processing
type GetResponseProcessor[T any] struct{}

func (p GetResponseProcessor[T]) ProcessResponse(response interface{}) ([]T, error) {
	return nil, fmt.Errorf("get processor cannot handle list responses")
}

func (p GetResponseProcessor[T]) ProcessSingleResponse(response interface{}) (T, error) {
	var zero T
	
	// Use type assertion to extract single data from different response types
	switch resp := response.(type) {
	case *compute_api.CatletsGetResponse:
		if resp.JSON200 == nil {
			return zero, fmt.Errorf("resource not found")
		}
		if item, ok := any(*resp.JSON200).(T); ok {
			return item, nil
		}
		return zero, fmt.Errorf("unexpected response data type")
	case *compute_api.VirtualNetworksGetResponse:
		if resp.JSON200 == nil {
			return zero, fmt.Errorf("resource not found")
		}
		if item, ok := any(*resp.JSON200).(T); ok {
			return item, nil
		}
		return zero, fmt.Errorf("unexpected response data type")
	case *compute_api.ProjectsGetResponse:
		if resp.JSON200 == nil {
			return zero, fmt.Errorf("resource not found")
		}
		if item, ok := any(*resp.JSON200).(T); ok {
			return item, nil
		}
		return zero, fmt.Errorf("unexpected response data type")
	case *compute_api.OperationsGetResponse:
		if resp.JSON200 == nil {
			return zero, fmt.Errorf("resource not found")
		}
		if item, ok := any(*resp.JSON200).(T); ok {
			return item, nil
		}
		return zero, fmt.Errorf("unexpected response data type")
	default:
		return zero, fmt.Errorf("unsupported response type: %T", response)
	}
}

// ExecuteCommand - One generic method that handles all command operations
func ExecuteCommand[T any](
	cmd *cobra.Command,
	apiCall func(context.Context, compute.ClientInterface) (interface{}, error),
	renderer interface{}, // TableRenderer[T] for lists, ResourceRenderer[T] for gets  
	resourceName string,
	permissions []string,
) error {
	// Extract options from command
	opts := ExtractCommonListOptions(cmd)
	
	// Get executor from Cobra context
	executor := GetExecutor(cmd)
	
	// Set up context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create runtime client options
	clientOpts := &runtime.ClientOptions{
		ConfigName: opts.ConfigName,
		ClientID:   opts.ClientID,
		Scopes:     permissions,
	}

	// Execute API call using type-safe helper
	response, err := compute.ExecuteWithType(executor, ctx, clientOpts, apiCall)
	if err != nil {
		return fmt.Errorf("failed to %s %s: %w", getOperationVerb(renderer), resourceName, err)
	}

	// Handle rendering based on renderer type
	switch r := renderer.(type) {
	case TableRenderer[T]:
		// This is a list operation
		processor := ListResponseProcessor[T]{}
		items, err := processor.ProcessResponse(response)
		if err != nil {
			return fmt.Errorf("failed to process %s list response: %w", resourceName, err)
		}
		// Handle list formatting
		switch opts.Format {
		case "json":
			output := map[string]interface{}{
				resourceName: items,
			}
			return json.NewEncoder(os.Stdout).Encode(output)
		case "yaml":
			return fmt.Errorf("YAML format not supported")
		default: // table format
			if len(items) == 0 {
				fmt.Printf("No %s found\n", resourceName)
				return nil
			}
			
			t := table.NewWriter()
			t.SetOutputMirror(os.Stdout)
			t.SetStyle(table.StyleLight)
			t.SetAutoIndex(false)
			t.SetColumnConfigs(r.ColumnConfigs())
			headers := r.Headers()
			headerRow := make(table.Row, len(headers))
			for i, h := range headers {
				headerRow[i] = h
			}
			t.AppendHeader(headerRow)
			
			for _, item := range items {
				rowData := r.Row(item)
				row := make(table.Row, len(rowData))
				for i, rd := range rowData {
					row[i] = rd
				}
				t.AppendRow(row)
			}
			
			t.Render()
			return nil
		}
		
	case ResourceRenderer[T]:
		// This is a get operation  
		processor := GetResponseProcessor[T]{}
		item, err := processor.ProcessSingleResponse(response)
		if err != nil {
			return fmt.Errorf("failed to process %s response: %w", resourceName, err)
		}
		return r.RenderResource(item, opts.Format)
		
	default:
		return fmt.Errorf("unsupported renderer type: %T", renderer)
	}
}

// Helper function to determine operation verb for error messages
func getOperationVerb(renderer interface{}) string {
	switch renderer.(type) {
	case TableRenderer[any]:
		return "list"
	case ResourceRenderer[any]:
		return "get"
	default:
		return "process"
	}
}

// GetLogger returns a configured logger based on debug flag
func GetLogger(cmd *cobra.Command) *slog.Logger {
	debug, _ := cmd.Root().PersistentFlags().GetBool("debug")
	
	var level slog.Level
	if debug {
		level = slog.LevelDebug
	} else {
		level = slog.LevelInfo
	}
	
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	})
	
	return slog.New(handler)
}

// GetExecutor returns the executor from Cobra context
func GetExecutor(cmd *cobra.Command) *compute.Executor {
	executor, ok := cmd.Context().Value("executor").(*compute.Executor)
	if !ok {
		// Fallback to default executor if not found in context
		return compute.DefaultExecutor
	}
	return executor
}

