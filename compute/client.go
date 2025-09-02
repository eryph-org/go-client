package compute

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/auth"
	"github.com/eryph-org/go-client/runtime/credentials"
	"github.com/eryph-org/go-client/runtime/endpoints"
	"github.com/eryph-org/go-client/runtime/environment"
	tlsconfig "github.com/eryph-org/go-client/runtime/tls"
)

// Client provides a high-level interface to the Eryph Compute API.
type Client struct {
	api      *compute_api.ClientWithResponses
	tokenProvider *auth.TokenProvider
	endpoint string
	logger   *slog.Logger
}

// ClientOptions configures the compute client.
type ClientOptions struct {
	// OPTION 1: Automatic discovery (all optional)
	ConfigName string
	ClientID   string
	ClientName string

	// OPTION 2: Manual credentials
	Credentials *credentials.ClientCredentials

	// OPTION 3: Manual endpoint (otherwise discovered)
	ComputeEndpoint string

	// TLS configuration (applies to both token & API)
	TLSConfig *tlsconfig.Config

	// Other options
	Scopes     []string
	Logger     *slog.Logger
	HTTPClient *http.Client

	// Environment for discovery (defaults to DefaultEnvironment)
	Environment environment.Environment
}

// NewClient creates a new compute client with flexible discovery options.
func NewClient(ctx context.Context, opts *ClientOptions) (*Client, error) {
	if opts == nil {
		opts = &ClientOptions{}
	}

	// Set defaults
	if opts.Scopes == nil {
		opts.Scopes = []string{"compute:read", "compute:write"}
	}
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
	var creds *credentials.ClientCredentials
	var err error

	if opts.Credentials != nil {
		// Manual credentials provided
		creds = opts.Credentials
		opts.Logger.Debug("using manual credentials", "client", creds.ClientID)
	} else {
		// Use discovery
		lookup := credentials.NewLookup(opts.Environment, opts.TLSConfig, opts.Logger)
		
		if opts.ClientID != "" {
			creds, err = lookup.FindCredentialsByID(opts.ClientID, opts.ConfigName)
			if err != nil {
				return nil, fmt.Errorf("failed to find credentials by ID: %w", err)
			}
		} else if opts.ClientName != "" {
			creds, err = lookup.FindCredentialsByName(opts.ClientName, opts.ConfigName)
			if err != nil {
				return nil, fmt.Errorf("failed to find credentials by name: %w", err)
			}
		} else {
			creds, err = lookup.FindCredentials()
			if err != nil {
				return nil, fmt.Errorf("failed to discover credentials: %w", err)
			}
		}
		opts.Logger.Debug("discovered credentials", "client", creds.ClientID, "config", creds.Configuration)
	}

	// 2. Determine compute endpoint
	var computeEndpoint string
	
	if opts.ComputeEndpoint != "" {
		// Manual endpoint provided
		computeEndpoint = opts.ComputeEndpoint
		opts.Logger.Debug("using manual compute endpoint", "url", computeEndpoint)
	} else {
		// Use discovery
		configName := opts.ConfigName
		if configName == "" && creds.Configuration != "" {
			configName = creds.Configuration // from discovered credentials
		}
		if configName == "" {
			configName = "default"
		}

		endpointLookup := endpoints.NewLookup(opts.Environment, configName, opts.Logger)
		computeEndpoint, err = endpointLookup.GetComputeEndpoint()
		if err != nil {
			// Try to derive from identity/token endpoint
			if creds.TokenEndpoint != "" {
				computeEndpoint, err = endpoints.DeriveComputeFromTokenEndpoint(creds.TokenEndpoint)
				if err != nil {
					return nil, fmt.Errorf("failed to derive compute endpoint: %w", err)
				}
				opts.Logger.Debug("derived compute endpoint from token endpoint", "url", computeEndpoint)
			} else {
				return nil, fmt.Errorf("no compute endpoint found and cannot derive from token endpoint: %w", err)
			}
		} else {
			opts.Logger.Debug("discovered compute endpoint", "url", computeEndpoint)
		}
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

	// 7. Create API client with authentication
	apiClient, err := compute_api.NewClientWithResponses(computeEndpoint, compute_api.WithHTTPClient(apiHTTPClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create API client: %w", err)
	}

	return &Client{
		api:           apiClient,
		tokenProvider: tokenProvider,
		endpoint:      computeEndpoint,
		logger:        opts.Logger,
	}, nil
}

// TestConnection verifies the client can authenticate and connect to the API.
func (c *Client) TestConnection(ctx context.Context) error {
	// Try to get API version as a connection test
	resp, err := c.api.VersionGetWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("connection test failed with status: %d", resp.StatusCode())
	}
	return nil
}

// GetEndpoint returns the compute API endpoint URL.
func (c *Client) GetEndpoint() string {
	return c.endpoint
}

// API returns the underlying API client for direct access.
func (c *Client) API() *compute_api.ClientWithResponses {
	return c.api
}

// authTransport adds authentication headers to HTTP requests.
type authTransport struct {
	base          http.RoundTripper
	tokenProvider *auth.TokenProvider
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Get access token
	token, err := t.tokenProvider.GetAccessTokenWithContext(req.Context())
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	// Clone request and add headers
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+token)
	
	// Add user agent if not already set
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", getUserAgent())
	}

	// Use base transport or default
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}

	return base.RoundTrip(req)
}

// getUserAgent returns the user agent string for HTTP requests.
// Version will be injected at build time via ldflags.
var (
	// These will be set by the build system
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func getUserAgent() string {
	return fmt.Sprintf("eryph-go-client/%s (%s; %s)", version, commit, date)
}