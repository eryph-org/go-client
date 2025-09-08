package runtime

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/eryph-org/go-client/runtime/auth"
	"github.com/eryph-org/go-client/runtime/config"
	"github.com/eryph-org/go-client/runtime/environment"
	tlsconfig "github.com/eryph-org/go-client/runtime/tls"
)

// BaseClient provides the common client infrastructure that all API modules can use
type BaseClient struct {
	TokenProvider *auth.TokenProvider
	HTTPClient    *http.Client
	Endpoint      string
	Logger        *slog.Logger
	Credentials   *config.ClientCredentials
}

// ClientOptions configures client creation for any API module
type ClientOptions struct {
	// OPTION 1: Automatic discovery (all optional)
	ConfigName string
	ClientID   string
	ClientName string

	// OPTION 2: Manual credentials
	Credentials *config.ClientCredentials

	// OPTION 3: Manual endpoint (otherwise discovered)
	Endpoint string

	// TLS configuration (applies to both token & API)
	TLSConfig *tlsconfig.Config

	// Other options
	Scopes     []string
	Logger     *slog.Logger
	HTTPClient *http.Client

	// Environment for discovery (defaults to DefaultEnvironment)
	Environment environment.Environment
}

// NewBaseClient creates a base client with all the common infrastructure setup
// The endpointType parameter specifies which endpoint to discover ("compute", "identity", etc.)
func NewBaseClient(ctx context.Context, opts *ClientOptions, endpointType string) (*BaseClient, error) {
	if opts == nil {
		opts = &ClientOptions{}
	}

	// Set defaults
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = http.DefaultClient
	}
	if opts.Environment == nil {
		opts.Environment = environment.NewDefaultEnvironment()
	}

	// 1. Determine credentials
	var creds *config.ClientCredentials
	var err error

	if opts.Credentials != nil {
		// Manual credentials provided
		creds = opts.Credentials
		opts.Logger.Debug("using manual credentials", "client", creds.ID)
	} else {
		// Use discovery
		lookup := config.NewClientCredentialsLookup(opts.Environment, opts.Logger)
		
		if opts.ClientID != "" {
			creds = lookup.GetCredentialsByClientId(opts.ClientID, opts.ConfigName)
			if creds == nil {
				return nil, fmt.Errorf("failed to find credentials by ID: %s", opts.ClientID)
			}
		} else if opts.ClientName != "" {
			// Note: ClientName lookup not implemented in current config package
			return nil, fmt.Errorf("client name lookup not yet implemented")
		} else {
			creds = lookup.FindCredentials()
			if creds == nil {
				return nil, fmt.Errorf("failed to discover credentials")
			}
		}
		opts.Logger.Debug("discovered credentials", "client", creds.ID, "config", creds.Configuration)
	}

	// 2. Determine endpoint
	var endpoint string
	
	if opts.Endpoint != "" {
		// Manual endpoint provided
		endpoint = opts.Endpoint
		opts.Logger.Debug("using manual endpoint", "type", endpointType, "url", endpoint)
	} else {
		// Use discovery
		endpointLookup := config.NewEndpointLookup(opts.Environment, opts.Logger)
		
		switch endpointType {
		case "compute":
			endpointPtr := endpointLookup.GetEndpoint(config.EndpointCompute, creds.Configuration)
			if endpointPtr == nil {
				return nil, fmt.Errorf("no compute endpoint found for configuration '%s'", creds.Configuration)
			}
			endpoint = endpointPtr.String()
		case "identity":
			endpointPtr := endpointLookup.GetEndpoint(config.EndpointIdentity, creds.Configuration)
			if endpointPtr == nil {
				return nil, fmt.Errorf("no identity endpoint found for configuration '%s'", creds.Configuration)
			}
			endpoint = endpointPtr.String()
		default:
			return nil, fmt.Errorf("unsupported endpoint type: %s", endpointType)
		}
		
		opts.Logger.Debug("discovered endpoint", "type", endpointType, "url", endpoint)
	}

	// 3. Create TLS configuration
	var tlsConfig *tls.Config
	if opts.TLSConfig != nil {
		tlsConfig, err = opts.TLSConfig.ToGoTLSConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to create TLS config: %w", err)
		}
	}

	// 4. Create HTTP clients with TLS config
	tokenHTTPClient := opts.HTTPClient
	if tlsConfig != nil {
		tokenHTTPClient = &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
			Timeout: opts.HTTPClient.Timeout,
		}
	}

	// 5. Create token provider
	tokenProvider := auth.NewTokenProvider(creds, opts.Scopes, tokenHTTPClient)

	// 6. Create authenticated HTTP client for API calls
	apiTransport := &authTransport{
		base:          opts.HTTPClient.Transport,
		tokenProvider: tokenProvider,
	}
	if tlsConfig != nil {
		apiTransport.base = &http.Transport{
			TLSClientConfig: tlsConfig,
		}
	}
	
	apiHTTPClient := &http.Client{
		Transport: apiTransport,
		Timeout:   opts.HTTPClient.Timeout,
	}

	return &BaseClient{
		TokenProvider: tokenProvider,
		HTTPClient:    apiHTTPClient,
		Endpoint:      endpoint,
		Logger:        opts.Logger,
		Credentials:   creds,
	}, nil
}

// authTransport implements http.RoundTripper to add OAuth2 authentication
type authTransport struct {
	base          http.RoundTripper
	tokenProvider *auth.TokenProvider
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone the request to avoid modifying the original
	reqCopy := req.Clone(req.Context())
	
	// Get access token
	accessToken, err := t.tokenProvider.GetAccessTokenWithContext(req.Context())
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}
	
	// Add Authorization header
	reqCopy.Header.Set("Authorization", "Bearer "+accessToken)
	
	// Use the base transport
	if t.base == nil {
		t.base = http.DefaultTransport
	}
	
	return t.base.RoundTrip(reqCopy)
}