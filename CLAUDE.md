# Claude Code Instructions

This document provides comprehensive guidance for Claude Code when working with the **Eryph Go Client** repository.

## Repository Overview

The **Eryph Go Client** is a monorepo containing Go client libraries for the Eryph infrastructure platform, providing OAuth2-authenticated access to compute resources (catlets, networks, projects) with cross-platform credential discovery and automatic token management.

## Critical Constraints (NEVER VIOLATE)

- **GitHub Organization**: `github.com/eryph-org/go-client` (**CRITICAL**: Never use `github.com/eryph/go-client`)
- **NO CLIENT SECRETS**: Authentication uses RSA private keys only (OAuth2 JWT Bearer Assertion RFC 7523)
- **No Placeholder Code**: Never create placeholder functions, TODO comments, or "if needed in future" code
- **Cross-Platform**: All functionality must work on Windows, Linux, and macOS
- **No PowerShell**: Use JavaScript or direct commands for cross-platform compatibility
- **Complete Implementation**: All code must be functional, not placeholder

## Current Repository Structure & Status

```
go-client/
├── cmd/eryph-cli/          # CLI application (✅ Basic implementation)
│   └── main.go             # Command handlers for config/catlets
├── runtime/                # Core runtime module (⚠️ PARTIALLY IMPLEMENTED)
│   ├── auth/               # OAuth2 JWT authentication (✅ COMPLETE)
│   │   └── token.go        # TokenProvider with automatic refresh
│   ├── config/             # Configuration structures (⚠️ INCOMPLETE)
│   │   └── config.go       # Basic config types, missing discovery
│   ├── client.go           # High-level client wrapper (⚠️ BASIC)
│   └── go.mod              # Runtime module definition
├── compute/                # Compute API client module (❌ MISSING)
│   └── go.mod              # Module definition only
├── build/                  # Build output directory
├── examples/               # Empty - needs usage examples
├── e2e/                    # Empty - needs end-to-end tests  
├── scripts/                # Empty - needs build automation
├── go.work                 # ❌ MISSING - Go workspace config
└── package.json            # ❌ MISSING - pnpm/tooling config
```

## Module Architecture & Implementation Status

### runtime/ (Authentication & Configuration)
**Status**: Partially implemented | **Dependencies**: None (standalone)

**Current Components**:
- ✅ `auth/token.go` - Complete OAuth2 JWT token management with automatic refresh
- ⚠️ `config/config.go` - Basic structures, missing file I/O and discovery
- ⚠️ `client.go` - Basic wrapper, needs comprehensive error handling

**Missing Critical Components**:
- ❌ `environment/` - Cross-platform path/OS abstraction (REQUIRED)
- ❌ `config/discovery.go` - Hierarchical credential discovery (REQUIRED)
- ❌ `config/reader.go` - Configuration file I/O with JSON marshaling (REQUIRED)
- ❌ `endpoints/` - Service endpoint lookup and discovery (REQUIRED)

### compute/ (API Client)
**Status**: Not implemented | **Dependencies**: runtime/, generated client

**Required Components**:
- ❌ `generated/` - Generated API client using go-swagger/OpenAPI (REQUIRED)
- ❌ `client.go` - High-level wrapper with enhanced error handling (REQUIRED)
- ❌ `operations.go` - Long-running operation tracking (REQUIRED)
- ❌ `models.go` - Enhanced model types with validation (REQUIRED)

### cmd/eryph-cli (Testing CLI)
**Status**: Basic placeholder implementation
- ✅ **Current**: Config testing commands (list/test/show) - basic functionality
- ❌ **Missing**: Actual catlet operations (list/get/create) - needs compute client

## Authentication Architecture (CRITICAL TECHNICAL DETAILS)

### OAuth2 Client Credentials Flow with JWT Bearer Assertion (RFC 7523)

**CRITICAL**: **NO CLIENT SECRETS** - Uses RSA private key signing only

```go
// Current implementation in runtime/auth/token.go
type TokenProvider struct {
    clientID      string
    privateKey    *rsa.PrivateKey  // RSA key for JWT signing (RS256)
    tokenEndpoint string
    // Thread-safe token management with 5-minute expiration buffer
}
```

### Authentication Flow (Complete Process):
1. **Discover credentials** from hierarchical configuration (current → user → system)
2. **Create JWT client assertion** using RSA private key with RS256 algorithm
3. **Request OAuth2 access token** from identity endpoint using JWT assertion
4. **Use Bearer token** for API requests with automatic refresh (5-min buffer)

