// Package compute provides operation management functionality for compute resources
package compute

import (
	"context"
	"fmt"
	"time"

	"github.com/eryph-org/go-client/compute_api"
)

// OperationFilter defines filters for listing operations
type OperationFilter struct {
	Status *compute_api.OperationStatus
	Since  *time.Time
}

// OperationManager provides operation management functionality
type OperationManager struct {
	client *Client
}

// NewOperationManager creates a new operation manager
func NewOperationManager(client *Client) *OperationManager {
	return &OperationManager{
		client: client,
	}
}

// Event types for enhanced operation tracking
type LogEntryEvent struct {
	Entry compute_api.OperationLogEntry
	Operation *compute_api.Operation
}

type TaskNewEvent struct {
	Task compute_api.OperationTask
	Operation *compute_api.Operation
}

type TaskUpdateEvent struct {
	Task compute_api.OperationTask
	Operation *compute_api.Operation
}

type ResourceEvent struct {
	Resource compute_api.OperationResource
	Operation *compute_api.Operation
}

type StatusChangeEvent struct {
	OldStatus compute_api.OperationStatus
	NewStatus compute_api.OperationStatus
	Operation *compute_api.Operation
}

// OperationCallbacks defines all available callback types
type OperationCallbacks struct {
	OnLogEntry     func(LogEntryEvent)
	OnTaskNew      func(TaskNewEvent)
	OnTaskUpdate   func(TaskUpdateEvent)
	OnResource     func(ResourceEvent)
	OnStatusChange func(StatusChangeEvent)
}

// OperationTracker provides enhanced operation tracking with incremental updates
type OperationTracker struct {
	client               *Client
	operationID          string
	processedLogIDs      map[string]bool
	processedTaskIDs     map[string]bool
	processedResourceIDs map[string]bool
	lastTimestamp        *time.Time
	lastStatus           *compute_api.OperationStatus
	callbacks            OperationCallbacks
}


// NewOperationTracker creates a new operation tracker with enhanced capabilities
func (om *OperationManager) NewOperationTracker(operationID string) *OperationTracker {
	// Initialize with epoch time to catch all logs from the beginning
	epochTime := time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC)
	return &OperationTracker{
		client:               om.client,
		operationID:          operationID,
		processedLogIDs:      make(map[string]bool),
		processedTaskIDs:     make(map[string]bool),
		processedResourceIDs: make(map[string]bool),
		lastTimestamp:        &epochTime,
	}
}

// SetCallbacks configures the callbacks for this tracker
func (ot *OperationTracker) SetCallbacks(callbacks OperationCallbacks) {
	ot.callbacks = callbacks
}

// Poll retrieves the current operation state and processes updates
func (ot *OperationTracker) Poll(ctx context.Context) (*compute_api.Operation, error) {
	params := &compute_api.OperationsGetParams{
		Expand: stringPtr("logs,tasks,resources"),
	}
	
	// Use timestamp filtering for efficient log fetching
	if ot.lastTimestamp != nil {
		params.LogTimeStamp = ot.lastTimestamp
	}

	resp, err := ot.client.api.OperationsGetWithResponse(ctx, ot.operationID, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get operation: %w", err)
	}

	if resp.JSON200 != nil {
		operation := resp.JSON200
		ot.processUpdates(operation)
		return operation, nil
	}

	if resp.ApplicationproblemJSONDefault != nil {
		problem := resp.ApplicationproblemJSONDefault
		title := "Unknown error"
		detail := "No additional details available"
		
		if problem.Title != nil {
			title = *problem.Title
		}
		if problem.Detail != nil {
			detail = *problem.Detail
		}
		
		return nil, fmt.Errorf("API error: %s - %s", title, detail)
	}

	return nil, fmt.Errorf("unexpected response status: %s", resp.Status())
}

// TrackToCompletion tracks an operation until completion with enhanced callbacks
func (ot *OperationTracker) TrackToCompletion(ctx context.Context, pollInterval time.Duration) (*compute_api.Operation, error) {
	if pollInterval <= 0 {
		pollInterval = 5 * time.Second
	}

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Poll for current state
		op, err := ot.Poll(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to poll operation: %w", err)
		}

		// Check if operation is complete
		switch op.Status {
		case compute_api.OperationStatusCompleted:
			return op, nil
		case compute_api.OperationStatusFailed:
			errorMsg := "Operation failed"
			if op.StatusMessage != nil {
				errorMsg = *op.StatusMessage
			}
			return op, fmt.Errorf("operation failed: %s", errorMsg)
		case compute_api.OperationStatusQueued, compute_api.OperationStatusRunning:
			// Continue waiting
		}

		// Wait before next poll
		time.Sleep(pollInterval)
	}
}


// GetOperation retrieves operation details
func (om *OperationManager) GetOperation(ctx context.Context, operationID string) (*compute_api.Operation, error) {
	params := &compute_api.OperationsGetParams{}
	resp, err := om.client.api.OperationsGetWithResponse(ctx, operationID, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get operation: %w", err)
	}

	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}

	if resp.ApplicationproblemJSONDefault != nil {
		problem := resp.ApplicationproblemJSONDefault
		title := "Unknown error"
		detail := "No additional details available"
		
		if problem.Title != nil {
			title = *problem.Title
		}
		if problem.Detail != nil {
			detail = *problem.Detail
		}
		
		return nil, fmt.Errorf("API error: %s - %s", title, detail)
	}

	return nil, fmt.Errorf("unexpected response status: %s", resp.Status())
}

