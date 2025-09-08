package environment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TestEnvironment provides a mock implementation of Environment for testing.
type TestEnvironment struct {
	// File system mock
	files           map[string][]byte      // path -> content
	filePermissions map[string]os.FileMode // path -> permissions
	directories     map[string]bool        // path -> is directory

	// Process mock
	runningProcesses map[int]string // PID -> process name

	// System state mock
	isAdmin     bool
	currentUser string
	homeDir     string
	currentDir  string
	platform    string // "windows", "linux", "darwin"

	// Environment variables mock
	envVars map[string]string // key -> value

	// Runtime discovery mock
	runtimeFiles map[string]*RuntimeInfo // path -> runtime info

	// System client mock
	systemClients map[string]*SystemClientInfo // identity_provider -> client info
}

// NewTestEnvironment creates a new test environment with sensible defaults.
func NewTestEnvironment() *TestEnvironment {
	return &TestEnvironment{
		files:            make(map[string][]byte),
		filePermissions:  make(map[string]os.FileMode),
		directories:      make(map[string]bool),
		runningProcesses: make(map[int]string),
		envVars:          make(map[string]string),
		runtimeFiles:     make(map[string]*RuntimeInfo),
		systemClients:    make(map[string]*SystemClientInfo),

		// Defaults
		platform:    "linux",
		currentUser: "testuser",
		homeDir:     "/home/testuser",
		currentDir:  "/home/testuser/project",
		isAdmin:     false,
	}
}

// Builder pattern for easy test setup

func (e *TestEnvironment) WithPlatform(platform string) *TestEnvironment {
	e.platform = platform
	return e
}

func (e *TestEnvironment) WithHomeDir(dir string) *TestEnvironment {
	e.homeDir = dir
	return e
}

func (e *TestEnvironment) WithCurrentDir(dir string) *TestEnvironment {
	e.currentDir = dir
	return e
}

func (e *TestEnvironment) WithCurrentUser(user string) *TestEnvironment {
	e.currentUser = user
	return e
}

func (e *TestEnvironment) AsAdmin() *TestEnvironment {
	e.isAdmin = true
	return e
}

func (e *TestEnvironment) WithFile(path string, content []byte) *TestEnvironment {
	e.files[path] = content
	return e
}

func (e *TestEnvironment) WithFileString(path, content string) *TestEnvironment {
	e.files[path] = []byte(content)
	return e
}

func (e *TestEnvironment) WithDirectory(path string) *TestEnvironment {
	e.directories[path] = true
	return e
}

func (e *TestEnvironment) WithRunningProcess(pid int, name string) *TestEnvironment {
	e.runningProcesses[pid] = name
	return e
}

func (e *TestEnvironment) WithRuntimeInfo(path string, info *RuntimeInfo) *TestEnvironment {
	e.runtimeFiles[path] = info
	return e
}

func (e *TestEnvironment) WithSystemClient(identityProvider string, client *SystemClientInfo) *TestEnvironment {
	e.systemClients[identityProvider] = client
	return e
}

func (e *TestEnvironment) WithEnvVar(key, value string) *TestEnvironment {
	e.envVars[key] = value
	return e
}

// Environment interface implementation

func (e *TestEnvironment) ReadFile(filename string) ([]byte, error) {
	content, exists := e.files[filename]
	if !exists {
		return nil, fmt.Errorf("file not found: %s", filename)
	}
	return content, nil
}

func (e *TestEnvironment) WriteFile(filename string, data []byte, perm os.FileMode) error {
	e.files[filename] = data
	e.filePermissions[filename] = perm
	return nil
}

func (e *TestEnvironment) FileExists(filename string) bool {
	_, exists := e.files[filename]
	return exists
}

func (e *TestEnvironment) IsDir(path string) bool {
	return e.directories[path]
}

func (e *TestEnvironment) Mkdir(path string, perm os.FileMode) error {
	e.directories[path] = true
	return nil
}

func (e *TestEnvironment) MkdirAll(path string, perm os.FileMode) error {
	e.directories[path] = true
	return nil
}

