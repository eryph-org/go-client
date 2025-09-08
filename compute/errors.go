package compute

import (
	"fmt"
)

// ComputeError represents a compute-specific API error.
type ComputeError struct {
	Message string
	Code    int
}

func (e *ComputeError) Error() string {
	if e.Code > 0 {
		return fmt.Sprintf("compute API error (HTTP %d): %s", e.Code, e.Message)
	}
	return fmt.Sprintf("compute API error: %s", e.Message)
}