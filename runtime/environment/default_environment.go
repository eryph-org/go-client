package environment

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// DefaultEnvironment provides the real implementation of Environment interface.
type DefaultEnvironment struct{}

// NewDefaultEnvironment creates a new default environment.
func NewDefaultEnvironment() *DefaultEnvironment {
	return &DefaultEnvironment{}
}

// File operations

func (e *DefaultEnvironment) ReadFile(filename string) ([]byte, error) {
	return os.ReadFile(filename)
}

func (e *DefaultEnvironment) WriteFile(filename string, data []byte, perm os.FileMode) error {
	return os.WriteFile(filename, data, perm)
}

func (e *DefaultEnvironment) FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func (e *DefaultEnvironment) IsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func (e *DefaultEnvironment) Mkdir(path string, perm os.FileMode) error {
	return os.Mkdir(path, perm)
}

func (e *DefaultEnvironment) MkdirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

// Path operations

func (e *DefaultEnvironment) Join(elem ...string) string {
	return filepath.Join(elem...)
}

func (e *DefaultEnvironment) Dir(path string) string {
	return filepath.Dir(path)
}

func (e *DefaultEnvironment) Base(path string) string {
	return filepath.Base(path)
}

func (e *DefaultEnvironment) Abs(path string) (string, error) {
	return filepath.Abs(path)
}

func (e *DefaultEnvironment) ExpandUserDir(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}

	homeDir, err := e.HomeDir()
	if err != nil {
		return "", err
	}

	if path == "~" {
		return homeDir, nil
	}

	if strings.HasPrefix(path, "~/") {
		return filepath.Join(homeDir, path[2:]), nil
	}

	return path, nil
}

// User/system information

func (e *DefaultEnvironment) CurrentUser() (string, error) {
	currentUser, err := user.Current()
	if err != nil {
		return "", err
	}
	return currentUser.Username, nil
}

func (e *DefaultEnvironment) HomeDir() (string, error) {
	currentUser, err := user.Current()
	if err != nil {
		return "", err
	}
	return currentUser.HomeDir, nil
}

func (e *DefaultEnvironment) IsAdmin() (bool, error) {
	switch e.Platform() {
	case "windows":
		return e.isWindowsAdmin()
	case "linux", "darwin":
		return e.isUnixRoot()
	default:
		return false, fmt.Errorf("unsupported platform: %s", e.Platform())
	}
}

func (e *DefaultEnvironment) Platform() string {
	return runtime.GOOS
}

func (e *DefaultEnvironment) Getenv(key string) string {
	return os.Getenv(key)
}

// Process operations

func (e *DefaultEnvironment) ProcessRunning(pid int, name string) (bool, error) {
	switch e.Platform() {
	case "windows":
		return e.isWindowsProcessRunning(pid, name)
	case "linux", "darwin":
		return e.isUnixProcessRunning(pid, name)
	default:
		return false, fmt.Errorf("unsupported platform: %s", e.Platform())
	}
}

// Configuration path resolution

func (e *DefaultEnvironment) GetConfigPath(location ConfigStoreLocation) (string, error) {
	switch location {
	case CurrentDirectory:
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		return filepath.Join(cwd, ".eryph"), nil

	case UserHome:
		if e.Platform() == "windows" {
			// On Windows, use AppData\Roaming for user configuration
			homeDir, err := e.HomeDir()
			if err != nil {
				return "", err
			}
			return filepath.Join(homeDir, "AppData", "Roaming", ".eryph"), nil
		} else {
			// On Unix-like systems, use home directory directly
			homeDir, err := e.HomeDir()
			if err != nil {
				return "", err
			}
			return filepath.Join(homeDir, ".eryph"), nil
		}

	case System:
		return e.getSystemConfigPath()

	default:
		return "", fmt.Errorf("unknown config store location: %d", location)
	}
}

// System client DPAPI decryption

// GetEncryptedSystemClient gets encrypted system client private key for identity provider
// Following Ruby pattern: get_encrypted_system_client
func (e *DefaultEnvironment) GetEncryptedSystemClient(identityProviderName, identityEndpoint string) ([]byte, error) {
	// Build private key path: C:\ProgramData\eryph\{provider}\private\clients\system-client.key
	var privateKeyPath string
	if IsWindows(e) {
		privateKeyPath = filepath.Join("C:", "ProgramData", "eryph", identityProviderName, "private", "clients", "system-client.key")
	} else {
		privateKeyPath = filepath.Join("/etc", "eryph", identityProviderName, "private", "clients", "system-client.key")
	}

	// Check if file exists
	if !e.FileExists(privateKeyPath) {
		return nil, nil // Not found, but not an error
	}

	// Read encrypted binary data
	encryptedData, err := e.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read encrypted key file %s: %w", privateKeyPath, err)
	}

	if IsWindows(e) {
		// On Windows, decrypt DPAPI-protected data using PowerShell
		decryptedData, err := e.decryptDPAPIData(encryptedData, identityEndpoint)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt system client private key using DPAPI: %w", err)
		}
		return decryptedData, nil
	} else {
		// On non-Windows systems, assume it's already in PEM format
		return encryptedData, nil
	}
}

