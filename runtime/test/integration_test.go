package test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"testing"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/runtime/config"
	"github.com/eryph-org/go-client/runtime/credentials"
	"github.com/eryph-org/go-client/runtime/environment"
	tlsconfig "github.com/eryph-org/go-client/runtime/tls"
)

// TestFlexibleAPIPatterns tests all the flexible API usage patterns.
func TestFlexibleAPIPatterns(t *testing.T) {
	ctx := context.Background()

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
		name     string
		setup    func(*environment.TestEnvironment)
		options  *compute.ClientOptions
		wantErr  bool
		checkErr func(error) bool
	}{
		{
			name: "fully_automatic_discovery",
			setup: func(env *environment.TestEnvironment) {
				// Set up default configuration with client
				defaultConfig := &config.Configuration{
					Name: "default",
					Endpoints: map[string]string{
						"identity": "https://identity.local",
						"compute":  "https://compute.local",
					},
					Clients: []config.Client{
						{
							ID:             "client-1",
							Name:           "Test Client",
							PrivateKeyFile: "client-1.pem",
						},
					},
				}
				
				configJSON, _ := json.Marshal(defaultConfig)
				env.WithFile("/home/testuser/.eryph/default.config", configJSON).
					WithFile("/home/testuser/.eryph/private/client-1.pem", privateKeyData)
			},
			options: &compute.ClientOptions{
				// No options - fully automatic
			},
			wantErr: false,
		},
		{
			name: "specific_client_by_id",
			setup: func(env *environment.TestEnvironment) {
				defaultConfig := &config.Configuration{
					Name: "default",
					Endpoints: map[string]string{
						"identity": "https://identity.local",
					},
					Clients: []config.Client{
						{
							ID:             "client-1",
							Name:           "Client 1",
							PrivateKeyFile: "client-1.pem",
						},
						{
							ID:             "client-2", 
							Name:           "Client 2",
							PrivateKeyFile: "client-2.pem",
						},
					},
				}
				
				configJSON, _ := json.Marshal(defaultConfig)
				env.WithFile("/home/testuser/.eryph/default.config", configJSON).
					WithFile("/home/testuser/.eryph/private/client-1.pem", privateKeyData).
					WithFile("/home/testuser/.eryph/private/client-2.pem", privateKeyData)
			},
			options: &compute.ClientOptions{
				ClientID: "client-2",
			},
			wantErr: false,
		},
		{
			name: "manual_credentials_auto_endpoint",
			setup: func(env *environment.TestEnvironment) {
				// Set up config for endpoint discovery only
				defaultConfig := &config.Configuration{
					Name: "default",
					Endpoints: map[string]string{
						"compute": "https://compute.discovered",
					},
				}
				
				configJSON, _ := json.Marshal(defaultConfig)
				env.WithFile("/home/testuser/.eryph/default.config", configJSON)
			},
			options: &compute.ClientOptions{
				Credentials: credentials.NewCredentials(
					"manual-client",
					privateKey,
					"https://identity.manual/connect/token",
				),
			},
			wantErr: false,
		},
		{
			name: "fully_manual",
			setup: func(env *environment.TestEnvironment) {
				// No config files needed
			},
			options: &compute.ClientOptions{
				Credentials: credentials.NewCredentials(
					"manual-client",
					privateKey,
					"https://identity.manual/connect/token",
				),
				ComputeEndpoint: "https://compute.manual/api",
				TLSConfig: &tlsconfig.Config{
					InsecureSkipVerify: true, // For testing
				},
			},
			wantErr: false,
		},
		{
			name: "zero_config_insecure",
			setup: func(env *environment.TestEnvironment) {
				// Zero config with fallback endpoints
			},
			options: &compute.ClientOptions{
				ConfigName: "zero",
				Credentials: credentials.NewCredentials(
					"zero-client",
					privateKey,
					"https://localhost:8080/connect/token",
				),
				TLSConfig: tlsconfig.NewInsecureConfig(),
			},
			wantErr: false,
		},
		{
			name: "missing_credentials_error",
			setup: func(env *environment.TestEnvironment) {
				// No config files
			},
			options: &compute.ClientOptions{
				// No credentials or discovery info
			},
			wantErr: true,
			checkErr: func(err error) bool {
				return fmt.Sprintf("%v", err) != ""
			},
		},
		{
			name: "missing_endpoint_error",
			setup: func(env *environment.TestEnvironment) {
				// Config with no endpoints
				defaultConfig := &config.Configuration{
					Name:      "default",
					Endpoints: map[string]string{}, // empty
				}
				
				configJSON, _ := json.Marshal(defaultConfig)
				env.WithFile("/home/testuser/.eryph/default.config", configJSON)
			},
			options: &compute.ClientOptions{
				Credentials: credentials.NewCredentials(
					"test-client",
					privateKey,
					"", // no token endpoint to derive from
				),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up test environment
			env := environment.NewTestEnvironment()
			if tt.setup != nil {
				tt.setup(env)
			}

			// Set environment in options
			if tt.options == nil {
				tt.options = &compute.ClientOptions{}
			}
			tt.options.Environment = env

			// Create client
			client, err := compute.NewClient(ctx, tt.options)

			// Check error expectation
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if tt.checkErr != nil && !tt.checkErr(err) {
					t.Errorf("error check failed: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Basic validation
			if client == nil {
				t.Error("client is nil")
				return
			}

			if client.GetEndpoint() == "" {
				t.Error("client endpoint is empty")
			}

			t.Logf("Successfully created client with endpoint: %s", client.GetEndpoint())
		})
	}
}

// TestCredentialDiscoveryHierarchy tests the configuration hierarchy.
func TestCredentialDiscoveryHierarchy(t *testing.T) {
	
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY", 
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyData := pem.EncodeToMemory(privateKeyPEM)

	tests := []struct {
		name           string
		setupEnv       func(*environment.TestEnvironment)
		options        *compute.ClientOptions
		expectedClient string
		expectedConfig string
	}{
		{
			name: "current_directory_wins",
			setupEnv: func(env *environment.TestEnvironment) {
				// Current directory config
				currentConfig := &config.Configuration{
					Name: "default",
					Endpoints: map[string]string{"identity": "https://current.local"},
					Clients: []config.Client{{
						ID: "current-client", Name: "Current", PrivateKeyFile: "current-client.pem",
					}},
				}
				
				// User home config  
				userConfig := &config.Configuration{
					Name: "default",
					Endpoints: map[string]string{"identity": "https://user.local"},
					Clients: []config.Client{{
						ID: "user-client", Name: "User", PrivateKeyFile: "user-client.pem", 
					}},
				}

				currentJSON, _ := json.Marshal(currentConfig)
				userJSON, _ := json.Marshal(userConfig)
				
				env.WithFile("/home/testuser/project/.eryph/default.config", currentJSON).
					WithFile("/home/testuser/project/.eryph/private/current-client.pem", privateKeyData).
					WithFile("/home/testuser/.eryph/default.config", userJSON).
					WithFile("/home/testuser/.eryph/private/user-client.pem", privateKeyData)
			},
			options: &compute.ClientOptions{},
			expectedClient: "current-client",
		},
		{
			name: "user_home_fallback",
			setupEnv: func(env *environment.TestEnvironment) {
				// Only user home config
				userConfig := &config.Configuration{
					Name: "default",
					Endpoints: map[string]string{"identity": "https://user.local"},
					Clients: []config.Client{{
						ID: "user-client", Name: "User", PrivateKeyFile: "user-client.pem",
					}},
				}

				userJSON, _ := json.Marshal(userConfig)
				env.WithFile("/home/testuser/.eryph/default.config", userJSON).
					WithFile("/home/testuser/.eryph/private/user-client.pem", privateKeyData)
			},
			options: &compute.ClientOptions{},
			expectedClient: "user-client", 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			tt.setupEnv(env)
			
			tt.options.Environment = env
			
			// We can't easily test the actual client creation since we'd need a real server
			// But we can test the credential discovery part
			lookup := credentials.NewLookup(env, nil, nil)
			
			creds, err := lookup.FindCredentials()
			if err != nil {
				t.Fatalf("credential discovery failed: %v", err)
			}

			if creds.ClientID != tt.expectedClient {
				t.Errorf("expected client %s, got %s", tt.expectedClient, creds.ClientID)
			}

			t.Logf("Successfully discovered client: %s", creds.ClientID)
		})
	}
}