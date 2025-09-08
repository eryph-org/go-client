package catlets

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/compute_api"
	"github.com/eryph-org/go-client/runtime/permissions"
	"github.com/eryph-org/go-client/cmd/eryph-cli/internal/commands"
)

// createCmd represents the catlet create command
var createCmd = &cobra.Command{
	Use:   "create [INLINE-CONFIG]",
	Short: "Create a new catlet from configuration",
	Long: `Create a new catlet from configuration.

Supports multiple input modes:
1. Quick catlet creation with flags (like docker pull)
2. Inline YAML configuration as argument
3. Configuration file using --file flag
4. Configuration from stdin using --file -

Variable definitions in configuration will be populated from command-line flags, 
environment variables, or interactive prompts.`,
	Example: `  # Quick catlet creation (like docker pull)
  eryph-cli catlet create --parent dbosoft/ubuntu-22.04
  eryph-cli catlet create --parent dbosoft/ubuntu-22.04 --name my-server

  # Inline YAML configuration
  eryph-cli catlet create "parent: dbosoft/ubuntu-22.04"
  eryph-cli catlet create "parent: dbosoft/ubuntu-22.04\nname: my-server"

  # Create from configuration file
  eryph-cli catlet create --file catlet.yaml
  eryph-cli catlet create --file catlet.json

  # Create from stdin
  cat catlet.yaml | eryph-cli catlet create --file -
  echo "parent: dbosoft/ubuntu-22.04" | eryph-cli catlet create --file -

  # With variables from command line
  eryph-cli catlet create --file catlet.yaml --var name=web01 --var env=prod

  # Skip variable prompts (use defaults/provided values only)
  eryph-cli catlet create --file catlet.yaml --skip-variables-prompt`,
	Args:          cobra.MaximumNArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCatletCreate,
}

// Variable represents a configuration variable
type Variable struct {
	Name     string      `yaml:"name" json:"name"`
	Type     string      `yaml:"type,omitempty" json:"type,omitempty"`
	Required *bool       `yaml:"required,omitempty" json:"required,omitempty"`
	Secret   *bool       `yaml:"secret,omitempty" json:"secret,omitempty"`
	Value    interface{} `yaml:"value,omitempty" json:"value,omitempty"`
}


func init() {
	catletsCmd.AddCommand(createCmd)

	// Add common async flags
	commands.AddCommonAsyncFlags(createCmd)

	// Command-specific flags
	createCmd.Flags().String("file", "", "Configuration file path (use - for stdin)")
	createCmd.Flags().StringSlice("var", nil, "Set variable values (--var name=value)")
	createCmd.Flags().StringSlice("var-file", nil, "Load variables from file (JSON/YAML)")
	createCmd.Flags().String("name", "", "Catlet name (for quick creation or override)")
	createCmd.Flags().String("project", "", "Project name (for quick creation or override)")
	createCmd.Flags().String("parent", "", "Parent image for quick catlet creation")
	createCmd.Flags().Bool("skip-variables-prompt", false, "Skip interactive variable prompts")
	createCmd.Flags().Bool("validate-only", false, "Only validate configuration, don't create")
}

