package display

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/eryph-org/go-client/compute_api"
)

// TaskType distinguishes workers from orchestrators
type TaskType int
const (
	WORKER TaskType = iota
	ORCHESTRATOR
)

// UIDataModel represents the exact display state
type UIDataModel struct {
	OperationName string
	Slots         []UISlot
}

// UISlot represents one line in the tree display
type UISlot struct {
	Index      int    // Slot position in display
	Icon       string // Status icon (▶, ✓, ⏳, ✗)
	TaskName   string // Task display name
	StatusText string // Status text with progress or state info
	ParentInfo string // Parent context for nested tasks
	Connector  string // Tree connector (├─ or └─)
}

// SlotEntry represents a stable display position for progressive flattening
type SlotEntry struct {
	TaskID       string
	TaskName     string
	TaskType     TaskType
	Status       compute_api.OperationTaskStatus
	Progress     int32
	
	// Orchestrator info
	ActiveChildCount int
	TotalChildCount  int
	
	// Context info
	DirectChild  bool   // Is direct child of primary task
	ParentName   string // Parent task name for context
	
	// Tracking info
	AssignedAt   time.Time
	AssignReason string
}

// StableDisplay manages progressive flattening task display
type StableDisplay struct {
	mu             sync.RWMutex
	slots          []SlotEntry            // Stable display slots
	taskToSlot     map[string]int         // Task ID -> slot mapping
	allTasks       map[string]*TaskInfo   // Task hierarchy
	operation      *compute_api.Operation
	useLogsMode    bool
	debugMode      bool
	renderCount    int                    // Render counter for throttling
	lastLines      int                    // Lines for ANSI clearing
	lastSlotCount  int                    // Slot count for change detection
	completedTasks map[string]bool        // Completion tracking
}

// TaskInfo holds complete task hierarchy information
type TaskInfo struct {
	Task     compute_api.OperationTask
	Parent   *TaskInfo
	Children []*TaskInfo
	Context  string // Display context
	Depth    int    // Hierarchy depth
}

// NewOperationDisplay creates a new stable operation display
func NewOperationDisplay(operationID string) *StableDisplay {
	return &StableDisplay{
		slots:          make([]SlotEntry, 0),
		taskToSlot:     make(map[string]int),
		allTasks:       make(map[string]*TaskInfo),
		completedTasks: make(map[string]bool),
		useLogsMode:    shouldUseLogsMode(false),
		renderCount:    0,
	}
}

// SetLogsMode sets the display mode
func (d *StableDisplay) SetLogsMode(logsMode bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.useLogsMode = logsMode
}

// SetDebugMode enables debug output
func (d *StableDisplay) SetDebugMode(debugMode bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.debugMode = debugMode
}

// shouldUseLogsMode determines display mode based on environment
func shouldUseLogsMode(explicitLogsFlag bool) bool {
	if explicitLogsFlag {
		return true
	}
	
	// Auto-detect non-interactive environments
	if !isTerminal() {
		return true
	}
	
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		return true
	}
	
	if os.Getenv("NO_COLOR") != "" {
		return true
	}
	
	return false
}

// isTerminal checks if stdout is a terminal
func isTerminal() bool {
	stat, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// Start initializes the display
func (d *StableDisplay) Start() {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	if d.useLogsMode {
		fmt.Printf("[%s] Operation tracking started\n", time.Now().Format("15:04:05"))
	} else {
		// Hide cursor for clean display updates
		d.lastLines = 0
		fmt.Print("\033[?25l") // Hide cursor for entire operation
	}
}

// Stop cleans up the display
func (d *StableDisplay) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	if d.useLogsMode {
		fmt.Printf("[%s] Operation tracking completed\n", time.Now().Format("15:04:05"))
	} else {
		// Restore cursor and add final newline
		fmt.Print("\033[?25h") // Show cursor
		fmt.Printf("\n")
	}
}

