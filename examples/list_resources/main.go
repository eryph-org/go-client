package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// ListResourcesExample demonstrates querying and listing various Eryph resources
func main() {
	fmt.Println("Eryph Go Client - List Resources Example")
	fmt.Println("=======================================")

	// Step 1: Create compute client
	fmt.Println("\n🔧 Step 1: Creating compute client...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	client, err := compute.NewClient(ctx, &runtime.ClientOptions{
		Scopes: []string{"compute:read"},
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	fmt.Println("✅ Read-only compute client created")

	// Step 2: List Projects
	fmt.Println("\n📁 Step 2: Listing projects...")
	
	projectsResp, err := client.API().ProjectsListWithResponse(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to list projects: %v", err)
	}
	
	if projectsResp.StatusCode() != 200 {
		log.Fatalf("Projects API returned status %d: %s", projectsResp.StatusCode(), string(projectsResp.Body))
	}

	projects := projectsResp.JSON200.Value
	fmt.Printf("Found %d project(s):\n", len(projects))
	
	for _, project := range projects {
		fmt.Printf("   📂 %s\n", project.Name)
		fmt.Printf("      ID: %s\n", project.Id)
		if project.TenantId != nil {
			fmt.Printf("      Tenant: %s\n", *project.TenantId)
		}
		fmt.Println()
	}

	// Step 3: List Catlets (VMs)
	fmt.Println("\n💻 Step 3: Listing catlets (virtual machines)...")
	
	catletsResp, err := client.API().CatletsListWithResponse(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to list catlets: %v", err)
	}
	
	if catletsResp.StatusCode() != 200 {
		log.Fatalf("Catlets API returned status %d: %s", catletsResp.StatusCode(), string(catletsResp.Body))
	}

	catlets := catletsResp.JSON200.Value
	fmt.Printf("Found %d catlet(s):\n", len(catlets))
	
	statusCounts := make(map[string]int)
	
	for _, catlet := range catlets {
		status := "Unknown"
		if catlet.Status != nil {
			status = string(*catlet.Status)
			statusCounts[status]++
		} else {
			statusCounts["Unknown"]++
		}
		
		fmt.Printf("   🖥️  %s\n", catlet.Name)
		fmt.Printf("      ID: %s\n", catlet.Id)
		fmt.Printf("      Status: %s\n", status)
		
		if catlet.Project != nil {
			fmt.Printf("      Project: %s\n", *catlet.Project)
		}
		
		// Show CPU and memory if available
		if catlet.Cpu != nil && catlet.Cpu.Count != nil {
			fmt.Printf("      CPU: %d core(s)\n", int(*catlet.Cpu.Count))
		}
		
		if catlet.Memory != nil && catlet.Memory.Startup != nil {
			fmt.Printf("      Memory: %d MB\n", int(*catlet.Memory.Startup))
		}
		
		fmt.Println()
	}

	// Show status summary
	if len(statusCounts) > 0 {
		fmt.Println("📊 Catlet status summary:")
		for status, count := range statusCounts {
			fmt.Printf("   %s: %d\n", status, count)
		}
		fmt.Println()
	}

	// Step 4: List Networks
	fmt.Println("\n🌐 Step 4: Listing networks...")
	
	networksResp, err := client.API().NetworksListWithResponse(ctx, nil)
	if err != nil {
		log.Printf("Warning: Failed to list networks: %v", err)
	} else if networksResp.StatusCode() != 200 {
		log.Printf("Warning: Networks API returned status %d", networksResp.StatusCode())
	} else {
		networks := networksResp.JSON200.Value
		fmt.Printf("Found %d network(s):\n", len(networks))
		
		for _, network := range networks {
			fmt.Printf("   🔗 %s\n", network.Name)
			fmt.Printf("      ID: %s\n", network.Id)
			
			if network.Project != nil {
				fmt.Printf("      Project: %s\n", *network.Project)
			}
			
			// Show subnets if available
			if network.Subnets != nil && len(*network.Subnets) > 0 {
				fmt.Printf("      Subnets: %d\n", len(*network.Subnets))
				for _, subnet := range *network.Subnets {
					if subnet.IpPool != nil {
						fmt.Printf("        - %s\n", *subnet.IpPool)
					}
				}
			}
			
			fmt.Println()
		}
	}

	// Step 5: List Genes (VM Templates)
	fmt.Println("\n🧬 Step 5: Listing genes (VM templates)...")
	
	genesResp, err := client.API().GenesListWithResponse(ctx, nil)
	if err != nil {
		log.Printf("Warning: Failed to list genes: %v", err)
	} else if genesResp.StatusCode() != 200 {
		log.Printf("Warning: Genes API returned status %d", genesResp.StatusCode())
	} else {
		genes := genesResp.JSON200.Value
		fmt.Printf("Found %d gene(s):\n", len(genes))
		
		// Group genes by organization/family
		genesByFamily := make(map[string][]compute_api.Gene)
		
		for _, gene := range genes {
			family := "unknown"
			if strings.Contains(gene.Name, "/") {
				parts := strings.Split(gene.Name, "/")
				if len(parts) >= 2 {
					family = parts[0] + "/" + parts[1]
				}
			}
			genesByFamily[family] = append(genesByFamily[family], gene)
		}
		
		for family, familyGenes := range genesByFamily {
			fmt.Printf("   📚 %s (%d genes)\n", family, len(familyGenes))
			
			for _, gene := range familyGenes {
				fmt.Printf("      🧬 %s\n", gene.Name)
				fmt.Printf("         ID: %s\n", gene.Id)
				
				if gene.Project != nil {
					fmt.Printf("         Project: %s\n", *gene.Project)
				}
				
				// Show gene details if available
				if gene.GeneType != nil {
					fmt.Printf("         Type: %s\n", string(*gene.GeneType))
				}
			}
			fmt.Println()
		}
	}

	// Step 6: List Recent Operations
	fmt.Println("\n⚙️  Step 6: Listing recent operations...")
	
	operationsResp, err := client.API().OperationsListWithResponse(ctx, nil)
	if err != nil {
		log.Printf("Warning: Failed to list operations: %v", err)
	} else if operationsResp.StatusCode() != 200 {
		log.Printf("Warning: Operations API returned status %d", operationsResp.StatusCode())
	} else {
		operations := operationsResp.JSON200.Value
		fmt.Printf("Found %d recent operation(s):\n", len(operations))
		
		// Show only the most recent 10 operations
		count := len(operations)
		if count > 10 {
			count = 10
		}
		
		for i := 0; i < count; i++ {
			op := operations[i]
			
			fmt.Printf("   ⚡ Operation %s\n", op.Id)
			fmt.Printf("      Status: %s\n", string(op.Status))
			
			if op.StatusMessage != nil && *op.StatusMessage != "" {
				fmt.Printf("      Message: %s\n", *op.StatusMessage)
			}
			
			if op.Project != nil {
				fmt.Printf("      Project: %s\n", *op.Project)
			}
			
			// Show progress if available
			if op.Progress != nil {
				fmt.Printf("      Progress: %.1f%%\n", *op.Progress)
			}
			
			fmt.Println()
		}
		
		if len(operations) > 10 {
			fmt.Printf("   ... and %d more operations\n", len(operations)-10)
			fmt.Println()
		}
	}

	// Step 7: Summary and Statistics
	fmt.Println("\n📈 Step 7: Resource summary...")
	
	fmt.Printf("Resource Summary:\n")
	fmt.Printf("   Projects: %d\n", len(projects))
	fmt.Printf("   Catlets: %d\n", len(catlets))
	
	if networksResp != nil && networksResp.StatusCode() == 200 {
		fmt.Printf("   Networks: %d\n", len(networksResp.JSON200.Value))
	}
	
	if genesResp != nil && genesResp.StatusCode() == 200 {
		fmt.Printf("   Genes: %d\n", len(genesResp.JSON200.Value))
	}
	
	if operationsResp != nil && operationsResp.StatusCode() == 200 {
		fmt.Printf("   Recent Operations: %d\n", len(operationsResp.JSON200.Value))
	}

	fmt.Println("\n🎉 List resources example completed!")
	fmt.Println("\nWhat you learned:")
	fmt.Println("- How to query different resource types (projects, catlets, networks, genes)")
	fmt.Println("- How to handle API responses and error conditions")
	fmt.Println("- How to extract and display resource information")
	fmt.Println("- How to organize and summarize resource data")
	fmt.Println("\nNext steps:")
	fmt.Println("- Try filtering resources by project or status")
	fmt.Println("- Implement pagination for large resource lists")
	fmt.Println("- Add resource monitoring and alerting")
}