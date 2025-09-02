package compute

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ComputeError represents a generic compute API error.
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

// ProblemDetails represents an RFC 7807 Problem Details response.
type ProblemDetails struct {
	Type     string                 `json:"type,omitempty"`
	Title    string                 `json:"title,omitempty"`
	Status   int                    `json:"status,omitempty"`
	Detail   string                 `json:"detail,omitempty"`
	Instance string                 `json:"instance,omitempty"`
	Errors   map[string]interface{} `json:"errors,omitempty"`
}

func (p *ProblemDetails) Error() string {
	if p.Detail != "" {
		return p.Detail
	}
	if p.Title != "" {
		return p.Title
	}
	return "unknown API error"
}

// ProblemDetailsError wraps a ProblemDetails with additional context.
type ProblemDetailsError struct {
	*ProblemDetails
	StatusCode   int
	ResponseBody string
}

func (e *ProblemDetailsError) Error() string {
	return fmt.Sprintf("API error (HTTP %d): %s", e.StatusCode, e.ProblemDetails.Error())
}

// NewProblemDetailsError creates a ProblemDetailsError from an HTTP response.
func NewProblemDetailsError(resp *http.Response, body []byte) error {
	var pd ProblemDetails
	
	if err := json.Unmarshal(body, &pd); err != nil {
		// If we can't parse as problem details, return a generic error
		return &ComputeError{
			Message: string(body),
			Code:    resp.StatusCode,
		}
	}

	return &ProblemDetailsError{
		ProblemDetails: &pd,
		StatusCode:     resp.StatusCode,
		ResponseBody:   string(body),
	}
}

// IsNotFound checks if the error indicates a resource was not found.
func IsNotFound(err error) bool {
	var pde *ProblemDetailsError
	if errors.As(err, &pde) {
		return pde.StatusCode == http.StatusNotFound
	}
	
	var ce *ComputeError
	if errors.As(err, &ce) {
		return ce.Code == http.StatusNotFound
	}
	
	return false
}

// IsUnauthorized checks if the error indicates authentication failed.
func IsUnauthorized(err error) bool {
	var pde *ProblemDetailsError
	if errors.As(err, &pde) {
		return pde.StatusCode == http.StatusUnauthorized
	}
	
	var ce *ComputeError
	if errors.As(err, &ce) {
		return ce.Code == http.StatusUnauthorized
	}
	
	return false
}