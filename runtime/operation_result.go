package runtime

import (
	"github.com/eryph-org/go-client/compute_api"
)

// OperationWrapper wraps an operation with convenience methods
// Based on Ruby client's OperationResult - provides resource extraction helpers
// Note: Renamed to avoid collision with compute_api.OperationResult
type OperationWrapper struct {
	Operation *compute_api.Operation
	client    *compute_api.ClientWithResponses
}

// NewOperationWrapper creates a new operation wrapper
func NewOperationWrapper(op *compute_api.Operation, client *compute_api.ClientWithResponses) *OperationWrapper {
	return &OperationWrapper{
		Operation: op,
		client:    client,
	}
}

// ID returns the operation ID
func (r *OperationWrapper) ID() string {
	return r.Operation.Id
}

// Status returns the operation status
func (r *OperationWrapper) Status() compute_api.OperationStatus {
	return r.Operation.Status
}

// IsCompleted returns true if the operation completed successfully
func (r *OperationWrapper) IsCompleted() bool {
	return r.Operation.Status == compute_api.OperationStatusCompleted
}

// IsFailed returns true if the operation failed
func (r *OperationWrapper) IsFailed() bool {
	return r.Operation.Status == compute_api.OperationStatusFailed
}

// StatusMessage returns the operation status message if available
func (r *OperationWrapper) StatusMessage() string {
	if r.Operation.StatusMessage != nil {
		return *r.Operation.StatusMessage
	}
	return ""
}

// FindResourcesByType returns all resources of the given type
// This is essential for extracting created resource IDs from operations
func (r *OperationWrapper) FindResourcesByType(resourceType string) []compute_api.OperationResource {
	var resources []compute_api.OperationResource
	if r.Operation.Resources != nil {
		for _, res := range *r.Operation.Resources {
			if string(res.ResourceType) == resourceType {
				resources = append(resources, res)
			}
		}
	}
	return resources
}

// GetCatletIDs returns all catlet IDs created by this operation
func (r *OperationWrapper) GetCatletIDs() []string {
	var ids []string
	for _, res := range r.FindResourcesByType("Catlet") {
		ids = append(ids, res.ResourceId)
	}
	return ids
}

// GetFirstCatletID returns the first catlet ID or empty string
// Convenient for single catlet creation operations
func (r *OperationWrapper) GetFirstCatletID() string {
	ids := r.GetCatletIDs()
	if len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// GetVirtualDiskIDs returns all virtual disk IDs created by this operation
func (r *OperationWrapper) GetVirtualDiskIDs() []string {
	var ids []string
	for _, res := range r.FindResourcesByType("VirtualDisk") {
		ids = append(ids, res.ResourceId)
	}
	return ids
}

// GetProjectIDs returns all project IDs created by this operation
func (r *OperationWrapper) GetProjectIDs() []string {
	var ids []string
	for _, res := range r.FindResourcesByType("Project") {
		ids = append(ids, res.ResourceId)
	}
	return ids
}

// GetLogEntries returns all log entries from the operation
func (r *OperationWrapper) GetLogEntries() []compute_api.OperationLogEntry {
	if r.Operation.LogEntries != nil {
		return *r.Operation.LogEntries
	}
	return []compute_api.OperationLogEntry{}
}

// GetTasks returns all tasks from the operation
func (r *OperationWrapper) GetTasks() []compute_api.OperationTask {
	if r.Operation.Tasks != nil {
		return *r.Operation.Tasks
	}
	return []compute_api.OperationTask{}
}