### Configuration Hierarchy (Cross-Platform Paths):

| Priority | Windows | Linux/macOS | Current Directory |
|----------|---------|-------------|-------------------|
| 1 (Highest) | `.\eryph\` | `./eryph/` | `./eryph/` |
| 2 (User) | `%APPDATA%\eryph\` | `~/.config/eryph/` | - |
| 3 (System) | `%PROGRAMDATA%\eryph\` | `/etc/eryph/` | - |

### Configuration File Format:
```json
{
  "clients": {
    "default": {
      "clientId": "client-id",
      "privateKeyPath": "path/to/private-key.pem",
      "identityEndpoint": "https://identity.example.com",
      "computeEndpoint": "https://compute.example.com"
    }
  },
  "defaultClient": "default"
}
```

## Build System Requirements (Currently Missing)

### Required Files:

**`package.json`** - pnpm configuration for build tooling:
```json
{
  "name": "go-client",
  "private": true,
  "packageManager": "pnpm@10.5.2",
  "scripts": {
    "generate": "oapi-codegen -config oapi-codegen.yaml swagger.json",
    "build": "node scripts/build-all.js",
    "test": "go test ./...",
    "clean": "rm -rf compute/generated build/"
  },
  "dependencies": {}
}
```

**`go.work`** - Go workspace configuration:
```go
go 1.21

use (
    ./runtime
    ./compute
)
```

**`scripts/build-all.js`** - Cross-platform build automation:
```javascript
// Multi-platform Go builds (Windows/Linux/macOS, amd64/arm64)
// Binary naming and output organization
// Version embedding from git
```

### Build System Architecture:
- **pnpm**: Tooling and build script management
- **oapi-codegen**: Generate modern Go client code from OpenAPI specifications  
- **JavaScript**: Cross-platform build scripts (NO PowerShell)
- **Go workspace**: Manage multiple modules in monorepo

## Development Workflow & Implementation Phases

### Phase 1: Foundation (Missing Critical Files) - IMMEDIATE PRIORITY
1. **Create `go.work`** - Go workspace configuration for monorepo
2. **Create `package.json`** - pnpm tooling setup with go-swagger
3. **Implement Environment abstraction** - Cross-platform paths/OS detection  
4. **Add configuration file I/O** - JSON marshaling for credential files
5. **Implement hierarchical discovery** - Multi-location credential lookup

### Phase 2: API Client Generation
1. **Set up oapi-codegen generation** - Generate compute client from OpenAPI with modern Go patterns
2. **Create high-level client wrapper** - Enhanced error handling and operations
3. **Implement operation tracking** - Long-running operation monitoring
4. **Add comprehensive error types** - Custom error handling with ProblemDetails

### Phase 3: Testing & Build System
1. **Create cross-platform build scripts** - Multi-target builds and versioning
2. **Implement comprehensive tests** - Unit, integration, end-to-end
3. **Add real CLI functionality** - Actual catlet operations (not placeholders)
4. **Set up CI/CD pipeline** - Automated testing and builds

## Reference Implementation Patterns (CRITICAL FOR CONSISTENCY)

### Ruby Client (`D:\Source\Repos\eryph\ruby-client`) - PRIMARY REFERENCE
**Most complete implementation** with comprehensive patterns:

**Key Classes to Replicate in Go**:
- `ClientCredentialsLookup` → Need equivalent credential discovery system
- `ConfigStoresReader` → Need configuration file I/O with JSON marshaling
- `Environment` → Need cross-platform file system abstraction
- `EndpointLookup` → Need service endpoint discovery mechanism
- `TokenProvider` → ✅ Already implemented in `runtime/auth/token.go`

**Critical Ruby Patterns**:
```ruby
# Configuration hierarchy implementation pattern
locations = [
  Environment::ConfigStoreLocation::CURRENT_DIRECTORY,
  Environment::ConfigStoreLocation::USER,
  Environment::ConfigStoreLocation::SYSTEM,
]

# Cross-platform path resolution pattern
def user_config_directory
  case Environment.os
  when :windows then File.join(ENV['APPDATA'], 'eryph')
  when :linux, :darwin then File.join(Dir.home, '.config', 'eryph')
  end
