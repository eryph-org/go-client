package compute

import (
	"context"
	"fmt"

	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// ClientProvider creates compute clients - this is the main injection point for testing
type ClientProvider interface {
	NewClient(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error)
}

// DefaultClientProvider creates real clients using the existing NewClient function
type DefaultClientProvider struct{}

func (p *DefaultClientProvider) NewClient(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
	client, err := NewClient(ctx, opts)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// Executor handles compute operations with injected dependencies
type Executor struct {
	clientProvider ClientProvider
}

// NewExecutor creates an executor with real dependencies for production use
func NewExecutor() *Executor {
	return &Executor{
		clientProvider: &DefaultClientProvider{},
	}
}

// NewExecutorWithProvider creates an executor with custom client provider (for testing)
func NewExecutorWithProvider(provider ClientProvider) *Executor {
	return &Executor{
		clientProvider: provider,
	}
}

// AsyncOperation defines the signature for async operations (create/delete/start/stop)
type AsyncOperation func(ctx context.Context, client ClientInterface) (*compute_api.Operation, error)

// ExecuteWithType provides type-safe execution for get operations
func ExecuteWithType[T any](
	executor *Executor,
	ctx context.Context,
	opts *runtime.ClientOptions,
	apiCall func(context.Context, ClientInterface) (T, error),
) (T, error) {
	var zero T
	
	// Wrap the typed API call to return interface{}
	wrappedOp := func(ctx context.Context, client ClientInterface) (interface{}, error) {
		return apiCall(ctx, client)
	}
	
	// Execute using the method (preserves DI)
	result, err := executor.Call(ctx, opts, wrappedOp)
	if err != nil {
		return zero, err
	}
	
	// Type-safe cast back
	typed, ok := result.(T)
	if !ok {
		return zero, fmt.Errorf("unexpected type: got %T, want %T", result, zero)
	}
	
	return typed, nil
}

// ExecuteListWithType provides type-safe execution for list operations
func ExecuteListWithType[T any](
	executor *Executor,
	ctx context.Context,
	opts *runtime.ClientOptions,
	apiCall func(context.Context, ClientInterface) ([]T, error),
) ([]T, error) {
	var zero []T
	
	// Wrap the typed API call to return interface{}
	wrappedOp := func(ctx context.Context, client ClientInterface) (interface{}, error) {
		return apiCall(ctx, client)
	}
	
	// Execute using the method (preserves DI)
	result, err := executor.Call(ctx, opts, wrappedOp)
	if err != nil {
		return zero, err
	}
	
	// Type-safe cast back
	typed, ok := result.([]T)
	if !ok {
		return zero, fmt.Errorf("unexpected type: got %T, want []%T", result, zero)
	}
	
	return typed, nil
}

// Call executes any synchronous API call with the provided client options
func (e *Executor) Call(
	ctx context.Context,
	opts *runtime.ClientOptions,
	apiCall func(context.Context, ClientInterface) (interface{}, error),
) (interface{}, error) {
	// Create client using injected provider
	client, err := e.clientProvider.NewClient(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	// Execute API call
	return apiCall(ctx, client)
}

// AsyncCall executes an async API call and returns the Eryph Operation for tracking
func (e *Executor) AsyncCall(
	ctx context.Context,
	opts *runtime.ClientOptions,
	apiCall AsyncOperation,
) (*compute_api.Operation, error) {
	// Create client using injected provider
	client, err := e.clientProvider.NewClient(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	// Execute API call
	return apiCall(ctx, client)
}

// Generic operations only - specific operations are implemented as callbacks in commands

// GetClient returns a client for the given options (used for operation tracking)
func (e *Executor) GetClient(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
	return e.clientProvider.NewClient(ctx, opts)
}

// Default executor instance for convenience
var DefaultExecutor = NewExecutor()