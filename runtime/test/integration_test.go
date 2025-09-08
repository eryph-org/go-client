package test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"testing"

	"github.com/eryph-org/go-client/runtime/config"
	"github.com/eryph-org/go-client/runtime/environment"
)

// noopLogger implements config.Logger interface for testing
type noopLogger struct{}

func (l *noopLogger) Debug(msg string, args ...any) {}
func (l *noopLogger) Info(msg string, args ...any)  {}
func (l *noopLogger) Warn(msg string, args ...any)  {}
func (l *noopLogger) Error(msg string, args ...any) {}

// TestClientCredentialLookup tests the complete credential discovery hierarchy.
func TestClientCredentialLookup(t *testing.T) {
	// Create test private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate test private key: %v", err)
	}

	// Convert to PEM
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)

	tests := []struct {
		name           string
		setup          func(*environment.TestEnvironment)
		configName     string
		expectedClient string
		expectedConfig string
		wantErr        bool
		errorContains  string
	}{
		{
			name: "current_directory_priority",
			setup: func(env *environment.TestEnvironment) {
				// Current directory config with string endpoints for proper JSON serialization
				currentConfigRaw := struct {
					DefaultClientID string                 `json:"defaultClientId,omitempty"`
					Clients         []*config.ClientData   `json:"clients,omitempty"`
					Endpoints       map[string]string      `json:"endpoints,omitempty"`
				}{
					DefaultClientID: "current-client",
					Clients: []*config.ClientData{{
						ID:   "current-client",
						Name: "Current Client",
					}},
					Endpoints: map[string]string{
						"identity": "https://current.local",
					},
				}
				
				// User home config (should be ignored) with string endpoints
				userConfigRaw := struct {
					DefaultClientID string                 `json:"defaultClientId,omitempty"`
					Clients         []*config.ClientData   `json:"clients,omitempty"`
					Endpoints       map[string]string      `json:"endpoints,omitempty"`
				}{
					DefaultClientID: "user-client",
					Clients: []*config.ClientData{{
						ID:   "user-client",
						Name: "User Client",
					}},
				}

				currentJSON, _ := json.Marshal(currentConfigRaw)
				userJSON, _ := json.Marshal(userConfigRaw)
				
				env.WithDirectory("/home/testuser/project/.eryph").
					WithDirectory("/home/testuser/project/.eryph/private").
					WithDirectory("/home/testuser/.eryph").
					WithDirectory("/home/testuser/.eryph/private").
					WithFile("/home/testuser/project/.eryph/default.config", currentJSON).
					WithFile("/home/testuser/project/.eryph/private/current-client.key", privateKeyData).
					WithFile("/home/testuser/.eryph/default.config", userJSON).
					WithFile("/home/testuser/.eryph/private/user-client.key", privateKeyData)
			},
			configName:     "default",
			expectedClient: "current-client",
			expectedConfig: "default",
		},
		{
			name: "user_home_fallback",
			setup: func(env *environment.TestEnvironment) {
				// Only user home config (no current directory) with string endpoints
				userConfigRaw := struct {
					DefaultClientID string                 `json:"defaultClientId,omitempty"`
					Clients         []*config.ClientData   `json:"clients,omitempty"`
					Endpoints       map[string]string      `json:"endpoints,omitempty"`
				}{
					DefaultClientID: "user-client",
					Clients: []*config.ClientData{{
						ID:   "user-client",
						Name: "User Client",
					}},
					Endpoints: map[string]string{
						"identity": "https://user.local",
					},
				}

				userJSON, _ := json.Marshal(userConfigRaw)
				env.WithDirectory("/home/testuser/.eryph").
					WithDirectory("/home/testuser/.eryph/private").
					WithFile("/home/testuser/.eryph/default.config", userJSON).
					WithFile("/home/testuser/.eryph/private/user-client.key", privateKeyData)
			},
			configName:     "default",
			expectedClient: "user-client",
			expectedConfig: "default",
		},
		{
			name: "system_fallback_windows",
			setup: func(env *environment.TestEnvironment) {
				// System config only (Windows)
				env.WithPlatform("windows").AsAdmin()
				
				systemConfigRaw := struct {
					DefaultClientID string                 `json:"defaultClientId,omitempty"`
					Clients         []*config.ClientData   `json:"clients,omitempty"`
					Endpoints       map[string]string      `json:"endpoints,omitempty"`
				}{
					DefaultClientID: "system-client",
					Clients: []*config.ClientData{{
						ID:   "system-client",
						Name: "System Client",
					}},
					Endpoints: map[string]string{
						"identity": "https://system.local",
					},
				}

				systemJSON, _ := json.Marshal(systemConfigRaw)
				env.WithDirectory("C:\\ProgramData\\eryph").
					WithDirectory("C:\\ProgramData\\eryph\\private").
					WithFile("C:\\ProgramData\\eryph\\default.config", systemJSON).
					WithFile("C:\\ProgramData\\eryph\\private\\system-client.key", privateKeyData)
			},
			configName:     "default",
			expectedClient: "system-client",
			expectedConfig: "default",
		},
		{
			name: "no_credentials_found",
			setup: func(env *environment.TestEnvironment) {
				// Empty environment - no config files
			},
			configName:    "default",
			wantErr:       true,
			errorContains: "no credentials found",
		},
		{
			name: "invalid_json_config",
			setup: func(env *environment.TestEnvironment) {
				// Invalid JSON in config file
				env.WithFile("/home/testuser/.eryph/default.config", []byte("invalid-json"))
			},
			configName:    "default",
			wantErr:       true,
			errorContains: "invalid character",
		},
		{
			name: "missing_private_key",
			setup: func(env *environment.TestEnvironment) {
				// Config exists but private key file is missing
				userConfig := &config.ClientConfig{
					DefaultClientID: "user-client",
					Clients: []*config.ClientData{{
						ID:   "user-client",
						Name: "User Client",
					}},
				}

				userJSON, _ := json.Marshal(userConfig)
				env.WithDirectory("/home/testuser/.eryph").
					WithDirectory("/home/testuser/.eryph/private").
					WithFile("/home/testuser/.eryph/default.config", userJSON)
				// NOTE: No private key file
			},
			configName:    "default",
			wantErr:       true,
			errorContains: "file not found",
		},
		{
			name: "system_client_not_admin",
			setup: func(env *environment.TestEnvironment) {
				// Windows system client requires admin but user is not admin
				env.WithPlatform("windows") // Not calling AsAdmin()
				
				systemConfig := &config.ClientConfig{
					DefaultClientID: "system-client",
					Clients: []*config.ClientData{{
						ID:   "system-client",
						Name: "System Client",
					}},
				}

				systemJSON, _ := json.Marshal(systemConfig)
				env.WithDirectory("C:\\ProgramData\\eryph").
					WithFile("C:\\ProgramData\\eryph\\default.config", systemJSON)
			},
			configName:    "default",
			wantErr:       true,
			errorContains: "started as admin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up test environment
			env := environment.NewTestEnvironment()
			if tt.setup != nil {
				tt.setup(env)
			}

			// Create logger
			logger := &noopLogger{}
			
			// Create credential lookup
			lookup := config.NewClientCredentialsLookup(env, logger)

			// Test credential discovery
			var creds *config.ClientCredentials
			var err error
			
			if tt.configName == "" {
				// Test automatic discovery (FindCredentials)
				creds = lookup.FindCredentials()
				if creds == nil && !tt.wantErr {
					t.Error("Expected credentials but got nil")
					return
				}
			} else {
				// Test specific config lookup
				creds = lookup.GetDefaultCredentials(tt.configName)
			}

			// Check error expectation
			if tt.wantErr {
				if err == nil && creds != nil {
					t.Error("Expected error but got credentials")
					return
				}
				if tt.errorContains != "" && err != nil {
					if !contains(err.Error(), tt.errorContains) {
						t.Errorf("Expected error to contain '%s', got: %v", tt.errorContains, err)
					}
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if creds == nil {
				t.Error("Expected credentials but got nil")
				return
			}

			// Validate credentials
			if creds.ID != tt.expectedClient {
				t.Errorf("Expected client ID '%s', got '%s'", tt.expectedClient, creds.ID)
			}
			
			if creds.Configuration != tt.expectedConfig {
				t.Errorf("Expected configuration '%s', got '%s'", tt.expectedConfig, creds.Configuration)
			}
			
			if len(creds.KeyPairData) == 0 {
				t.Error("Expected key pair data but got empty")
			}
			
			if creds.IdentityProvider == nil {
				t.Error("Expected identity provider but got nil")
			}

			t.Logf("Successfully discovered credentials for client: %s (config: %s)", creds.ID, creds.Configuration)
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && s != substr && (s == substr || len(s) >= len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestAutomaticCredentialDiscovery tests the FindCredentials method that tries multiple configs.
func TestAutomaticCredentialDiscovery(t *testing.T) {
	// Create test private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate test private key: %v", err)
	}

	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY", 
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)

	tests := []struct {
		name           string
		setupEnv       func(*environment.TestEnvironment) 
		expectedClient string
		expectedConfig string
		wantErr        bool
	}{
		{
			name: "finds_default_config",
			setupEnv: func(env *environment.TestEnvironment) {
				// Set up default config with string endpoints
				defaultConfigRaw := struct {
					DefaultClientID string                 `json:"defaultClientId,omitempty"`
					Clients         []*config.ClientData   `json:"clients,omitempty"`
					Endpoints       map[string]string      `json:"endpoints,omitempty"`
				}{
					DefaultClientID: "default-client",
					Clients: []*config.ClientData{{
						ID:   "default-client",
						Name: "Default Client",
					}},
					Endpoints: map[string]string{
						"identity": "https://default.local",
					},
				}

				defaultJSON, _ := json.Marshal(defaultConfigRaw)
				env.WithDirectory("/home/testuser/.eryph").
					WithDirectory("/home/testuser/.eryph/private").
					WithFile("/home/testuser/.eryph/default.config", defaultJSON).
					WithFile("/home/testuser/.eryph/private/default-client.key", privateKeyData)
			},
			expectedClient: "default-client",
			expectedConfig: "default",
		},
		{
			name: "falls_back_to_zero_on_windows",
			setupEnv: func(env *environment.TestEnvironment) {
				// Set up environment as Windows with eryph-zero running (requires admin)
				env.WithPlatform("windows").AsAdmin().
					WithRunningProcess(4788, "eryph-zero")
				
				// Create zero runtime file (lock file)
				runtimeInfo := &environment.RuntimeInfo{
					ProcessName: "eryph-zero",
					ProcessID:   4788,
					Endpoints: map[string]string{
						"identity": "https://localhost:50820/identity",
						"compute":  "https://localhost:50820/compute",
					},
				}
				
				// Create the lock file as JSON content and set runtime info
				lockFileJSON, _ := json.Marshal(runtimeInfo)
				env.WithFile("C:\\ProgramData\\eryph\\zero\\.lock", lockFileJSON).
					WithRuntimeInfo("C:\\ProgramData\\eryph\\zero\\.lock", runtimeInfo).
					WithSystemClient("localhost:50820", &environment.SystemClientInfo{
						ID:         "eryph-zero-client",
						PrivateKey: privateKeyData,
					})
			},
			expectedClient: "system-client",
			expectedConfig: "zero",
		},
		{
			name: "falls_back_to_local",
			setupEnv: func(env *environment.TestEnvironment) {
				// Only local config available with string endpoints
				localConfigRaw := struct {
					DefaultClientID string                 `json:"defaultClientId,omitempty"`
					Clients         []*config.ClientData   `json:"clients,omitempty"`
					Endpoints       map[string]string      `json:"endpoints,omitempty"`
				}{
					DefaultClientID: "local-client",
					Clients: []*config.ClientData{{
						ID:   "local-client",
						Name: "Local Client",
					}},
					Endpoints: map[string]string{
						"identity": "https://local.local",
					},
				}

				localJSON, _ := json.Marshal(localConfigRaw)
				env.WithDirectory("/home/testuser/.eryph").
					WithDirectory("/home/testuser/.eryph/private").
					WithFile("/home/testuser/.eryph/local.config", localJSON).
					WithFile("/home/testuser/.eryph/private/local-client.key", privateKeyData)
			},
			expectedClient: "local-client",
			expectedConfig: "local",
		},
		{
			name: "no_configs_found",
			setupEnv: func(env *environment.TestEnvironment) {
				// Empty environment
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			if tt.setupEnv != nil {
				tt.setupEnv(env)
			}
			
			logger := &noopLogger{}
			lookup := config.NewClientCredentialsLookup(env, logger)
			
			// Test automatic discovery
			creds := lookup.FindCredentials()
			
			if tt.wantErr {
				if creds != nil {
					t.Error("Expected nil credentials but got some")
				}
				return
			}

			if creds == nil {
				t.Error("Expected credentials but got nil")
				return
			}

			if creds.ID != tt.expectedClient {
				t.Errorf("Expected client ID '%s', got '%s'", tt.expectedClient, creds.ID)
			}
			
			if creds.Configuration != tt.expectedConfig {
				t.Errorf("Expected configuration '%s', got '%s'", tt.expectedConfig, creds.Configuration)
			}

			t.Logf("Successfully discovered credentials: client=%s, config=%s", creds.ID, creds.Configuration)
		})
	}
}