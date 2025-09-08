# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release of Eryph Go Client
- OAuth2 JWT authentication with automatic token refresh
- Cross-platform credential discovery (Windows, Linux, macOS)
- Hierarchical configuration system (current directory → user home → system)
- Generated API client from OpenAPI specifications using oapi-codegen
- Long-running operation tracking and monitoring
- Comprehensive error handling with custom error types
- Complete test suite (unit, integration, E2E)
- CLI application for testing and examples
- Cross-platform build system with pnpm and Node.js
- E2E tests with real eryph-zero integration

### Changed
- N/A (initial release)

### Deprecated
- N/A (initial release)

### Removed
- N/A (initial release)

### Fixed
- E2E test cleanup context timeout issue (fixed expired context usage)

### Security
- RSA private key authentication (no client secrets stored)
- Secure token management with automatic expiration handling

## Release Notes

### v0.1.0-beta (Unreleased)

This is the initial beta release of the Eryph Go Client, providing a comprehensive Go client library for the Eryph infrastructure platform.

**Key Features:**

🔐 **Secure Authentication**
- OAuth2 JWT Bearer Assertion (RFC 7523) with RSA private keys
- No client secrets - enhanced security model
- Automatic token refresh with 5-minute expiration buffer
- Cross-platform credential discovery

🌍 **Cross-Platform Support**
- Native support for Windows, Linux, and macOS
- Platform-aware path resolution and file system operations
- Environment abstraction for consistent behavior across platforms

📁 **Intelligent Configuration**
- Hierarchical credential discovery (current directory → user → system)
- JSON-based configuration with separate private key storage
- Support for multiple client configurations
- System client support for local development (eryph-zero)

⚡ **Modern API Client**
- Generated from OpenAPI specifications using oapi-codegen
- High-level wrapper with enhanced error handling
- Long-running operation tracking with automatic polling
- Comprehensive resource management (catlets, networks, projects, genes)

🧪 **Comprehensive Testing**
- Unit tests with cross-platform environment mocking
- Integration tests for credential discovery flows
- End-to-end tests with real eryph-zero instances
- 90%+ test coverage across all modules

🛠 **Developer Experience**
- Go workspaces for monorepo structure
- Cross-platform build system with multi-target support
- CLI application for testing and development
- Comprehensive documentation and examples

**Breaking Changes:**
- N/A (initial release)

**Known Issues:**
- E2E tests require Windows with eryph-zero running and admin privileges
- Some OpenAPI client features may require additional implementation

**Migration Guide:**
- N/A (initial release)

**Contributors:**
- Special thanks to the Eryph community and all beta testers
- Built on patterns from mature Ruby and .NET reference implementations

---

## Release Template

Use this template for future releases:

```markdown
## [X.Y.Z] - YYYY-MM-DD

### Added
- New features and capabilities

### Changed
- Changes to existing functionality

### Deprecated
- Features marked for removal in future versions

### Removed
- Features removed in this version

### Fixed
- Bug fixes and corrections

### Security
- Security improvements and vulnerability fixes
```

## Contribution Guidelines

When adding entries to this changelog:

1. **Add entries to [Unreleased]** section as you work
2. **Use present tense** ("Add feature" not "Added feature")
3. **Be specific** - include function names, modules affected
4. **Group by category** - Added, Changed, Fixed, etc.
5. **Reference issues/PRs** where applicable
6. **Update on release** - move [Unreleased] items to versioned section

## Links

- [Repository](https://github.com/eryph-org/go-client)
- [Issues](https://github.com/eryph-org/go-client/issues)
- [Releases](https://github.com/eryph-org/go-client/releases)
- [Contributing Guide](CONTRIBUTING.md)