func (e *TestEnvironment) Join(elem ...string) string {
	if e.platform == "windows" {
		return strings.Join(elem, "\\")
	}
	return strings.Join(elem, "/")
}

func (e *TestEnvironment) Dir(path string) string {
	dir := filepath.Dir(path)
	// Convert to environment-consistent path separators
	if e.platform == "windows" {
		return strings.ReplaceAll(dir, "/", "\\")
	}
	return strings.ReplaceAll(dir, "\\", "/")
}

func (e *TestEnvironment) Base(path string) string {
	return filepath.Base(path)
}

func (e *TestEnvironment) Abs(path string) (string, error) {
	if strings.HasPrefix(path, "/") || (e.platform == "windows" && len(path) > 1 && path[1] == ':') {
		return path, nil // Already absolute
	}
	return e.Join(e.currentDir, path), nil
}

func (e *TestEnvironment) ExpandUserDir(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}

	if path == "~" {
		return e.homeDir, nil
	}

	if strings.HasPrefix(path, "~/") {
		return e.Join(e.homeDir, path[2:]), nil
	}

	return path, nil
}

func (e *TestEnvironment) CurrentUser() (string, error) {
	return e.currentUser, nil
}

func (e *TestEnvironment) HomeDir() (string, error) {
	return e.homeDir, nil
}

func (e *TestEnvironment) IsAdmin() (bool, error) {
	return e.isAdmin, nil
}

func (e *TestEnvironment) Platform() string {
	return e.platform
}

func (e *TestEnvironment) Getenv(key string) string {
	return e.envVars[key]
}

func (e *TestEnvironment) ProcessRunning(pid int, name string) (bool, error) {
	processName, exists := e.runningProcesses[pid]
	if !exists {
		return false, nil
	}
	return processName == name, nil
}

func (e *TestEnvironment) GetConfigPath(location ConfigStoreLocation) (string, error) {
	switch location {
	case CurrentDirectory:
		return e.Join(e.currentDir, ".eryph"), nil

	case UserHome:
		return e.Join(e.homeDir, ".eryph"), nil

	case System:
		switch e.platform {
		case "windows":
			return e.Join("C:", "ProgramData", "eryph"), nil
		case "linux", "darwin":
			return "/etc/eryph", nil
		default:
			return "", fmt.Errorf("unsupported platform: %s", e.platform)
		}

	default:
		return "", fmt.Errorf("unknown config store location: %d", location)
	}
}

// GetEncryptedSystemClient returns test encrypted system client data
func (e *TestEnvironment) GetEncryptedSystemClient(identityProviderName, identityEndpoint string) ([]byte, error) {
	// For testing, return test PEM data
	return []byte("-----BEGIN RSA PRIVATE KEY-----\ntest-key-data\n-----END RSA PRIVATE KEY-----"), nil
}

// Test helper methods

func (e *TestEnvironment) GetFile(path string) ([]byte, bool) {
	content, exists := e.files[path]
	return content, exists
}

func (e *TestEnvironment) GetFileString(path string) (string, bool) {
	content, exists := e.files[path]
	if !exists {
		return "", false
	}
	return string(content), true
}

func (e *TestEnvironment) ListFiles() []string {
	var files []string
	for path := range e.files {
		files = append(files, path)
	}
	return files
}

func (e *TestEnvironment) ListDirectories() []string {
	var dirs []string
	for path := range e.directories {
		dirs = append(dirs, path)
	}
	return dirs
}

// SetPlatform sets the platform for testing
func (e *TestEnvironment) SetPlatform(platform string) {
	e.platform = platform
	// Update default paths based on platform
	if platform == "windows" {
		e.homeDir = "C:\\Users\\testuser"
		e.currentDir = "C:\\Users\\testuser\\project"
	} else {
		e.homeDir = "/home/testuser"
		e.currentDir = "/home/testuser/project"
	}
}

// SetSystemClientInfo sets system client info for a specific identity provider
func (e *TestEnvironment) SetSystemClientInfo(identityProvider, identityEndpoint string, client *SystemClientInfo) {
	e.systemClients[identityProvider] = client
}