// UpdateOperation updates the operation status
func (d *StableDisplay) UpdateOperation(op *compute_api.Operation) {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	d.operation = op
	
	// Force final display update for completed operations
	if !d.useLogsMode && (op.Status == compute_api.OperationStatusCompleted || 
		op.Status == compute_api.OperationStatusFailed) {
		d.render()
	}
}

// AddTask processes a task update
func (d *StableDisplay) AddTask(task compute_api.OperationTask, isNew bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	// Debug: Log raw task data
	if d.debugMode {
		d.debugLogTask(task, isNew)
	}
	
	// Update task info
	taskInfo := d.getOrCreateTaskInfo(task)
	d.updateTaskHierarchy()
	
	// Debug: Log hierarchy after update
	if d.debugMode {
		d.debugLogHierarchy()
	}
	
	// Extract context for display
	context := d.extractContext(taskInfo)
	
	if d.debugMode {
		// Skip rendering in debug mode, just show raw data
		return
	}
	
	// Update display using progressive flattening
	d.newUpdateDisplay(taskInfo, context)
}

// AddLog adds a log entry
func (d *StableDisplay) AddLog(entry compute_api.OperationLogEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	if d.useLogsMode {
		message := "-"
		if entry.Message != nil {
			message = *entry.Message
		}
		fmt.Printf("[%s] %s\n", entry.Timestamp.Format("2006-01-02 15:04:05"), message)
	}
	// Interactive mode ignores individual log entries
}

// getOrCreateTaskInfo gets or creates task info
func (d *StableDisplay) getOrCreateTaskInfo(task compute_api.OperationTask) *TaskInfo {
	taskInfo, exists := d.allTasks[task.Id]
	if !exists {
		taskInfo = &TaskInfo{}
		d.allTasks[task.Id] = taskInfo
	}
	
	taskInfo.Task = task
	return taskInfo
}

// updateTaskHierarchy builds the task hierarchy
func (d *StableDisplay) updateTaskHierarchy() {
	// Clear existing relationships
	for _, task := range d.allTasks {
		task.Parent = nil
		task.Children = nil
		task.Depth = 0
	}
	
	// Build parent-child relationships
	for _, task := range d.allTasks {
		if task.Task.ParentTaskId != nil {
			if parent, exists := d.allTasks[*task.Task.ParentTaskId]; exists {
				task.Parent = parent
				parent.Children = append(parent.Children, task)
				task.Depth = parent.Depth + 1
			}
		}
	}
}

// extractContext finds meaningful context from task hierarchy
func (d *StableDisplay) extractContext(task *TaskInfo) string {
	return getTaskDisplayName(task.Task)
}



// newUpdateDisplay implements progressive flattening display system
func (d *StableDisplay) newUpdateDisplay(task *TaskInfo, context string) {
	// Check if task needs slot assignment
	shouldAssign, reason := d.shouldAssignSlot(task)
	
	// Update existing slot or create new one
	slotIndex, exists := d.taskToSlot[task.Task.Id]
	if exists {
		// Update existing slot
		d.updateSlot(slotIndex, task)
	} else if shouldAssign {
		// CRITICAL: Double-check task doesn't already have a slot (should never happen)
		if existingSlot, hasSlot := d.taskToSlot[task.Task.Id]; hasSlot {
			// Use existing slot instead of creating new one
			d.updateSlot(existingSlot, task)
		} else {
			// Assign new slot
			slotIndex = len(d.slots)
			d.slots = append(d.slots, SlotEntry{})
			d.taskToSlot[task.Task.Id] = slotIndex
			d.createSlot(slotIndex, task, reason)
		}
	}
	
	// Render display
	d.render()
}

// updateSlot updates an existing slot with current task info
func (d *StableDisplay) updateSlot(slotIndex int, task *TaskInfo) {
	if slotIndex >= len(d.slots) {
		return // Silent failure for now
	}
	
	slot := &d.slots[slotIndex]
	
	// Verify this slot belongs to this task (detect corruption)
	if slot.TaskID != task.Task.Id {
		return // Silent failure for now
	}
	
	slot.Status = task.Task.Status
	slot.Progress = task.Task.Progress
	slot.TaskType = d.analyzeTaskType(task)
	
	// Update orchestrator info
	if slot.TaskType == ORCHESTRATOR {
		slot.ActiveChildCount = d.countActiveChildren(task)
		slot.TotalChildCount = len(task.Children)
	}
}

