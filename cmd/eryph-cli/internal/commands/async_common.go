package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/display"
)

// CommonAsyncOptions holds common options for async operations
type CommonAsyncOptions struct {
	CommonListOptions
	Wait       bool
	NoWait     bool
	Yes        bool
	Force      bool
	Logs       bool
	DebugTasks bool
}

// ExtractCommonAsyncOptions extracts async options from cobra command
func ExtractCommonAsyncOptions(cmd *cobra.Command) CommonAsyncOptions {
	baseOpts := ExtractCommonListOptions(cmd)
	
	wait, _ := cmd.Flags().GetBool("wait")
	noWait, _ := cmd.Flags().GetBool("no-wait")
	yes, _ := cmd.Flags().GetBool("yes")
	force, _ := cmd.Flags().GetBool("force")
	logs, _ := cmd.Flags().GetBool("logs")
	debugTasks, _ := cmd.Flags().GetBool("debug-tasks")

	// Default behavior: wait unless --no-wait is specified
	if !wait && !noWait {
		wait = true
	}

	return CommonAsyncOptions{
		CommonListOptions: baseOpts,
		Wait:              wait && !noWait,
		NoWait:            noWait,
		Yes:               yes,
		Force:             force,
		Logs:              logs,
		DebugTasks:        debugTasks,
	}
}

// AsyncOperation defines a generic async operation function type
type AsyncOperation func(ctx context.Context, client compute.ClientInterface, id string) (*compute_api.Operation, error)

// CreateOperation defines a create operation function type that returns CatletsCreateResponse
type CreateOperation func(ctx context.Context, client compute.ClientInterface) (*compute_api.CatletsCreateResponse, error)

// GetOperation defines a generic get operation function type
type GetOperation[T any] func(ctx context.Context, client compute.ClientInterface, id string) (T, error)

// ExecuteAsyncCommand handles the generic async command pattern using compute client
func ExecuteAsyncCommand(
	cmd *cobra.Command,
	idOrName string,
	nameFlag string,
	projectFlag *string,
	opts CommonAsyncOptions,
	permissions []string,
	operation func(context.Context, compute.ClientInterface, string) (interface{}, error),
	resolver ResourceResolver,
	resourceType string,
) error {
	// Get executor from Cobra context
	executor := GetExecutor(cmd)
	
	// Set up context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create runtime client options
	clientOpts := &runtime.ClientOptions{
		ConfigName: opts.CommonListOptions.ConfigName,
		ClientID:   opts.CommonListOptions.ClientID,
		Scopes:     permissions,
	}

	// Wrap the async operation to handle resolution and extraction inside
	wrappedOp := func(ctx context.Context, client compute.ClientInterface) (interface{}, error) {
		// Type assert to concrete client for resolver
		concreteClient, ok := client.(*compute.Client)
		if !ok {
			return nil, fmt.Errorf("expected *compute.Client, got %T", client)
		}
		
		// Resolve resource ID inside the operation
		resourceID, err := ResolveResourceID(ctx, concreteClient, idOrName, nameFlag, projectFlag, resolver, resourceType)
		if err != nil {
			return nil, err
		}
		
		// Call the actual operation to get raw response
		rawResp, err := operation(ctx, client, resourceID)
		if err != nil {
			return nil, err
		}
		
		// Extract operation from the raw response using reflection to handle different response types
		return extractOperationFromResponse(rawResp)
	}

	// Execute using executor
	result, err := compute.ExecuteWithType[interface{}](executor, ctx, clientOpts, wrappedOp)
	if err != nil {
		return fmt.Errorf("failed to execute %s operation: %w", resourceType, err)
	}
	
	// Type assert the result to Operation
	op, ok := result.(*compute_api.Operation)
	if !ok {
		return fmt.Errorf("expected *compute_api.Operation, got %T", result)
	}

	// Get client for operation tracking
	clientInterface, err := executor.GetClient(ctx, clientOpts)
	if err != nil {
		return err
	}

	// Type assert to concrete client for tracking
	client, ok := clientInterface.(*compute.Client)
	if !ok {
		return fmt.Errorf("expected *compute.Client, got %T", clientInterface)
	}

	// Handle operation result with display
	return HandleAsyncOperationWithDisplay(op, opts, client)
}

