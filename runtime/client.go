// Package runtime provides the core eryph client runtime functionality.
package runtime

import (
	"context"
	"fmt"
	"net/http"

	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/auth"
	"github.com/eryph-org/go-client/runtime/config"
)

// Client represents a configured eryph client
type Client struct {
	credentials   *config.ClientCredentials
	tokenProvider *auth.TokenProvider
	httpClient    *http.Client
}

// NewClient creates a new eryph client with the given credentials
func NewClient(credentials *config.ClientCredentials, scopes []string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	
	tokenProvider := auth.NewTokenProvider(credentials, scopes, httpClient)
	
	return &Client{
		credentials:   credentials,
		tokenProvider: tokenProvider,
		httpClient:    httpClient,
	}
}

// GetAccessToken gets a valid access token for API calls
func (c *Client) GetAccessToken() (string, error) {
	return c.tokenProvider.GetAccessToken()
}

// GetAuthorizationHeader gets the authorization header for API calls
func (c *Client) GetAuthorizationHeader() (string, error) {
	token, err := c.tokenProvider.GetToken()
	if err != nil {
		return "", err
	}
	return token.AuthorizationHeader(), nil
}

// GetTokenProvider returns the underlying token provider
func (c *Client) GetTokenProvider() *auth.TokenProvider {
	return c.tokenProvider
}

// HTTPClient returns the underlying HTTP client
func (c *Client) HTTPClient() *http.Client {
	return c.httpClient
}

// Credentials returns the client credentials
func (c *Client) Credentials() *config.ClientCredentials {
	return c.credentials
}

// ComputeClient wraps the generated compute API client with authentication
type ComputeClient struct {
	client        *compute_api.ClientWithResponses
	tokenProvider *auth.TokenProvider
	credentials   *config.ClientCredentials
}

// NewComputeClient creates a new authenticated compute client
func NewComputeClient(credentials *config.ClientCredentials, computeEndpoint string) (*ComputeClient, error) {
	// Create token provider for OAuth2 authentication
	scopes := []string{"compute:read", "compute:write"}
	tokenProvider := auth.NewTokenProvider(credentials, scopes, nil)

	// Create HTTP client with auth middleware
	httpClient := &http.Client{
		Transport: &AuthTransport{
			tokenProvider: tokenProvider,
			underlying:    http.DefaultTransport,
		},
	}

	// Create generated API client
	client, err := compute_api.NewClientWithResponses(computeEndpoint, compute_api.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create compute client: %w", err)
	}

	return &ComputeClient{
		client:        client,
		tokenProvider: tokenProvider,
		credentials:   credentials,
	}, nil
}

// NewComputeClientFromConfig creates a compute client from config.ClientCredentials
func NewComputeClientFromConfig(configCreds *config.ClientCredentials, computeEndpoint string) (*ComputeClient, error) {
	// Now that both functions use the same type, just call NewComputeClient directly
	return NewComputeClient(configCreds, computeEndpoint)
}

// ListCatlets lists all catlets, optionally filtered by project
func (c *ComputeClient) ListCatlets(ctx context.Context, projectID *string) (*compute_api.CatletList, error) {
	params := &compute_api.CatletsListParams{
		ProjectId: projectID,
	}

	resp, err := c.client.CatletsListWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to list catlets: %w", err)
	}

	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}

	if resp.ApplicationproblemJSONDefault != nil {
		problem := resp.ApplicationproblemJSONDefault
		title := "Unknown error"
		detail := "No additional details available"
		
		if problem.Title != nil {
			title = *problem.Title
		}
		if problem.Detail != nil {
			detail = *problem.Detail
		}
		
		return nil, fmt.Errorf("API error: %s - %s", title, detail)
	}

	return nil, fmt.Errorf("unexpected response status: %s", resp.Status())
}

// AuthTransport implements http.RoundTripper to add OAuth2 authentication
type AuthTransport struct {
	tokenProvider *auth.TokenProvider
	underlying    http.RoundTripper
}

func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Get access token
	token, err := t.tokenProvider.GetToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	// Add Authorization header
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))
	req.Header.Set("User-Agent", "eryph-go-client/0.1.0")

	// Make the request
	return t.underlying.RoundTrip(req)
}
