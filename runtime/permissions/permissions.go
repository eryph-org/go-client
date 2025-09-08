// Package permissions defines the OAuth2 scopes for Eryph API operations.
package permissions

// Compute permissions
const (
	ComputeRead  = "compute:read"
	ComputeWrite = "compute:write"
)

// Catlet permissions  
const (
	CatletsRead    = "compute:catlets:read"
	CatletsWrite   = "compute:catlets:write"
	CatletsControl = "compute:catlets:control"
)

// Gene permissions
const (
	GenesRead  = "compute:genes:read"  
	GenesWrite = "compute:genes:write"
)

// Project permissions
const (
	ProjectsRead  = "compute:projects:read"
	ProjectsWrite = "compute:projects:write"
)

// VirtualNetwork permissions
const (
	VirtualNetworksRead  = "compute:virtualnetworks:read"
	VirtualNetworksWrite = "compute:virtualnetworks:write"
)

// Operation permissions
const (
	OperationsRead = "compute:operations:read"
)

// Permission sets for common operations
var (
	// ListCatletsPermissions defines minimal permissions for listing catlets
	ListCatletsPermissions = []string{CatletsRead}

	// GetCatletPermissions defines minimal permissions for getting a catlet
	GetCatletPermissions = []string{CatletsRead}

	// CreateCatletPermissions defines minimal permissions for creating catlets
	CreateCatletPermissions = []string{CatletsWrite}

	// UpdateCatletPermissions defines minimal permissions for updating catlets
	UpdateCatletPermissions = []string{CatletsWrite}

	// DeleteCatletPermissions defines minimal permissions for deleting catlets
	DeleteCatletPermissions = []string{CatletsWrite}

	// StartCatletPermissions defines minimal permissions for starting catlets
	StartCatletPermissions = []string{CatletsControl}

	// StopCatletPermissions defines minimal permissions for stopping catlets
	StopCatletPermissions = []string{CatletsControl}

	// RestartCatletPermissions defines minimal permissions for restarting catlets
	RestartCatletPermissions = []string{CatletsControl}

	// ListGenesPermissions defines minimal permissions for listing genes
	ListGenesPermissions = []string{GenesRead}

	// GetGenePermissions defines minimal permissions for getting a gene
	GetGenePermissions = []string{GenesRead}

	// CreateGenePermissions defines minimal permissions for creating genes
	CreateGenePermissions = []string{GenesWrite}

	// UpdateGenePermissions defines minimal permissions for updating genes
	UpdateGenePermissions = []string{GenesWrite}

	// DeleteGenePermissions defines minimal permissions for deleting genes
	DeleteGenePermissions = []string{GenesWrite}

	// ListProjectsPermissions defines minimal permissions for listing projects
	ListProjectsPermissions = []string{ProjectsRead}

	// GetProjectPermissions defines minimal permissions for getting a project
	GetProjectPermissions = []string{ProjectsRead}

	// CreateProjectPermissions defines minimal permissions for creating projects
	CreateProjectPermissions = []string{ProjectsWrite}

	// UpdateProjectPermissions defines minimal permissions for updating projects
	UpdateProjectPermissions = []string{ProjectsWrite}

	// DeleteProjectPermissions defines minimal permissions for deleting projects
	DeleteProjectPermissions = []string{ProjectsWrite}

	// ListVirtualNetworksPermissions defines minimal permissions for listing virtual networks
	ListVirtualNetworksPermissions = []string{VirtualNetworksRead}

	// GetVirtualNetworkPermissions defines minimal permissions for getting a virtual network
	GetVirtualNetworkPermissions = []string{VirtualNetworksRead}

	// CreateVirtualNetworkPermissions defines minimal permissions for creating virtual networks
	CreateVirtualNetworkPermissions = []string{VirtualNetworksWrite}

	// UpdateVirtualNetworkPermissions defines minimal permissions for updating virtual networks
	UpdateVirtualNetworkPermissions = []string{VirtualNetworksWrite}

	// DeleteVirtualNetworkPermissions defines minimal permissions for deleting virtual networks
	DeleteVirtualNetworkPermissions = []string{VirtualNetworksWrite}

	// ListOperationsPermissions defines minimal permissions for listing operations
	ListOperationsPermissions = []string{OperationsRead}

	// GetOperationPermissions defines minimal permissions for getting an operation
	GetOperationPermissions = []string{OperationsRead}
)