// createSlot creates a new slot entry
func (d *StableDisplay) createSlot(slotIndex int, task *TaskInfo, reason string) {
	slot := &d.slots[slotIndex]
	slot.TaskID = task.Task.Id
	slot.TaskName = getTaskDisplayName(task.Task)
	slot.Status = task.Task.Status
	slot.Progress = task.Task.Progress
	slot.TaskType = d.analyzeTaskType(task)
	slot.DirectChild = d.isDirectChild(task)
	slot.ParentName = d.getParentName(task)
	slot.AssignedAt = time.Now()
	slot.AssignReason = reason
	
	// Update orchestrator info
	if slot.TaskType == ORCHESTRATOR {
		slot.ActiveChildCount = d.countActiveChildren(task)
		slot.TotalChildCount = len(task.Children)
	}
}

// countActiveChildren counts running/queued children
func (d *StableDisplay) countActiveChildren(task *TaskInfo) int {
	count := 0
	for _, child := range task.Children {
		if child.Task.Status == compute_api.OperationTaskStatusRunning || 
		   child.Task.Status == compute_api.OperationTaskStatusQueued {
			count++
		}
	}
	return count
}


// analyzeTaskType determines if task is worker or orchestrator
func (d *StableDisplay) analyzeTaskType(task *TaskInfo) TaskType {
	activeChildren := 0
	for _, child := range task.Children {
		if child.Task.Status == compute_api.OperationTaskStatusRunning || 
		   child.Task.Status == compute_api.OperationTaskStatusQueued {
			activeChildren++
		}
	}
	
	if activeChildren > 0 {
		return ORCHESTRATOR
	}
	return WORKER
}

// shouldAssignSlot determines if task needs a new slot
func (d *StableDisplay) shouldAssignSlot(task *TaskInfo) (bool, string) {
	// Already has slot? Don't assign new one
	if existingSlot, exists := d.taskToSlot[task.Task.Id]; exists {
		return false, fmt.Sprintf("already has slot %d", existingSlot)
	}
	
	// Active task? Assign slot
	if task.Task.Status == compute_api.OperationTaskStatusRunning || 
	   task.Task.Status == compute_api.OperationTaskStatusQueued {
		return true, "active task"
	}
	
	return false, fmt.Sprintf("status %s", task.Task.Status)
}

// getPrimaryTask finds the primary task (direct child of operation)
func (d *StableDisplay) getPrimaryTask() *TaskInfo {
	if d.operation == nil {
		return nil
	}
	
	var primaryTask *TaskInfo
	for _, task := range d.allTasks {
		if task.Task.ParentTaskId != nil && *task.Task.ParentTaskId == d.operation.Id {
			if primaryTask == nil || task.Task.Id < primaryTask.Task.Id {
				primaryTask = task
			}
		}
	}
	return primaryTask
}

// isDirectChild checks if task is direct child of primary task
func (d *StableDisplay) isDirectChild(task *TaskInfo) bool {
	primaryTask := d.getPrimaryTask()
	if primaryTask == nil {
		return false
	}
	
	return task.Task.ParentTaskId != nil && *task.Task.ParentTaskId == primaryTask.Task.Id
}

// getParentName gets the parent task name for context
func (d *StableDisplay) getParentName(task *TaskInfo) string {
	if task.Task.ParentTaskId == nil {
		return ""
	}
	
	parentTask, exists := d.allTasks[*task.Task.ParentTaskId]
	if !exists {
		return "unknown"
	}
	
	return getTaskDisplayName(parentTask.Task)
}


// getRunningIcon returns status icon for tasks
func getRunningIcon(status compute_api.OperationTaskStatus) string {
	switch status {
	case compute_api.OperationTaskStatusRunning:
		return "▶"
	case compute_api.OperationTaskStatusCompleted:
		return "✓"
	case compute_api.OperationTaskStatusFailed:
		return "✗"
	case compute_api.OperationTaskStatusQueued:
		return "⏳"
	default:
		return "○"
	}
}