// ExecuteCreateCommand handles catlet creation using compute package
func ExecuteCreateCommand(
	opts CommonAsyncOptions,
	permissions []string,
	operation CreateOperation,
	resourceType string,
) error {
	// Setup runtime client options
	clientOptions := &runtime.ClientOptions{
		ConfigName:  opts.ConfigName,
		ClientID:    opts.ClientID,
		Scopes:      permissions,
	}

	// Set up context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create compute client
	computeClient, err := compute.NewClient(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to create compute client: %w", err)
	}

	// Execute create operation - get raw response
	resp, err := operation(ctx, computeClient)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", resourceType, err)
	}

	// Extract operation from response using generic handler
	op, err := extractOperationFromResponse(resp)
	if err != nil {
		return err
	}

	// Handle async operation with display
	return HandleAsyncOperationWithDisplay(op, opts, computeClient)
}

// ProjectCreateOperation defines the function signature for project create operations
type ProjectCreateOperation func(context.Context, compute.ClientInterface) (*compute_api.ProjectsCreateResponse, error)

// ExecuteProjectCreateCommand handles project creation using compute package
func ExecuteProjectCreateCommand(
	opts CommonAsyncOptions,
	permissions []string,
	operation ProjectCreateOperation,
	resourceType string,
) error {
	// Setup runtime client options
	clientOptions := &runtime.ClientOptions{
		ConfigName:  opts.ConfigName,
		ClientID:    opts.ClientID,
		Scopes:      permissions,
	}

	// Set up context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create compute client
	computeClient, err := compute.NewClient(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to create compute client: %w", err)
	}

	// Execute create operation - get raw response
	resp, err := operation(ctx, computeClient)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", resourceType, err)
	}

	// Extract operation from response using generic handler
	op, err := extractOperationFromResponse(resp)
	if err != nil {
		return err
	}

	// Handle async operation with display
	return HandleAsyncOperationWithDisplay(op, opts, computeClient)
}

// ExecuteGetCommand handles the generic get command pattern

// HandleAsyncOperationWithDisplay handles the result of an async operation with CLI display
func HandleAsyncOperationWithDisplay(op *compute_api.Operation, opts CommonAsyncOptions, computeClient *compute.Client) error {
	if opts.NoWait {
		// Just print operation ID and exit
		if opts.Format == "json" {
			return json.NewEncoder(os.Stdout).Encode(op)
		} else {
			fmt.Printf("Operation started: %s\n", op.Id)
			fmt.Printf("Use 'eryph-cli operation get %s' to check status\n", op.Id)
		}
		return nil
	}

	// Create display for operation tracking
	operationDisplay := display.NewOperationDisplay(op.Id)
	operationDisplay.SetLogsMode(shouldUseLogsMode(opts.Logs))
	operationDisplay.SetDebugMode(opts.DebugTasks)
	operationDisplay.Start()
	defer operationDisplay.Stop()

	// Wait for operation with enhanced progress tracking using compute package
	manager := compute.NewOperationManager(computeClient)
	tracker := manager.NewOperationTracker(op.Id)
	
	// Set up enhanced callbacks to update the rich display
	processedTasks := make(map[string]bool)
	
	tracker.SetCallbacks(compute.OperationCallbacks{
		OnStatusChange: func(event compute.StatusChangeEvent) {
			operationDisplay.UpdateOperation(event.Operation)
		},
		OnTaskNew: func(event compute.TaskNewEvent) {
			operationDisplay.AddTask(event.Task, true)
			processedTasks[event.Task.Id] = true
		},
		OnTaskUpdate: func(event compute.TaskUpdateEvent) {
			isNew := !processedTasks[event.Task.Id]
			operationDisplay.AddTask(event.Task, isNew)
			processedTasks[event.Task.Id] = true
		},
		OnLogEntry: func(event compute.LogEntryEvent) {
			operationDisplay.AddLog(event.Entry)
		},
		OnResource: func(event compute.ResourceEvent) {
			// Store resource info for final display - don't print during uilive operation
			// This prevents disrupting uilive's terminal tracking
		},
	})
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Tracking message removed to prevent uilive interference
	
	finalOp, err := tracker.TrackToCompletion(ctx, 1*time.Second)
	if err != nil {
		return fmt.Errorf("operation failed: %w", err)
	}

	// Force final display update to show correct final state
	operationDisplay.UpdateOperation(finalOp)
	
	// Update all tasks with their final status from the completed operation
	if finalOp.Tasks != nil {
		for _, task := range *finalOp.Tasks {
			operationDisplay.AddTask(task, false) // false = not new, just updating
		}
	}
	
	// Stop the display before showing final results
	operationDisplay.Stop()
	
	fmt.Printf("\n") // Add space before final results
	
	// Fetch operation with full details including logs for final display
	// Only do this in interactive mode - in logs mode user already saw all logs
	if !opts.Logs {
		manager := compute.NewOperationManager(computeClient)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		
		if detailedOp, err := manager.GetOperationWithDetails(ctx, finalOp.Id); err == nil {
			// Use the detailed operation with logs for final display
			finalOp = detailedOp
		}
		// If fetching detailed operation fails, still use the original finalOp
	}

	// Display final results
	// Show logs only in interactive mode (user hasn't seen them yet)
	showLogs := !opts.Logs
	return DisplayOperationResults(finalOp, opts.Format, showLogs)
}

