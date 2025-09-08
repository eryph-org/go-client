package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"github.com/eryph-org/go-client/runtime/environment"
)

func TestNewClientCredentialsLookup(t *testing.T) {
	env := environment.NewTestEnvironment()
	logger := &testLogger{}
	
	lookup := NewClientCredentialsLookup(env, logger)
	
	if lookup == nil {
		t.Fatal("Expected non-nil ClientCredentialsLookup")
	}
	
	if lookup.environment != env {
		t.Error("Expected environment to be set correctly")
	}
	
	if lookup.logger != logger {
		t.Error("Expected logger to be set correctly") 
	}
}

func TestFindCredentials(t *testing.T) {
	tests := []struct {
		name               string
		platform          string
		setupConfigs      map[string]*ClientConfig
		setupSystemClient *environment.SystemClientInfo
		expectedConfig    string
	}{
		{
			name:     "Windows with zero config",
			platform: "windows",
			setupConfigs: map[string]*ClientConfig{
				"zero": {
					DefaultClientID: "zero-client",
					Clients: []*ClientData{{
						ID:   "zero-client",
						Name: "zero-client",
					}},
					Endpoints: map[string]*url.URL{
						"identity": mustParseURL("https://localhost:50820/identity"),
						"compute":  mustParseURL("https://localhost:50820/compute"),
					},
				},
			},
			setupSystemClient: &environment.SystemClientInfo{
				ID:         "system-client",
				PrivateKey: []byte("-----BEGIN RSA PRIVATE KEY-----\ntest\n-----END RSA PRIVATE KEY-----"),
			},
			expectedConfig: "zero",
		},
		{
			name:     "Linux with local config",
			platform: "linux",
			setupConfigs: map[string]*ClientConfig{
				"local": {
					DefaultClientID: "local-client",
					Clients: []*ClientData{{
						ID:   "local-client",
						Name: "local-client",
					}},
					Endpoints: map[string]*url.URL{
						"identity": mustParseURL("https://localhost:50820/identity"),
						"compute":  mustParseURL("https://localhost:50820/compute"),
					},
				},
			},
			expectedConfig: "local",
		},
		{
			name:           "No configs available",
			platform:       "windows",
			setupConfigs:   map[string]*ClientConfig{},
			expectedConfig: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			env.SetPlatform(tt.platform)
			
			// Setup test configs
			for configName, config := range tt.setupConfigs {
				setupTestConfig(env, configName, config)
			}
			
			// Setup system client if provided
			if tt.setupSystemClient != nil {
				env.SetSystemClientInfo("zero", "https://localhost:50820/identity", tt.setupSystemClient)
				// Set as admin for system client access
				env.AsAdmin()
				
				// Set up mock lock file for running eryph-zero
				lockFileContent := `{"processName":"eryph-zero","processId":4788,"endpoints":{"base":"https://localhost:50820/","identity":"https://localhost:50820/identity","compute":"https://localhost:50820/compute"}}`
				if env.Platform() == "windows" {
					lockFilePath := env.Join("C:", "ProgramData", "eryph", "zero", ".lock")
					env.WithFileString(lockFilePath, lockFileContent)
					// Mock running process
					env.WithRunningProcess(4788, "eryph-zero")
				}
			}
			
			logger := &testLogger{}
			lookup := NewClientCredentialsLookup(env, logger)
			
			creds := lookup.FindCredentials()
			
			if tt.expectedConfig == "" {
				if creds != nil {
					t.Errorf("Expected no credentials, got %+v", creds)
				}
			} else {
				if creds == nil {
					t.Fatal("Expected credentials, got nil")
				}
				if creds.Configuration != tt.expectedConfig {
					t.Errorf("Expected config %s, got %s", tt.expectedConfig, creds.Configuration)
				}
			}
		})
	}
}

