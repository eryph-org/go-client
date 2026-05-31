package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/eryph-org/go-client/runtime/config"
)

func TestTokenResponse(t *testing.T) {
	t.Run("authorization_header", func(t *testing.T) {
		token := &TokenResponse{
			AccessToken: "test-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			IssuedAt:    time.Now(),
		}
		
		expected := "Bearer test-token"
		if header := token.AuthorizationHeader(); header != expected {
			t.Errorf("Expected authorization header '%s', got '%s'", expected, header)
		}
	})
	
	t.Run("expiry_not_expired", func(t *testing.T) {
		token := &TokenResponse{
			AccessToken: "test-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			IssuedAt:    time.Now(),
		}
		
		if token.Expired(300) {
			t.Error("Token should not be expired")
		}
	})
	
	t.Run("expiry_expired_old_token", func(t *testing.T) {
		oldToken := &TokenResponse{
			AccessToken: "old-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			IssuedAt:    time.Now().Add(-2 * time.Hour),
		}
		
		if !oldToken.Expired(300) {
			t.Error("Old token should be expired")
		}
	})
	
	t.Run("expiry_zero_expires_in", func(t *testing.T) {
		token := &TokenResponse{
			AccessToken: "test-token",
			TokenType:   "Bearer",
			ExpiresIn:   0,
			IssuedAt:    time.Now(),
		}
		
		if !token.Expired(300) {
			t.Error("Token with zero expires_in should be expired")
		}
	})
}

func TestJWTCreation(t *testing.T) {
	// Generate test key and convert to PEM
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)
	
	t.Run("valid_jwt_creation", func(t *testing.T) {
		// Create test credentials
		identityProvider, _ := url.Parse("https://localhost:8000/identity")
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		// Create token provider
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		// Test JWT assertion creation
		assertion, err := provider.createClientAssertion("https://localhost:8000/identity/connect/token", legacyClientAssertionJwtType)
		if err != nil {
			t.Fatal(err)
		}
		
		// Basic validation - JWT should have 3 parts separated by dots
		if len(assertion) == 0 {
			t.Fatal("JWT assertion is empty")
		}
		
		parts := strings.Split(assertion, ".")
		if len(parts) != 3 {
			t.Errorf("Expected JWT to have 3 parts, found %d", len(parts))
		}
		
		// Verify each part is not empty
		for i, part := range parts {
			if len(part) == 0 {
				t.Errorf("JWT part %d is empty", i)
			}
		}
	})
	
	t.Run("invalid_pem_data", func(t *testing.T) {
		// Create credentials with invalid PEM data
		identityProvider, _ := url.Parse("https://localhost:8000/identity")
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      []byte("invalid-pem-data"),
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		// Should fail to create JWT assertion
		_, err := provider.createClientAssertion("https://localhost:8000/identity/connect/token", legacyClientAssertionJwtType)
		if err == nil {
			t.Error("Expected error with invalid PEM data")
		}
	})
}

func TestResolveAssertionFormat(t *testing.T) {
	newProvider := func(serverURL string) *TokenProvider {
		identityProvider, _ := url.Parse(serverURL + "/identity")
		creds := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      []byte("unused"),
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		return NewTokenProvider(creds, []string{"compute:read"}, nil)
	}

	t.Run("new_server_advertises_issuer_audience", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"issuer":"` + "http://" + r.Host + `/identity","eryph_client_assertion_audience":"issuer"}`))
		}))
		defer server.Close()

		audience, tokenType, err := newProvider(server.URL).resolveAssertionFormat()
		if err != nil {
			t.Fatal(err)
		}
		if audience != server.URL+"/identity" {
			t.Errorf("expected issuer audience %q, got %q", server.URL+"/identity", audience)
		}
		if tokenType != clientAuthenticationJwtType {
			t.Errorf("expected token type %q, got %q", clientAuthenticationJwtType, tokenType)
		}
	})

	t.Run("legacy_server_omits_flag", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"issuer":"http://` + r.Host + `/identity"}`))
		}))
		defer server.Close()

		audience, tokenType, err := newProvider(server.URL).resolveAssertionFormat()
		if err != nil {
			t.Fatal(err)
		}
		if audience != server.URL+"/identity/connect/token" {
			t.Errorf("expected token-endpoint audience, got %q", audience)
		}
		if tokenType != legacyClientAssertionJwtType {
			t.Errorf("expected legacy token type %q, got %q", legacyClientAssertionJwtType, tokenType)
		}
	})

	t.Run("issuer_flag_but_missing_issuer_fails_closed", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"eryph_client_assertion_audience":"issuer"}`))
		}))
		defer server.Close()

		if _, _, err := newProvider(server.URL).resolveAssertionFormat(); err == nil {
			t.Error("expected an error when the issuer audience is required but the issuer is missing")
		}
	})

	t.Run("discovery_unreachable_fails_closed", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		if _, _, err := newProvider(server.URL).resolveAssertionFormat(); err == nil {
			t.Error("expected an error when the discovery document cannot be read")
		}
	})
}