func runCatletCreate(cmd *cobra.Command, args []string) error {
	// Extract options
	opts := commands.ExtractCommonAsyncOptions(cmd)

	// Get flags
	fileFlag, _ := cmd.Flags().GetString("file")
	varSlice, _ := cmd.Flags().GetStringSlice("var")
	varFiles, _ := cmd.Flags().GetStringSlice("var-file")
	nameFlag, _ := cmd.Flags().GetString("name")
	projectFlag, _ := cmd.Flags().GetString("project")
	parentFlag, _ := cmd.Flags().GetString("parent")
	skipVarPrompt, _ := cmd.Flags().GetBool("skip-variables-prompt")
	validateOnly, _ := cmd.Flags().GetBool("validate-only")

	// Determine input mode and read configuration
	configData, err := determineAndReadConfig(args, fileFlag, parentFlag, nameFlag, projectFlag)
	if err != nil {
		return fmt.Errorf("failed to read configuration: %w", err)
	}
	
	// Parse configuration
	config, err := parseConfig(configData, "")
	if err != nil {
		return fmt.Errorf("failed to parse configuration: %w", err)
	}

	// Convert to map immediately after parsing
	configMap := make(map[string]interface{})
	
	// Add the main struct fields
	if name, ok := config["name"].(string); ok && name != "" {
		configMap["name"] = name
	}
	if parent, ok := config["parent"].(string); ok && parent != "" {
		configMap["parent"] = parent
	}
	if project, ok := config["project"].(string); ok && project != "" {
		configMap["project"] = project
	}
	
	// Copy all other config data
	for k, v := range config {
		if k != "name" && k != "parent" && k != "project" {
			configMap[k] = v
		}
	}

	// Load and apply variables
	variables := make(map[string]interface{})

	// Load from variable files
	for _, varFile := range varFiles {
		fileVars, err := loadVariablesFromFile(varFile)
		if err != nil {
			return fmt.Errorf("failed to load variables from %s: %w", varFile, err)
		}
		for k, v := range fileVars {
			variables[k] = v
		}
	}

	// Parse command-line variables
	for _, varPair := range varSlice {
		key, value, err := parseVariable(varPair)
		if err != nil {
			return fmt.Errorf("invalid variable format '%s': %w", varPair, err)
		}
		variables[key] = value
	}

	// Setup client
	client, err := commands.SetupComputeClient(opts.CommonListOptions, permissions.CreateCatletPermissions)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Process variables (populate from API and prompt if needed)
	if hasVariables(config) {
		err = processVariables(config, variables, skipVarPrompt)
		if err != nil {
			return fmt.Errorf("variable processing failed: %w", err)
		}
	}

	// Apply variables to config map
	finalConfig, err := applyVariablesToConfigMap(configMap, variables)
	if err != nil {
		return fmt.Errorf("failed to apply variables: %w", err)
	}

	// Validate configuration
	err = validateConfiguration(ctx, client, finalConfig)
	if err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	fmt.Printf("✓ Configuration validation passed\n")

	if validateOnly {
		fmt.Printf("Configuration is valid. Skipping creation (--validate-only specified).\n")
		return nil
	}

	// Define the create operation function - returns raw response for generic processing
	createOperation := func(ctx context.Context, client compute.ClientInterface) (*compute_api.CatletsCreateResponse, error) {
		createReq := compute_api.NewCatletRequest{
			Configuration: finalConfig,
		}
		
		return client.API().CatletsCreateWithResponse(ctx, createReq)
	}

	// Use generic create command handler - handles response processing and operation tracking
	return commands.ExecuteCreateCommand(opts, permissions.CreateCatletPermissions, createOperation, "catlet")
}

// readConfigInput reads configuration from file or stdin
// determineAndReadConfig handles the multiple input modes for catlet creation
func determineAndReadConfig(args []string, fileFlag, parentFlag, nameFlag, projectFlag string) ([]byte, error) {
	// Mode 1: Quick catlet creation with --parent flag
	if parentFlag != "" && fileFlag == "" && len(args) == 0 {
		return buildQuickConfig(parentFlag, nameFlag, projectFlag)
	}
	
	// Mode 2: Configuration from --file flag
	if fileFlag != "" {
		if fileFlag == "-" {
			// Read from stdin
			return io.ReadAll(os.Stdin)
		}
		// Read from file
		return os.ReadFile(fileFlag)
	}
	
	// Mode 3: Inline YAML as positional argument
	if len(args) == 1 {
		inlineConfig := args[0]
		
		// Detect if user likely intended to pass a filename instead of inline YAML
		if isLikelyFilename(inlineConfig) {
			return nil, fmt.Errorf("'%s' looks like a filename - did you mean '--file %s'? For inline YAML, use quotes: \"parent: %s\"", 
				inlineConfig, inlineConfig, inlineConfig)
		}
		
		// Apply name/project overrides to inline config if provided
		if nameFlag != "" || projectFlag != "" {
			inlineConfig = applyOverridesToInlineConfig(inlineConfig, nameFlag, projectFlag)
		}
		return []byte(inlineConfig), nil
	}
	
	// Mode 4: Stdin (legacy mode when no file flag but no args)
	if len(args) == 0 && fileFlag == "" && parentFlag == "" {
		return io.ReadAll(os.Stdin)
	}
	
	return nil, fmt.Errorf("no configuration provided - use --parent for quick creation, --file for config file, or provide inline YAML")
}

// buildQuickConfig creates a simple YAML config for quick catlet creation
func buildQuickConfig(parent, name, project string) ([]byte, error) {
	config := fmt.Sprintf("parent: %s", parent)
	
	if name != "" {
		config += fmt.Sprintf("\nname: %s", name)
	}
	
	if project != "" {
		config += fmt.Sprintf("\nproject: %s", project)
	}
	
	return []byte(config), nil
}

// applyOverridesToInlineConfig adds name/project overrides to inline YAML
func applyOverridesToInlineConfig(inlineConfig, name, project string) string {
	result := inlineConfig
	
	if name != "" {
		result += fmt.Sprintf("\nname: %s", name)
	}
	
	if project != "" {
		result += fmt.Sprintf("\nproject: %s", project)
	}
	
	return result
}