func TestGetDefaultCredentials(t *testing.T) {
	tests := []struct {
		name         string
		configName   string
		setupConfig  *ClientConfig
		expectedID   string
		shouldBeNil  bool
	}{
		{
			name:       "Valid default config",
			configName: "default",
			setupConfig: &ClientConfig{
				DefaultClientID: "default-client",
				Clients: []*ClientData{{
					ID:   "default-client",
					Name: "default-client",
				}},
				Endpoints: map[string]*url.URL{
					"identity": mustParseURL("https://localhost:50820/identity"),
					"compute":  mustParseURL("https://localhost:50820/compute"),
				},
			},
			expectedID: "default-client",
		},
		{
			name:        "Non-existent config",
			configName:  "nonexistent", 
			shouldBeNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			
			if tt.setupConfig != nil {
				setupTestConfig(env, tt.configName, tt.setupConfig)
			}
			
			logger := &testLogger{}
			lookup := NewClientCredentialsLookup(env, logger)
			
			creds := lookup.GetDefaultCredentials(tt.configName)
			
			if tt.shouldBeNil {
				if creds != nil {
					t.Errorf("Expected nil credentials, got %+v", creds)
				}
			} else {
				if creds == nil {
					t.Fatal("Expected credentials, got nil")
				}
				if creds.ID != tt.expectedID {
					t.Errorf("Expected ID %s, got %s", tt.expectedID, creds.ID)
				}
				if creds.Configuration != tt.configName {
					t.Errorf("Expected config %s, got %s", tt.configName, creds.Configuration)
				}
			}
		})
	}
}

func TestGetSystemClientCredentials(t *testing.T) {
	tests := []struct {
		name               string
		platform          string
		configName        string
		setupSystemClient *environment.SystemClientInfo
		expectError       bool
		expectedID        string
	}{
		{
			name:       "Windows with valid system client",
			platform:   "windows",
			configName: "zero",
			setupSystemClient: &environment.SystemClientInfo{
				ID:         "system-client",
				PrivateKey: []byte("-----BEGIN RSA PRIVATE KEY-----\ntest\n-----END RSA PRIVATE KEY-----"),
				TokenEndpoint: "https://localhost:50820/identity/connect/token",
				Endpoints: map[string]string{
					"identity": "https://localhost:50820/identity",
					"compute":  "https://localhost:50820/compute",
				},
			},
			expectedID: "system-client",
		},
		{
			name:        "Linux (not supported)",
			platform:    "linux",
			configName:  "zero",
			expectError: true,
		},
		{
			name:       "Windows without system client",
			platform:   "windows", 
			configName: "zero",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			env.SetPlatform(tt.platform)
			
			if tt.setupSystemClient != nil {
				env.SetSystemClientInfo("zero", "https://localhost:50820/identity", tt.setupSystemClient)
				// Set as admin for system client access
				env.AsAdmin()
				
				// Set up mock lock file for running eryph-zero
				lockFileContent := `{"processName":"eryph-zero","processId":4788,"endpoints":{"base":"https://localhost:50820/","identity":"https://localhost:50820/identity","compute":"https://localhost:50820/compute"}}`
				if env.Platform() == "windows" {
					lockFilePath := env.Join("C:", "ProgramData", "eryph", "zero", ".lock")
					env.WithFileString(lockFilePath, lockFileContent)
					// Mock running process
					env.WithRunningProcess(4788, "eryph-zero")
				}
			}
			
			logger := &testLogger{}
			lookup := NewClientCredentialsLookup(env, logger)
			
			creds, err := lookup.GetSystemClientCredentials(tt.configName)
			
			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				if creds == nil {
					t.Fatal("Expected credentials, got nil")
				}
				if creds.ID != tt.expectedID {
					t.Errorf("Expected ID %s, got %s", tt.expectedID, creds.ID)
				}
			}
		})
	}
}

