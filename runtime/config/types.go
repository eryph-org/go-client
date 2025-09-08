// Package config provides configuration management for eryph clients.
package config

import (
	"net/url"
)

// ConfigStoreLocation specifies where configuration stores are located
type ConfigStoreLocation int

const (
	CurrentDirectory ConfigStoreLocation = iota
	UserHome
	System
)

// Configuration name constants
const (
	ConfigurationDefault = "default"
	ConfigurationZero    = "zero"
	ConfigurationLocal   = "local"
)

// Endpoint name constants
const (
	EndpointIdentity = "identity"
	EndpointCompute  = "compute"
)

// ClientData represents a client configuration entry
type ClientData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewClientData creates a new ClientData
func NewClientData(id, name string) *ClientData {
	return &ClientData{
		ID:   id,
		Name: name,
	}
}

// ClientConfig represents the structure of a configuration file
type ClientConfig struct {
	DefaultClientID string                `json:"defaultClientId,omitempty"`
	Clients         []*ClientData         `json:"clients,omitempty"`
	Endpoints       map[string]*url.URL   `json:"endpoints,omitempty"`
}

// ClientCredentials contains credentials for OAuth2 authentication
type ClientCredentials struct {
	ID               string
	KeyPairData      []byte    // SecureString in .NET, []byte in Go
	IdentityProvider *url.URL
	Configuration    string
}

// NewClientCredentials creates a new ClientCredentials
func NewClientCredentials(id string, keyPairData []byte, identityProvider *url.URL, configuration string) *ClientCredentials {
	return &ClientCredentials{
		ID:               id,
		KeyPairData:      keyPairData,
		IdentityProvider: identityProvider,
		Configuration:    configuration,
	}
}