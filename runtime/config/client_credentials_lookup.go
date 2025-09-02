package config

import (
	"fmt"
	"net/url"

	"github.com/eryph-org/go-client/runtime/environment"
)

// ClientCredentialsLookup provides credential discovery following .NET implementation
type ClientCredentialsLookup struct {
	environment environment.Environment
	logger      Logger
}

// NewClientCredentialsLookup creates a new ClientCredentialsLookup instance
func NewClientCredentialsLookup(env environment.Environment, logger Logger) *ClientCredentialsLookup {
	return &ClientCredentialsLookup{
		environment: env,
		logger:      logger,
	}
}

// FindCredentials performs automatic credential discovery across multiple configurations
func (c *ClientCredentialsLookup) FindCredentials() *ClientCredentials {
	if environment.IsWindows(c.environment) {
		return c.FindCredentialsWithConfigs(ConfigurationDefault, ConfigurationZero, ConfigurationLocal)
	}
	return c.FindCredentialsWithConfigs(ConfigurationDefault, ConfigurationLocal)
}

// FindCredentialsWithConfigs tries to find credentials in the specified configurations in order
func (c *ClientCredentialsLookup) FindCredentialsWithConfigs(configNames ...string) *ClientCredentials {
	for _, configName := range configNames {
		// Try default credentials first (ignore errors like .NET catches exceptions)
		if result := c.GetDefaultCredentials(configName); result != nil {
			return result
		}

		// Try system client credentials (ignore errors like .NET catches exceptions)
		if result, err := c.GetSystemClientCredentials(configName); err == nil && result != nil {
			return result
		}
	}
	return nil
}

// GetDefaultCredentials gets default credentials from specified configuration
func (c *ClientCredentialsLookup) GetDefaultCredentials(configName string) *ClientCredentials {
	if configName == "" {
		configName = ConfigurationDefault
	}

	storesReader := NewConfigStoresReader(c.environment, c.logger, configName)
	defaultClient := storesReader.GetDefaultClient()
	if defaultClient == nil {
		return nil
	}

	credentials, err := storesReader.GetClientCredentials(defaultClient.ID)
	if err != nil {
		return nil
	}
	return credentials
}

// GetCredentialsByClientName gets credentials for specified client name
func (c *ClientCredentialsLookup) GetCredentialsByClientName(clientName string, configName string) *ClientCredentials {
	if clientName == "" {
		return nil
	}
	if configName == "" {
		configName = ConfigurationDefault
	}

	storesReader := NewConfigStoresReader(c.environment, c.logger, configName)
	clientData := storesReader.GetClientByName(clientName)
	if clientData == nil {
		return nil
	}

	credentials, err := storesReader.GetClientCredentials(clientData.ID)
	if err != nil {
		return nil
	}
	return credentials
}

// GetCredentialsByClientId gets credentials for specified client ID
func (c *ClientCredentialsLookup) GetCredentialsByClientId(clientId string, configName string) *ClientCredentials {
	if clientId == "" {
		return nil
	}
	if configName == "" {
		configName = ConfigurationDefault
	}

	storesReader := NewConfigStoresReader(c.environment, c.logger, configName)
	clientData := storesReader.GetClientById(clientId)
	if clientData == nil {
		return nil
	}

	credentials, err := storesReader.GetClientCredentials(clientData.ID)
	if err != nil {
		return nil
	}
	return credentials
}

// GetSystemClientCredentials gets system client credentials with admin check
func (c *ClientCredentialsLookup) GetSystemClientCredentials(configName string) (*ClientCredentials, error) {
	if configName == "" {
		configName = ConfigurationLocal
	}

	// Check if configuration supports system client
	if configName != ConfigurationZero && configName != ConfigurationLocal {
		return nil, fmt.Errorf("The system client is not supported for configuration '%s'", configName)
	}

	// Check platform support
	if !environment.IsWindows(c.environment) && !environment.IsLinux(c.environment) {
		return nil, fmt.Errorf("The system client exists only on Windows and Linux systems")
	}

	// Check eryph-zero platform restriction
	if !environment.IsWindows(c.environment) && configName == ConfigurationZero {
		return nil, fmt.Errorf("The system client for eryph zero exists only on Windows")
	}

	// Check Windows admin privileges
	if environment.IsWindows(c.environment) {
		isAdmin, err := c.environment.IsAdmin()
		if err != nil {
			return nil, fmt.Errorf("failed to check admin privileges: %w", err)
		}
		if !isAdmin {
			return nil, fmt.Errorf("This application has to be started as admin to access the eryph system client")
		}
	}

	// Get identity provider info
	var identityInfo interface {
		IsRunning() bool
		Endpoints() map[string]*url.URL
		GetSystemClientPrivateKey() ([]byte, error)
	}

	if configName == ConfigurationZero {
		identityInfo = NewEryphZeroInfo(c.environment, c.logger)
	} else {
		identityInfo = NewLocalIdentityProviderInfo(c.environment, "identity", c.logger)
	}

	// Check if running
	if !identityInfo.IsRunning() {
		if configName == ConfigurationZero {
			return nil, fmt.Errorf("could not find running eryph zero endpoint. Make sure that the eryph zero process is running")
		}
		return nil, fmt.Errorf("could not find running local identity endpoint. Make sure that the eryph identity process is running")
	}

	// Get identity endpoint
	endpoints := identityInfo.Endpoints()
	identityEndpoint, hasIdentity := endpoints[EndpointIdentity]
	if !hasIdentity {
		return nil, fmt.Errorf("could not find identity endpoint for system-client")
	}

	// Get private key
	privateKey, err := identityInfo.GetSystemClientPrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get system client private key: %w", err)
	}

	credentials := NewClientCredentials("system-client", privateKey, identityEndpoint, configName)
	return credentials, nil
}