func TestGetCredentialsByClientName(t *testing.T) {
	tests := []struct {
		name         string
		clientName   string
		configName   string
		setupConfig  *ClientConfig
		expectedID   string
		shouldBeNil  bool
	}{
		{
			name:       "Valid client name",
			clientName: "test-client",
			configName: "default",
			setupConfig: &ClientConfig{
				DefaultClientID: "default-client",
				Clients: []*ClientData{
					{
						ID:   "test-client",
						Name: "test-client",
					},
					{
						ID:   "other-client", 
						Name: "other-client",
					},
				},
				Endpoints: map[string]*url.URL{
					"identity": mustParseURL("https://localhost:50820/identity"),
					"compute":  mustParseURL("https://localhost:50820/compute"),
				},
			},
			expectedID: "test-client",
		},
		{
			name:        "Empty client name",
			clientName:  "",
			configName:  "default",
			shouldBeNil: true,
		},
		{
			name:       "Non-existent client",
			clientName: "nonexistent-client",
			configName: "default",
			setupConfig: &ClientConfig{
				DefaultClientID: "default-client",
				Clients: []*ClientData{{
					ID:   "default-client",
					Name: "default-client",
				}},
				Endpoints: map[string]*url.URL{
					"identity": mustParseURL("https://localhost:50820/identity"),
				},
			},
			shouldBeNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			
			if tt.setupConfig != nil {
				setupTestConfig(env, tt.configName, tt.setupConfig)
			}
			
			logger := &testLogger{}
			lookup := NewClientCredentialsLookup(env, logger)
			
			creds := lookup.GetCredentialsByClientName(tt.clientName, tt.configName)
			
			if tt.shouldBeNil {
				if creds != nil {
					t.Errorf("Expected nil credentials, got %+v", creds)
				}
			} else {
				if creds == nil {
					t.Fatal("Expected credentials, got nil")
				}
				if creds.ID != tt.expectedID {
					t.Errorf("Expected ID %s, got %s", tt.expectedID, creds.ID)
				}
			}
		})
	}
}

func TestGetCredentialsByClientId(t *testing.T) {
	tests := []struct {
		name         string
		clientID     string
		configName   string
		setupConfig  *ClientConfig
		expectedID   string
		shouldBeNil  bool
	}{
		{
			name:       "Valid client ID",
			clientID:   "test-client-id",
			configName: "default",
			setupConfig: &ClientConfig{
				DefaultClientID: "default-client",
				Clients: []*ClientData{
					{
						ID:   "test-client-id",
						Name: "test-client",
					},
					{
						ID:   "other-client-id", 
						Name: "other-client",
					},
				},
				Endpoints: map[string]*url.URL{
					"identity": mustParseURL("https://localhost:50820/identity"),
					"compute":  mustParseURL("https://localhost:50820/compute"),
				},
			},
			expectedID: "test-client-id",
		},
		{
			name:        "Empty client ID",
			clientID:    "",
			configName:  "default",
			shouldBeNil: true,
		},
		{
			name:       "Non-existent client ID",
			clientID:   "nonexistent-id",
			configName: "default",
			setupConfig: &ClientConfig{
				DefaultClientID: "default-client",
				Clients: []*ClientData{{
					ID:   "default-client",
					Name: "default-client",
				}},
				Endpoints: map[string]*url.URL{
					"identity": mustParseURL("https://localhost:50820/identity"),
				},
			},
			shouldBeNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := environment.NewTestEnvironment()
			
			if tt.setupConfig != nil {
				setupTestConfig(env, tt.configName, tt.setupConfig)
			}
			
			logger := &testLogger{}
			lookup := NewClientCredentialsLookup(env, logger)
			
			creds := lookup.GetCredentialsByClientId(tt.clientID, tt.configName)
			
			if tt.shouldBeNil {
				if creds != nil {
					t.Errorf("Expected nil credentials, got %+v", creds)
				}
			} else {
				if creds == nil {
					t.Fatal("Expected credentials, got nil")
				}
				if creds.ID != tt.expectedID {
					t.Errorf("Expected ID %s, got %s", tt.expectedID, creds.ID)
				}
			}
		})
	}
}