// isLikelyFilename detects if a string is likely a filename rather than inline YAML
func isLikelyFilename(s string) bool {
	// Check for common file extensions
	commonExts := []string{".yaml", ".yml", ".json", ".txt"}
	for _, ext := range commonExts {
		if strings.HasSuffix(strings.ToLower(s), ext) {
			return true
		}
	}
	
	// Check for file path patterns (contains / or \)
	if strings.Contains(s, "/") || strings.Contains(s, "\\") {
		return true
	}
	
	// Check if it doesn't contain YAML syntax indicators
	yamlIndicators := []string{":", "\n", "- ", "parent:", "name:", "cpu:", "memory:"}
	hasYamlSyntax := false
	for _, indicator := range yamlIndicators {
		if strings.Contains(s, indicator) {
			hasYamlSyntax = true
			break
		}
	}
	
	// If it's a single word without YAML syntax, likely a filename
	if !hasYamlSyntax && !strings.Contains(s, " ") && len(s) > 3 {
		return true
	}
	
	return false
}

func readConfigInput(args []string) ([]byte, error) {
	if len(args) == 0 || args[0] == "-" {
		// Read from stdin
		return io.ReadAll(os.Stdin)
	}

	// Read from file
	filename := args[0]
	return os.ReadFile(filename)
}

// parseConfig parses YAML or JSON configuration directly into map
func parseConfig(data []byte, parentOverride string) (map[string]interface{}, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("no configuration provided")
	}

	// Trim and detect format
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

	// Apply parent override
	if parentOverride != "" {
		config["parent"] = parentOverride
	}

	return config, nil
}

// processVariables handles variable population from API and user input
func processVariables(config map[string]interface{}, variables map[string]interface{}, skipPrompt bool) error {
	configVars := extractVariablesFromConfig(config)
	
	// First, apply provided variables to the config
	applyVariablesToConfigVars(configVars, variables)

	// If we should prompt for variables and have some variables defined
	if !skipPrompt && len(configVars) > 0 {
		// Check if any variables still need values
		needsInput := false
		for _, v := range configVars {
			if isVariableRequired(v) && isVariableEmpty(v.Value) {
				needsInput = true
				break
			}
		}

		if needsInput {
			err := promptForVariables(configVars)
			if err != nil {
				return fmt.Errorf("failed to collect variable values: %w", err)
			}
		}
	}

	return nil
}

// extractVariablesFromConfig extracts variables from config map
func extractVariablesFromConfig(config map[string]interface{}) []Variable {
	if varsInterface, exists := config["variables"]; exists {
		if varsList, ok := varsInterface.([]interface{}); ok {
			var variables []Variable
			for _, varInterface := range varsList {
				if varMap, ok := varInterface.(map[string]interface{}); ok {
					var variable Variable
					if name, ok := varMap["name"].(string); ok {
						variable.Name = name
					}
					if varType, ok := varMap["type"].(string); ok {
						variable.Type = varType
					}
					if required, ok := varMap["required"].(bool); ok {
						variable.Required = &required
					}
					if secret, ok := varMap["secret"].(bool); ok {
						variable.Secret = &secret
					}
					if value, exists := varMap["value"]; exists {
						variable.Value = value
					}
					variables = append(variables, variable)
				}
			}
			return variables
		}
	}
	return nil
}

// parseVariable parses a variable assignment like "key=value"
func parseVariable(varPair string) (string, interface{}, error) {
	parts := strings.SplitN(varPair, "=", 2)
	if len(parts) != 2 {
		return "", nil, fmt.Errorf("expected format: name=value")
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])

	if key == "" {
		return "", nil, fmt.Errorf("variable name cannot be empty")
	}

	// Try to parse as JSON value, fall back to string
	var parsedValue interface{}
	if err := json.Unmarshal([]byte(value), &parsedValue); err != nil {
		// Not valid JSON, treat as string
		parsedValue = value
	}

	return key, parsedValue, nil
}

// loadVariablesFromFile loads variables from a JSON or YAML file
func loadVariablesFromFile(filename string) (map[string]interface{}, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var variables map[string]interface{}

	// Try JSON first, then YAML
	if err := json.Unmarshal(data, &variables); err != nil {
		if err := yaml.Unmarshal(data, &variables); err != nil {
			return nil, fmt.Errorf("failed to parse as JSON or YAML: %w", err)
		}
	}

	return variables, nil
}


