// Package environment provides platform abstraction for eryph clients.
package environment

import (
	"os"
)

// Environment provides an abstraction over OS operations.
// This interface allows for easy testing and cross-platform compatibility.
type Environment interface {
	// File operations
	ReadFile(filename string) ([]byte, error)
	WriteFile(filename string, data []byte, perm os.FileMode) error
	FileExists(filename string) bool
	IsDir(path string) bool
	Mkdir(path string, perm os.FileMode) error
	MkdirAll(path string, perm os.FileMode) error

	// Path operations
	Join(elem ...string) string
	Dir(path string) string
	Base(path string) string
	Abs(path string) (string, error)
	ExpandUserDir(path string) (string, error)

	// User/system information
	CurrentUser() (string, error)
	HomeDir() (string, error)
	IsAdmin() (bool, error)
	Platform() string // "windows", "linux", "darwin"
	
	// Environment variables
	Getenv(key string) string

	// Process operations
	ProcessRunning(pid int, name string) (bool, error)

	// Configuration path resolution
	GetConfigPath(location ConfigStoreLocation) (string, error)

	// System client DPAPI decryption (Windows only)
	GetEncryptedSystemClient(identityProviderName, identityEndpoint string) ([]byte, error)
}

// ConfigStoreLocation represents where configuration stores are located.
type ConfigStoreLocation int

const (
	// CurrentDirectory represents the current working directory (.eryph)
	CurrentDirectory ConfigStoreLocation = iota
	// UserHome represents the user's home directory (~/.eryph)
	UserHome
	// System represents the system-wide configuration directory
	System
)

// SystemClientInfo contains information about a system client for zero/local configs.
type SystemClientInfo struct {
	ID            string
	PrivateKey    []byte
	TokenEndpoint string
	Endpoints     map[string]string
}

// RuntimeInfo contains information about a running eryph identity provider.
type RuntimeInfo struct {
	ProcessName string            `json:"processName"`
	ProcessID   int               `json:"processId"`
	Endpoints   map[string]string `json:"endpoints"`
}

// IsWindows returns true if the current platform is Windows.
func IsWindows(env Environment) bool {
	return env.Platform() == "windows"
}

// IsLinux returns true if the current platform is Linux.
func IsLinux(env Environment) bool {
	return env.Platform() == "linux"
}

// IsDarwin returns true if the current platform is macOS.
func IsDarwin(env Environment) bool {
	return env.Platform() == "darwin"
}

// IsUnix returns true if the current platform is Unix-like (Linux or macOS).
func IsUnix(env Environment) bool {
	platform := env.Platform()
	return platform == "linux" || platform == "darwin"
}