func TestNewClientData(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		clientName string
		expected *ClientData
	}{
		{
			name:       "Valid client data",
			id:         "test-id",
			clientName: "test-name",
			expected: &ClientData{
				ID:   "test-id",
				Name: "test-name",
			},
		},
		{
			name:       "Empty values",
			id:         "",
			clientName: "",
			expected: &ClientData{
				ID:   "",
				Name: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewClientData(tt.id, tt.clientName)
			
			if result.ID != tt.expected.ID {
				t.Errorf("Expected ID %s, got %s", tt.expected.ID, result.ID)
			}
			if result.Name != tt.expected.Name {
				t.Errorf("Expected Name %s, got %s", tt.expected.Name, result.Name)
			}
		})
	}
}

func TestConfigStoreErrorPaths(t *testing.T) {
	t.Run("Config store with no endpoints", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		config := &ClientConfig{
			DefaultClientID: "test-client",
			Clients: []*ClientData{{
				ID:   "test-client",
				Name: "test-client",
			}},
			// No endpoints - should cause empty result
		}
		setupTestConfig(env, "test", config)
		
		store := GetStore(UserHome, env, "test")
		endpoints := store.Endpoints()
		
		if len(endpoints) != 0 {
			t.Errorf("Expected empty endpoints, got %d", len(endpoints))
		}
	})
	
	t.Run("Config store with no clients", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		config := &ClientConfig{
			DefaultClientID: "test-client",
			// No clients - should return empty slice
		}
		setupTestConfig(env, "test", config)
		
		store := GetStore(UserHome, env, "test")
		clients := store.GetClients()
		
		if len(clients) != 0 {
			t.Errorf("Expected empty clients, got %d", len(clients))
		}
	})
	
	t.Run("Config store with missing private key file", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		config := &ClientConfig{
			Clients: []*ClientData{{
				ID:   "test-client",
				Name: "test-client",
			}},
		}
		// Setup config but don't create private key file
		store := GetStore(UserHome, env, "test")
		storePath := store.StorePath()
		env.WithDirectory(storePath)
		configFilePath := env.Join(storePath, "test.config")
		configJSON := marshalTestConfig(config)
		env.WithFileString(configFilePath, string(configJSON))
		// Note: No private key file created
		
		clients := store.GetClients()
		if len(clients) == 0 {
			t.Fatal("Expected at least one client")
		}
		
		// Should return empty credentials when private key missing
		creds, err := store.GetClientCredentials(clients, nil)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if len(creds) != 0 {
			t.Errorf("Expected empty credentials due to missing private key, got %d", len(creds))
		}
	})
}

func TestFindCredentialsWithConfigsEdgeCases(t *testing.T) {
	t.Run("Some configs fail, others succeed", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("linux")
		
		// Set up a good config
		goodConfig := &ClientConfig{
			DefaultClientID: "good-client",
			Clients: []*ClientData{{
				ID:   "good-client",
				Name: "good-client",
			}},
			Endpoints: map[string]*url.URL{
				"identity": mustParseURL("https://localhost:50820/identity"),
			},
		}
		setupTestConfig(env, "good", goodConfig)
		
		logger := &testLogger{}
		lookup := NewClientCredentialsLookup(env, logger)
		
		// Try to find credentials where first config fails but second succeeds
		creds := lookup.FindCredentialsWithConfigs("nonexistent", "good")
		
		if creds == nil {
			t.Fatal("Expected to find credentials from good config")
		}
		if creds.Configuration != "good" {
			t.Errorf("Expected config 'good', got %s", creds.Configuration)
		}
	})
}