// applyVariablesToConfigVars applies provided variables to the config variable definitions
func applyVariablesToConfigVars(configVars []Variable, providedVars map[string]interface{}) {
	for i, configVar := range configVars {
		if providedValue, exists := providedVars[configVar.Name]; exists {
			configVars[i].Value = providedValue
		}
	}
}

// isVariableRequired checks if a variable is required
func isVariableRequired(v Variable) bool {
	return v.Required != nil && *v.Required
}

// isVariableEmpty checks if a variable value is empty/nil
func isVariableEmpty(value interface{}) bool {
	if value == nil {
		return true
	}
	if str, ok := value.(string); ok {
		return strings.TrimSpace(str) == ""
	}
	return false
}

// promptForVariables interactively prompts for variable values following .NET pattern
func promptForVariables(variables []Variable) error {
	if len(variables) == 0 {
		return nil
	}

	// Check if any required variables are missing values
	anyRequired := false
	for _, v := range variables {
		if isVariableRequired(v) && isVariableEmpty(v.Value) {
			anyRequired = true
			break
		}
	}

	// Present the choice prompt like .NET implementation
	fmt.Printf("Catlet variables\n")
	prompt := "Would you like to provide variable values interactively?"
	if anyRequired {
		prompt += " Some required variables are missing values. The deployment will fail if you do not specify them."
	}
	fmt.Printf("%s\n\n", prompt)

	// Present choices
	fmt.Printf("1. Yes - You will be asked to provide values for all variables\n")
	fmt.Printf("2. No - You will not be asked for any values\n")
	if anyRequired {
		fmt.Printf("3. Required only - You will only be asked for required variables without values\n")
	}
	
	defaultChoice := 2 // Default to "No"
	if anyRequired {
		defaultChoice = 3 // Default to "Required only" if required vars missing
	}
	
	fmt.Printf("\nChoice [%d]: ", defaultChoice)
	
	reader := bufio.NewReader(os.Stdin)
	line, isPrefix, err := reader.ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read choice: %w", err)
	}
	if isPrefix {
		return fmt.Errorf("input line too long")
	}

	choiceStr := strings.TrimSpace(string(line))
	choice := defaultChoice
	if choiceStr != "" {
		var parseErr error
		choice, parseErr = strconv.Atoi(choiceStr)
		if parseErr != nil || choice < 1 || (choice > 2 && !anyRequired) || (choice > 3 && anyRequired) {
			return fmt.Errorf("invalid choice")
		}
	}

	// Handle choice
	switch choice {
	case 1: // Yes - all variables
		return promptForAllVariables(variables)
	case 2: // No - skip all
		return nil
	case 3: // Required only
		if !anyRequired {
			return fmt.Errorf("invalid choice")
		}
		return promptForRequiredVariables(variables)
	default:
		return fmt.Errorf("invalid choice")
	}
}

// promptForAllVariables prompts for all variables
func promptForAllVariables(variables []Variable) error {
	fmt.Printf("\n")
	
	for i := range variables {
		if err := promptForSingleVariable(&variables[i]); err != nil {
			return err
		}
	}
	
	return nil
}

