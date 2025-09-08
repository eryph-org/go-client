package compute

import (
	"fmt"

	"github.com/eryph-org/go-client/compute_api"
)

// ExtractOperationFrom202Response extracts an operation from any 202 async response
// This is a generic function that works with any response type that has the standard async response fields
func ExtractOperationFrom202Response(statusCode int, json202 *compute_api.Operation, problemDetails *compute_api.ProblemDetails) (*compute_api.Operation, error) {
	if statusCode == 202 {
		if json202 == nil {
			return nil, fmt.Errorf("no operation found in 202 response")
		}
		return json202, nil
	}
	
	// Handle error responses with ProblemDetails
	if problemDetails != nil {
		title := "API Error"
		detail := "No additional details available"
		
		if problemDetails.Title != nil {
			title = *problemDetails.Title
		}
		if problemDetails.Detail != nil {
			detail = *problemDetails.Detail
		}
		
		return nil, fmt.Errorf("%s: %s", title, detail)
	}
	
	return nil, fmt.Errorf("unexpected response status: %d", statusCode)
}

// ExtractOperation202 extracts an operation from a 202 response
func ExtractOperation202(resp *compute_api.CatletsCreateResponse) (*compute_api.Operation, error) {
	if resp.StatusCode() != 202 {
		return nil, fmt.Errorf("expected 202 response, got %d", resp.StatusCode())
	}
	
	if resp.JSON202 == nil {
		return nil, fmt.Errorf("no operation found in 202 response")
	}
	
	return resp.JSON202, nil
}

// ExtractProblemDetails extracts error details from a response and returns a formatted error
func ExtractProblemDetails(resp *compute_api.CatletsCreateResponse) error {
	if resp.ApplicationproblemJSONDefault == nil {
		return nil
	}
	
	problem := resp.ApplicationproblemJSONDefault
	title := "API Error"
	detail := "No additional details available"
	
	if problem.Title != nil {
		title = *problem.Title
	}
	if problem.Detail != nil {
		detail = *problem.Detail
	}
	
	return fmt.Errorf("%s: %s", title, detail)
}

