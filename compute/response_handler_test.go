package compute

import (
	"net/http"
	"testing"

	"github.com/eryph-org/go-client/compute_api"
)

func TestExtractOperationFrom202Response(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		operation      *compute_api.Operation
		problemDetails *compute_api.ProblemDetails
		expectError    bool
		expectedID     string
		errorContains  string
	}{
		{
			name:       "successful 202 response",
			statusCode: 202,
			operation: &compute_api.Operation{
				Id:     "operation-123",
				Status: compute_api.OperationStatusRunning,
			},
			expectedID: "operation-123",
		},
		{
			name:        "202 response with nil operation",
			statusCode:  202,
			operation:   nil,
			expectError: true,
			errorContains: "no operation found in 202 response",
		},
		{
			name:       "error response with problem details",
			statusCode: 400,
			problemDetails: &compute_api.ProblemDetails{
				Title:  stringPtr("Bad Request"),
				Detail: stringPtr("Invalid input data"),
			},
			expectError:   true,
			errorContains: "Bad Request: Invalid input data",
		},
		{
			name:       "error response with partial problem details",
			statusCode: 500,
			problemDetails: &compute_api.ProblemDetails{
				Title: stringPtr("Internal Server Error"),
			},
			expectError:   true,
			errorContains: "Internal Server Error: No additional details available",
		},
		{
			name:       "error response with detail only",
			statusCode: 403,
			problemDetails: &compute_api.ProblemDetails{
				Detail: stringPtr("Access denied"),
			},
			expectError:   true,
			errorContains: "API Error: Access denied",
		},
		{
			name:          "unexpected status code without problem details",
			statusCode:    404,
			expectError:   true,
			errorContains: "unexpected response status: 404",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ExtractOperationFrom202Response(tt.statusCode, tt.operation, tt.problemDetails)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got none")
					return
				}
				if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("expected error to contain '%s', got '%s'", tt.errorContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("expected operation, got nil")
				return
			}

			if result.Id != tt.expectedID {
				t.Errorf("expected operation ID '%s', got '%s'", tt.expectedID, result.Id)
			}
		})
	}
}

func TestExtractOperation202(t *testing.T) {
	tests := []struct {
		name        string
		response    *compute_api.CatletsCreateResponse
		expectError bool
		expectedID  string
	}{
		{
			name: "successful 202 response",
			response: &compute_api.CatletsCreateResponse{
				HTTPResponse: createMockHTTPResponse(202),
				JSON202: &compute_api.Operation{
					Id:     "operation-456",
					Status: compute_api.OperationStatusRunning,
				},
			},
			expectedID: "operation-456",
		},
		{
			name: "wrong status code",
			response: &compute_api.CatletsCreateResponse{
				HTTPResponse: createMockHTTPResponse(200),
			},
			expectError: true,
		},
		{
			name: "202 response with nil operation",
			response: &compute_api.CatletsCreateResponse{
				HTTPResponse: createMockHTTPResponse(202),
				JSON202:      nil,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ExtractOperation202(tt.response)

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

			if result == nil {
				t.Errorf("expected operation, got nil")
				return
			}

			if result.Id != tt.expectedID {
				t.Errorf("expected operation ID '%s', got '%s'", tt.expectedID, result.Id)
			}
		})
	}
}

func TestExtractProblemDetails(t *testing.T) {
	tests := []struct {
		name          string
		response      *compute_api.CatletsCreateResponse
		expectError   bool
		errorContains string
	}{
		{
			name: "response with problem details",
			response: &compute_api.CatletsCreateResponse{
				ApplicationproblemJSONDefault: &compute_api.ProblemDetails{
					Title:  stringPtr("Validation Error"),
					Detail: stringPtr("Missing required field"),
				},
			},
			expectError:   true,
			errorContains: "Validation Error: Missing required field",
		},
		{
			name: "response with partial problem details",
			response: &compute_api.CatletsCreateResponse{
				ApplicationproblemJSONDefault: &compute_api.ProblemDetails{
					Title: stringPtr("Server Error"),
				},
			},
			expectError:   true,
			errorContains: "Server Error: No additional details available",
		},
		{
			name: "response without problem details",
			response: &compute_api.CatletsCreateResponse{
				ApplicationproblemJSONDefault: nil,
			},
			expectError: false,
		},
		{
			name: "response with empty problem details",
			response: &compute_api.CatletsCreateResponse{
				ApplicationproblemJSONDefault: &compute_api.ProblemDetails{},
			},
			expectError:   true,
			errorContains: "API Error: No additional details available",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ExtractProblemDetails(tt.response)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got none")
					return
				}
				if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("expected error to contain '%s', got '%s'", tt.errorContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// Helper functions

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(substr) <= len(s) && s[0:len(substr)] == substr) ||
		(len(s) > len(substr) && s[len(s)-len(substr):] == substr) ||
		containsAtIndex(s, substr))
}

func containsAtIndex(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Mock HTTP response for testing
func createMockHTTPResponse(statusCode int) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
	}
}