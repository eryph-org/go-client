package compute

import (
	"context"
	"fmt"
	"net/http"

	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime"
)

// ClientInterface defines the interface for compute clients
type ClientInterface interface {
	API() compute_api.ClientWithResponsesInterface
}

// Client provides a high-level interface to the Eryph Compute API.
type Client struct {
	*runtime.BaseClient // Embed the base client
	api                 *compute_api.ClientWithResponses
}

// NewClient creates a new compute client using runtime client factory
func NewClient(ctx context.Context, opts *runtime.ClientOptions) (*Client, error) {
	// Set default scopes for compute if not provided
	if opts != nil && opts.Scopes == nil {
		opts = &runtime.ClientOptions{
			ConfigName:  opts.ConfigName,
			ClientID:    opts.ClientID,
			ClientName:  opts.ClientName,
			Credentials: opts.Credentials,
			Endpoint:    opts.Endpoint,
			TLSConfig:   opts.TLSConfig,
			Scopes:      []string{"compute:read", "compute:write"}, // Default compute scopes
			Logger:      opts.Logger,
			HTTPClient:  opts.HTTPClient,
			Environment: opts.Environment,
		}
	} else if opts == nil {
		opts = &runtime.ClientOptions{
			Scopes: []string{"compute:read", "compute:write"},
		}
	}

	// Use runtime factory to create base client
	baseClient, err := runtime.NewBaseClient(ctx, opts, "compute")
	if err != nil {
		return nil, fmt.Errorf("failed to create base client: %w", err)
	}

	// Create compute-specific API client
	apiClient, err := compute_api.NewClientWithResponses(
		baseClient.Endpoint,
		compute_api.WithHTTPClient(baseClient.HTTPClient),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create compute API client: %w", err)
	}

	return &Client{
		BaseClient: baseClient,
		api:        apiClient,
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

// GetEndpoint returns the compute API endpoint URL (now via embedded BaseClient).
func (c *Client) GetEndpoint() string {
	return c.Endpoint
}

// API returns the underlying API client for direct access.
func (c *Client) API() compute_api.ClientWithResponsesInterface {
	return c.api
}