// getTaskDisplayName returns a user-friendly display name for a task
func getTaskDisplayName(task compute_api.OperationTask) string {
	if task.DisplayName != nil && *task.DisplayName != "" {
		return *task.DisplayName
	}
	
	// Fallback to task name, removing "Command" suffix if present
	name := task.Name
	if len(name) > 7 && name[len(name)-7:] == "Command" {
		name = name[:len(name)-7]
	}
	
	return name
}


// getTaskStatusIcon returns an icon for task status
func getTaskStatusIcon(status compute_api.OperationTaskStatus) string {
	switch status {
	case compute_api.OperationTaskStatusCompleted:
		return "✓"
	case compute_api.OperationTaskStatusFailed:
		return "✗"
	case compute_api.OperationTaskStatusRunning:
		return "▶"
	case compute_api.OperationTaskStatusQueued:
		return "⏳"
	default:
		return "○"
	}
}

// DisplayOperationResults displays the results of a completed operation
func DisplayOperationResults(op *compute_api.Operation, format string, showLogs bool) error {
	if format == "json" {
		return json.NewEncoder(os.Stdout).Encode(op)
	}

	// Operation status
	statusIcon := "✓"
	if op.Status == compute_api.OperationStatusFailed {
		statusIcon = "✗"
	}
	fmt.Printf("\n%s Operation %s %s\n", statusIcon, op.Id, string(op.Status))
	
	// Only show status message if it's different from the operation status
	if op.StatusMessage != nil && *op.StatusMessage != "" && *op.StatusMessage != string(op.Status) {
		fmt.Printf("  Status: %s\n", *op.StatusMessage)
	}

	// Only show task hierarchy in logs mode or JSON format (not in interactive mode)
	// Interactive mode already showed progress during execution

	// Display resources affected
	if op.Resources != nil && len(*op.Resources) > 0 {
		fmt.Printf("\nResources:\n")
		for _, resource := range *op.Resources {
			resourceType := string(resource.ResourceType)
			fmt.Printf("  • %s: %s\n", resourceType, resource.ResourceId)
		}
	}

	// Display recent log entries if available and requested
	if showLogs && op.LogEntries != nil && len(*op.LogEntries) > 0 {
		fmt.Printf("\nRecent Log Entries:\n")
		entries := *op.LogEntries
		
		// Sort entries by timestamp (most recent last)
		for i := 0; i < len(entries)-1; i++ {
			for j := i + 1; j < len(entries); j++ {
				if entries[i].Timestamp.After(entries[j].Timestamp) {
					entries[i], entries[j] = entries[j], entries[i]
				}
			}
		}
		
		// Show only last 3 entries
		start := 0
		maxEntries := 3
		if len(entries) > maxEntries {
			start = len(entries) - maxEntries
			fmt.Printf("  (showing last %d of %d entries)\n", maxEntries, len(entries))
		} else if len(entries) > 1 {
			fmt.Printf("  (showing all %d entries)\n", len(entries))
		}
		
		for i := start; i < len(entries); i++ {
			entry := entries[i]
			timestamp := entry.Timestamp.Format("2006-01-02 15:04:05")
			
			message := "-"
			if entry.Message != nil {
				message = *entry.Message
			}
			
			fmt.Printf("  [%s] %s\n", timestamp, message)
		}
	}

	return nil
}