// decryptDPAPIData decrypts DPAPI-protected data using PowerShell (Windows only)
// Following Ruby pattern: decrypt_dpapi_data
func (e *DefaultEnvironment) decryptDPAPIData(encryptedData []byte, entropy string) ([]byte, error) {
	if !IsWindows(e) {
		return nil, fmt.Errorf("DPAPI decryption only available on Windows")
	}

	// Create temporary files
	tempDir := os.TempDir()
	encryptedFile := filepath.Join(tempDir, fmt.Sprintf("encrypted_key_%d.bin", time.Now().UnixNano()))
	outputFile := filepath.Join(tempDir, fmt.Sprintf("decrypted_output_%d.txt", time.Now().UnixNano()))
	scriptFile := filepath.Join(tempDir, fmt.Sprintf("decrypt_dpapi_%d.ps1", time.Now().UnixNano()))

	// Ensure cleanup
	defer func() {
		os.Remove(encryptedFile)
		os.Remove(outputFile)
		os.Remove(scriptFile)
	}()

	// Write encrypted binary data to temp file
	if err := os.WriteFile(encryptedFile, encryptedData, 0600); err != nil {
		return nil, fmt.Errorf("failed to write encrypted data: %w", err)
	}

	// Create PowerShell script for DPAPI decryption (following Ruby pattern exactly)
	scriptContent := e.createDPAPIDecryptScript(encryptedFile, outputFile, entropy)
	if err := os.WriteFile(scriptFile, []byte(scriptContent), 0600); err != nil {
		return nil, fmt.Errorf("failed to write PowerShell script: %w", err)
	}

	// Execute PowerShell script
	cmd := exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-File", scriptFile)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("PowerShell script execution failed: %w", err)
	}

	// Check if output file exists and has content
	if !e.FileExists(outputFile) {
		return nil, fmt.Errorf("DPAPI decryption failed: no output file")
	}

	// Read decrypted result
	result, err := e.ReadFile(outputFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read decrypted result: %w", err)
	}

	resultStr := strings.TrimSpace(string(result))
	if strings.HasPrefix(resultStr, "ERROR:") {
		return nil, fmt.Errorf("DPAPI decryption failed: %s", resultStr)
	}

	return []byte(resultStr), nil
}

// createDPAPIDecryptScript creates PowerShell script for DPAPI decryption
// Following Ruby pattern: create_dpapi_decrypt_script  
func (e *DefaultEnvironment) createDPAPIDecryptScript(encryptedFilePath, outputFilePath, entropy string) string {
	// Escape single quotes in entropy (following Ruby pattern)
	entropyValue := strings.ReplaceAll(entropy, "'", "''")
	
	// Build entropy value line conditionally
	entropyLine := ""
	if entropy != "" {
		entropyLine = fmt.Sprintf("$entropyValues += ,[System.Text.Encoding]::UTF8.GetBytes('%s')", entropyValue)
	}

	return fmt.Sprintf(`try {
    # Load required .NET assemblies
    Add-Type -AssemblyName System.Security -ErrorAction Stop
    
    $encryptedBytes = [System.IO.File]::ReadAllBytes('%s')
    
    # Prepare entropy values to try
    $entropyValues = @()
    
    # First try the provided entropy (identity endpoint URI)
    %s
    
    # Also try some fallback values
    $entropyValues += ,$null
    $entropyValues += ,[System.Text.Encoding]::UTF8.GetBytes("eryph")
    $entropyValues += ,[System.Text.Encoding]::UTF8.GetBytes("zero")
    
    $scopes = @([System.Security.Cryptography.DataProtectionScope]::CurrentUser, [System.Security.Cryptography.DataProtectionScope]::LocalMachine)
    
    foreach ($entropy in $entropyValues) {
        foreach ($scope in $scopes) {
            try {
                $decryptedBytes = [System.Security.Cryptography.ProtectedData]::Unprotect($encryptedBytes, $entropy, $scope)
                $decryptedString = [System.Text.Encoding]::UTF8.GetString($decryptedBytes)
                [System.IO.File]::WriteAllText('%s', $decryptedString)
                exit 0
            } catch {
                # Continue to next combination
            }
        }
    }
    
    # If all combinations failed
    [System.IO.File]::WriteAllText('%s', 'ERROR: Unable to decrypt data with any entropy/scope combination')
    exit 1
} catch {
    [System.IO.File]::WriteAllText('%s', "ERROR: $($_.Exception.Message)")
    exit 1
}`, 
		strings.ReplaceAll(encryptedFilePath, "/", "\\"),
		entropyLine,
		strings.ReplaceAll(outputFilePath, "/", "\\"),
		strings.ReplaceAll(outputFilePath, "/", "\\"),
		strings.ReplaceAll(outputFilePath, "/", "\\"))
}

// Platform-specific implementations

func (e *DefaultEnvironment) isWindowsAdmin() (bool, error) {
	cmd := exec.Command("powershell", "-Command", "([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole] 'Administrator')")
	output, err := cmd.Output()
	if err != nil {
		return false, err
	}

	result := strings.TrimSpace(string(output))
	return strings.EqualFold(result, "True"), nil
}

func (e *DefaultEnvironment) isUnixRoot() (bool, error) {
	return os.Geteuid() == 0, nil
}

func (e *DefaultEnvironment) isWindowsProcessRunning(pid int, name string) (bool, error) {
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf("Get-Process -Id %d -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -eq '%s' } | Select-Object -First 1", pid, name))
	output, err := cmd.Output()
	if err != nil {
		return false, nil // Process not found or error
	}

	// If output is not empty, process was found with matching name
	return strings.TrimSpace(string(output)) != "", nil
}

func (e *DefaultEnvironment) isUnixProcessRunning(pid int, name string) (bool, error) {
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=")
	output, err := cmd.Output()
	if err != nil {
		return false, nil // Process not found
	}

	processName := strings.TrimSpace(string(output))
	return processName == name, nil
}

func (e *DefaultEnvironment) getSystemConfigPath() (string, error) {
	switch e.Platform() {
	case "windows":
		programData := os.Getenv("ProgramData")
		if programData == "" {
			programData = "C:\\ProgramData"
		}
		return filepath.Join(programData, "eryph"), nil

	case "linux", "darwin":
		return "/etc/eryph", nil

	default:
		return "", fmt.Errorf("unsupported platform: %s", e.Platform())
	}
}
