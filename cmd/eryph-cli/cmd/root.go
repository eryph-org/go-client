package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	
	"github.com/eryph-org/go-client/compute"
	"github.com/eryph-org/go-client/cmd/eryph-cli/cmd/catlets"
	"github.com/eryph-org/go-client/cmd/eryph-cli/cmd/projects"
	"github.com/eryph-org/go-client/cmd/eryph-cli/cmd/networks"
	"github.com/eryph-org/go-client/cmd/eryph-cli/cmd/operations"
	"github.com/eryph-org/go-client/cmd/eryph-cli/cmd/config"
)

var (
	// Version information (set by main)
	version = "dev"
	commit  = "unknown" 
	date    = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "eryph-cli",
	Short: "Eryph command line interface",
	Long: `Eryph CLI provides command-line access to Eryph compute resources.

The CLI supports multiple output formats and automatic configuration discovery
to make working with Eryph infrastructure simple and scriptable.`,
	Version: version,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

// GetFormat returns the current output format from persistent flags
func GetFormat() string {
	format, _ := rootCmd.PersistentFlags().GetString("format")
	return format
}

// SetVersionInfo sets the version information for the CLI
func SetVersionInfo(v, c, d string) {
	version, commit, date = v, c, d
	rootCmd.Version = fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date)
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringP("format", "f", "table", "Output format: table, json, yaml")
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable colored output")
	rootCmd.PersistentFlags().Bool("debug", false, "Enable debug logging")
	
	// Version template
	rootCmd.SetVersionTemplate(`{{printf "%s\n" .Version}}`)
	
	// Register command families
	rootCmd.AddCommand(catlets.GetCatletsCommand())
	rootCmd.AddCommand(projects.GetProjectsCommand())
	rootCmd.AddCommand(networks.GetNetworksCommand())
	rootCmd.AddCommand(operations.GetOperationsCommand())
	rootCmd.AddCommand(config.GetConfigCommand())
	
	// Inject executor via Cobra's PersistentPreRunE
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		// In production, create real executor
		if cmd.Context().Value("executor") == nil {
			executor := compute.NewExecutor()
			ctx := context.WithValue(cmd.Context(), "executor", executor)
			cmd.SetContext(ctx)
		}
		// In tests, executor is already injected
		return nil
	}
}

// GetLogger returns a configured logger based on debug flag
func GetLogger() *slog.Logger {
	debug, _ := rootCmd.PersistentFlags().GetBool("debug")
	
	var level slog.Level
	if debug {
		level = slog.LevelDebug
	} else {
		level = slog.LevelInfo
	}
	
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	})
	
	return slog.New(handler)
}

// GetExecutor returns the executor from Cobra context
func GetExecutor(cmd *cobra.Command) *compute.Executor {
	executor, ok := cmd.Context().Value("executor").(*compute.Executor)
	if !ok {
		// Fallback to default executor if not found in context
		return compute.DefaultExecutor
	}
	return executor
}

// SetExecutor allows tests to inject mock executor
func SetExecutor(cmd *cobra.Command, executor *compute.Executor) {
	ctx := context.WithValue(cmd.Context(), "executor", executor)
	cmd.SetContext(ctx)
}