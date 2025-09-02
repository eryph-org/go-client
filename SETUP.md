# Eryph Go Client - Complete Technical Setup & Implementation Guide

This document provides comprehensive technical documentation for implementing the **Eryph Go Client**, including all architectural patterns, authentication mechanisms, build systems, and implementation details derived from mature Ruby and .NET reference implementations.

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Authentication System](#authentication-system)  
3. [Configuration Management](#configuration-management)
4. [Build System & Tooling](#build-system--tooling)
5. [Implementation Roadmap](#implementation-roadmap)
6. [Reference Implementation Analysis](#reference-implementation-analysis)
7. [Cross-Platform Development](#cross-platform-development)
8. [API Client Generation](#api-client-generation)
9. [Error Handling & Validation](#error-handling--validation)
10. [Testing Strategy](#testing-strategy)

## Architecture Overview

The Eryph Go Client follows a **two-layer monorepo architecture** with separate Go modules for runtime functionality and API-specific client code.

### Repository Structure & Module Dependencies

```
github.com/eryph-org/go-client/
├── runtime/                    # Core authentication & configuration
│   ├── auth/                   # OAuth2 JWT authentication  
│   ├── config/                 # Configuration discovery & I/O
│   ├── environment/            # Cross-platform abstraction
│   ├── endpoints/              # Service endpoint discovery
│   └── go.mod                  # Module: github.com/eryph-org/go-client/runtime
├── compute/                    # Compute API client
│   ├── generated/              # oapi-codegen generated client
│   ├── client.go               # High-level wrapper
│   ├── operations.go           # Long-running operation tracking
│   └── go.mod                  # Module: github.com/eryph-org/go-client/compute
├── cmd/eryph-cli/              # CLI application
│   └── main.go                 # Command-line interface
├── scripts/                    # Cross-platform build automation
├── examples/                   # Usage examples and documentation
├── e2e/                        # End-to-end testing
├── go.work                     # Go workspace configuration
└── package.json                # pnpm tooling dependencies
```

### Dependency Graph

```mermaid
graph TD
    A[cmd/eryph-cli] --> B[compute]
    B --> C[runtime]
    C --> D[Standard Library Only]
    
    E[examples] --> B
    F[e2e] --> A
    
    G[oapi-codegen] --> B
    H[pnpm] --> G
```

**Key Principles:**
- **Runtime module**: Zero external dependencies (stdlib only)
- **Compute module**: Depends only on runtime + generated client
- **CLI application**: Minimal dependencies, uses high-level wrappers
- **Cross-platform**: All code must work on Windows, Linux, macOS

## Authentication System

### OAuth2 Client Credentials Flow with JWT Bearer Assertion (RFC 7523)

**CRITICAL**: Eryph uses **NO CLIENT SECRETS** - only RSA private key authentication.

#### Complete Authentication Flow

```mermaid
sequenceDiagram
    participant App as Go Application
    participant Config as Config Discovery
    participant JWT as JWT Provider
    participant Identity as Identity Service
    participant API as Compute API
    
    App->>Config: Discover credentials
    Config->>Config: Search hierarchy (current→user→system)
    Config-->>App: ClientCredentials
    
    App->>JWT: Request token
    JWT->>JWT: Create JWT client assertion (RS256)
    JWT->>Identity: POST /connect/token
    Identity-->>JWT: OAuth2 access token
    JWT-->>App: Bearer token (cached)
    
    App->>API: API request with Bearer token
    API-->>App: API response
    
    Note over JWT: Auto-refresh 5 minutes before expiration
```

#### JWT Client Assertion Structure

The JWT client assertion MUST be signed with RS256 and contain:

```go
type JWTClaims struct {
    Issuer    string `json:"iss"` // Client ID
    Subject   string `json:"sub"` // Client ID  
    Audience  string `json:"aud"` // Token endpoint URL
    IssuedAt  int64  `json:"iat"` // Unix timestamp
    ExpiresAt int64  `json:"exp"` // Unix timestamp (iat + 300 seconds)
    JTI       string `json:"jti"` // Unique identifier (UUID)
}
```

#### Current Implementation Status

**✅ IMPLEMENTED**: `runtime/auth/token.go`
```go
type TokenProvider struct {
    clientID      string
    privateKey    *rsa.PrivateKey  // RSA private key for signing
    tokenEndpoint string
    
    // Thread-safe token management
    mu          sync.RWMutex
    cachedToken *oauth2.Token
    
    // HTTP client for token requests
    httpClient *http.Client
}

func (tp *TokenProvider) GetToken() (*oauth2.Token, error) {
    // Automatic token refresh with 5-minute buffer
    // Thread-safe implementation with mutex protection
}
```

**Key Features**:
- ✅ RS256 JWT signing with RSA private keys
- ✅ Automatic token refresh with 5-minute buffer
- ✅ Thread-safe token caching with mutex protection
- ✅ Configurable HTTP client and timeout handling
- ✅ Comprehensive error handling for auth failures

## Configuration Management

### Hierarchical Configuration Discovery

The client MUST search for configuration files in this exact order:

| Priority | Windows | Linux/macOS | Description |
|----------|---------|-------------|-------------|
| 1 (Highest) | `.\eryph\config.json` | `./eryph/config.json` | Current directory |
| 2 (User) | `%APPDATA%\eryph\config.json` | `~/.config/eryph/config.json` | User-specific |
| 3 (System) | `%PROGRAMDATA%\eryph\config.json` | `/etc/eryph/config.json` | System-wide |

### Configuration File Format

```json
{
  "clients": {
    "default": {
      "clientId": "eryph-terraform-provider", 
      "privateKeyPath": "~/.eryph/terraform.pem",
      "identityEndpoint": "https://identity.prod.eryph.com",
      "computeEndpoint": "https://compute.prod.eryph.com"
    },
    "zero": {
      "clientId": "eryph-zero-system",
      "privateKeyPath": "%PROGRAMDATA%\\eryph\\zero\\system-client.pem",
      "identityEndpoint": "https://localhost:7009",
      "computeEndpoint": "https://localhost:8000"
    },
    "local": {
      "clientId": "local-deployment",
      "privateKeyPath": "/etc/eryph/client.pem", 
      "identityEndpoint": "https://identity.local.eryph",
      "computeEndpoint": "https://compute.local.eryph"
    }
  },
  "defaultClient": "default"
}
```

### Configuration Types & Validation

```go
type EryphConfig struct {
    Clients       map[string]*ClientConfig `json:"clients"`
    DefaultClient string                   `json:"defaultClient"`
}

type ClientConfig struct {
    ClientID         string `json:"clientId"`
    PrivateKeyPath   string `json:"privateKeyPath"`
    IdentityEndpoint string `json:"identityEndpoint"`
    ComputeEndpoint  string `json:"computeEndpoint"`
}

// Validation requirements
func (c *ClientConfig) Validate() error {
    // ClientID: Required, non-empty string
    // PrivateKeyPath: Must be valid file path, RSA private key
    // IdentityEndpoint: Must be valid HTTPS URL with /connect/token
    // ComputeEndpoint: Must be valid HTTPS URL
}
```

### Implementation Status

**❌ MISSING**: Complete configuration discovery system
**❌ MISSING**: JSON marshaling/unmarshaling
**❌ MISSING**: Cross-platform path expansion (`~`, `%VAR%`)
**❌ MISSING**: Configuration validation and error handling
**❌ MISSING**: Environment abstraction for file system operations

**Required Implementation**:
```go
// runtime/config/discovery.go
type ClientCredentialsDiscovery struct {
    environment Environment
    logger      Logger
}

func (d *ClientCredentialsDiscovery) DiscoverCredentials(configName string) (*ClientCredentials, error)
func (d *ClientCredentialsDiscovery) GetAvailableConfigurations() []ConfigInfo
func (d *ClientCredentialsDiscovery) TestCredentials(configName string) (*TestResult, error)

// runtime/config/reader.go  
type ConfigReader struct {
    environment Environment
}

func (r *ConfigReader) ReadConfig(path string) (*EryphConfig, error)
func (r *ConfigReader) WriteConfig(path string, config *EryphConfig) error
```

## Build System & Tooling

### Required Build System Files

#### `go.work` - Go Workspace Configuration
```go
go 1.21

use (
    ./runtime
    ./compute  
)
```

#### `package.json` - pnpm Tooling Dependencies
```json
{
  "name": "go-client",
  "private": true,
  "packageManager": "pnpm@10.5.2",
  "engines": {
    "node": ">=18.0.0"
  },
  "scripts": {
    "generate": "swagger generate client -f swagger.json -t compute/generated --name Compute --spec-name compute --client-package compute --model-package models",
    "generate:clean": "rm -rf compute/generated && pnpm generate",
    "build": "node scripts/build-all.js",
    "build:clean": "rm -rf build && pnpm build",
    "test": "go test ./...",
    "test:runtime": "go test ./runtime/...",
    "test:compute": "go test ./compute/...",
    "test:e2e": "go test ./e2e/...",
    "lint": "golangci-lint run ./...",
    "clean": "rm -rf compute/generated build node_modules"
  },
  "dependencies": {},
  "devDependencies": {
    "@types/node": "^20.0.0"
  }
}
```

#### `scripts/build-all.js` - Cross-Platform Build Automation
```javascript
#!/usr/bin/env node

const { execSync } = require('child_process');
const path = require('path');
const fs = require('fs');

// Build targets
const platforms = [
    { GOOS: 'windows', GOARCH: 'amd64', ext: '.exe' },
    { GOOS: 'windows', GOARCH: 'arm64', ext: '.exe' },
    { GOOS: 'linux', GOARCH: 'amd64', ext: '' },
    { GOOS: 'linux', GOARCH: 'arm64', ext: '' },
    { GOOS: 'darwin', GOARCH: 'amd64', ext: '' },
    { GOOS: 'darwin', GOARCH: 'arm64', ext: '' }
];

// Get version info from git
const version = process.env.VERSION || execSync('git describe --tags --always --dirty', { encoding: 'utf8' }).trim();
const commit = execSync('git rev-parse HEAD', { encoding: 'utf8' }).trim();
const date = new Date().toISOString();

// Build flags
const ldflags = `-X main.version=${version} -X main.commit=${commit} -X main.date=${date}`;

// Create build directory
const buildDir = path.join(process.cwd(), 'build');
if (fs.existsSync(buildDir)) {
    fs.rmSync(buildDir, { recursive: true });
}
fs.mkdirSync(buildDir, { recursive: true });

// Build for each platform
for (const platform of platforms) {
    const { GOOS, GOARCH, ext } = platform;
    const outputName = `eryph-cli-${GOOS}-${GOARCH}${ext}`;
    const outputPath = path.join(buildDir, outputName);
    
    console.log(`Building ${outputName}...`);
    
    try {
        execSync(`go build -ldflags="${ldflags}" -o "${outputPath}" ./cmd/eryph-cli`, {
            env: { ...process.env, GOOS, GOARCH },
            stdio: 'inherit'
        });
        console.log(`✅ Built ${outputName}`);
    } catch (error) {
        console.error(`❌ Failed to build ${outputName}:`, error.message);
        process.exit(1);
    }
}

console.log(`\n🎉 Build complete! Binaries in ${buildDir}/`);
```

### Build System Architecture

1. **pnpm**: Manages build tooling and dependency management
2. **oapi-codegen**: Generates modern Go client code from OpenAPI specification
3. **Node.js scripts**: Cross-platform build automation (NO PowerShell)
4. **Go workspace**: Manages multiple modules in monorepo
5. **Git integration**: Version embedding from git tags/commits

## Implementation Roadmap

### Phase 1: Foundation (IMMEDIATE PRIORITY)

**Missing Critical Files**:
1. `go.work` - Go workspace configuration
2. `package.json` - pnpm tooling setup
3. `scripts/build-all.js` - Build automation

**Missing Core Implementation**:
4. `runtime/environment/` - Cross-platform abstraction
5. `runtime/config/discovery.go` - Configuration discovery
6. `runtime/config/reader.go` - File I/O with JSON marshaling

#### 1.1 Environment Abstraction (REQUIRED)

**Purpose**: Cross-platform file system, path, and OS detection

```go
// runtime/environment/environment.go
package environment

import (
    "os"
    "path/filepath"
    "runtime"
)

type Environment interface {
    OS() string                              // "windows", "linux", "darwin"
    UserConfigDir() (string, error)         // Cross-platform user config directory
    SystemConfigDir() (string, error)       // Cross-platform system config directory
    CurrentDir() (string, error)            // Current working directory
    ExpandPath(path string) (string, error) // Expand ~, %VAR%, etc.
    FileExists(path string) bool            // Check if file exists
    ReadFile(path string) ([]byte, error)   // Read file contents
    WriteFile(path string, data []byte) error // Write file contents
}

type defaultEnvironment struct {
    osType string
}

func New() Environment {
    return &defaultEnvironment{
        osType: runtime.GOOS,
    }
}

func (e *defaultEnvironment) UserConfigDir() (string, error) {
    switch e.osType {
    case "windows":
        appdata := os.Getenv("APPDATA")
        if appdata == "" {
            return "", fmt.Errorf("APPDATA environment variable not set")
        }
        return filepath.Join(appdata, "eryph"), nil
    case "linux", "darwin":
        home := os.Getenv("HOME")
        if home == "" {
            return "", fmt.Errorf("HOME environment variable not set")
        }
        return filepath.Join(home, ".config", "eryph"), nil
    default:
        return "", fmt.Errorf("unsupported operating system: %s", e.osType)
    }
}

func (e *defaultEnvironment) SystemConfigDir() (string, error) {
    switch e.osType {
    case "windows":
        programdata := os.Getenv("PROGRAMDATA") 
        if programdata == "" {
            return "", fmt.Errorf("PROGRAMDATA environment variable not set")
        }
        return filepath.Join(programdata, "eryph"), nil
    case "linux", "darwin":
        return "/etc/eryph", nil
    default:
        return "", fmt.Errorf("unsupported operating system: %s", e.osType)
    }
}
```

#### 1.2 Configuration Discovery (REQUIRED)

**Purpose**: Hierarchical credential lookup following Ruby client patterns

```go
// runtime/config/discovery.go
package config

type ClientCredentialsDiscovery struct {
    environment Environment
    logger      Logger
}

type ConfigInfo struct {
    Name         string
    Source       string  // "current", "user", "system"
    Path         string
    DefaultClient string
    ClientCount   int
}

type TestResult struct {
    ConfigName    string
    Available     bool
    ClientID      string  
    ClientName    string
    TokenEndpoint string
    Configuration string
    Error         string
}

func NewCredentialsDiscovery(env Environment, logger Logger) *ClientCredentialsDiscovery {
    return &ClientCredentialsDiscovery{
        environment: env,
        logger:      logger,
    }
}

func (d *ClientCredentialsDiscovery) DiscoverCredentials(configName string) (*ClientCredentials, error) {
    // 1. Search configuration hierarchy
    // 2. Load and parse configuration file
    // 3. Select appropriate client configuration
    // 4. Load and validate private key
    // 5. Return complete ClientCredentials
}

func (d *ClientCredentialsDiscovery) GetAvailableConfigurations() []ConfigInfo {
    // Search all configuration locations
    // Return summary information for each found configuration
}

func (d *ClientCredentialsDiscovery) TestCredentials(configName string) (*TestResult, error) {
    // Attempt to discover and validate credentials
    // Test OAuth2 token acquisition
    // Return detailed test results
}
```

#### 1.3 Configuration File I/O (REQUIRED)

```go
// runtime/config/reader.go
package config

type ConfigReader struct {
    environment Environment
}

func NewConfigReader(env Environment) *ConfigReader {
    return &ConfigReader{environment: env}
}

func (r *ConfigReader) ReadConfig(configPath string) (*EryphConfig, error) {
    // 1. Expand path (handle ~, %VAR%)
    // 2. Read file contents
    // 3. Parse JSON
    // 4. Validate configuration structure
    // 5. Return parsed configuration
}

func (r *ConfigReader) WriteConfig(configPath string, config *EryphConfig) error {
    // 1. Validate configuration
    // 2. Marshal to JSON with proper formatting
    // 3. Ensure directory exists
    // 4. Write file atomically
}
```

### Phase 2: API Client Generation

#### 2.1 OpenAPI Client Generation

**Setup oapi-codegen generation**:
```bash
# Install oapi-codegen tool (Go-based, not npm)
go install github.com/deepmap/oapi-codegen/v2/cmd/oapi-codegen@latest

# Generate client from OpenAPI specification  
pnpm generate

# Result: compute/generated/client.go with modern Go client
```

**Generated Structure**:
```
compute/generated/
└── client.go                   # Complete client with models and interfaces
```

#### 2.2 High-Level Client Wrapper

```go
// compute/client.go
package compute

type Client struct {
    runtime  *runtime.Client      // Runtime client with authentication
    api      *generated.Compute   // Generated API client
    config   *ClientCredentials   // Configuration and credentials
}

func NewClient(configName string) (*Client, error) {
    // 1. Discover credentials using runtime
    // 2. Initialize generated API client
    // 3. Set up authentication and error handling
    // 4. Return configured high-level client
}

// High-level operations
func (c *Client) ListCatlets(ctx context.Context) ([]*Catlet, error)
func (c *Client) GetCatlet(ctx context.Context, id string) (*Catlet, error) 
func (c *Client) CreateCatlet(ctx context.Context, config *CatletConfig) (*Operation, error)
func (c *Client) DeleteCatlet(ctx context.Context, id string) (*Operation, error)
```

#### 2.3 Long-Running Operation Tracking

```go
// compute/operations.go  
package compute

type Operation struct {
    ID       string
    Type     string
    Status   string  // "running", "completed", "failed"
    Progress int     // 0-100
    client   *Client
}

func (op *Operation) Wait(ctx context.Context) error {
    // Poll operation status until completion
    // Handle context cancellation and timeouts
}

func (op *Operation) WaitWithCallback(ctx context.Context, callback func(*Operation)) error {
    // Wait with progress callbacks
}
```

### Phase 3: Testing & Build System

#### 3.1 Comprehensive Testing

**Unit Tests** (`*_test.go` alongside implementation):
```go
// runtime/config/discovery_test.go
func TestCredentialDiscovery_Hierarchy(t *testing.T) {
    // Test configuration file discovery order
    // Use mock Environment for cross-platform testing
}

func TestCredentialDiscovery_ConfigurationValidation(t *testing.T) {
    // Test configuration parsing and validation
    // Test error handling for invalid configurations  
}

// runtime/auth/token_test.go
func TestTokenProvider_JWTAssertion(t *testing.T) {
    // Test JWT client assertion creation
    // Verify RS256 signing and claims structure
}

func TestTokenProvider_AutoRefresh(t *testing.T) {
    // Test automatic token refresh logic
    // Test thread safety with concurrent access
}
```

**Integration Tests**:
```go
// e2e/authentication_test.go
func TestEndToEndAuthentication(t *testing.T) {
    // Test complete OAuth2 flow with real identity service
    // Skip if credentials not available
}

// e2e/compute_client_test.go  
func TestComputeClient_Integration(t *testing.T) {
    // Test actual API operations with real Eryph instance
    // Requires test environment configuration
}
```

#### 3.2 Cross-Platform Build System

**Continuous Integration**:
```yaml
# .github/workflows/build.yml (example)
name: Build and Test
on: [push, pull_request]

jobs:
  test:
    strategy:
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
        go-version: [1.21]
    
    runs-on: ${{ matrix.os }}
    steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v4
      with:
        go-version: ${{ matrix.go-version }}
    - uses: pnpm/action-setup@v2
    
    - name: Install dependencies
      run: pnpm install
      
    - name: Generate API client
      run: pnpm generate
      
    - name: Run tests
      run: go test ./...
      
    - name: Build binaries
      run: pnpm build
```

## Reference Implementation Analysis

### Ruby Client Patterns (`D:\Source\Repos\eryph\ruby-client`)

The Ruby client provides the most complete reference implementation:

#### Configuration Discovery Pattern
```ruby
class ClientCredentialsLookup
  def discover(config_name = nil)
    locations = [
      Environment::ConfigStoreLocation::CURRENT_DIRECTORY,
      Environment::ConfigStoreLocation::USER,
      Environment::ConfigStoreLocation::SYSTEM,
    ]
    
    locations.each do |location|
      config_path = File.join(location.path, 'config.json')
      next unless File.exist?(config_path)
      
      config = load_config(config_path)
      return select_client_credentials(config, config_name)
    end
    
    raise NoCredentialsError, "No valid credentials found"
  end
end
```

#### Cross-Platform Environment Pattern  
```ruby
class Environment
  def self.os
    case RbConfig::CONFIG['host_os']
    when /mswin|mingw|cygwin/ then :windows
    when /darwin/ then :darwin  
    when /linux/ then :linux
    else :unknown
    end
  end
  
  def user_config_directory
    case self.class.os
    when :windows
      File.join(ENV['APPDATA'], 'eryph')
    when :linux, :darwin
      File.join(Dir.home, '.config', 'eryph')
    end
  end
end
```

#### Token Provider Pattern
```ruby
class TokenProvider
  def initialize(credentials)
    @client_id = credentials.client_id
    @private_key = credentials.private_key
    @token_endpoint = credentials.token_endpoint
    @token_mutex = Mutex.new
    @cached_token = nil
  end
  
  def access_token
    @token_mutex.synchronize do
      return @cached_token[:access_token] if token_valid?
      
      @cached_token = request_token
      @cached_token[:access_token]
    end
  end
  
  private
  
  def request_token
    jwt_assertion = create_jwt_client_assertion
    # OAuth2 token request implementation...
  end
end
```

### .NET Client Patterns (`D:\Source\Repos\eryph\dotnet-clientruntime`)

Enterprise-grade patterns for error handling and system integration:

#### Error Handling Pattern
```csharp
public class EryphAuthenticationException : EryphException
{
    public string TokenEndpoint { get; }
    public string ClientId { get; }
    
    public EryphAuthenticationException(
        string message, 
        string tokenEndpoint, 
        string clientId, 
        Exception innerException = null) 
        : base(message, innerException)
    {
        TokenEndpoint = tokenEndpoint;
        ClientId = clientId; 
    }
}

public static class ProblemDetailsExtensions
{
    public static EryphException ToEryphException(this ProblemDetails problemDetails)
    {
        return problemDetails.Status switch
        {
            401 => new EryphAuthenticationException(problemDetails.Title),
            403 => new EryphAuthorizationException(problemDetails.Title),
            404 => new EryphResourceNotFoundException(problemDetails.Title),
            _ => new EryphApiException(problemDetails.Title, problemDetails.Status)
        };
    }
}
```

#### System Client Pattern (Privilege Escalation)
```csharp
public class SystemClientProvider
{
    public async Task<ClientCredentials> GetSystemClientAsync()
    {
        if (!IsRunningAsAdministrator())
        {
            throw new EryphSystemClientException(
                "System client requires administrator privileges"
            );
        }
        
        var systemConfigPath = GetSystemConfigPath();
        return await LoadCredentialsAsync(systemConfigPath);
    }
    
    private static bool IsRunningAsAdministrator()
    {
        var identity = WindowsIdentity.GetCurrent();
        var principal = new WindowsPrincipal(identity);
        return principal.IsInRole(WindowsBuiltInRole.Administrator);
    }
}
```

## Cross-Platform Development

### File System Abstraction

**Critical Requirements**:
- **Never hardcode paths** - Use Environment abstraction
- **Handle path separators** - Use `filepath.Join()` exclusively
- **Expand environment variables** - Support `~`, `%VAR%`, `$VAR`
- **Test on all platforms** - Windows, Linux, macOS

### Path Expansion Implementation

```go
func (e *defaultEnvironment) ExpandPath(path string) (string, error) {
    // Handle tilde expansion
    if strings.HasPrefix(path, "~/") || path == "~" {
        home := os.Getenv("HOME")
        if home == "" {
            user, err := user.Current()
            if err != nil {
                return "", fmt.Errorf("cannot determine home directory: %w", err)
            }
            home = user.HomeDir
        }
        
        if path == "~" {
            return home, nil
        }
        return filepath.Join(home, path[2:]), nil
    }
    
    // Handle Windows environment variables (%VAR%)
    if runtime.GOOS == "windows" {
        re := regexp.MustCompile(`%([^%]+)%`)
        path = re.ReplaceAllStringFunc(path, func(match string) string {
            envVar := match[1 : len(match)-1]
            if value := os.Getenv(envVar); value != "" {
                return value
            }
            return match
        })
    }
    
    // Handle Unix environment variables ($VAR)
    path = os.ExpandEnv(path)
    
    // Convert to absolute path
    if !filepath.IsAbs(path) {
        cwd, err := os.Getwd()
        if err != nil {
            return "", fmt.Errorf("cannot determine current directory: %w", err)
        }
        path = filepath.Join(cwd, path)
    }
    
    return filepath.Clean(path), nil
}
```

### Configuration File Locations

**Windows**:
- Current: `.\eryph\config.json`
- User: `%APPDATA%\eryph\config.json` (typically `C:\Users\{user}\AppData\Roaming\eryph\`)
- System: `%PROGRAMDATA%\eryph\config.json` (typically `C:\ProgramData\eryph\`)

**Linux/macOS**:
- Current: `./eryph/config.json`  
- User: `~/.config/eryph/config.json`
- System: `/etc/eryph/config.json`

## API Client Generation

### oapi-codegen Configuration

The client uses **oapi-codegen** for modern Go client generation:

```bash
# Install oapi-codegen
go install github.com/deepmap/oapi-codegen/v2/cmd/oapi-codegen@latest

# Generate client from OpenAPI specification
oapi-codegen -config oapi-codegen.yaml swagger.json
```

**Configuration file (oapi-codegen.yaml)**:
```yaml
package: compute
output: compute/generated/client.go

generate:
  client: true
  models: true
  embedded-spec: true

output-options:
  skip-fmt: false
  skip-prune: false
```

### Generated Client Integration

```go
// compute/client.go - High-level wrapper around generated client

type Client struct {
    // Generated client
    api *compute.Compute
    
    // Runtime authentication
    runtime *runtime.Client
    
    // Configuration
    config *ClientCredentials
}

func NewClient(configName string) (*Client, error) {
    // 1. Use runtime to discover credentials
    credentials, err := runtime.DiscoverCredentials(configName)
    if err != nil {
        return nil, fmt.Errorf("credential discovery failed: %w", err)
    }
    
    // 2. Create runtime client with authentication
    runtimeClient, err := runtime.NewClient(credentials)
    if err != nil {
        return nil, fmt.Errorf("runtime client creation failed: %w", err)
    }
    
    // 3. Configure generated client transport
    transport := httptransport.New(credentials.ComputeEndpoint, "", nil)
    transport.DefaultAuthentication = runtimeClient.AuthProvider()
    
    // 4. Create generated client
    apiClient := compute.New(transport, strfmt.Default)
    
    return &Client{
        api:     apiClient,
        runtime: runtimeClient,
        config:  credentials,
    }, nil
}
```

### Error Handling Integration

```go
func (c *Client) ListCatlets(ctx context.Context) ([]*Catlet, error) {
    params := catlets.NewCatletsListParamsWithContext(ctx)
    
    result, err := c.api.Catlets.CatletsList(params)
    if err != nil {
        // Convert generated client errors to custom types
        return nil, c.handleAPIError("ListCatlets", err)
    }
    
    // Convert generated models to high-level types
    catlets := make([]*Catlet, len(result.Payload))
    for i, catletModel := range result.Payload {
        catlets[i] = &Catlet{
            ID:     catletModel.ID,
            Name:   catletModel.Name,
            State:  catletModel.State,
            // ... other fields
        }
    }
    
    return catlets, nil
}

func (c *Client) handleAPIError(operation string, err error) error {
    switch e := err.(type) {
    case *catlets.CatletsListUnauthorized:
        return &AuthenticationError{
            Operation: operation,
            Message:   "Authentication failed",
            Endpoint:  c.config.ComputeEndpoint,
        }
    case *catlets.CatletsListForbidden:
        return &AuthorizationError{
            Operation: operation,
            Message:   "Access denied",
        }
    case *catlets.CatletsListNotFound:
        return &ResourceNotFoundError{
            Operation: operation,
            Resource:  "catlets",
        }
    default:
        return &APIError{
            Operation: operation,
            Message:   err.Error(),
        }
    }
}
```

## Error Handling & Validation

### Custom Error Types

```go
// runtime/errors/errors.go
package errors

import "fmt"

// Base error interface
type EryphError interface {
    error
    ErrorCode() string
    Details() map[string]interface{}
}

// Authentication errors
type AuthenticationError struct {
    Message    string
    Endpoint   string
    ClientID   string
    Underlying error
}

func (e *AuthenticationError) Error() string {
    return fmt.Sprintf("authentication failed: %s (endpoint: %s, client: %s)", 
        e.Message, e.Endpoint, e.ClientID)
}

func (e *AuthenticationError) ErrorCode() string { return "AUTH_FAILED" }
func (e *AuthenticationError) Unwrap() error { return e.Underlying }

// Configuration errors  
type ConfigurationError struct {
    ConfigPath string
    Field      string
    Message    string
    Underlying error
}

func (e *ConfigurationError) Error() string {
    return fmt.Sprintf("configuration error in %s: %s (field: %s)", 
        e.ConfigPath, e.Message, e.Field)
}

func (e *ConfigurationError) ErrorCode() string { return "CONFIG_INVALID" }

// API errors with ProblemDetails support
type APIError struct {
    StatusCode     int
    Operation      string
    ProblemDetails *ProblemDetails
    Underlying     error
}

type ProblemDetails struct {
    Type     string `json:"type"`
    Title    string `json:"title"`
    Status   int    `json:"status"`
    Detail   string `json:"detail"`
    Instance string `json:"instance"`
}

func (e *APIError) Error() string {
    if e.ProblemDetails != nil {
        return fmt.Sprintf("API error in %s: %s (status: %d)", 
            e.Operation, e.ProblemDetails.Title, e.StatusCode)
    }
    return fmt.Sprintf("API error in %s: HTTP %d", e.Operation, e.StatusCode)
}

func (e *APIError) ErrorCode() string { return "API_ERROR" }
```

### Configuration Validation

```go
// runtime/config/validation.go
package config

import (
    "crypto/rsa"
    "crypto/x509"
    "encoding/pem"
    "fmt"
    "net/url"
    "os"
    "strings"
)

func (c *ClientConfig) Validate(env Environment) error {
    var errs []string
    
    // Validate ClientID
    if c.ClientID == "" {
        errs = append(errs, "clientId is required")
    }
    
    // Validate PrivateKeyPath
    if c.PrivateKeyPath == "" {
        errs = append(errs, "privateKeyPath is required")
    } else {
        if err := c.validatePrivateKey(env); err != nil {
            errs = append(errs, fmt.Sprintf("privateKeyPath: %v", err))
        }
    }
    
    // Validate IdentityEndpoint
    if err := c.validateEndpoint(c.IdentityEndpoint, "identityEndpoint"); err != nil {
        errs = append(errs, err.Error())
    }
    
    // Validate ComputeEndpoint  
    if err := c.validateEndpoint(c.ComputeEndpoint, "computeEndpoint"); err != nil {
        errs = append(errs, err.Error())
    }
    
    if len(errs) > 0 {
        return fmt.Errorf("configuration validation failed: %s", strings.Join(errs, ", "))
    }
    
    return nil
}

func (c *ClientConfig) validatePrivateKey(env Environment) error {
    keyPath, err := env.ExpandPath(c.PrivateKeyPath)
    if err != nil {
        return fmt.Errorf("path expansion failed: %w", err)
    }
    
    if !env.FileExists(keyPath) {
        return fmt.Errorf("private key file not found: %s", keyPath)
    }
    
    keyData, err := env.ReadFile(keyPath)
    if err != nil {
        return fmt.Errorf("failed to read private key: %w", err)
    }
    
    block, _ := pem.Decode(keyData)
    if block == nil {
        return fmt.Errorf("invalid PEM format")
    }
    
    _, err = x509.ParsePKCS1PrivateKey(block.Bytes)
    if err != nil {
        // Try PKCS8 format
        _, err = x509.ParsePKCS8PrivateKey(block.Bytes)
        if err != nil {
            return fmt.Errorf("invalid RSA private key format: %w", err)
        }
    }
    
    return nil
}

func (c *ClientConfig) validateEndpoint(endpoint, fieldName string) error {
    if endpoint == "" {
        return fmt.Errorf("%s is required", fieldName)
    }
    
    u, err := url.Parse(endpoint)
    if err != nil {
        return fmt.Errorf("%s must be valid URL: %w", fieldName, err)
    }
    
    if u.Scheme != "https" && u.Scheme != "http" {
        return fmt.Errorf("%s must use http or https scheme", fieldName)
    }
    
    if u.Host == "" {
        return fmt.Errorf("%s must include hostname", fieldName)
    }
    
    return nil
}
```

## Testing Strategy

### Unit Testing Framework

```go
// runtime/config/discovery_test.go
package config

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// Mock Environment for testing
type MockEnvironment struct {
    mock.Mock
}

func (m *MockEnvironment) OS() string {
    args := m.Called()
    return args.String(0)
}

func (m *MockEnvironment) UserConfigDir() (string, error) {
    args := m.Called()
    return args.String(0), args.Error(1)
}

// Test credential discovery hierarchy
func TestClientCredentialsDiscovery_Hierarchy(t *testing.T) {
    tests := []struct {
        name           string
        osType         string
        currentExists  bool
        userExists     bool
        systemExists   bool
        expectedSource string
    }{
        {
            name:           "Current directory priority",
            osType:         "linux",
            currentExists:  true,
            userExists:     true,
            systemExists:   true,
            expectedSource: "current",
        },
        {
            name:           "User fallback",
            osType:         "linux", 
            currentExists:  false,
            userExists:     true,
            systemExists:   true,
            expectedSource: "user",
        },
        {
            name:           "System fallback",
            osType:         "windows",
            currentExists:  false,
            userExists:     false,
            systemExists:   true,
            expectedSource: "system",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            env := &MockEnvironment{}
            env.On("OS").Return(tt.osType)
            
            // Configure mock behavior based on test case
            if tt.currentExists {
                env.On("CurrentDir").Return("/test/current", nil)
                env.On("FileExists", "/test/current/eryph/config.json").Return(true)
                env.On("ReadFile", "/test/current/eryph/config.json").Return(validConfigJSON, nil)
            }
            
            discovery := NewCredentialsDiscovery(env, &mockLogger{})
            credentials, err := discovery.DiscoverCredentials("")
            
            assert.NoError(t, err)
            assert.NotNil(t, credentials)
            assert.Equal(t, tt.expectedSource, credentials.Source)
        })
    }
}

// Test OAuth2 JWT token flow
func TestTokenProvider_GetToken(t *testing.T) {
    // Test token acquisition and caching
    // Test automatic refresh logic
    // Test thread safety
}

// Test cross-platform path handling
func TestEnvironment_CrossPlatform(t *testing.T) {
    tests := []struct {
        name     string
        osType   string
        input    string
        expected string
    }{
        {
            name:     "Windows APPDATA expansion",
            osType:   "windows",
            input:    "%APPDATA%\\eryph\\config.json",
            expected: "C:\\Users\\test\\AppData\\Roaming\\eryph\\config.json",
        },
        {
            name:     "Unix home expansion",
            osType:   "linux",
            input:    "~/.config/eryph/config.json",
            expected: "/home/test/.config/eryph/config.json", 
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            env := NewEnvironment()
            result, err := env.ExpandPath(tt.input)
            
            assert.NoError(t, err)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

### Integration Testing

```go
// e2e/authentication_test.go
package e2e

import (
    "context"
    "testing"
    "github.com/eryph-org/go-client/runtime"
)

func TestAuthentication_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }
    
    // Test requires valid configuration
    client, err := runtime.NewClient("")
    if err != nil {
        t.Skipf("No valid credentials available: %v", err)
    }
    
    // Test token acquisition
    ctx := context.Background()
    token, err := client.GetToken(ctx)
    
    assert.NoError(t, err)
    assert.NotEmpty(t, token.AccessToken)
    assert.True(t, token.Valid())
}

func TestComputeClient_EndToEnd(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping e2e test in short mode")
    }
    
    client, err := compute.NewClient("")
    if err != nil {
        t.Skipf("Cannot create compute client: %v", err)
    }
    
    ctx := context.Background()
    
    // Test API operations
    catlets, err := client.ListCatlets(ctx)
    assert.NoError(t, err)
    assert.NotNil(t, catlets)
}
```

### Test Configuration

```go
// testing/config.go - Test utilities
package testing

import (
    "crypto/rand"
    "crypto/rsa"
    "crypto/x509"
    "encoding/pem"
    "fmt"
)

// Generate test RSA key pair
func GenerateTestKeyPair() (*rsa.PrivateKey, string, error) {
    privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
    if err != nil {
        return nil, "", fmt.Errorf("failed to generate RSA key: %w", err)
    }
    
    // Encode private key to PEM
    privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
    privateKeyPEM := pem.EncodeToMemory(&pem.Block{
        Type:  "RSA PRIVATE KEY",
        Bytes: privateKeyBytes,
    })
    
    return privateKey, string(privateKeyPEM), nil
}

// Create test configuration
func CreateTestConfig() *config.EryphConfig {
    return &config.EryphConfig{
        Clients: map[string]*config.ClientConfig{
            "test": {
                ClientID:         "test-client",
                PrivateKeyPath:   "test-key.pem", 
                IdentityEndpoint: "https://identity.test.eryph.com",
                ComputeEndpoint:  "https://compute.test.eryph.com",
            },
        },
        DefaultClient: "test",
    }
}
```

## Summary

This comprehensive setup guide provides all the technical details and implementation patterns needed to build the complete Eryph Go Client. The implementation follows proven patterns from the Ruby and .NET reference clients while adapting to Go conventions and best practices.

**Key Implementation Priorities**:

1. **Phase 1 Foundation**: Environment abstraction, configuration discovery, file I/O
2. **Phase 2 API Generation**: oapi-codegen client generation, high-level wrappers 
3. **Phase 3 Production**: Comprehensive testing, cross-platform builds, CI/CD

**Success Metrics**:
- ✅ Cross-platform authentication with RSA private keys
- ✅ Hierarchical configuration discovery matching Ruby patterns
- ✅ Generated API clients with high-level wrappers
- ✅ Comprehensive test coverage (unit/integration/e2e)
- ✅ Multi-platform binary builds (Windows/Linux/macOS)

The implementation preserves all critical technical decisions and architectural patterns while ensuring complete functionality and maintainability.