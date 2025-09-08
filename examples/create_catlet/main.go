package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// CreateCatletExample demonstrates creating and managing a virtual machine using executors
func main() {
	fmt.Println("Eryph Go Client - Create Catlet Example")
	fmt.Println("======================================")

	// Step 1: Create executor for async operations
	fmt.Println("\n🔧 Step 1: Creating compute executor...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	executor := compute.NewExecutor()
	fmt.Println("✅ Compute executor created")

	// Step 2: Define catlet configuration and client options
	catletName := fmt.Sprintf("example-catlet-%d", time.Now().Unix())
	
	fmt.Printf("\n📋 Step 2: Defining catlet configuration...\n")
	fmt.Printf("   Name: %s\n", catletName)
	fmt.Printf("   Parent: dbosoft/ubuntu-22.04/starter\n")
	fmt.Printf("   CPU: 1 core\n")  
	fmt.Printf("   Memory: 1GB startup, 512MB min, 2GB max\n")

	writeOptions := &runtime.ClientOptions{
		Scopes: []string{"compute:write"},
	}

	createReq := compute_api.NewCatletRequest{
		Configuration: map[string]interface{}{
			"name":   catletName,
			"parent": "dbosoft/ubuntu-22.04/starter",
			"cpu": map[string]interface{}{
				"count": 1,
			},
			"memory": map[string]interface{}{
				"startup": 1024,
				"minimum": 512,
				"maximum": 2048,
			},
		},
	}

	// Step 3: Create the catlet using executor
	fmt.Println("\n🚀 Step 3: Creating catlet with executor...")
	
	operation, err := executor.AsyncCall(
		ctx,
		writeOptions,
		func(ctx context.Context, client compute.ClientInterface) (*compute_api.Operation, error) {
			resp, err := client.API().CatletsCreateWithResponse(ctx, createReq)
			if err != nil {
				return nil, fmt.Errorf("API call failed: %w", err)
			}
			if resp.StatusCode() != 202 {
				return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode(), string(resp.Body))
			}
			return resp.JSON202, nil
		},
	)
	
	if err != nil {
		log.Fatalf("Failed to create catlet: %v", err)
	}

	operationID := operation.Id
	fmt.Printf("✅ Catlet creation initiated using executor\n")
	fmt.Printf("   Operation ID: %s\n", operationID)

	// Step 4: Track the operation to completion using operation manager
	fmt.Println("\n⏳ Step 4: Tracking operation with operation manager...")
	
	// Get client for operation tracking
	client, err := executor.GetClient(ctx, writeOptions)
	if err != nil {
		log.Fatalf("Failed to get client for operations: %v", err)
	}
	
	manager := compute.NewOperationManager(client)
	tracker := manager.NewOperationTracker(operationID)
	
	// Set up progress monitoring
	progressCtx, progressCancel := context.WithTimeout(ctx, 8*time.Minute)
	defer progressCancel()
	
	fmt.Println("   Waiting for operation to complete (this may take several minutes)...")
	
	finalOp, err := tracker.TrackToCompletion(progressCtx, 5*time.Second)
	if err != nil {
		log.Fatalf("Operation tracking failed: %v", err)
	}
	
	if finalOp.Status != compute_api.OperationStatusCompleted {
		statusMsg := "Unknown"
		if finalOp.StatusMessage != nil {
			statusMsg = *finalOp.StatusMessage
		}
		log.Fatalf("Operation failed: status=%s, message=%s", string(finalOp.Status), statusMsg)
	}

	fmt.Printf("✅ Operation completed successfully\n")

	// Step 5: Extract created resources using operation wrapper
	fmt.Println("\n📦 Step 5: Extracting created resources...")
	
	// Type assert to get the concrete client type for operation wrapper
	apiClient, ok := client.API().(*compute_api.ClientWithResponses)
	if !ok {
		log.Fatal("Failed to get concrete API client type")
	}
	
	result := runtime.NewOperationWrapper(finalOp, apiClient)
	catletID := result.GetFirstCatletID()
	
	if catletID == "" {
		log.Fatal("No catlet ID found in operation resources")
	}
	
	fmt.Printf("✅ Created catlet with ID: %s\n", catletID)

	// Step 6: Verify the catlet using executor
	fmt.Println("\n🔍 Step 6: Verifying catlet creation with executor...")
	
	readOptions := &runtime.ClientOptions{
		Scopes: []string{"compute:read"},
	}
	
	catlet, err := compute.ExecuteWithType(
		executor,
		ctx,
		readOptions,
		func(ctx context.Context, client compute.ClientInterface) (*compute_api.Catlet, error) {
			resp, err := client.API().CatletsGetByIdWithResponse(ctx, catletID)
			if err != nil {
				return nil, fmt.Errorf("API call failed: %w", err)
			}
			if resp.StatusCode() != 200 {
				return nil, fmt.Errorf("catlet not found or API error: %d", resp.StatusCode())
			}
			return resp.JSON200, nil
		},
	)
	
	if err != nil {
		log.Printf("Warning: Failed to retrieve catlet details: %v", err)
	} else {
		status := "Unknown"
		if catlet.Status != nil {
			status = string(*catlet.Status)
		}
		
		fmt.Printf("✅ Catlet verification successful:\n")
		fmt.Printf("   ID: %s\n", catlet.Id)
		fmt.Printf("   Name: %s\n", catlet.Name)
		fmt.Printf("   Status: %s\n", status)
		
		if catlet.Project != nil {
			fmt.Printf("   Project: %s\n", *catlet.Project)
		}
	}

	// Step 7: Show the catlet in the list using executor
	fmt.Println("\n📝 Step 7: Finding catlet in list with executor...")
	
	catlets, err := compute.ExecuteListWithType(
		executor,
		ctx,
		readOptions,
		func(ctx context.Context, client compute.ClientInterface) ([]compute_api.Catlet, error) {
			resp, err := client.API().CatletsListWithResponse(ctx, nil)
			if err != nil {
				return nil, fmt.Errorf("API call failed: %w", err)
			}
			if resp.StatusCode() != 200 {
				return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), string(resp.Body))
			}
			return resp.JSON200.Value, nil
		},
	)
	
	if err != nil {
		log.Printf("Warning: Failed to list catlets: %v", err)
	} else {
		found := false
		for _, catlet := range catlets {
			if catlet.Id == catletID {
				found = true
				status := "Unknown"
				if catlet.Status != nil {
					status = string(*catlet.Status)
				}
				fmt.Printf("✅ Found catlet in list: %s (%s)\n", catlet.Name, status)
				break
			}
		}
		
		if !found {
			log.Printf("Warning: Created catlet not found in list")
		}
	}

	// Step 8: Cleanup (optional - ask user)
	fmt.Println("\n🧹 Step 8: Cleanup options...")
	fmt.Println("The catlet has been created successfully!")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Printf("1. Keep the catlet running (ID: %s)\n", catletID)
	fmt.Println("2. Delete it now")
	fmt.Println("")
	fmt.Print("Delete the catlet now? (y/N): ")
	
	var response string
	fmt.Scanln(&response)
	
	if response == "y" || response == "Y" {
		fmt.Println("\nDeleting catlet using executor...")
		
		// Delete using executor's async call
		deleteOp, err := executor.AsyncCall(
			ctx,
			writeOptions,
			func(ctx context.Context, client compute.ClientInterface) (*compute_api.Operation, error) {
				resp, err := client.API().CatletsDeleteWithResponse(ctx, catletID)
				if err != nil {
					return nil, fmt.Errorf("API call failed: %w", err)
				}
				if resp.StatusCode() != 202 {
					return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode(), string(resp.Body))
				}
				return resp.JSON202, nil
			},
		)
		
		if err != nil {
			log.Printf("Warning: Failed to delete catlet: %v", err)
		} else {
			deleteOpID := deleteOp.Id
			fmt.Printf("Delete operation initiated: %s\n", deleteOpID)
			
			// Track deletion using operation manager
			deleteTracker := manager.NewOperationTracker(deleteOpID)
			deleteCtx, deleteCancel := context.WithTimeout(ctx, 3*time.Minute)
			defer deleteCancel()
			
			_, err = deleteTracker.TrackToCompletion(deleteCtx, 3*time.Second)
			if err != nil {
				log.Printf("Warning: Delete operation failed: %v", err)
			} else {
				fmt.Println("✅ Catlet deleted successfully")
			}
		}
	} else {
		fmt.Printf("\nCatlet preserved. You can manage it using:\n")
		fmt.Printf("- Eryph CLI: eryph catlets get %s\n", catletID)
		fmt.Printf("- Web UI: (if available)\n")
		fmt.Printf("- This Go client library with executors\n")
	}

	fmt.Println("\n🎉 Create catlet example completed!")
	fmt.Println("\nWhat you learned:")
	fmt.Println("- How to use executor.AsyncCall() for create operations")
	fmt.Println("- How to use operation managers for tracking async operations")
	fmt.Println("- How to use ExecuteWithType() for single resource queries")
	fmt.Println("- How to use ExecuteListWithType() for resource listings")
	fmt.Println("- How to combine executors with operation wrappers")
	fmt.Println("- How to handle both creation and deletion workflows")
}