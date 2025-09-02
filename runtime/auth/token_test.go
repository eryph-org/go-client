package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/eryph-org/go-client/runtime/config"
)

func TestTokenResponse(t *testing.T) {
	token := &TokenResponse{
		AccessToken: "test-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		IssuedAt:    time.Now(),
	}
	
	// Test authorization header
	expected := "Bearer test-token"
	if header := token.AuthorizationHeader(); header != expected {
		t.Errorf("Expected authorization header '%s', got '%s'", expected, header)
	}
	
	// Test expiry - should not be expired with 1 hour
	if token.Expired(300) {
		t.Error("Token should not be expired")
	}
	
	// Test expiry with very old token
	oldToken := &TokenResponse{
		AccessToken: "old-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		IssuedAt:    time.Now().Add(-2 * time.Hour),
	}
	
	if !oldToken.Expired(300) {
		t.Error("Old token should be expired")
	}
}

func TestJWTCreation(t *testing.T) {
	// Generate test key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test credentials
	credentials := &config.ClientCredentials{
		ClientID:      "test-client",
		ClientName:    "Test Client",
		PrivateKey:    privateKey,
		TokenEndpoint: "https://localhost:8000/identity/connect/token",
		Configuration: "test",
	}
	
	// Create token provider
	provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
	
	// Test JWT assertion creation
	assertion, err := provider.createClientAssertion()
	if err != nil {
		t.Fatal(err)
	}
	
	// Basic validation - JWT should have 3 parts separated by dots
	parts := len(assertion)
	if parts == 0 {
		t.Fatal("JWT assertion is empty")
	}
	
	// Should contain dots (JWT has 3 parts: header.payload.signature)
	dotCount := 0
	for _, char := range assertion {
		if char == '.' {
			dotCount++
		}
	}
	
	if dotCount != 2 {
		t.Errorf("Expected JWT to have 2 dots, found %d", dotCount)
	}
	
	t.Logf("Generated JWT assertion: %s", assertion)
}

func TestTokenProvider(t *testing.T) {
	// Generate test key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test credentials
	credentials := &config.ClientCredentials{
		ClientID:      "test-client",
		ClientName:    "Test Client",  
		PrivateKey:    privateKey,
		TokenEndpoint: "https://localhost:8000/identity/connect/token",
		Configuration: "test",
	}
	
	// Create token provider
	provider := NewTokenProvider(credentials, []string{"compute:read"}, nil)
	
	// Verify provider was created
	if provider == nil {
		t.Fatal("Token provider should not be nil")
	}
	
	if provider.credentials != credentials {
		t.Error("Provider credentials don't match")
	}
	
	if len(provider.scopes) != 1 || provider.scopes[0] != "compute:read" {
		t.Errorf("Expected scopes [compute:read], got %v", provider.scopes)
	}
}
