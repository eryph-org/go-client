// Package auth provides JWT-based authentication for eryph clients.
package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/eryph-org/go-client/runtime/config"
)

// TokenAPIResponse represents the raw OAuth2 token response from server
type TokenAPIResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"` // Raw comma-separated string from server
}

// TokenResponse represents the business/domain token model
type TokenResponse struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int
	Scopes      []string  // Parsed array for easy use
	IssuedAt    time.Time
}

// ToTokenResponse converts API response to business model
func (api *TokenAPIResponse) ToTokenResponse() *TokenResponse {
	var scopes []string
	if api.Scope != "" {
		scopes = strings.Split(api.Scope, ",")
		// Trim whitespace from each scope
		for i, scope := range scopes {
			scopes[i] = strings.TrimSpace(scope)
		}
	}
	
	tokenType := api.TokenType
	if tokenType == "" {
		tokenType = "Bearer"
	}
	
	return &TokenResponse{
		AccessToken: api.AccessToken,
		TokenType:   tokenType,
		ExpiresIn:   api.ExpiresIn,
		Scopes:      scopes,
		IssuedAt:    time.Now(),
	}
}

// Expired checks if the token is expired or will expire soon
func (tr *TokenResponse) Expired(bufferSeconds int) bool {
	if tr.ExpiresIn <= 0 {
		return true
	}
	
	expiresAt := tr.IssuedAt.Add(time.Duration(tr.ExpiresIn) * time.Second)
	return time.Now().Add(time.Duration(bufferSeconds) * time.Second).After(expiresAt)
}

// AuthorizationHeader returns the authorization header value
func (tr *TokenResponse) AuthorizationHeader() string {
	return fmt.Sprintf("%s %s", tr.TokenType, tr.AccessToken)
}

// TokenProvider provides OAuth2 access tokens using client credentials flow with JWT authentication
type TokenProvider struct {
	credentials  *config.ClientCredentials
	scopes       []string
	httpClient   *http.Client
	currentToken *TokenResponse
	mutex        sync.Mutex
}

// NewTokenProvider creates a new token provider
func NewTokenProvider(creds *config.ClientCredentials, scopes []string, httpClient *http.Client) *TokenProvider {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	
	// Require explicit scopes - no defaults
	if scopes == nil || len(scopes) == 0 {
		panic("scopes are required - specify the minimal permissions needed for this operation")
	}
	
	return &TokenProvider{
		credentials: creds,
		scopes:      scopes,
		httpClient:  httpClient,
	}
}

// GetToken gets a valid access token, refreshing if necessary
func (tp *TokenProvider) GetToken() (*TokenResponse, error) {
	tp.mutex.Lock()
	defer tp.mutex.Unlock()
	
	if tp.currentToken == nil || tp.currentToken.Expired(300) { // 5 minute buffer
		token, err := tp.requestNewToken()
		if err != nil {
			return nil, err
		}
		tp.currentToken = token
	}
	
	return tp.currentToken, nil
}

// GetAccessToken gets just the access token string
func (tp *TokenProvider) GetAccessToken() (string, error) {
	token, err := tp.GetToken()
	if err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

// GetAccessTokenWithContext gets just the access token string with context (for future use)
func (tp *TokenProvider) GetAccessTokenWithContext(ctx context.Context) (string, error) {
	// For now, ignore context but keep interface for future cancellation support
	return tp.GetAccessToken()
}

// requestNewToken requests a new token from the authorization server
func (tp *TokenProvider) requestNewToken() (*TokenResponse, error) {
	// Create JWT client assertion
	assertion, err := tp.createClientAssertion()
	if err != nil {
		return nil, fmt.Errorf("failed to create client assertion: %w", err)
	}
	
	// Prepare request
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", tp.credentials.ID)
	form.Set("client_assertion_type", "urn:ietf:params:oauth:client-assertion-type:jwt-bearer")
	form.Set("client_assertion", assertion)
	form.Set("scopes", strings.Join(tp.scopes, ","))
	
	tokenEndpoint := tp.credentials.IdentityProvider.String() + "/connect/token"
	req, err := http.NewRequest("POST", tokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}
	
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "eryph-go-client/0.1.0")
	
	// Make request
	resp, err := tp.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token request failed with status %d: %s", resp.StatusCode, resp.Status)
	}
	
	// Parse API response
	var apiResp TokenAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}
	
	// Convert to business model
	tokenResp := apiResp.ToTokenResponse()
	
	return tokenResp, nil
}

// createClientAssertion creates a JWT client assertion for authentication
func (tp *TokenProvider) createClientAssertion() (string, error) {
	now := time.Now().Unix()
	
	// Create JWT header
	header := map[string]interface{}{
		"alg": "RS256",
		"typ": "JWT",
	}
	
	// Create JWT claims
	tokenEndpoint := tp.credentials.IdentityProvider.String() + "/connect/token"
	claims := map[string]interface{}{
		"iss": tp.credentials.ID,     // issuer
		"sub": tp.credentials.ID,     // subject
		"aud": tokenEndpoint,         // audience
		"jti": generateJTI(),         // JWT ID
		"iat": now,                   // issued at
		"exp": now + 300,             // expires in 5 minutes
	}
	
	// Encode header and claims
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("failed to marshal header: %w", err)
	}
	
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal claims: %w", err)
	}
	
	// Base64URL encode
	headerEncoded := base64URLEncode(headerJSON)
	claimsEncoded := base64URLEncode(claimsJSON)
	
	// Create signing input
	signingInput := headerEncoded + "." + claimsEncoded
	
	// Sign with RSA private key using RS256
	signature, err := tp.signRS256([]byte(signingInput))
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}
	
	signatureEncoded := base64URLEncode(signature)
	
	// Return complete JWT
	return signingInput + "." + signatureEncoded, nil
}

// signRS256 signs data using RSA-SHA256
func (tp *TokenProvider) signRS256(data []byte) ([]byte, error) {
	privateKey, err := tp.parsePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	
	hash := sha256.Sum256(data)
	return rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
}

// parsePrivateKey parses the RSA private key from PEM data
func (tp *TokenProvider) parsePrivateKey() (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(tp.credentials.KeyPairData)
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block containing the private key")
	}
	
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8 format if PKCS1 fails
		keyInterface, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		
		rsaKey, ok := keyInterface.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("private key is not an RSA key")
		}
		return rsaKey, nil
	}
	
	return privateKey, nil
}

// Helper functions

func base64URLEncode(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}

func generateJTI() string {
	// Generate random UUID-like string for JWT ID
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