// formatProgressBar creates a visual progress bar
func formatProgressBar(progress int32, width int) string {
	if progress <= 0 || progress >= 100 {
		return "" // No progress bar for 0% or 100%
	}
	
	filled := int((float32(progress) * float32(width)) / 100)
	empty := width - filled
	
	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return fmt.Sprintf("[%s] %d%%", bar, progress)
}

// BuildUIModel creates the complete UI data model from current slots
func (d *StableDisplay) BuildUIModel() *UIDataModel {
	// Get primary task for operation name
	primaryTask := d.getPrimaryTask()
	if primaryTask == nil {
		return &UIDataModel{
			OperationName: "Unknown Operation",
			Slots:         []UISlot{},
		}
	}
	
	// Get primary task status icon (static symbols)
	var primaryIcon string
	switch primaryTask.Task.Status {
	case compute_api.OperationTaskStatusRunning:
		primaryIcon = "●" // Simple solid circle for running
	case compute_api.OperationTaskStatusCompleted:
		primaryIcon = "✓"
	case compute_api.OperationTaskStatusFailed:
		primaryIcon = "✗"
	case compute_api.OperationTaskStatusQueued:
		primaryIcon = "⏳"
	default:
		primaryIcon = "○" // Empty circle for other states
	}
	
	operationName := fmt.Sprintf("%s %s", primaryIcon, getTaskDisplayName(primaryTask.Task))
	if d.operation != nil {
		operationName += fmt.Sprintf(" (Operation ID: %s)", d.operation.Id)
	}
	uiSlots := []UISlot{}
	
	// Convert all slots (except primary task) to UISlots
	totalSlots := 0
	for _, slot := range d.slots {
		if slot.TaskID != primaryTask.Task.Id {
			totalSlots++
		}
	}
	
	slotIndex := 0
	for i, slot := range d.slots {
		// Skip the primary task itself (it's shown as operation name)
		if slot.TaskID == primaryTask.Task.Id {
			continue
		}
		
		// Determine tree connector
		connector := "├─"
		if slotIndex == totalSlots-1 {
			connector = "└─"
		}
		
		// Get status icon
		icon := getRunningIcon(slot.Status)
		
		// Build status text
		statusText := ""
		if slot.TaskType == ORCHESTRATOR && slot.ActiveChildCount > 0 {
			statusText = fmt.Sprintf("(ops: %d running)", slot.ActiveChildCount)
		} else if slot.TaskType == WORKER && slot.Progress > 0 && slot.Status == compute_api.OperationTaskStatusRunning {
			progressBar := formatProgressBar(slot.Progress, 10)
			if progressBar != "" {
				statusText = progressBar
			} else {
				statusText = "[running]"
			}
		} else if slot.TaskType == WORKER {
			switch slot.Status {
			case compute_api.OperationTaskStatusRunning:
				statusText = "[running]"
			case compute_api.OperationTaskStatusQueued:
				statusText = "[queued]"
			case compute_api.OperationTaskStatusCompleted:
				statusText = "[completed]"
			case compute_api.OperationTaskStatusFailed:
				statusText = "[failed]"
			}
		}
		
		// Build parent info
		parentInfo := ""
		if !slot.DirectChild && slot.ParentName != "" && slot.ParentName != "unknown" {
			parentInfo = fmt.Sprintf("(in %s)", slot.ParentName)
		}
		
		uiSlots = append(uiSlots, UISlot{
			Index:      i,
			Icon:       icon,
			TaskName:   slot.TaskName,
			StatusText: statusText,
			ParentInfo: parentInfo,
			Connector:  connector,
		})
		
		slotIndex++
	}
	
	return &UIDataModel{
		OperationName: operationName,
		Slots:         uiSlots,
	}
}