func TestSystemClientCredentialsErrorPaths(t *testing.T) {
	t.Run("Empty config name defaults to local", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("linux")
		
		logger := &testLogger{}
		lookup := NewClientCredentialsLookup(env, logger)
		
		// Should default to "local" and fail on Linux without setup
		_, err := lookup.GetSystemClientCredentials("")
		if err == nil {
			t.Error("Expected error for local config without setup")
		}
	})
	
	t.Run("Unsupported config for system client", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("linux")
		
		logger := &testLogger{}
		lookup := NewClientCredentialsLookup(env, logger)
		
		_, err := lookup.GetSystemClientCredentials("unsupported")
		if err == nil {
			t.Error("Expected error for unsupported config")
		}
		expectedMsg := "The system client is not supported for configuration 'unsupported'"
		if err.Error() != expectedMsg {
			t.Errorf("Expected error %q, got %q", expectedMsg, err.Error())
		}
	})
	
	t.Run("Unsupported platform", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("darwin") // Unsupported platform
		
		logger := &testLogger{}
		lookup := NewClientCredentialsLookup(env, logger)
		
		_, err := lookup.GetSystemClientCredentials("zero")
		if err == nil {
			t.Error("Expected error for unsupported platform")
		}
	})
	
	t.Run("Zero config on non-Windows", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("linux")
		
		logger := &testLogger{}
		lookup := NewClientCredentialsLookup(env, logger)
		
		_, err := lookup.GetSystemClientCredentials("zero")
		if err == nil {
			t.Error("Expected error for zero config on Linux")
		}
		expectedMsg := "The system client for eryph zero exists only on Windows"
		if err.Error() != expectedMsg {
			t.Errorf("Expected error %q, got %q", expectedMsg, err.Error())
		}
	})
}

func TestGetStoreErrorPaths(t *testing.T) {
	t.Run("Unknown location", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		
		// Test with invalid location (cast to avoid compile error)
		store := GetStore(ConfigStoreLocation(999), env, "test")
		
		if store != nil {
			t.Error("Expected nil store for unknown location")
		}
	})
}

func TestConfigStoresReaderEdgeCases(t *testing.T) {
	t.Run("GetClientByName", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		config := &ClientConfig{
			Clients: []*ClientData{
				{ID: "client1", Name: "first-client"},
				{ID: "client2", Name: "second-client"},
			},
		}
		setupTestConfig(env, "test", config)
		
		logger := &testLogger{}
		reader := NewConfigStoresReader(env, logger, "test")
		
		// Test finding existing client by name
		client := reader.GetClientByName("first-client")
		if client == nil {
			t.Fatal("Expected to find client by name")
		}
		if client.ID != "client1" {
			t.Errorf("Expected client ID 'client1', got %s", client.ID)
		}
		
		// Test non-existent client name
		client = reader.GetClientByName("nonexistent")
		if client != nil {
			t.Errorf("Expected nil for nonexistent client, got %+v", client)
		}
	})
	
	t.Run("GetClientCredentials with error", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		
		logger := &testLogger{}
		reader := NewConfigStoresReader(env, logger, "nonexistent")
		
		// Should return error when no config exists
		creds, err := reader.GetClientCredentials("any-client")
		if err == nil {
			t.Error("Expected error for nonexistent config")
		}
		if creds != nil {
			t.Errorf("Expected nil credentials, got %+v", creds)
		}
	})
	
	t.Run("GetClientCredentials with missing endpoint", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		config := &ClientConfig{
			Clients: []*ClientData{{
				ID:   "test-client",
				Name: "test-client",
			}},
			// No endpoints - should fail
		}
		setupTestConfig(env, "test", config)
		
		logger := &testLogger{}
		reader := NewConfigStoresReader(env, logger, "test")
		
		creds, err := reader.GetClientCredentials("test-client")
		if err == nil {
			t.Error("Expected error for missing endpoint")
		}
		if creds != nil {
			t.Errorf("Expected nil credentials, got %+v", creds)
		}
	})
}