// promptForRequiredVariables prompts only for required variables without values
func promptForRequiredVariables(variables []Variable) error {
	fmt.Printf("\n")
	
	for i := range variables {
		if isVariableRequired(variables[i]) && isVariableEmpty(variables[i].Value) {
			if err := promptForSingleVariable(&variables[i]); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// promptForSingleVariable prompts for a single variable value with validation retry
func promptForSingleVariable(variable *Variable) error {
	for {
		prompt := formatVariablePrompt(*variable)
		fmt.Print(prompt)

		reader := bufio.NewReader(os.Stdin)
		line, isPrefix, err := reader.ReadLine()
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}
		if isPrefix {
			return fmt.Errorf("input line too long")
		}
		
		input := strings.TrimSpace(string(line))
		
		// If empty and has default, keep default
		if input == "" && !isVariableEmpty(variable.Value) {
			break // Keep existing default value
		}

		// If empty and required, show error and retry like .NET
		if input == "" && isVariableRequired(*variable) {
			fmt.Printf("The provided value is invalid. Please try again.\n")
			continue
		}

		// Validate the value (like .NET's IsValueValid)
		if input != "" && !isValidVariableValue(input, variable.Type) {
			fmt.Printf("The provided value is invalid. Please try again.\n")
			continue
		}

		// Set the value if provided
		if input != "" {
			variable.Value = parseVariableValue(input, variable.Type)
		}
		
		break
	}
	
	return nil
}

// formatVariablePrompt creates a user-friendly prompt for a variable
func formatVariablePrompt(v Variable) string {
	var prompt strings.Builder

	prompt.WriteString(fmt.Sprintf("[%s] %s", getVariableType(v.Type), v.Name))

	if !isVariableEmpty(v.Value) {
		if isVariableSecret(v) {
			prompt.WriteString(" (***)")
		} else {
			prompt.WriteString(fmt.Sprintf(" (%v)", v.Value))
		}
	}

	if isVariableRequired(v) {
		prompt.WriteString(" *required*")
	}

	prompt.WriteString(": ")
	return prompt.String()
}

// getVariableType returns the display type for a variable
func getVariableType(varType string) string {
	if varType == "" {
		return "string"
	}
	return varType
}

// isVariableSecret checks if a variable is marked as secret
func isVariableSecret(v Variable) bool {
	return v.Secret != nil && *v.Secret
}

// parseVariableValue parses a string value according to the variable type
func parseVariableValue(input, varType string) interface{} {
	switch strings.ToLower(varType) {
	case "boolean", "bool":
		switch strings.ToLower(input) {
		case "true", "yes", "y", "1":
			return true
		case "false", "no", "n", "0":
			return false
		}
		return input // Return as string if not a clear boolean
	case "number", "int", "integer":
		// Try to parse as number, fall back to string
		if num, err := json.Number(input).Int64(); err == nil {
			return num
		}
		if num, err := json.Number(input).Float64(); err == nil {
			return num
		}
		return input
	default:
		return input
	}
}


// findVariableIndex finds the index of a variable by name
func findVariableIndex(variables []Variable, name string) int {
	for i, v := range variables {
		if v.Name == name {
			return i
		}
	}
	return -1
}

// isValidVariableValue validates a variable value based on its type (like .NET's IsValueValid)
func isValidVariableValue(value, varType string) bool {
	if value == "" {
		return true // Empty values are handled separately
	}

	switch varType {
	case "boolean", "bool":
		_, err := strconv.ParseBool(value)
		return err == nil
	case "number", "int", "integer":
		_, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			_, err = strconv.ParseFloat(value, 64)
		}
		return err == nil
	case "string", "":
		return true // All strings are valid
	default:
		return true // Unknown types default to valid
	}
}

// validateConfiguration validates the catlet configuration via API
func validateConfiguration(ctx context.Context, client *compute.Client, config map[string]interface{}) error {
	validateReq := compute_api.ValidateConfigRequest{
		Configuration: config,
	}

	resp, err := client.API().CatletsValidateConfigWithResponse(ctx, validateReq)
	if err != nil {
		return fmt.Errorf("validation request failed: %w", err)
	}

	// Handle non-200 responses
	if resp.StatusCode() != 200 {
		if resp.ApplicationproblemJSONDefault != nil {
			problem := resp.ApplicationproblemJSONDefault
			title := "Validation failed"
			detail := "Configuration validation returned an error"

			if problem.Title != nil {
				title = *problem.Title
			}
			if problem.Detail != nil {
				detail = *problem.Detail
			}

			return fmt.Errorf("validation failed: %s - %s", title, detail)
		}
		return fmt.Errorf("validation failed with status %d", resp.StatusCode())
	}

	if resp.JSON200 == nil {
		return fmt.Errorf("unexpected validation response format")
	}

	result := resp.JSON200
	if !result.IsValid {
		fmt.Printf("❌ Configuration validation failed:\n")
		if result.Errors != nil {
			for _, issue := range *result.Errors {
				member := "<root>"
				if issue.Member != nil {
					member = *issue.Member
				}

				message := issue.Message
				if message == "" {
					message = "Unknown error"
				}

				fmt.Printf("  - %s: %s\n", member, message)
			}
		}
		return fmt.Errorf("validation failed")
	}

	return nil
}

// parseConfigToMap parses YAML or JSON configuration directly into a map
func parseConfigToMap(data []byte) (map[string]interface{}, error) {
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

// applyVariablesToConfigMap applies variables to a config map
func applyVariablesToConfigMap(config map[string]interface{}, variables map[string]interface{}) (map[string]interface{}, error) {
	// Make a copy of the config
	result := make(map[string]interface{})
	for k, v := range config {
		result[k] = v
	}
	
	// Apply command line variable overrides
	for k, v := range variables {
		result[k] = v
	}
	
	// TODO: Add variable substitution (${variable_name}) if needed
	
	return result, nil
}

// hasVariables checks if config has variables defined
func hasVariables(config map[string]interface{}) bool {
	if varsInterface, exists := config["variables"]; exists {
		if varsList, ok := varsInterface.([]interface{}); ok {
			return len(varsList) > 0
		}
	}
	return false
}
