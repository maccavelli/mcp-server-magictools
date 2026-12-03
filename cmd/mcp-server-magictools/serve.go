// Package cmd provides functionality for the cmd subsystem.
package main

import (
	"context"
	"fmt"

	"github.com/maccavelli/mcp-server-magictools/internal/config"

	"github.com/spf13/cobra"
)

// ServeFunc is a callback to the main server loop defined in main.go
// This avoids circular dependencies while keeping the logic in main.go for now.
var ServeFunc func(ctx context.Context, configPath, dbPath, logPath, logLevel string, noOptimize, debug bool) error

// serviceEnvFlag holds `serve --service-env KEY=VALUE` entries. The Windows
// task action carries the service environment this way, because a task action
// has no environment block (0026-MADR D4).
var serviceEnvFlag []string

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server (default)",
	RunE: func(cmd *cobra.Command, args []string) error {
		// The service environment decides service mode, so it is applied
		// before anything reads configuration.
		if err := applyServiceEnv(serviceEnvFlag, setServiceEnv); err != nil {
			return err
		}
		// On Windows, a serve that Task Scheduler started frees the console
		// it alone was given (0026-MADR D12); elsewhere this does nothing.
		detachTaskConsoleFn()
		// Skip stdout hijacking in service mode — no stdio pipe to protect
		if !config.IsServiceMode() {
			HijackStdout()
		}
		// The serve loop runs directly under every launcher: the Windows
		// task stops it through POST /shutdown (0026-MADR D6, D7).
		return ServeFunc(cmd.Context(), CfgPath, DBPath, LogPath, LogLevelFlag, NoOptimize, Debug)
	},
}

func init() {
	serveCmd.Flags().StringArrayVar(&serviceEnvFlag, "service-env", nil,
		"KEY=VALUE set before serving; only MCP_SERVICE_MODE, MCP_ENDPOINT_IDE_PORT, MCP_REC_URL and MCP_SOC_URL (used by the Windows task)")
	if err := serveCmd.Flags().MarkHidden("service-env"); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(serveCmd)
	// Make serve the default if no subcommand is provided
	// We wrap it to ensure we don't hijack if --version is requested via legacy flag
	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if ShowVersion {
			fmt.Printf("mcp-server-magictools %s\n", Version)
			return nil
		}
		return serveCmd.RunE(cmd, args)
	}
}
