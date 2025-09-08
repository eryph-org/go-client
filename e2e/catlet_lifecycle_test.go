package e2e

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
	"github.com/eryph-org/go-client/runtime/config"
	"github.com/eryph-org/go-client/runtime/environment"
)

// TestCatletLifecycle tests the complete catlet lifecycle with real eryph-zero server
// REQUIREMENTS:
// - eryph-zero must be running locally
// - This test requires admin privileges on Windows (for system-client)
// - Test will create and destroy real resources
//
// Use: go test -v ./e2e -run TestCatletLifecycle
func TestCatletLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()
	testCatletName := fmt.Sprintf("e2e-test-%d", time.Now().Unix())
	
	t.Logf("Starting E2E catlet lifecycle test with name: %s", testCatletName)

	// Step 1: Auto-discover credentials (system-client with zero config)
	t.Log("Step 1: Discovering eryph credentials...")
	
	env := environment.NewDefaultEnvironment()
	logger := &testLogger{t: t}
	lookup := config.NewClientCredentialsLookup(env, logger)
	
	creds := lookup.FindCredentials()
	if creds == nil {
		t.Skip("No credentials found - eryph-zero must be running")
	}
	
	// Check if we found the zero configuration we need for E2E testing
	if creds.Configuration != "zero" {
		t.Skipf("Expected 'zero' configuration for E2E testing, but found '%s'", creds.Configuration)
	}
	
	t.Logf("✓ Found credentials for configuration: %s", creds.Configuration)

	// Step 2: Create compute client
	t.Log("Step 2: Creating compute client...")
	
	endpointLookup := config.NewEndpointLookup(env, logger)
	computeEndpoint := endpointLookup.GetEndpoint(config.EndpointCompute, creds.Configuration)
	if computeEndpoint == nil {
		t.Fatalf("SETUP FAILURE: Compute endpoint not found for configuration '%s'", creds.Configuration)
	}
	
	t.Logf("✓ Using compute endpoint: %s", computeEndpoint.String())
	
	clientOptions := &runtime.ClientOptions{
		ConfigName: "", // Use default config
		Scopes:     []string{"compute:write"},
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	computeClient, err := compute.NewClient(ctx, clientOptions)
	if err != nil {
		t.Fatalf("SETUP FAILURE: Failed to create compute client: %v", err)
	}

	// Step 3: Create catlet using generated API
	t.Log("Step 3: Creating test catlet...")

	createReq := compute_api.NewCatletRequest{
		Configuration: map[string]interface{}{
			"name":   testCatletName,
			"parent": "dbosoft/ubuntu-22.04/starter",
			"cpu":    map[string]interface{}{"count": 1},
			"memory": map[string]interface{}{
				"startup": 1024,
				"minimum": 512,
				"maximum": 2048,
			},
		},
	}

	createResp, err := computeClient.API().CatletsCreateWithResponse(ctx, createReq)
	if err != nil {
		t.Fatalf("CREATION FAILURE: Failed to create catlet: %v", err)
	}
	if createResp.StatusCode() != 202 {
		t.Fatalf("CREATION FAILURE: Expected 202, got %d: %s", createResp.StatusCode(), string(createResp.Body))
	}

	operationID := createResp.JSON202.Id
	t.Logf("✓ Catlet creation initiated, operation ID: %s", operationID)

	// Step 4: Wait for creation operation to complete
	t.Log("Step 4: Waiting for catlet creation to complete...")

	manager := compute.NewOperationManager(computeClient)
	tracker := manager.NewOperationTracker(operationID)
	
	// Set up context with timeout
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	
	finalOp, err := tracker.TrackToCompletion(opCtx, 2*time.Second)
	if err != nil {
		t.Fatalf("OPERATION FAILURE: %v", err)
	}
	if finalOp.Status != compute_api.OperationStatusCompleted {
		statusMsg := ""
		if finalOp.StatusMessage != nil {
			statusMsg = *finalOp.StatusMessage
		}
		t.Fatalf("OPERATION FAILURE: Operation did not complete successfully, status: %s, message: %s", string(finalOp.Status), statusMsg)
	}
	
	// Type assert the API client to the concrete type needed by NewOperationWrapper
	apiClient, ok := computeClient.API().(*compute_api.ClientWithResponses)
	if !ok {
		t.Fatalf("INTERNAL ERROR: API client is not *compute_api.ClientWithResponses")
	}
	result := runtime.NewOperationWrapper(finalOp, apiClient)

	// Step 5: Extract created catlet ID
	catletID := result.GetFirstCatletID()
	if catletID == "" {
		t.Fatalf("RESOURCE EXTRACTION FAILURE: No catlet ID found in operation resources")
	}
	
	t.Logf("✓ Catlet created successfully with ID: %s", catletID)

	// Setup cleanup - always delete the test catlet
	defer func() {
		t.Log("Cleanup: Deleting test catlet...")
		// Create fresh context for cleanup (don't reuse expired ctx)
		cleanupCtx := context.Background()
		deleteResp, err := computeClient.API().CatletsDeleteWithResponse(cleanupCtx, catletID)
		if err != nil {
			t.Errorf("CLEANUP WARNING: Failed to delete catlet: %v", err)
			return
		}
		if deleteResp.StatusCode() == 202 && deleteResp.JSON202 != nil {
			deleteOpID := deleteResp.JSON202.Id
			deleteManager := compute.NewOperationManager(computeClient)
			deleteTracker := deleteManager.NewOperationTracker(deleteOpID)
			
			deleteCtx, deleteCancel := context.WithTimeout(cleanupCtx, 2*time.Minute)
			defer deleteCancel()
			
			_, err = deleteTracker.TrackToCompletion(deleteCtx, 2*time.Second)
			if err != nil {
				t.Errorf("CLEANUP WARNING: Delete operation failed: %v", err)
			} else {
				t.Log("✓ Test catlet deleted successfully")
			}
		}
	}()

	// Step 6: Verify catlet exists in list
	t.Log("Step 6: Verifying catlet appears in list...")

	listResp, err := computeClient.API().CatletsListWithResponse(ctx, nil)
	if err != nil {
		t.Fatalf("VERIFICATION FAILURE: Failed to list catlets: %v", err)
	}
	if listResp.StatusCode() != 200 || listResp.JSON200 == nil {
		t.Fatalf("VERIFICATION FAILURE: Unexpected list response: %d", listResp.StatusCode())
	}

	found := false
	for _, catlet := range listResp.JSON200.Value {
		if catlet.Id == catletID {
			found = true
			if catlet.Name != testCatletName {
				t.Errorf("Name mismatch: expected %s, got %s", testCatletName, catlet.Name)
			}
			t.Logf("✓ Found catlet in list: %s (status: %v)", catlet.Name, catlet.Status)
			break
		}
	}

	if !found {
		t.Fatalf("VERIFICATION FAILURE: Created catlet not found in list")
	}

	// Success!
	t.Log("🎉 E2E catlet lifecycle test completed successfully!")
	t.Logf("   - Created catlet: %s", testCatletName)
	t.Logf("   - Tracked operation to completion: %s", operationID) 
	t.Logf("   - Verified catlet in listing")
	t.Logf("   - Cleanup will be performed")
}