// DisplayTaskTree displays a hierarchical task tree with status information
func DisplayTaskTree(tasks []compute_api.OperationTask, operationId string) {
	// Build task hierarchy
	taskMap := make(map[string]*compute_api.OperationTask)
	for i := range tasks {
		taskMap[tasks[i].Id] = &tasks[i]
	}
	
	// Find root tasks (tasks whose parent is the operation itself or nil)
	var rootTasks []*compute_api.OperationTask
	for _, task := range tasks {
		if task.ParentTaskId == nil || *task.ParentTaskId == operationId {
			rootTasks = append(rootTasks, &task)
		}
	}
	
	// Display each root task and its children
	for i, task := range rootTasks {
		isLast := (i == len(rootTasks)-1)
		displayTaskNode(task, taskMap, "", isLast)
	}
}

// displayTaskNode recursively displays a task and its children
func displayTaskNode(task *compute_api.OperationTask, taskMap map[string]*compute_api.OperationTask, prefix string, isLast bool) {
	// Get status icon
	icon := getTaskStatusIcon(task.Status)
	
	// Get display name
	name := getTaskDisplayName(*task)
	
	// Build connector
	connector := "├─"
	if isLast {
		connector = "└─"
	}
	
	// Add progress information if available
	statusInfo := ""
	if task.Progress > 0 && task.Progress < 100 && task.Status == compute_api.OperationTaskStatusRunning {
		statusInfo = fmt.Sprintf(" [%d%%]", task.Progress)
	} else {
		statusInfo = fmt.Sprintf(" [%s]", string(task.Status))
	}
	
	fmt.Printf("  %s%s %s %s%s\n", prefix, connector, icon, name, statusInfo)
	
	// Find children of this task
	var children []*compute_api.OperationTask
	for _, t := range taskMap {
		if t.ParentTaskId != nil && *t.ParentTaskId == task.Id {
			children = append(children, t)
		}
	}
	
	// Display children
	childPrefix := prefix
	if isLast {
		childPrefix += "  "
	} else {
		childPrefix += "│ "
	}
	
	for i, child := range children {
		isLastChild := (i == len(children)-1)
		displayTaskNode(child, taskMap, childPrefix, isLastChild)
	}
}

// DisplayFullOperationResults displays the complete results of an operation with optional task tree and configurable log display
func DisplayFullOperationResults(op *compute_api.Operation, format string, showTasks bool, showFullLogs bool) error {
	if format == "json" {
		return json.NewEncoder(os.Stdout).Encode(op)
	}

	// Operation status
	statusIcon := "✓"
	if op.Status == compute_api.OperationStatusFailed {
		statusIcon = "✗"
	}
	fmt.Printf("\n%s Operation %s %s\n", statusIcon, op.Id, string(op.Status))
	
	// Only show status message if it's different from the operation status
	if op.StatusMessage != nil && *op.StatusMessage != "" && *op.StatusMessage != string(op.Status) {
		fmt.Printf("  Status: %s\n", *op.StatusMessage)
	}

	// Display project information
	if op.Projects != nil && len(*op.Projects) > 0 {
		fmt.Printf("\nProjects:\n")
		for _, project := range *op.Projects {
			fmt.Printf("  • %s (ID: %s)\n", project.Name, project.Id)
		}
	}

	// Display resources affected
	if op.Resources != nil && len(*op.Resources) > 0 {
		fmt.Printf("\nResources:\n")
		for _, resource := range *op.Resources {
			resourceType := string(resource.ResourceType)
			fmt.Printf("  • %s: %s\n", resourceType, resource.ResourceId)
		}
	}

	// Display task tree if requested
	if showTasks && op.Tasks != nil && len(*op.Tasks) > 0 {
		fmt.Printf("\nTasks:\n")
		DisplayTaskTree(*op.Tasks, op.Id)
	}

	// Display log entries with configurable limit
	if op.LogEntries != nil && len(*op.LogEntries) > 0 {
		entries := *op.LogEntries
		
		// Sort entries by timestamp (most recent last)
		for i := 0; i < len(entries)-1; i++ {
			for j := i + 1; j < len(entries); j++ {
				if entries[i].Timestamp.After(entries[j].Timestamp) {
					entries[i], entries[j] = entries[j], entries[i]
				}
			}
		}
		
		if showFullLogs {
			fmt.Printf("\nLog Entries:\n")
			fmt.Printf("  (showing all %d entries)\n", len(entries))
			
			for _, entry := range entries {
				timestamp := entry.Timestamp.Format("2006-01-02 15:04:05")
				
				message := "-"
				if entry.Message != nil {
					message = *entry.Message
				}
				
				fmt.Printf("  [%s] %s\n", timestamp, message)
			}
		} else {
			// Show only last 3 entries (same as interactive mode)
			fmt.Printf("\nRecent Log Entries:\n")
			start := 0
			maxEntries := 3
			if len(entries) > maxEntries {
				start = len(entries) - maxEntries
				fmt.Printf("  (showing last %d of %d entries)\n", maxEntries, len(entries))
			} else if len(entries) > 1 {
				fmt.Printf("  (showing all %d entries)\n", len(entries))
			}
			
			for i := start; i < len(entries); i++ {
				entry := entries[i]
				timestamp := entry.Timestamp.Format("2006-01-02 15:04:05")
				
				message := "-"
				if entry.Message != nil {
					message = *entry.Message
				}
				
				fmt.Printf("  [%s] %s\n", timestamp, message)
			}
		}
	}

	return nil
}