func TestTokenProvider(t *testing.T) {
	// Generate test key and convert to PEM
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)
	
	t.Run("provider_creation", func(t *testing.T) {
		identityProvider, _ := url.Parse("https://localhost:8000/identity")
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		if provider == nil {
			t.Fatal("Token provider should not be nil")
		}
		
		if provider.credentials != credentials {
			t.Error("Provider credentials don't match")
		}
		
		if len(provider.scopes) != 1 || provider.scopes[0] != "compute:read" {
			t.Errorf("Expected scopes [compute:read], got %v", provider.scopes)
		}
		
		if provider.httpClient == nil {
			t.Error("HTTP client should not be nil")
		}
	})
	
	t.Run("nil_scopes_panics", func(t *testing.T) {
		identityProvider, _ := url.Parse("https://localhost:8000/identity")
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		// Test that nil scopes cause a panic as designed
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Expected panic when scopes are nil, but function did not panic")
			}
		}()
		
		NewTokenProvider(credentials, nil, nil)
	})
}

func TestTokenAPIResponse(t *testing.T) {
	t.Run("conversion_with_scopes", func(t *testing.T) {
		apiResp := &TokenAPIResponse{
			AccessToken: "test-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			Scope:       "compute:read,compute:write",
		}
		
		tokenResp := apiResp.ToTokenResponse()
		
		if tokenResp.AccessToken != "test-token" {
			t.Errorf("Expected access token 'test-token', got '%s'", tokenResp.AccessToken)
		}
		
		if tokenResp.TokenType != "Bearer" {
			t.Errorf("Expected token type 'Bearer', got '%s'", tokenResp.TokenType)
		}
		
		if tokenResp.ExpiresIn != 3600 {
			t.Errorf("Expected expires in 3600, got %d", tokenResp.ExpiresIn)
		}
		
		expectedScopes := []string{"compute:read", "compute:write"}
		if len(tokenResp.Scopes) != 2 || 
		   tokenResp.Scopes[0] != expectedScopes[0] || 
		   tokenResp.Scopes[1] != expectedScopes[1] {
			t.Errorf("Expected scopes %v, got %v", expectedScopes, tokenResp.Scopes)
		}
	})
	
	t.Run("conversion_empty_token_type", func(t *testing.T) {
		apiResp := &TokenAPIResponse{
			AccessToken: "test-token",
			TokenType:   "",
			ExpiresIn:   3600,
			Scope:       "",
		}
		
		tokenResp := apiResp.ToTokenResponse()
		
		if tokenResp.TokenType != "Bearer" {
			t.Errorf("Expected default token type 'Bearer', got '%s'", tokenResp.TokenType)
		}
		
		if len(tokenResp.Scopes) != 0 {
			t.Errorf("Expected empty scopes, got %v", tokenResp.Scopes)
		}
	})
	
	t.Run("conversion_whitespace_scopes", func(t *testing.T) {
		apiResp := &TokenAPIResponse{
			AccessToken: "test-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			Scope:       " compute:read , compute:write ",
		}
		
		tokenResp := apiResp.ToTokenResponse()
		
		expectedScopes := []string{"compute:read", "compute:write"}
		if len(tokenResp.Scopes) != 2 || 
		   tokenResp.Scopes[0] != expectedScopes[0] || 
		   tokenResp.Scopes[1] != expectedScopes[1] {
			t.Errorf("Expected trimmed scopes %v, got %v", expectedScopes, tokenResp.Scopes)
		}
	})
}