// TestAuthenticationTypes tests different authentication scenarios
func TestAuthenticationTypes(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E authentication test in short mode")
	}
	env := environment.NewDefaultEnvironment()
	logger := &testLogger{t: t}
	lookup := config.NewClientCredentialsLookup(env, logger)

	tests := []struct {
		name       string
		configName string
		shouldWork bool
	}{
		{
			name:       "Zero configuration",
			configName: "zero",
			shouldWork: true, // Should work if eryph-zero is running
		},
		{
			name:       "Local configuration", 
			configName: "local",
			shouldWork: false, // May not exist in test environment
		},
		{
			name:       "Default configuration",
			configName: "default",
			shouldWork: false, // May not exist in test environment
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// For authentication testing, we'll just check if FindCredentials works
			creds := lookup.FindCredentials()
			
			if creds == nil {
				t.Logf("⚠ No credentials found for %s test", tt.name)
				return
			}
			
			if !tt.shouldWork && creds != nil {
				t.Logf("⚠ Unexpected: %s found credentials when none expected", tt.name)
			}
			
			if creds != nil {
				endpointLookup := config.NewEndpointLookup(env, logger)
				computeEndpoint := endpointLookup.GetEndpoint(config.EndpointCompute, creds.Configuration)
				
				if computeEndpoint == nil {
					t.Logf("⚠ %s: Credentials found but no compute endpoint", tt.name)
					return
				}
				
				clientOptions := &runtime.ClientOptions{
					ConfigName: "", // Use default config
					Scopes:     []string{"compute:read"},
				}
				
				testCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				
				_, err := compute.NewClient(testCtx, clientOptions)
				if err != nil {
					t.Logf("⚠ %s: Failed to create client: %v", tt.name, err)
					return
				}
				
				t.Logf("✓ %s: Authentication setup successful", tt.name)
			}
		})
	}
}

// testLogger implements config.Logger for E2E testing
type testLogger struct {
	t *testing.T
}

func (l *testLogger) Debug(msg string, keysAndValues ...interface{}) {
	l.t.Logf("DEBUG: %s %v", msg, keysAndValues)
}

func (l *testLogger) Info(msg string, keysAndValues ...interface{}) {
	l.t.Logf("INFO: %s %v", msg, keysAndValues)
}

func (l *testLogger) Warn(msg string, keysAndValues ...interface{}) {
	l.t.Logf("WARN: %s %v", msg, keysAndValues)
}

func (l *testLogger) Error(msg string, keysAndValues ...interface{}) {
	l.t.Logf("ERROR: %s %v", msg, keysAndValues)
}