func TestEndpointLookupEdgeCases(t *testing.T) {
	t.Run("GetEndpoint with empty config", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		logger := &testLogger{}
		lookup := NewEndpointLookup(env, logger)
		
		endpoint := lookup.GetEndpoint("compute", "")
		if endpoint != nil {
			t.Errorf("Expected nil endpoint for empty config, got %+v", endpoint)
		}
	})
	
	t.Run("GetEndpoint from config files", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		config := &ClientConfig{
			Endpoints: map[string]*url.URL{
				"compute": mustParseURL("https://test.example.com/compute"),
			},
		}
		setupTestConfig(env, "test", config)
		
		logger := &testLogger{}
		lookup := NewEndpointLookup(env, logger)
		
		endpoint := lookup.GetEndpoint("compute", "test")
		if endpoint == nil {
			t.Fatal("Expected to find compute endpoint")
		}
		if endpoint.String() != "https://test.example.com/compute" {
			t.Errorf("Expected compute endpoint URL, got %s", endpoint.String())
		}
	})
	
	t.Run("GetEndpoint from local runtime", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("windows")
		
		// Set up mock runtime with endpoints
		lockFileContent := `{"processName":"eryph-identity","processId":1234,"endpoints":{"identity":"https://runtime.example.com/identity","compute":"https://runtime.example.com/compute"}}`
		lockFilePath := env.Join("C:", "ProgramData", "eryph", "identity", ".lock")
		env.WithFileString(lockFilePath, lockFileContent)
		env.WithRunningProcess(1234, "eryph-identity")
		
		logger := &testLogger{}
		lookup := NewEndpointLookup(env, logger)
		
		endpoint := lookup.GetEndpoint("compute", "local")
		if endpoint == nil {
			t.Fatal("Expected to find runtime compute endpoint")
		}
		if endpoint.String() != "https://runtime.example.com/compute" {
			t.Errorf("Expected runtime compute endpoint URL, got %s", endpoint.String())
		}
	})
}

func TestLocalIdentityProviderInfoEdgeCases(t *testing.T) {
	t.Run("Process ID type handling", func(t *testing.T) {
		
		// Test different process ID formats
		testCases := []struct {
			name        string
			lockContent string
			expectRunning bool
		}{
			{
				name:        "Float process ID",
				lockContent: `{"processName":"test-proc","processId":1234.0,"endpoints":{}}`,
				expectRunning: false, // Process won't be found
			},
			{
				name:        "String process ID",
				lockContent: `{"processName":"test-proc","processId":"5678","endpoints":{}}`,
				expectRunning: false, // Process won't be found
			},
			{
				name:        "Invalid string process ID",
				lockContent: `{"processName":"test-proc","processId":"invalid","endpoints":{}}`,
				expectRunning: false,
			},
		}
		
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				env := environment.NewTestEnvironment()
				env.SetPlatform("windows")
				
				lockFilePath := env.Join("C:", "ProgramData", "eryph", "test", ".lock")
				env.WithFileString(lockFilePath, tc.lockContent)
				
				logger := &testLogger{}
				info := NewLocalIdentityProviderInfo(env, "test", logger)
				
				isRunning := info.IsRunning()
				if isRunning != tc.expectRunning {
					t.Errorf("Expected IsRunning=%v, got %v", tc.expectRunning, isRunning)
				}
			})
		}
	})
	
	t.Run("Empty identity provider name", func(t *testing.T) {
		env := environment.NewTestEnvironment()
		env.SetPlatform("windows")
		env.WithEnvVar("PROGRAMDATA", "C:\\ProgramData")
		logger := &testLogger{}
		
		// Should default to "identity"
		info := NewLocalIdentityProviderInfo(env, "", logger)
		
		// The info should use "identity" as default - construct path the same way the code does
		lockFilePath := env.Join("C:", "ProgramData", "eryph", "identity", ".lock")
		env.WithFileString(lockFilePath, `{"processName":"test","processId":123,"endpoints":{}}`)
		env.WithRunningProcess(123, "test")
		
		if !info.IsRunning() {
			t.Errorf("Expected IsRunning to work with default identity provider name. Lock file path: %s", lockFilePath)
		}
	})
}

// Helper functions for test setup

