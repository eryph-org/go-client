package runtime

import (
	"errors"
	"net/http"
	"testing"
)

func TestProblemDetails_Error(t *testing.T) {
	tests := []struct {
		name     string
		pd       ProblemDetails
		expected string
	}{
		{
			name: "with detail",
			pd: ProblemDetails{
				Detail: "Something went wrong",
				Title:  "Error",
			},
			expected: "Something went wrong",
		},
		{
			name: "with title only",
			pd: ProblemDetails{
				Title: "Bad Request",
			},
			expected: "Bad Request",
		},
		{
			name:     "empty problem details",
			pd:       ProblemDetails{},
			expected: "unknown API error",
		},
		{
			name: "with empty strings",
			pd: ProblemDetails{
				Detail: "",
				Title:  "",
			},
			expected: "unknown API error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.pd.Error()
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestProblemDetailsError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      ProblemDetailsError
		expected string
	}{
		{
			name: "complete error",
			err: ProblemDetailsError{
				ProblemDetails: &ProblemDetails{
					Detail: "Invalid request format",
					Title:  "Bad Request",
				},
				StatusCode:   400,
				ResponseBody: `{"title":"Bad Request","detail":"Invalid request format"}`,
			},
			expected: "API error (HTTP 400): Invalid request format",
		},
		{
			name: "with title only",
			err: ProblemDetailsError{
				ProblemDetails: &ProblemDetails{
					Title: "Server Error",
				},
				StatusCode: 500,
			},
			expected: "API error (HTTP 500): Server Error",
		},
		{
			name: "minimal error",
			err: ProblemDetailsError{
				ProblemDetails: &ProblemDetails{},
				StatusCode:     404,
			},
			expected: "API error (HTTP 404): unknown API error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.Error()
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestGenericAPIError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      GenericAPIError
		expected string
	}{
		{
			name: "error with code",
			err: GenericAPIError{
				Message: "Request failed",
				Code:    400,
			},
			expected: "API error (HTTP 400): Request failed",
		},
		{
			name: "error without code",
			err: GenericAPIError{
				Message: "Request failed",
				Code:    0,
			},
			expected: "API error: Request failed",
		},
		{
			name: "error with negative code",
			err: GenericAPIError{
				Message: "Request failed",
				Code:    -1,
			},
			expected: "API error: Request failed",
		},
		{
			name: "empty message",
			err: GenericAPIError{
				Message: "",
				Code:    200,
			},
			expected: "API error (HTTP 200): ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.Error()
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestNewProblemDetailsError(t *testing.T) {
	tests := []struct {
		name         string
		statusCode   int
		body         []byte
		expectType   interface{}
		expectStatus int
	}{
		{
			name:       "valid problem details JSON",
			statusCode: 400,
			body:       []byte(`{"title":"Bad Request","detail":"Invalid input","status":400}`),
			expectType: &ProblemDetailsError{},
			expectStatus: 400,
		},
		{
			name:       "invalid JSON - falls back to generic error",
			statusCode: 500,
			body:       []byte(`invalid json`),
			expectType: &GenericAPIError{},
			expectStatus: 500,
		},
		{
			name:       "empty body - falls back to generic error",
			statusCode: 404,
			body:       []byte(``),
			expectType: &GenericAPIError{},
			expectStatus: 404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock HTTP response
			resp := &http.Response{
				StatusCode: tt.statusCode,
			}

			result := NewProblemDetailsError(resp, tt.body)

			if result == nil {
				t.Errorf("expected error, got nil")
				return
			}

			switch expected := tt.expectType.(type) {
			case *ProblemDetailsError:
				pde, ok := result.(*ProblemDetailsError)
				if !ok {
					t.Errorf("expected ProblemDetailsError, got %T", result)
					return
				}
				if pde.StatusCode != tt.expectStatus {
					t.Errorf("expected status %d, got %d", tt.expectStatus, pde.StatusCode)
				}
			case *GenericAPIError:
				gae, ok := result.(*GenericAPIError)
				if !ok {
					t.Errorf("expected GenericAPIError, got %T", result)
					return
				}
				if gae.Code != tt.expectStatus {
					t.Errorf("expected code %d, got %d", tt.expectStatus, gae.Code)
				}
			default:
				t.Errorf("unexpected expected type: %T", expected)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "ProblemDetailsError with 404",
			err: &ProblemDetailsError{
				StatusCode: 404,
				ProblemDetails: &ProblemDetails{
					Title: "Not Found",
				},
			},
			expected: true,
		},
		{
			name: "ProblemDetailsError with 400",
			err: &ProblemDetailsError{
				StatusCode: 400,
				ProblemDetails: &ProblemDetails{
					Title: "Bad Request",
				},
			},
			expected: false,
		},
		{
			name: "GenericAPIError with 404",
			err: &GenericAPIError{
				Code:    404,
				Message: "Not found",
			},
			expected: true,
		},
		{
			name: "GenericAPIError with 500",
			err: &GenericAPIError{
				Code:    500,
				Message: "Server error",
			},
			expected: false,
		},
		{
			name:     "unrelated error",
			err:      errors.New("some other error"),
			expected: false,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsNotFound(tt.err)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestIsUnauthorized(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "ProblemDetailsError with 401",
			err: &ProblemDetailsError{
				StatusCode: 401,
				ProblemDetails: &ProblemDetails{
					Title: "Unauthorized",
				},
			},
			expected: true,
		},
		{
			name: "ProblemDetailsError with 403",
			err: &ProblemDetailsError{
				StatusCode: 403,
				ProblemDetails: &ProblemDetails{
					Title: "Forbidden",
				},
			},
			expected: false,
		},
		{
			name: "GenericAPIError with 401",
			err: &GenericAPIError{
				Code:    401,
				Message: "Unauthorized access",
			},
			expected: true,
		},
		{
			name: "GenericAPIError with 404",
			err: &GenericAPIError{
				Code:    404,
				Message: "Not found",
			},
			expected: false,
		},
		{
			name:     "unrelated error",
			err:      errors.New("some other error"),
			expected: false,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsUnauthorized(tt.err)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestErrorInterfaces(t *testing.T) {
	// Test that all error types implement the error interface
	var err error

	err = &ProblemDetails{Detail: "test"}
	if err.Error() == "" {
		t.Errorf("ProblemDetails should implement error interface")
	}

	err = &ProblemDetailsError{
		ProblemDetails: &ProblemDetails{Detail: "test"},
		StatusCode:     400,
	}
	if err.Error() == "" {
		t.Errorf("ProblemDetailsError should implement error interface")
	}

	err = &GenericAPIError{Message: "test", Code: 500}
	if err.Error() == "" {
		t.Errorf("GenericAPIError should implement error interface")
	}
}

// Test wrapping functionality with errors.As
func TestErrorWrapping(t *testing.T) {
	originalErr := &ProblemDetailsError{
		StatusCode: 404,
		ProblemDetails: &ProblemDetails{
			Detail: "Resource not found",
		},
	}

	// Wrap the error
	wrappedErr := errors.New("request failed: " + originalErr.Error())

	// Test that IsNotFound still works (it should not, since we're not using errors.As correctly)
	if IsNotFound(wrappedErr) {
		t.Errorf("IsNotFound should not work with simple wrapped errors")
	}

	// Test direct error matching
	if !IsNotFound(originalErr) {
		t.Errorf("IsNotFound should work with direct ProblemDetailsError")
	}
}