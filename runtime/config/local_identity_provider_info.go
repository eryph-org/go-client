package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"

	"github.com/eryph-org/go-client/runtime/environment"
)

// LocalIdentityProviderInfo provides runtime endpoint discovery
type LocalIdentityProviderInfo struct {
	environment          environment.Environment
	identityProviderName string
	logger               Logger
}

// NewLocalIdentityProviderInfo creates a new LocalIdentityProviderInfo instance
func NewLocalIdentityProviderInfo(env environment.Environment, identityProviderName string, logger Logger) *LocalIdentityProviderInfo {
	if identityProviderName == "" {
		identityProviderName = "identity"
	}
	
	return &LocalIdentityProviderInfo{
		environment:          env,
		identityProviderName: identityProviderName,
		logger:               logger,
	}
}

// IsRunning checks if the identity provider process is running
func (l *LocalIdentityProviderInfo) IsRunning() bool {
	l.logger.Debug("Checking if identity provider is running", "provider", l.identityProviderName)
	metadata := l.getMetadata()
	
	processNameValue, hasProcessName := metadata["processName"]
	processIdValue, hasProcessId := metadata["processId"]
	
	if !hasProcessName || !hasProcessId {
		l.logger.Debug("Missing process info", "hasProcessName", hasProcessName, "hasProcessId", hasProcessId)
		return false
	}
	
	processName, ok := processNameValue.(string)
	if !ok || processName == "" {
		l.logger.Debug("Invalid process name", "value", processNameValue)
		return false
	}
	
	var processId int
	switch pid := processIdValue.(type) {
	case float64:
		processId = int(pid)
	case int:
		processId = pid
	case string:
		var err error
		processId, err = strconv.Atoi(pid)
		if err != nil {
			l.logger.Debug("Failed to parse process ID", "pid", pid, "error", err)
			return false
		}
	default:
		l.logger.Debug("Unsupported process ID type", "type", fmt.Sprintf("%T", pid))
		return false
	}
	
	l.logger.Debug("Checking process", "name", processName, "pid", processId)
	isRunning, err := l.environment.ProcessRunning(processId, processName)
	l.logger.Debug("Process check result", "running", isRunning, "error", err)
	return isRunning
}

// Endpoints returns the endpoints provided by the running identity provider
func (l *LocalIdentityProviderInfo) Endpoints() map[string]*url.URL {
	result := make(map[string]*url.URL)
	
	if !l.IsRunning() {
		return result
	}
	
	metadata := l.getMetadata()
	
	endpointsValue, hasEndpoints := metadata["endpoints"]
	if !hasEndpoints {
		return result
	}
	
	endpointsMap, ok := endpointsValue.(map[string]interface{})
	if !ok {
		return result
	}
	
	for key, value := range endpointsMap {
		if urlStr, ok := value.(string); ok {
			if parsedURL, err := url.Parse(urlStr); err == nil {
				result[key] = parsedURL
			}
		}
	}
	
	return result
}

// GetSystemClientPrivateKey returns the DPAPI-encrypted system client private key
func (l *LocalIdentityProviderInfo) GetSystemClientPrivateKey() ([]byte, error) {
	endpoints := l.Endpoints()
	
	identityEndpoint, hasIdentity := endpoints[EndpointIdentity]
	if !hasIdentity {
		return nil, fmt.Errorf("could not find eryph-zero identity endpoint")
	}
	
	return l.environment.GetEncryptedSystemClient(l.identityProviderName, identityEndpoint.String())
}

// getMetadata reads the .lock file metadata
func (l *LocalIdentityProviderInfo) getMetadata() map[string]interface{} {
	var applicationDataPath string
	
	if environment.IsWindows(l.environment) {
		applicationDataPath = l.environment.Getenv("PROGRAMDATA")
		if applicationDataPath == "" {
			applicationDataPath = "C:\\ProgramData"
		}
	} else {
		applicationDataPath = "/var/lib"
	}
	
	applicationDataPath = filepath.Join(applicationDataPath, "eryph")
	lockFilePath := filepath.Join(applicationDataPath, l.identityProviderName, ".lock")
	
	l.logger.Debug("Looking for lock file", "path", lockFilePath)
	
	if !l.environment.FileExists(lockFilePath) {
		l.logger.Debug("Lock file does not exist")
		return make(map[string]interface{})
	}
	
	l.logger.Debug("Lock file found, reading metadata")
	data, err := l.environment.ReadFile(lockFilePath)
	if err != nil {
		l.logger.Debug("Failed to read lock file", "error", err)
		return make(map[string]interface{})
	}
	
	l.logger.Debug("Lock file content", "content", string(data))
	
	// Remove UTF-8 BOM if present
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	
	var metadata map[string]interface{}
	if err := json.Unmarshal(data, &metadata); err != nil {
		l.logger.Debug("Failed to parse JSON", "error", err)
		return make(map[string]interface{})
	}
	
	l.logger.Debug("Parsed metadata", "metadata", metadata)
	return metadata
}

// EryphZeroInfo represents Windows-only eryph-zero runtime discovery
type EryphZeroInfo struct {
	*LocalIdentityProviderInfo
}

// NewEryphZeroInfo creates a new EryphZeroInfo instance
func NewEryphZeroInfo(env environment.Environment, logger Logger) *EryphZeroInfo {
	return &EryphZeroInfo{
		LocalIdentityProviderInfo: NewLocalIdentityProviderInfo(env, "zero", logger),
	}
}

// IsRunning checks if eryph-zero is running (Windows only)
func (z *EryphZeroInfo) IsRunning() bool {
	return environment.IsWindows(z.environment) && z.LocalIdentityProviderInfo.IsRunning()
}