package config

import (
	"encoding/json"
	"net/url"

	"github.com/eryph-org/go-client/runtime/environment"
)

// ConfigStore represents a single configuration store location
type ConfigStore struct {
	configName  string
	environment environment.Environment
	location    ConfigStoreLocation
	storePath   string
}

// NewConfigStore creates a new ConfigStore instance
func NewConfigStore(configName string, basePath string, env environment.Environment, location ConfigStoreLocation) *ConfigStore {
	storePath := env.Join(basePath, ".eryph")
	return &ConfigStore{
		configName:  configName,
		environment: env,
		location:    location,
		storePath:   storePath,
	}
}

// NewConfigStoreWithExistingPath creates a ConfigStore with an already complete store path
func NewConfigStoreWithExistingPath(configName string, storePath string, env environment.Environment, location ConfigStoreLocation) *ConfigStore {
	return &ConfigStore{
		configName:  configName,
		environment: env,
		location:    location,
		storePath:   storePath,
	}
}

// GetStore creates a ConfigStore for the specified location
func GetStore(location ConfigStoreLocation, env environment.Environment, configName string) *ConfigStore {
	var basePath string
	
	switch location {
	case CurrentDirectory:
		configPath, _ := env.GetConfigPath(environment.CurrentDirectory)
		basePath = env.Dir(configPath)  // Get parent dir since GetConfigPath returns path WITH .eryph
	case UserHome:
		configPath, _ := env.GetConfigPath(environment.UserHome)  
		basePath = env.Dir(configPath)  // Get parent dir since GetConfigPath returns path WITH .eryph
	case System:
		// For system, GetConfigPath already returns the final .eryph directory path
		configPath, _ := env.GetConfigPath(environment.System)
		return NewConfigStoreWithExistingPath(configName, configPath, env, location)
	default:
		return nil
	}
	
	return NewConfigStore(configName, basePath, env, location)
}

// Location returns the store location type
func (cs *ConfigStore) Location() ConfigStoreLocation {
	return cs.location
}

// StorePath returns the full path to the store directory
func (cs *ConfigStore) StorePath() string {
	return cs.storePath
}

// Exists checks if the configuration store exists
func (cs *ConfigStore) Exists() bool {
	configPath := cs.getConfigFilePath()
	return cs.environment.IsDir(cs.storePath) && cs.environment.FileExists(configPath)
}

// Endpoints returns all endpoints configured in this store
func (cs *ConfigStore) Endpoints() map[string]*url.URL {
	settings := cs.getSettings()
	if settings.Endpoints == nil {
		return make(map[string]*url.URL)
	}
	return settings.Endpoints
}

// GetClients returns all clients configured in this store
func (cs *ConfigStore) GetClients() []*ClientData {
	settings := cs.getSettings()
	if settings.Clients == nil {
		return make([]*ClientData, 0)
	}
	return settings.Clients
}

// GetClientCredentials returns credentials for the specified clients
func (cs *ConfigStore) GetClientCredentials(clients []*ClientData, identityProvider *url.URL) ([]*ClientCredentials, error) {
	var credentials []*ClientCredentials
	
	for _, client := range clients {
		keyFileName := cs.environment.Join(cs.storePath, "private", client.ID+".key")
		
		if !cs.environment.FileExists(keyFileName) {
			continue
		}
		
		keyData, err := cs.environment.ReadFile(keyFileName)
		if err != nil {
			continue
		}
		
		cred := NewClientCredentials(client.ID, keyData, identityProvider, cs.configName)
		credentials = append(credentials, cred)
	}
	
	return credentials, nil
}

// GetDefaultClientId returns the default client ID from this store
func (cs *ConfigStore) GetDefaultClientId() string {
	settings := cs.getSettings()
	return settings.DefaultClientID
}

// getSettings loads the configuration from file
func (cs *ConfigStore) getSettings() *ClientConfig {
	configPath := cs.getConfigFilePath()
	
	if !cs.environment.FileExists(configPath) {
		return &ClientConfig{
			Endpoints: make(map[string]*url.URL),
			Clients:   make([]*ClientData, 0),
		}
	}
	
	data, err := cs.environment.ReadFile(configPath)
	if err != nil {
		return &ClientConfig{
			Endpoints: make(map[string]*url.URL),
			Clients:   make([]*ClientData, 0),
		}
	}
	
	// Parse JSON with custom handling for URL fields
	var rawConfig struct {
		DefaultClientID string                 `json:"defaultClientId,omitempty"`
		Clients         []*ClientData          `json:"clients,omitempty"`
		Endpoints       map[string]string      `json:"endpoints,omitempty"`
	}
	
	if err := json.Unmarshal(data, &rawConfig); err != nil {
		return &ClientConfig{
			Endpoints: make(map[string]*url.URL),
			Clients:   make([]*ClientData, 0),
		}
	}
	
	// Convert string endpoints to URLs
	endpoints := make(map[string]*url.URL)
	if rawConfig.Endpoints != nil {
		for key, value := range rawConfig.Endpoints {
			if parsedURL, err := url.Parse(value); err == nil {
				endpoints[key] = parsedURL
			}
		}
	}
	
	return &ClientConfig{
		DefaultClientID: rawConfig.DefaultClientID,
		Clients:         rawConfig.Clients,
		Endpoints:       endpoints,
	}
}

// getConfigFilePath returns the full path to the configuration file
func (cs *ConfigStore) getConfigFilePath() string {
	return cs.environment.Join(cs.storePath, cs.configName+".config")
}