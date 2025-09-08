package config

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/eryph-org/go-client/runtime/environment"
)

// ConfigStoresReader reads configuration from multiple store locations following .NET implementation
type ConfigStoresReader struct {
	configName  string
	environment environment.Environment
	logger      Logger
	stores      []*ConfigStore
}

// NewConfigStoresReader creates a new ConfigStoresReader instance (with Go logging enhancement)
func NewConfigStoresReader(env environment.Environment, logger Logger, configName string) *ConfigStoresReader {
	if configName == "" {
		configName = ConfigurationDefault
	}
	
	stores := getStores(env, configName)
	
	// Filter to only existing stores (.NET pattern)
	var existingStores []*ConfigStore
	for _, store := range stores {
		if store.Exists() {
			existingStores = append(existingStores, store)
		}
	}
	
	return &ConfigStoresReader{
		configName:  configName,
		environment: env,
		logger:      logger,
		stores:      existingStores,
	}
}

// GetClientCredentials returns client credentials for the specified client ID
func (r *ConfigStoresReader) GetClientCredentials(clientId string) (*ClientCredentials, error) {
	r.logger.Debug("Getting client credentials", "clientId", clientId, "config", r.configName)
	
	endpointLookup := NewEndpointLookup(r.environment, r.logger)
	identityEndpoint := endpointLookup.GetEndpoint(EndpointIdentity, r.configName)
	
	if identityEndpoint != nil {
		r.logger.Debug("Found identity endpoint", "endpoint", identityEndpoint.String())
		
		for _, store := range r.stores {
			clients := store.GetClients()
			var matchingClients []*ClientData
			
			for _, client := range clients {
				if client.ID == clientId {
					matchingClients = append(matchingClients, client)
					break
				}
			}
			
			if len(matchingClients) > 0 {
				r.logger.Debug("Found matching client in store", "store", store.StorePath())
				credentials, err := store.GetClientCredentials(matchingClients, identityEndpoint)
				if err == nil && len(credentials) > 0 {
					return credentials[0], nil
				}
			}
		}
		
		return nil, fmt.Errorf("client credentials not found for client ID: %s", clientId)
	}
	
	// Handle specific configuration error messages (matching .NET exactly)
	switch r.configName {
	case ConfigurationLocal:
		return nil, fmt.Errorf("could not find running local identity endpoint. Make sure that the eryph identity process is running")
	case ConfigurationZero:
		return nil, fmt.Errorf("could not find running eryph zero endpoint. Make sure that the eryph zero process is running")
	default:
		return nil, fmt.Errorf("could not find identity endpoint in configuration")
	}
}

// GetDefaultClient returns the default client configuration
func (r *ConfigStoresReader) GetDefaultClient() *ClientData {
	r.logger.Debug("Getting default client", "config", r.configName)
	
	defaultClientId := ""
	
	// Find default client ID from stores (first store wins)
	for _, store := range r.stores {
		clientId := store.GetDefaultClientId()
		if clientId != "" {
			defaultClientId = clientId
			break
		}
	}
	
	if defaultClientId == "" {
		r.logger.Debug("No default client ID found")
		return nil
	}
	
	r.logger.Debug("Found default client ID", "clientId", defaultClientId)
	return r.GetClientById(defaultClientId)
}

// GetClients returns all clients from all stores
func (r *ConfigStoresReader) GetClients() []*ClientData {
	r.logger.Debug("Getting all clients", "config", r.configName)
	
	type clientsByStore struct {
		storeLocation ConfigStoreLocation
		clients       []*ClientData
	}
	
	var allClientsByStore []clientsByStore
	
	for _, store := range r.stores {
		clients := store.GetClients()
		if len(clients) > 0 {
			allClientsByStore = append(allClientsByStore, clientsByStore{
				storeLocation: store.Location(),
				clients:       clients,
			})
		}
	}
	
	// Sort by store location priority (CurrentDirectory=0, UserHome=1, System=2)
	for i := 0; i < len(allClientsByStore); i++ {
		for j := i + 1; j < len(allClientsByStore); j++ {
			if allClientsByStore[i].storeLocation > allClientsByStore[j].storeLocation {
				allClientsByStore[i], allClientsByStore[j] = allClientsByStore[j], allClientsByStore[i]
			}
		}
	}
	
	// Flatten and deduplicate by client ID (.NET uses Distinct with ClientsComparer)
	var result []*ClientData
	seenIds := make(map[string]bool)
	
	for _, clientsByStore := range allClientsByStore {
		for _, client := range clientsByStore.clients {
			if !seenIds[client.ID] {
				result = append(result, client)
				seenIds[client.ID] = true
			}
		}
	}
	
	r.logger.Debug("Found clients", "count", len(result))
	return result
}

// GetClientById returns a client by ID
func (r *ConfigStoresReader) GetClientById(clientId string) *ClientData {
	r.logger.Debug("Getting client by ID", "clientId", clientId)
	
	clients := r.GetClients()
	for _, client := range clients {
		if client.ID == clientId {
			return client
		}
	}
	r.logger.Debug("Client not found", "clientId", clientId)
	return nil
}

// GetClientByName returns a client by name
func (r *ConfigStoresReader) GetClientByName(clientName string) *ClientData {
	r.logger.Debug("Getting client by name", "clientName", clientName)
	
	clients := r.GetClients()
	for _, client := range clients {
		if strings.EqualFold(client.Name, clientName) {
			return client
		}
	}
	r.logger.Debug("Client not found", "clientName", clientName)
	return nil
}

// GetEndpoints returns all endpoints from all stores
func (r *ConfigStoresReader) GetEndpoints() map[string]*url.URL {
	r.logger.Debug("Getting endpoints", "config", r.configName)
	
	result := make(map[string]*url.URL)
	
	// Collect endpoints from all stores, with first store taking precedence (.NET uses GroupBy.First)
	for _, store := range r.stores {
		endpoints := store.Endpoints()
		for key, value := range endpoints {
			if _, exists := result[key]; !exists {
				result[key] = value
			}
		}
	}
	
	r.logger.Debug("Found endpoints", "count", len(result))
	return result
}

// getStores returns the configuration stores in priority order (matching .NET GetStores)
func getStores(env environment.Environment, configName string) []*ConfigStore {
	return []*ConfigStore{
		GetStore(CurrentDirectory, env, configName),
		GetStore(UserHome, env, configName),
		GetStore(System, env, configName),
	}
}