func setupTestConfig(env *environment.TestEnvironment, configName string, config *ClientConfig) {
	// Set up config in user home directory by default
	setupTestConfigAtLocation(env, configName, config, environment.UserHome)
}

func setupTestConfigAtLocation(env *environment.TestEnvironment, configName string, config *ClientConfig, location environment.ConfigStoreLocation) {
	// Create a store using GetStore to see what path it computes
	store := GetStore(ConfigStoreLocation(location), env, configName)
	storePath := store.StorePath()
	
	// Create the store directory
	env.WithDirectory(storePath)
	
	// Create the config file using environment-aware path joining
	configFilePath := env.Join(storePath, configName+".config")
	configJSON := marshalTestConfig(config)
	env.WithFileString(configFilePath, string(configJSON))
	
	// Add any client private key files
	if config.Clients != nil {
		privateDir := env.Join(storePath, "private")
		env.WithDirectory(privateDir)
		
		for _, client := range config.Clients {
			keyPath := env.Join(privateDir, client.ID+".key")
			env.WithFileString(keyPath, "-----BEGIN RSA PRIVATE KEY-----\ntest-private-key-data\n-----END RSA PRIVATE KEY-----")
		}
	}
}

func marshalTestConfig(config *ClientConfig) []byte {
	// Convert to the raw JSON structure that getSettings expects
	rawConfig := struct {
		DefaultClientID string                 `json:"defaultClientId,omitempty"`
		Clients         []*ClientData          `json:"clients,omitempty"`
		Endpoints       map[string]string      `json:"endpoints,omitempty"`
	}{
		DefaultClientID: config.DefaultClientID,
		Clients:         config.Clients,
		Endpoints:       make(map[string]string),
	}
	
	// Convert URL endpoints to strings
	if config.Endpoints != nil {
		for key, url := range config.Endpoints {
			rawConfig.Endpoints[key] = url.String()
		}
	}
	
	data, err := json.Marshal(rawConfig)
	if err != nil {
		panic(fmt.Sprintf("Failed to marshal config: %v", err))
	}
	return data
}

// testLogger implements Logger interface for testing
type testLogger struct {
	messages []string
}

func (l *testLogger) Debug(msg string, args ...any) {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	l.messages = append(l.messages, "DEBUG: "+msg)
}

func (l *testLogger) Info(msg string, args ...any) {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	l.messages = append(l.messages, "INFO: "+msg)
}

func (l *testLogger) Warn(msg string, args ...any) {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	l.messages = append(l.messages, "WARN: "+msg)
}

func (l *testLogger) Error(msg string, args ...any) {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	l.messages = append(l.messages, "ERROR: "+msg)
}

