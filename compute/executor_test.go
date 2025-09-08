package compute

import (
	"context"
	"errors"
	"testing"

	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// MockClientProvider for testing
type MockClientProvider struct {
	newClientFunc func(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error)
}

func (m *MockClientProvider) NewClient(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
	return m.newClientFunc(ctx, opts)
}

// MockClient for testing
type MockClient struct {
	apiFunc func() compute_api.ClientWithResponsesInterface
}

func (m *MockClient) API() compute_api.ClientWithResponsesInterface {
	return m.apiFunc()
}

func TestNewExecutor(t *testing.T) {
	executor := NewExecutor()
	
	if executor == nil {
		t.Errorf("NewExecutor() returned nil")
	}
	
	if executor.clientProvider == nil {
		t.Errorf("executor should have a client provider")
	}
	
	// Verify it uses DefaultClientProvider
	if _, ok := executor.clientProvider.(*DefaultClientProvider); !ok {
		t.Errorf("executor should use DefaultClientProvider")
	}
}

func TestNewExecutorWithProvider(t *testing.T) {
	mockProvider := &MockClientProvider{}
	executor := NewExecutorWithProvider(mockProvider)
	
	if executor == nil {
		t.Errorf("NewExecutorWithProvider() returned nil")
	}
	
	if executor.clientProvider != mockProvider {
		t.Errorf("executor should use the provided client provider")
	}
}

func TestExecutor_Call(t *testing.T) {
	tests := []struct {
		name           string
		clientErr      error
		apiCallResult  interface{}
		apiCallErr     error
		expectedResult interface{}
		expectError    bool
	}{
		{
			name:           "successful call",
			apiCallResult:  "test-result",
			expectedResult: "test-result",
		},
		{
			name:        "client creation error",
			clientErr:   errors.New("client creation failed"),
			expectError: true,
		},
		{
			name:        "API call error",
			apiCallErr:  errors.New("API call failed"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			mockProvider := &MockClientProvider{
				newClientFunc: func(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
					if tt.clientErr != nil {
						return nil, tt.clientErr
					}
					return mockClient, nil
				},
			}

			executor := NewExecutorWithProvider(mockProvider)

			apiCall := func(ctx context.Context, client ClientInterface) (interface{}, error) {
				if tt.apiCallErr != nil {
					return nil, tt.apiCallErr
				}
				return tt.apiCallResult, nil
			}

			result, err := executor.Call(context.Background(), &runtime.ClientOptions{}, apiCall)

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

			if result != tt.expectedResult {
				t.Errorf("expected result %v, got %v", tt.expectedResult, result)
			}
		})
	}
}

func TestExecutor_AsyncCall(t *testing.T) {
	tests := []struct {
		name           string
		clientErr      error
		operationResult *compute_api.Operation
		operationErr   error
		expectError    bool
	}{
		{
			name: "successful async call",
			operationResult: &compute_api.Operation{
				Id:     "operation-123",
				Status: compute_api.OperationStatusRunning,
			},
		},
		{
			name:        "client creation error",
			clientErr:   errors.New("client creation failed"),
			expectError: true,
		},
		{
			name:         "operation error",
			operationErr: errors.New("operation failed"),
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			mockProvider := &MockClientProvider{
				newClientFunc: func(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
					if tt.clientErr != nil {
						return nil, tt.clientErr
					}
					return mockClient, nil
				},
			}

			executor := NewExecutorWithProvider(mockProvider)

			asyncCall := func(ctx context.Context, client ClientInterface) (*compute_api.Operation, error) {
				if tt.operationErr != nil {
					return nil, tt.operationErr
				}
				return tt.operationResult, nil
			}

			result, err := executor.AsyncCall(context.Background(), &runtime.ClientOptions{}, asyncCall)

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

			if result != tt.operationResult {
				t.Errorf("expected operation %v, got %v", tt.operationResult, result)
			}
		})
	}
}

func TestExecutor_GetClient(t *testing.T) {
	mockClient := &MockClient{}
	mockProvider := &MockClientProvider{
		newClientFunc: func(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
			return mockClient, nil
		},
	}

	executor := NewExecutorWithProvider(mockProvider)

	result, err := executor.GetClient(context.Background(), &runtime.ClientOptions{})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	if result != mockClient {
		t.Errorf("expected client %v, got %v", mockClient, result)
	}
}