func TestTokenRequestFlow(t *testing.T) {
	// Generate test key and convert to PEM
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)
	
	t.Run("successful_token_request", func(t *testing.T) {
		// Mock server that returns a valid token response
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Serve the discovery document for the negotiation step.
			if r.URL.Path == "/.well-known/openid-configuration" {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"issuer":"http://` + r.Host + `","eryph_client_assertion_audience":"issuer"}`))
				return
			}

			// Verify request method and headers
			if r.Method != "POST" {
				t.Errorf("Expected POST request, got %s", r.Method)
			}
			
			contentType := r.Header.Get("Content-Type")
			if contentType != "application/x-www-form-urlencoded" {
				t.Errorf("Expected content type 'application/x-www-form-urlencoded', got '%s'", contentType)
			}
			
			userAgent := r.Header.Get("User-Agent")
			if userAgent != "eryph-go-client/0.1.0" {
				t.Errorf("Expected User-Agent 'eryph-go-client/0.1.0', got '%s'", userAgent)
			}
			
			// Parse form data to verify JWT assertion
			err := r.ParseForm()
			if err != nil {
				t.Errorf("Failed to parse form data: %v", err)
				return
			}
			
			grantType := r.Form.Get("grant_type")
			if grantType != "client_credentials" {
				t.Errorf("Expected grant_type 'client_credentials', got '%s'", grantType)
			}
			
			clientID := r.Form.Get("client_id")
			if clientID != "test-client" {
				t.Errorf("Expected client_id 'test-client', got '%s'", clientID)
			}
			
			assertionType := r.Form.Get("client_assertion_type")
			if assertionType != "urn:ietf:params:oauth:client-assertion-type:jwt-bearer" {
				t.Errorf("Expected JWT bearer assertion type, got '%s'", assertionType)
			}
			
			assertion := r.Form.Get("client_assertion")
			if assertion == "" {
				t.Error("Client assertion is empty")
			}
			
			scope := r.Form.Get("scope")
			if scope != "compute:read compute:write" {
				t.Errorf("Expected scope 'compute:read compute:write', got '%s'", scope)
			}
			
			// Return valid token response
			response := TokenAPIResponse{
				AccessToken: "valid-token",
				TokenType:   "Bearer",
				ExpiresIn:   3600,
				Scope:       "compute:read,compute:write",
			}
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()
		
		// Create credentials pointing to mock server
		identityProvider, _ := url.Parse(server.URL)
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read", "compute:write"}, nil)
		
		// Get token - should succeed
		token, err := provider.GetToken()
		if err != nil {
			t.Fatalf("Expected successful token request, got error: %v", err)
		}
		
		if token.AccessToken != "valid-token" {
			t.Errorf("Expected access token 'valid-token', got '%s'", token.AccessToken)
		}
		
		if token.TokenType != "Bearer" {
			t.Errorf("Expected token type 'Bearer', got '%s'", token.TokenType)
		}
	})
	
	t.Run("http_error_response", func(t *testing.T) {
		// Mock server that returns HTTP error
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Unauthorized"))
		}))
		defer server.Close()
		
		identityProvider, _ := url.Parse(server.URL)
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		_, err := provider.GetToken()
		if err == nil {
			t.Error("Expected error for HTTP 401 response")
		}
		
		if !strings.Contains(err.Error(), "401") {
			t.Errorf("Expected error to mention status 401, got: %v", err)
		}
	})
	
	t.Run("invalid_json_response", func(t *testing.T) {
		// Mock server that serves valid discovery but an invalid token response
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/.well-known/openid-configuration" {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"issuer":"http://` + r.Host + `"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("invalid-json"))
		}))
		defer server.Close()
		
		identityProvider, _ := url.Parse(server.URL)
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		_, err := provider.GetToken()
		if err == nil {
			t.Error("Expected error for invalid JSON response")
		}
		
		if !strings.Contains(err.Error(), "parse token response") {
			t.Errorf("Expected error about parsing token response, got: %v", err)
		}
	})
	
	t.Run("network_error", func(t *testing.T) {
		// Invalid URL that will cause network error
		identityProvider, _ := url.Parse("http://nonexistent-server:99999")
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		_, err := provider.GetToken()
		if err == nil {
			t.Error("Expected error for network failure")
		}
		
		if !strings.Contains(err.Error(), "discovery document") {
			t.Errorf("Expected error about reading the discovery document, got: %v", err)
		}
	})
}

func TestGetAccessToken(t *testing.T) {
	// Generate test key and convert to PEM
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)
	
	t.Run("get_access_token_string", func(t *testing.T) {
		// Mock server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			response := TokenAPIResponse{
				AccessToken: "string-only-token",
				TokenType:   "Bearer",
				ExpiresIn:   3600,
				Scope:       "compute:read",
			}
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()
		
		identityProvider, _ := url.Parse(server.URL)
		credentials := &config.ClientCredentials{
			ID:               "test-client",
			KeyPairData:      privateKeyData,
			IdentityProvider: identityProvider,
			Configuration:    "test",
		}
		
		provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
		
		tokenString, err := provider.GetAccessToken()
		if err != nil {
			t.Fatalf("Expected successful token request, got error: %v", err)
		}
		
		if tokenString != "string-only-token" {
			t.Errorf("Expected token string 'string-only-token', got '%s'", tokenString)
		}
	})
}