// RenderFromUIModel renders the tree from the UI data model
func (d *StableDisplay) RenderFromUIModel(model *UIDataModel) {
	// Clear previous display if this is not the first render
	if d.renderCount > 1 && d.lastLines > 0 {
		// Move cursor up to start of previous display
		fmt.Printf("\033[%dA", d.lastLines)
		// Clear from cursor to end of screen  
		fmt.Print("\033[J")
	}
	
	// Build complete output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("%s\n", model.OperationName))
	
	lineCount := 1
	for _, slot := range model.Slots {
		output.WriteString(fmt.Sprintf("  %s %s %s %s %s\n", 
			slot.Connector, slot.Icon, 
			slot.TaskName, slot.StatusText, slot.ParentInfo))
		lineCount++
	}
	
	// Print the complete output directly to stdout
	fmt.Print(output.String())
	
	// Update line count for next clear
	d.lastLines = lineCount
	
	// Force flush output
	os.Stdout.Sync()
}

// render displays the progressive flattening tree
func (d *StableDisplay) render() {
	d.renderCount++
	
	// Skip rendering in logs mode (logs print individually)
	if d.useLogsMode {
		return
	}
	
	// THROTTLE: Only render every 5 updates to prevent flooding
	// OR on key milestones (new slots, status changes)
	shouldRender := false
	
	// Always render first few times
	if d.renderCount <= 3 {
		shouldRender = true
	}
	
	// Render every 5th update to show progress
	if d.renderCount%5 == 0 {
		shouldRender = true
	}
	
	// Render when slots change (new tasks added)
	currentSlotCount := len(d.slots)
	if currentSlotCount != d.lastSlotCount {
		shouldRender = true
		d.lastSlotCount = currentSlotCount
	}
	
	// Render when tasks complete
	hasStatusChange := false
	for _, slot := range d.slots {
		if slot.Status == compute_api.OperationTaskStatusCompleted {
			key := slot.TaskID + "_completed"
			if !d.completedTasks[key] {
				d.completedTasks[key] = true
				hasStatusChange = true
			}
		}
	}
	if hasStatusChange {
		shouldRender = true
	}
	
	if !shouldRender {
		return
	}
	
	// Build and render the UI model
	model := d.BuildUIModel()
	d.RenderFromUIModel(model)
}






// formatTaskForTreeOutput formats a task for the final tree display
func (d *StableDisplay) formatTaskForTreeOutput(slot SlotEntry) string {
	// Get status icon
	statusIcon := getTaskStatusIcon(slot.Status)
	
	// Base name
	taskName := slot.TaskName
	
	// Add orchestrator info or progress
	if slot.TaskType == ORCHESTRATOR && slot.ActiveChildCount > 0 {
		taskName += fmt.Sprintf(" (ops: %d running)", slot.ActiveChildCount)
	} else if slot.TaskType == WORKER && slot.Progress > 0 && slot.Status == compute_api.OperationTaskStatusRunning {
		progressBar := formatProgressBar(slot.Progress, 10)
		if progressBar != "" {
			taskName += " " + progressBar
		}
	} else if slot.TaskType == WORKER {
		// Add status description for workers
		switch slot.Status {
		case compute_api.OperationTaskStatusRunning:
			taskName += " [running]"
		case compute_api.OperationTaskStatusQueued:
			taskName += " [queued]"
		case compute_api.OperationTaskStatusCompleted:
			taskName += " [completed]"
		case compute_api.OperationTaskStatusFailed:
			taskName += " [failed]"
		}
	}
	
	// Add parent context for non-direct children
	if !slot.DirectChild && slot.ParentName != "" && slot.ParentName != "unknown" {
		taskName += fmt.Sprintf(" (in %s)", slot.ParentName)
	}
	
	return fmt.Sprintf("%s %s", statusIcon, taskName)
}




// debugLogTask logs raw task data
func (d *StableDisplay) debugLogTask(task compute_api.OperationTask, isNew bool) {
	timestamp := time.Now().Format("15:04:05.000")
	action := "UPDATE"
	if isNew {
		action = "NEW"
	}
	
	parentID := "nil"
	if task.ParentTaskId != nil {
		parentID = *task.ParentTaskId
	}
	
	displayName := getTaskDisplayName(task)
	
	fmt.Printf("[%s] %s Task: ID=%s Name=\"%s\" Status=%s Progress=%d%% ParentId=%s\n",
		timestamp, action, task.Id, displayName, task.Status, task.Progress, parentID)
}

