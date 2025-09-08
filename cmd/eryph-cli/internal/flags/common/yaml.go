package common

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// readConfigInput reads configuration from file or stdin
func ReadConfigInput(configFile string, useStdin bool) ([]byte, error) {
	if useStdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("failed to read from stdin: %w", err)
		}
		return data, nil
	}

	if configFile == "" {
		return nil, fmt.Errorf("configuration file path is required")
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file '%s': %w", configFile, err)
	}
	return data, nil
}

// ParseConfigToMap parses YAML or JSON configuration directly into a map
func ParseConfigToMap(data []byte) (map[string]interface{}, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("configuration cannot be empty")
	}
	
	content := strings.TrimSpace(string(data))
	var config map[string]interface{}
	
	if strings.HasPrefix(content, "{") && strings.HasSuffix(content, "}") {
		// JSON format
		err := json.Unmarshal(data, &config)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON configuration: %w", err)
		}
	} else {
		// YAML format (default)
		err := yaml.Unmarshal(data, &config)
		if err != nil {
			return nil, fmt.Errorf("failed to parse YAML configuration: %w", err)
		}
	}
	
	return config, nil
}

// ParseConfigToInterface parses YAML or JSON configuration into interface{} for API requests
func ParseConfigToInterface(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("configuration cannot be empty")
	}
	
	content := strings.TrimSpace(string(data))
	var config interface{}
	
	if strings.HasPrefix(content, "{") && strings.HasSuffix(content, "}") {
		// JSON format
		err := json.Unmarshal(data, &config)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON configuration: %w", err)
		}
	} else {
		// YAML format (default)
		err := yaml.Unmarshal(data, &config)
		if err != nil {
			return nil, fmt.Errorf("failed to parse YAML configuration: %w", err)
		}
	}
	
	return config, nil
}