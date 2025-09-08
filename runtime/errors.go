package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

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
		return &GenericAPIError{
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

// GenericAPIError represents a generic API error.
type GenericAPIError struct {
	Message string
	Code    int
}

func (e *GenericAPIError) Error() string {
	if e.Code > 0 {
		return fmt.Sprintf("API error (HTTP %d): %s", e.Code, e.Message)
	}
	return fmt.Sprintf("API error: %s", e.Message)
}

// IsNotFound checks if the error indicates a resource was not found.
func IsNotFound(err error) bool {
	var pde *ProblemDetailsError
	if errors.As(err, &pde) {
		return pde.StatusCode == http.StatusNotFound
	}
	
	var gae *GenericAPIError
	if errors.As(err, &gae) {
		return gae.Code == http.StatusNotFound
	}
	
	return false
}

// IsUnauthorized checks if the error indicates authentication failed.
func IsUnauthorized(err error) bool {
	var pde *ProblemDetailsError
	if errors.As(err, &pde) {
		return pde.StatusCode == http.StatusUnauthorized
	}
	
	var gae *GenericAPIError
	if errors.As(err, &gae) {
		return gae.Code == http.StatusUnauthorized
	}
	
	return false
}