// debugLogHierarchy logs the current task hierarchy
func (d *StableDisplay) debugLogHierarchy() {
	timestamp := time.Now().Format("15:04:05.000")
	fmt.Printf("[%s] HIERARCHY:\n", timestamp)
	
	if d.operation != nil {
		fmt.Printf("         Operation: %s\n", d.operation.Id)
		
		// Find primary task (ParentId == operationId) - using stable selection
		var primaryTask *TaskInfo
		var allPrimaryTasks []*TaskInfo
		for _, task := range d.allTasks {
			if task.Task.ParentTaskId != nil && *task.Task.ParentTaskId == d.operation.Id {
				allPrimaryTasks = append(allPrimaryTasks, task)
				if primaryTask == nil || task.Task.Id < primaryTask.Task.Id {
					primaryTask = task
				}
			}
		}
		
		if primaryTask != nil {
			fmt.Printf("         └─ Primary: %s (ID=%s)\n", getTaskDisplayName(primaryTask.Task), primaryTask.Task.Id)
			if len(allPrimaryTasks) > 1 {
				fmt.Printf("         └─ *** MULTIPLE PRIMARY TASKS FOUND (%d) ***\n", len(allPrimaryTasks))
			}
		}
		
		if primaryTask == nil {
			fmt.Printf("         └─ *** NO PRIMARY TASK FOUND ***\n")
		}
		
		// Show all tasks in stable order (sorted by task ID for consistency)
		fmt.Printf("         All Tasks:\n")
		taskIDs := make([]string, 0, len(d.allTasks))
		for id := range d.allTasks {
			taskIDs = append(taskIDs, id)
		}
		
		// Sort task IDs for stable output
		for i := 0; i < len(taskIDs); i++ {
			for j := i + 1; j < len(taskIDs); j++ {
				if taskIDs[i] > taskIDs[j] {
					taskIDs[i], taskIDs[j] = taskIDs[j], taskIDs[i]
				}
			}
		}
		
		for _, id := range taskIDs {
			task := d.allTasks[id]
			parentID := "nil"
			if task.Task.ParentTaskId != nil {
				parentID = *task.Task.ParentTaskId
			}
			
			childCount := len(task.Children)
			fmt.Printf("           - ID=%s Name=\"%s\" Status=%s ParentId=%s Children=%d\n",
				id, getTaskDisplayName(task.Task), task.Task.Status, parentID, childCount)
		}
	}
	
	fmt.Printf("\n")
}

// printTaskHierarchy recursively prints task hierarchy for diagnostics
func (d *StableDisplay) printTaskHierarchy(task *TaskInfo, depth int) {
	indent := strings.Repeat("  ", depth)
	var marker string
	if depth == 0 {
		marker = "[PRIMARY]"
	} else {
		marker = fmt.Sprintf("[%s]", task.Task.Status)
	}
	
	fmt.Printf("%s%s %s %s\n", indent, task.Task.Id, getTaskDisplayName(task.Task), marker)
	
	// Print children
	for _, child := range task.Children {
		d.printTaskHierarchy(child, depth+1)
	}
}

// getTaskDisplayName returns a display name for a task
func getTaskDisplayName(task interface{}) string {
	// For now, return a generic name since task structure may vary
	return "Task"
}

// getTaskStatusIcon returns an icon for the task status
func getTaskStatusIcon(status interface{}) string {
	var statusStr string
	switch s := status.(type) {
	case string:
		statusStr = s
	case compute_api.OperationTaskStatus:
		statusStr = string(s)
	default:
		statusStr = "unknown"
	}
	switch statusStr {
	case "Running":
		return "▶"
	case "Completed":
		return "✓"
	case "Failed":
		return "✗"
	case "Pending":
		return "⏳"
	default:
		return "•"
	}
}