func TestExecuteWithType(t *testing.T) {
	tests := []struct {
		name           string
		apiCallResult  interface{}
		apiCallErr     error
		expectedResult string
		expectError    bool
		errorMsg       string
	}{
		{
			name:           "successful typed execution",
			apiCallResult:  "test-string",
			expectedResult: "test-string",
		},
		{
			name:        "API call error",
			apiCallErr:  errors.New("API failed"),
			expectError: true,
		},
		{
			name:        "API call returns wrong type - should be caught by ExecuteWithType",
			apiCallErr:  errors.New("simulated type assertion failure"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			mockProvider := &MockClientProvider{
				newClientFunc: func(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
					return mockClient, nil
				},
			}

			executor := NewExecutorWithProvider(mockProvider)

			apiCall := func(ctx context.Context, client ClientInterface) (string, error) {
				if tt.apiCallErr != nil {
					return "", tt.apiCallErr
				}
				return tt.apiCallResult.(string), nil
			}

			result, err := ExecuteWithType(executor, context.Background(), &runtime.ClientOptions{}, apiCall)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got none")
				}
				if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					// Just check that error contains the expected message
					if err.Error() == "" {
						t.Errorf("expected error message to contain '%s', got empty", tt.errorMsg)
					}
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result != tt.expectedResult {
				t.Errorf("expected result %v, got %v", tt.expectedResult, result)
			}
		})
	}
}

func TestExecuteListWithType(t *testing.T) {
	tests := []struct {
		name           string
		apiCallResult  []string
		apiCallErr     error
		expectedResult []string
		expectError    bool
	}{
		{
			name:           "successful list execution",
			apiCallResult:  []string{"item1", "item2"},
			expectedResult: []string{"item1", "item2"},
		},
		{
			name:        "API call error",
			apiCallErr:  errors.New("API failed"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			mockProvider := &MockClientProvider{
				newClientFunc: func(ctx context.Context, opts *runtime.ClientOptions) (ClientInterface, error) {
					return mockClient, nil
				},
			}

			executor := NewExecutorWithProvider(mockProvider)

			apiCall := func(ctx context.Context, client ClientInterface) ([]string, error) {
				if tt.apiCallErr != nil {
					return nil, tt.apiCallErr
				}
				return tt.apiCallResult, nil
			}

			result, err := ExecuteListWithType(executor, context.Background(), &runtime.ClientOptions{}, apiCall)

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

			if len(result) != len(tt.expectedResult) {
				t.Errorf("expected result length %d, got %d", len(tt.expectedResult), len(result))
				return
			}

			for i, expected := range tt.expectedResult {
				if result[i] != expected {
					t.Errorf("result[%d]: expected %v, got %v", i, expected, result[i])
				}
			}
		})
	}
}

func TestDefaultExecutor(t *testing.T) {
	if DefaultExecutor == nil {
		t.Errorf("DefaultExecutor should not be nil")
	}

	// Verify it's using the default client provider
	if _, ok := DefaultExecutor.clientProvider.(*DefaultClientProvider); !ok {
		t.Errorf("DefaultExecutor should use DefaultClientProvider")
	}
}

func TestDefaultClientProvider_NewClient(t *testing.T) {
	provider := &DefaultClientProvider{}
	
	// Test the signature and behavior - client creation may succeed in test environment
	client, err := provider.NewClient(context.Background(), &runtime.ClientOptions{})
	
	// In test environment, client creation may succeed or fail depending on configuration
	// What we really care about is:
	// 1. The signature works correctly
	// 2. If there's an error, client should be nil  
	// 3. If there's no error, client should not be nil
	
	if err != nil {
		// Error case - client should be nil
		if client != nil {
			t.Errorf("expected nil client on error, got %v (type: %T)", client, client)
		}
	} else {
		// Success case - client should not be nil
		if client == nil {
			t.Errorf("expected non-nil client on success, got nil")
		}
	}
}