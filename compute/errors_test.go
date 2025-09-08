package compute

import (
	"testing"
)

func TestComputeError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      ComputeError
		expected string
	}{
		{
			name: "error with code",
			err: ComputeError{
				Message: "Something went wrong",
				Code:    500,
			},
			expected: "compute API error (HTTP 500): Something went wrong",
		},
		{
			name: "error without code",
			err: ComputeError{
				Message: "Something went wrong",
				Code:    0,
			},
			expected: "compute API error: Something went wrong",
		},
		{
			name: "error with negative code",
			err: ComputeError{
				Message: "Something went wrong",
				Code:    -1,
			},
			expected: "compute API error: Something went wrong",
		},
		{
			name: "empty message with code",
			err: ComputeError{
				Message: "",
				Code:    404,
			},
			expected: "compute API error (HTTP 404): ",
		},
		{
			name: "empty message without code",
			err: ComputeError{
				Message: "",
				Code:    0,
			},
			expected: "compute API error: ",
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

func TestComputeError_IsError(t *testing.T) {
	// Test that ComputeError implements the error interface
	var err error = &ComputeError{
		Message: "test error",
		Code:    500,
	}

	if err == nil {
		t.Errorf("ComputeError should implement error interface")
	}

	expectedMessage := "compute API error (HTTP 500): test error"
	if err.Error() != expectedMessage {
		t.Errorf("expected '%s', got '%s'", expectedMessage, err.Error())
	}
}

func TestComputeError_ZeroValue(t *testing.T) {
	// Test zero value behavior
	var err ComputeError
	
	expected := "compute API error: "
	if err.Error() != expected {
		t.Errorf("expected '%s', got '%s'", expected, err.Error())
	}
}