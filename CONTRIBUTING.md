# Contributing to Eryph Go Client

Thank you for your interest in contributing to the Eryph Go Client! This document provides guidelines and information for contributors.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Development Workflow](#development-workflow)
- [Testing Guidelines](#testing-guidelines)
- [Coding Standards](#coding-standards)
- [Pull Request Process](#pull-request-process)
- [Release Process](#release-process)

## Code of Conduct

This project follows the [Contributor Covenant Code of Conduct](https://www.contributor-covenant.org/version/2/1/code_of_conduct/). By participating, you are expected to uphold this code. Please report unacceptable behavior to [conduct@eryph.io](mailto:conduct@eryph.io).

## Getting Started

### Prerequisites

- **Go 1.21+**: [Install Go](https://golang.org/doc/install)
- **pnpm**: [Install pnpm](https://pnpm.io/installation) for build tooling
- **Git**: [Install Git](https://git-scm.com/downloads)
- **eryph-zero** (for E2E testing): Windows only, requires admin privileges

### Fork and Clone

1. Fork the repository on GitHub
2. Clone your fork locally:
   ```bash
   git clone https://github.com/YOUR-USERNAME/go-client.git
   cd go-client
   ```
3. Add the upstream remote:
   ```bash
   git remote add upstream https://github.com/eryph-org/go-client.git
   ```

## Development Setup

### Install Dependencies

```bash
# Install pnpm dependencies for build tooling
pnpm install

# Initialize Go workspace
go work sync
```

### Verify Setup

```bash
# Run unit tests
go test ./runtime/... ./compute/...

# Build all platforms
pnpm run build

# Run linting
go vet ./...
```

## Development Workflow

### Branching Strategy

- **`main`**: Production-ready code, protected branch
- **`develop`**: Integration branch for features
- **`feature/*`**: Feature development branches
- **`bugfix/*`**: Bug fix branches
- **`hotfix/*`**: Critical production fixes

### Making Changes

1. **Create a branch** from `develop`:
   ```bash
   git checkout develop
   git pull upstream develop
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes** following the coding standards

3. **Test thoroughly**:
   ```bash
   # Unit tests
   go test ./...
   
   # E2E tests (if applicable)
   go test ./e2e -v
   
   # Build verification
   pnpm run build
   ```

4. **Commit with clear messages**:
   ```bash
   git add .
   git commit -m "feat: add catlet creation timeout handling
   
   - Implement configurable timeout for catlet creation
   - Add retry logic for transient failures
   - Update tests for timeout scenarios
   
   Closes #123"
   ```

## Testing Guidelines

### Test Categories

1. **Unit Tests**: Fast, isolated tests for individual components
2. **Integration Tests**: Test component interactions with mocked dependencies
3. **E2E Tests**: Full system tests with real eryph-zero instance

### Writing Tests

- **Location**: Place tests in `*_test.go` files alongside implementation
- **Naming**: Use descriptive test names: `TestClientCredentialsLookup_FindsSystemClient`
- **Structure**: Follow Arrange-Act-Assert pattern
- **Mocking**: Use `TestEnvironment` for OS-level mocking

### Test Environment

The `runtime/environment/test_environment.go` provides comprehensive mocking:

```go
func TestMyFeature(t *testing.T) {
    // Arrange
    env := environment.NewTestEnvironment()
    env.WithPlatform("windows").
        WithFile("C:\\config\\client.config", configJSON).
        WithFile("C:\\config\\private\\key.pem", keyData)
    
    // Act
    result := MyFunction(env)
    
    // Assert
    assert.Equal(t, expected, result)
}
```

### Running Tests

```bash
# Unit tests only
go test ./runtime/... ./compute/...

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# E2E tests (requires eryph-zero)
go test ./e2e -v

# Specific test
go test -run TestClientCredentialsLookup ./runtime/config
```

## Coding Standards

### Go Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use [gofmt](https://golang.org/cmd/gofmt/) for formatting
- Use [golangci-lint](https://golangci-lint.run/) for linting
- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Code Organization

```go
// Package documentation
package config

import (
    // Standard library first
    "context"
    "fmt"
    
    // Third-party packages
    "github.com/some/package"
    
    // Internal packages
    "github.com/eryph-org/go-client/runtime/environment"
)

// Public interfaces before implementations
type ClientProvider interface {
    NewClient(ctx context.Context) (Client, error)
}

// Public types before private
type Client struct {
    // Public fields first
    Name string
    
    // Private fields after
    client *http.Client
}
```

### Documentation

- **Public APIs**: Must have complete godoc comments
- **Complex Logic**: Explain the "why" with inline comments
- **Examples**: Include usage examples for key functions

```go
// NewClient creates a new Eryph compute client with automatic credential discovery.
// It searches for credentials in the following order:
//   1. Current directory (./.eryph/)
//   2. User home directory (~/.config/eryph/)
//   3. System directory (/etc/eryph/ or %PROGRAMDATA%\eryph\)
//
// Example:
//   client, err := compute.NewClient(ctx, &ClientOptions{
//       Scopes: []string{"compute:read", "compute:write"},
//   })
func NewClient(ctx context.Context, options *ClientOptions) (*Client, error) {
    // Implementation...
}
```

### Error Handling

- Use custom error types for specific domains:
  ```go
  type AuthenticationError struct {
      Endpoint string
      Cause    error
  }
  
  func (e *AuthenticationError) Error() string {
      return fmt.Sprintf("authentication failed for %s: %v", e.Endpoint, e.Cause)
  }
  ```

- Wrap errors with context:
  ```go
  if err != nil {
      return fmt.Errorf("failed to create client: %w", err)
  }
  ```

## Pull Request Process

### Before Submitting

1. **Update documentation** if needed
2. **Add/update tests** for new functionality
3. **Run the full test suite**
4. **Update CHANGELOG.md** if applicable
5. **Rebase on latest develop**

### PR Template

When opening a PR, please include:

- **Description**: What does this PR do?
- **Motivation**: Why is this change needed?
- **Testing**: How was this tested?
- **Breaking Changes**: Any breaking changes?
- **Related Issues**: Link to related issues

### Review Process

1. **Automated Checks**: CI must pass (tests, linting, security scans)
2. **Code Review**: At least one maintainer approval required
3. **Documentation**: Ensure documentation is updated
4. **Testing**: Verify test coverage is maintained

### Merging

- **Squash and merge** for feature branches
- **Merge commit** for release branches
- **Clean commit messages** following conventional commits

## Release Process

### Versioning

We use [Semantic Versioning](https://semver.org/):
- **Major** (v1.0.0): Breaking changes
- **Minor** (v1.1.0): New features, backward compatible
- **Patch** (v1.0.1): Bug fixes, backward compatible

### Release Steps

1. **Update CHANGELOG.md** with release notes
2. **Create release PR** to `main` from `develop`
3. **Tag the release** after merge: `git tag v1.0.0`
4. **Push tag**: `git push origin v1.0.0`
5. **GitHub Actions** will create the release automatically

## Architecture Guidelines

### Module Structure

- **`runtime/`**: Core authentication and configuration (no external API dependencies)
- **`compute/`**: High-level compute API client (depends on runtime)
- **`compute_api/`**: Generated low-level API client (from OpenAPI spec)

### Dependencies

- **Minimize dependencies**: Only add truly necessary dependencies
- **No CGO**: Keep builds simple and portable
- **Cross-platform**: All code must work on Windows, Linux, macOS

### Performance

- **Context propagation**: Always accept and forward context.Context
- **Resource cleanup**: Use defer for cleanup, implement io.Closer where appropriate
- **Memory efficiency**: Avoid unnecessary allocations in hot paths

## Getting Help

- **Documentation**: Check [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) for detailed technical docs
- **Discord**: Join the [Eryph Discord](https://discord.gg/eryph) for community discussion
- **Issues**: Search existing [GitHub issues](https://github.com/eryph-org/go-client/issues)
- **Email**: Technical questions to [dev@eryph.io](mailto:dev@eryph.io)

## Recognition

Contributors are recognized in:
- **CHANGELOG.md**: Each release acknowledges contributors
- **GitHub Contributors**: Automatically tracked by GitHub
- **Community**: Highlighted in community updates

Thank you for contributing to Eryph! 🎉