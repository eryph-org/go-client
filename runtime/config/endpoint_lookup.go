package config

import (
	"net/url"

	"github.com/eryph-org/go-client/runtime/environment"
)

// EndpointLookup provides endpoint discovery from configuration stores and runtime sources
type EndpointLookup struct {
	environment environment.Environment
	logger      Logger
}

// NewEndpointLookup creates a new EndpointLookup instance
func NewEndpointLookup(env environment.Environment, logger Logger) *EndpointLookup {
	return &EndpointLookup{
		environment: env,
		logger:      logger,
	}
}

// GetEndpoint returns the endpoint URL for the specified endpoint name and configuration
func (e *EndpointLookup) GetEndpoint(endpointName string, configName string) *url.URL {
	if configName == "" {
		configName = ConfigurationDefault
	}
	
	e.logger.Debug("Getting endpoint", "name", endpointName, "config", configName)
	
	// Get endpoints from configuration stores
	reader := NewConfigStoresReader(e.environment, e.logger, configName)
	storeEndpoints := reader.GetEndpoints()
	
	// Get endpoints from local runtime sources
	localEndpoints := e.getLocalEndpoints(configName)
	
	// Merge endpoints - store endpoints take precedence over local endpoints
	allEndpoints := make(map[string]*url.URL)
	
	// First add local endpoints
	for key, value := range localEndpoints {
		allEndpoints[key] = value
		e.logger.Debug("Added local endpoint", "name", key, "url", value.String())
	}
	
	// Then add store endpoints (overriding if necessary)
	for key, value := range storeEndpoints {
		allEndpoints[key] = value
		e.logger.Debug("Added store endpoint", "name", key, "url", value.String())
	}
	
	// Return the requested endpoint
	result := allEndpoints[endpointName]
	if result != nil {
		e.logger.Debug("Found endpoint", "name", endpointName, "url", result.String())
	} else {
		e.logger.Debug("Endpoint not found", "name", endpointName)
	}
	return result
}

// getLocalEndpoints returns endpoints from runtime sources
func (e *EndpointLookup) getLocalEndpoints(configName string) map[string]*url.URL {
	if configName != ConfigurationZero && configName != ConfigurationLocal {
		return make(map[string]*url.URL)
	}
	
	e.logger.Debug("Getting local endpoints", "config", configName)
	
	var identityInfo interface {
		Endpoints() map[string]*url.URL
	}
	
	if configName == ConfigurationZero {
		identityInfo = NewEryphZeroInfo(e.environment, e.logger)
	} else {
		identityInfo = NewLocalIdentityProviderInfo(e.environment, "identity", e.logger)
	}
	
	return identityInfo.Endpoints()
}