end
```

### .NET Client Runtime (`D:\Source\Repos\eryph\dotnet-clientruntime`) - ENTERPRISE PATTERNS
**Advanced error handling and system integration**:

- Comprehensive error handling with custom exception types
- Dependency injection support (adapt to Go patterns)
- System client privilege escalation (Windows Admin/Linux root)
- Azure.Core integration patterns (adapt for Go HTTP clients)

### .NET Compute Client (`D:\Source\Repos\eryph\dotnet-computeclient`) - API GENERATION
**Two-layer architecture pattern**:

- AutoRest generated client + high-level wrapper
- Operation tracking for long-running tasks
- Enhanced model types with validation
- Error handling with ProblemDetails support

## Eryph Platform Integration Details

### Service Endpoints & Configuration Profiles:
- **Identity Service**: `/connect/token` - OAuth2 token endpoint
- **Compute Service**: `/compute` - VM and resource management API
- **Eryph-Zero**: Windows-only local development identity provider

### Configuration Profile Types:
- **`default`** - Production environment with automatic credential discovery
- **`zero`** - Local Eryph-Zero development (Windows only, system client)
- **`local`** - Local production deployment (cross-platform)

### API Resource Types (from OpenAPI spec):
- **Catlets** - Virtual machine instances with lifecycle management
- **Networks** - Virtual networking configuration and management
- **Projects** - Resource organization and access control
- **Genes** - VM templates/images for catlet creation
- **Operations** - Asynchronous operation tracking and monitoring

## Testing Strategy & Implementation

### Unit Testing:
- Place alongside implementation files (`*_test.go`)
- Use Environment abstraction for cross-platform testing
- Mock external dependencies (HTTP clients, file system operations)
- Test error conditions and edge cases thoroughly

### Integration Testing:
- Test credential discovery across different platforms
- Test OAuth2 authentication flow with real identity providers
- Test configuration file parsing and validation
- Test cross-platform path resolution

### End-to-End Testing:
- Test complete client workflow with real Eryph instances
- Test CLI commands with actual API responses
- Test multi-platform builds and binary compatibility

## Error Handling Patterns (Need Implementation)

### Custom Error Types Required:
```go
type EryphError interface {
    error
    StatusCode() int
    ProblemDetails() *ProblemDetails
}

type AuthenticationError struct {
    Message string
    Endpoint string
}

type ConfigurationError struct {
    ConfigPath string
    ValidationErrors []string
}

type APIError struct {
    StatusCode int
    ProblemDetails *ProblemDetails
}
```

## Critical Implementation Guidelines

### Cross-Platform Development:
- **Never hardcode file paths** - Use Environment abstraction
- **Always handle token refresh** - 5-minute buffer before expiration
- **Support system clients** - Handle privilege escalation when needed
- **Validate configurations** - Provide clear error messages for setup issues
- **Follow Go conventions** - Proper error handling, context usage, documentation

### File Locations & Paths:
- **Current Implementation**: `runtime/auth/token.go` (✅ OAuth2 token management)
- **Reference Patterns**: `D:\Source\Repos\eryph\ruby-client\lib\eryph\clientruntime\`
- **OpenAPI Specification**: `D:\Source\Repos\eryph\ruby-client\swagger.json`
- **Configuration Examples**: `D:\Source\Repos\eryph\ruby-client\examples\`

### Success Criteria for Complete Implementation:
1. ✅ Authenticate using RSA private keys (no client secrets)
2. ❌ Discover credentials from hierarchical configuration locations
3. ❌ Generate API clients from OpenAPI specifications using go-swagger
4. ❌ Provide high-level wrapper with comprehensive error handling
5. ❌ Build cross-platform binaries (Windows/Linux/macOS, amd64/arm64)
6. ❌ Pass comprehensive test suite (unit/integration/e2e)
7. ✅ Match authentication patterns from Ruby/.NET reference implementations

## Next Steps & Priorities

**IMMEDIATE** (Required for basic functionality):
1. Create missing `go.work` and `package.json` files
2. Implement Environment abstraction for cross-platform paths
3. Add configuration file I/O with hierarchical discovery
4. Set up oapi-codegen for API client generation

**HIGH PRIORITY** (Required for production use):
1. Generate compute client from OpenAPI specification using oapi-codegen
2. Implement comprehensive error handling and validation
3. Add operation tracking for long-running tasks
4. Create cross-platform build system and automation