func TestAdditionalCoveragePaths(t *testing.T) {
	env := environment.NewTestEnvironment()
	logger := &testLogger{}
	lookup := NewClientCredentialsLookup(env, logger)
	
	// Test FindCredentialsWithConfigs with system client fallback
	t.Run("FindCredentialsWithConfigs system client fallback", func(t *testing.T) {
		env.SetPlatform("windows")
		env.WithEnvVar("PROGRAMDATA", "C:\\ProgramData")
		env.AsAdmin() // System client requires admin privileges
		
		// Create a config that has no default client but has system client
		config := &ClientConfig{
			Endpoints: map[string]*url.URL{
				"identity": mustParseURL("https://test.example.com"),
			},
			Clients: []*ClientData{}, // No clients
		}
		
		setupTestConfig(env, "zero", config)
		
		// Setup system client and runtime lock file for identity provider discovery
		env.WithSystemClient("zero", &environment.SystemClientInfo{
			ID:            "system-client-id",
			PrivateKey:    []byte("system-private-key"),
			TokenEndpoint: "https://test.example.com/connect/token",
			Endpoints:     map[string]string{"identity": "https://test.example.com"},
		})
		
		// Also need to setup the runtime lock file for identity provider discovery
		lockFilePath := env.Join("C:", "ProgramData", "eryph", "zero", ".lock")
		env.WithFileString(lockFilePath, `{"processName":"eryph-zero","processId":123,"endpoints":{"identity":"https://test.example.com"}}`)
		env.WithRunningProcess(123, "eryph-zero")
		
		credentials := lookup.FindCredentialsWithConfigs("zero")
		if credentials == nil {
			t.Error("Expected credentials from system client fallback")
		} else if credentials.ID != "system-client" {
			t.Errorf("Expected system-client, got %s", credentials.ID)
		}
	})
	
	// Test GetDefaultCredentials with empty config name
	t.Run("GetDefaultCredentials with empty config name", func(t *testing.T) {
		env.SetPlatform("linux")
		
		// Create default config
		config := &ClientConfig{
			DefaultClientID: "default-client",
			Endpoints: map[string]*url.URL{
				"identity": mustParseURL("https://test.example.com"),
			},
			Clients: []*ClientData{
				{ID: "default-client", Name: "Test Client"},
			},
		}
		
		setupTestConfig(env, "default", config)
		
		// Call with empty config name - should default to "default"
		credentials := lookup.GetDefaultCredentials("")
		if credentials == nil {
			t.Error("Expected credentials with empty config name defaulting to 'default'")
		}
	})
	
	// Test config store edge cases
	t.Run("ConfigStore with no endpoints but endpoints called", func(t *testing.T) {
		env.SetPlatform("linux")
		
		// Create config with no endpoints
		config := &ClientConfig{}
		setupTestConfig(env, "test", config)
		
		store := GetStore(UserHome, env, "test")
		endpoints := store.Endpoints()
		
		if len(endpoints) != 0 {
			t.Errorf("Expected empty endpoints, got %d", len(endpoints))
		}
	})
	
	// Test config store with malformed JSON
	t.Run("ConfigStore with malformed JSON", func(t *testing.T) {
		env.SetPlatform("linux")
		
		// Create config file with malformed JSON
		store := GetStore(UserHome, env, "malformed")
		env.WithDirectory(store.StorePath())
		env.WithFileString(store.StorePath()+"/malformed.config", `{"invalid json`)
		
		// Should handle malformed JSON gracefully
		endpoints := store.Endpoints()
		if len(endpoints) != 0 {
			t.Errorf("Expected empty endpoints for malformed JSON, got %d", len(endpoints))
		}
		
		clients := store.GetClients()
		if len(clients) != 0 {
			t.Errorf("Expected empty clients for malformed JSON, got %d", len(clients))
		}
	})
	
	// Test LocalIdentityProviderInfo error paths
	t.Run("LocalIdentityProviderInfo error cases", func(t *testing.T) {
		env.SetPlatform("windows")
		env.WithEnvVar("PROGRAMDATA", "C:\\ProgramData")
		logger := &testLogger{}
		info := NewLocalIdentityProviderInfo(env, "test", logger)
		
		// Test GetSystemClientPrivateKey without identity endpoint
		lockFilePath := env.Join("C:", "ProgramData", "eryph", "test", ".lock")
		env.WithFileString(lockFilePath, `{"processName":"test","processId":123,"endpoints":{"compute":"http://test"}}`) // No identity endpoint
		env.WithRunningProcess(123, "test")
		
		_, err := info.GetSystemClientPrivateKey()
		if err == nil {
			t.Error("Expected error when no identity endpoint")
		}
		
		// Test with invalid endpoint URL - use a truly invalid URL
		env.WithFileString(lockFilePath, `{"processName":"test","processId":123,"endpoints":{"identity":"://invalid"}}`)
		
		endpoints := info.Endpoints()
		if len(endpoints) != 0 {
			t.Errorf("Expected no endpoints for invalid URL, got %d", len(endpoints))
		}
	})
}

// Helper function to parse URLs in tests
func mustParseURL(rawurl string) *url.URL {
	u, err := url.Parse(rawurl)
	if err != nil {
		panic(err)
	}
	return u
}