// ResourceRenderer defines interface for rendering individual resources
type ResourceRenderer[T any] interface {
	RenderResource(resource T, format string) error
}

// PrintResourceResult prints a single resource using the renderer
func PrintResourceResult[T any](resource T, format string, renderer ResourceRenderer[T]) error {
	return renderer.RenderResource(resource, format)
}

// ConfirmDestroy shows confirmation prompt for destroy operations
func ConfirmDestroy(resourceType, resourceName, resourceID string, force bool) error {
	if force {
		return nil // Skip confirmation
	}

	fmt.Printf("About to destroy %s '%s' (ID: %s)\n", resourceType, resourceName, resourceID)
	fmt.Printf("This action cannot be undone.\n\n")
	fmt.Printf("Type 'yes' to confirm: ")

	var response string
	fmt.Scanln(&response)

	if response != "yes" {
		return fmt.Errorf("operation cancelled")
	}

	return nil
}

// AddCommonAsyncFlags adds common flags for async operations
func AddCommonAsyncFlags(cmd *cobra.Command) {
	AddCommonListFlags(cmd)
	cmd.Flags().Bool("wait", false, "Wait for operation to complete (default: true)")
	cmd.Flags().Bool("no-wait", false, "Don't wait for operation to complete")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompts")
	cmd.Flags().Bool("logs", false, "Show timestamped logs instead of progress display")
	cmd.Flags().Bool("debug-tasks", false, "Show raw task data for debugging")
}

// AddCommonDestroyFlags adds common flags for destroy operations
func AddCommonDestroyFlags(cmd *cobra.Command) {
	AddCommonAsyncFlags(cmd)
	cmd.Flags().BoolP("force", "f", false, "Force operation even if resource has dependencies")
}

// extractOperationFromResponse extracts an Operation from any async response type
// This uses reflection to handle different response types generically
func extractOperationFromResponse(rawResp interface{}) (*compute_api.Operation, error) {
	// Try to extract using our generic helper for all known response types
	switch resp := rawResp.(type) {
	case *compute_api.CatletsStartResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	case *compute_api.CatletsStopResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	case *compute_api.CatletsDeleteResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	case *compute_api.CatletsCreateResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	case *compute_api.ProjectsCreateResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	case *compute_api.ProjectsDeleteResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	case *compute_api.VirtualNetworksUpdateConfigResponse:
		return compute.ExtractOperationFrom202Response(resp.StatusCode(), resp.JSON202, resp.ApplicationproblemJSONDefault)
	default:
		return nil, fmt.Errorf("unsupported response type: %T", rawResp)
	}
}

// shouldUseLogsMode determines if logs mode should be used based on user preference
func shouldUseLogsMode(logs bool) bool {
	return logs
}