// ListOperations lists operations with optional filtering
func (om *OperationManager) ListOperations(ctx context.Context, filter *OperationFilter) (*compute_api.OperationList, error) {
	params := &compute_api.OperationsListParams{}
	
	// Apply filters if provided
	if filter != nil {
		// Note: Status filtering not available in current API params
		// Would need to filter client-side or wait for API update
		if filter.Since != nil {
			params.LogTimeStamp = filter.Since
		}
	}

	resp, err := om.client.api.OperationsListWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to list operations: %w", err)
	}

	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}

	if resp.ApplicationproblemJSONDefault != nil {
		problem := resp.ApplicationproblemJSONDefault
		title := "Unknown error"
		detail := "No additional details available"
		
		if problem.Title != nil {
			title = *problem.Title
		}
		if problem.Detail != nil {
			detail = *problem.Detail
		}
		
		return nil, fmt.Errorf("API error: %s - %s", title, detail)
	}

	return nil, fmt.Errorf("unexpected response status: %s", resp.Status())
}

// GetOperationWithDetails retrieves operation details with expanded information
func (om *OperationManager) GetOperationWithDetails(ctx context.Context, operationID string) (*compute_api.Operation, error) {
	return om.GetOperationWithDetailsAndProjects(ctx, operationID, false)
}

// GetOperationWithDetailsAndProjects retrieves operation details with expanded information and optional project data
func (om *OperationManager) GetOperationWithDetailsAndProjects(ctx context.Context, operationID string, includeProjects bool) (*compute_api.Operation, error) {
	// Use minimal timestamp to ensure logs are included
	epochTime := time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC)
	
	expandFields := "logs,tasks,resources"
	if includeProjects {
		expandFields += ",projects"
	}
	
	params := &compute_api.OperationsGetParams{
		Expand: stringPtr(expandFields),
		LogTimeStamp: &epochTime,
	}
	
	resp, err := om.client.api.OperationsGetWithResponse(ctx, operationID, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get operation: %w", err)
	}

	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}

	if resp.ApplicationproblemJSONDefault != nil {
		problem := resp.ApplicationproblemJSONDefault
		title := "Unknown error"
		detail := "No additional details available"
		
		if problem.Title != nil {
			title = *problem.Title
		}
		if problem.Detail != nil {
			detail = *problem.Detail
		}
		
		return nil, fmt.Errorf("API error: %s - %s", title, detail)
	}

	return nil, fmt.Errorf("unexpected response status: %s", resp.Status())
}

// CancelOperation cancels a running operation (if supported)
func (om *OperationManager) CancelOperation(ctx context.Context, operationID string) error {
	// Note: Cancel operation not yet available in generated client
	// This would call something like client.OperationsCancelWithResponse
	return fmt.Errorf("operation cancellation not yet implemented")
}

// processUpdates processes incremental updates from a polled operation
func (ot *OperationTracker) processUpdates(operation *compute_api.Operation) {
	// Process status change
	if ot.lastStatus == nil || *ot.lastStatus != operation.Status {
		oldStatus := compute_api.OperationStatusQueued // Default for first time
		if ot.lastStatus != nil {
			oldStatus = *ot.lastStatus
		}
		
		if ot.callbacks.OnStatusChange != nil {
			ot.callbacks.OnStatusChange(StatusChangeEvent{
				OldStatus: oldStatus,
				NewStatus: operation.Status,
				Operation: operation,
			})
		}
		
		ot.lastStatus = &operation.Status
	}

	// Process log entries
	if operation.LogEntries != nil {
		for _, logEntry := range *operation.LogEntries {
			if ot.processedLogIDs[logEntry.Id] {
				continue
			}
			
			ot.processedLogIDs[logEntry.Id] = true
			
			// Update timestamp for filtering
			if ot.lastTimestamp == nil || logEntry.Timestamp.After(*ot.lastTimestamp) {
				ot.lastTimestamp = &logEntry.Timestamp
			}
			
			if ot.callbacks.OnLogEntry != nil {
				ot.callbacks.OnLogEntry(LogEntryEvent{
					Entry:     logEntry,
					Operation: operation,
				})
			}
		}
	}

	// Process tasks
	if operation.Tasks != nil {
		for _, task := range *operation.Tasks {
			if ot.processedTaskIDs[task.Id] {
				// Task update
				if ot.callbacks.OnTaskUpdate != nil {
					ot.callbacks.OnTaskUpdate(TaskUpdateEvent{
						Task:      task,
						Operation: operation,
					})
				}
			} else {
				// New task
				ot.processedTaskIDs[task.Id] = true
				
				if ot.callbacks.OnTaskNew != nil {
					ot.callbacks.OnTaskNew(TaskNewEvent{
						Task:      task,
						Operation: operation,
					})
				}
			}
		}
	}

	// Process resources
	if operation.Resources != nil {
		for _, resource := range *operation.Resources {
			if ot.processedResourceIDs[resource.Id] {
				continue
			}
			
			ot.processedResourceIDs[resource.Id] = true
			
			if ot.callbacks.OnResource != nil {
				ot.callbacks.OnResource(ResourceEvent{
					Resource:  resource,
					Operation: operation,
				})
			}
		}
	}
}

// GetStats returns statistics about what has been processed
func (ot *OperationTracker) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"operation_id":        ot.operationID,
		"processed_logs":      len(ot.processedLogIDs),
		"processed_tasks":     len(ot.processedTaskIDs),
		"processed_resources": len(ot.processedResourceIDs),
		"last_timestamp":      ot.lastTimestamp,
	}
}

// Reset clears the tracking state
func (ot *OperationTracker) Reset() {
	ot.processedLogIDs = make(map[string]bool)
	ot.processedTaskIDs = make(map[string]bool)
	ot.processedResourceIDs = make(map[string]bool)
	epochTime := time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC)
	ot.lastTimestamp = &epochTime
	ot.lastStatus = nil
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}