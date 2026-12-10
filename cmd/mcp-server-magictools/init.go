package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

var (
	forceReset bool
	yesPrompt  bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize missing MagicTools configuration files",
	Long:  `Creates missing configuration files (config.yaml, servers.yaml, tool_overrides.yaml) with default templates. Use --force to reset existing files after confirmation.`,
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	paths, err := config.ResolvePaths(CfgPath)
	if err != nil {
		return err
	}

	if strings.HasSuffix(paths.Config, ".json") {
		return fmt.Errorf("init targets must be YAML config files; .json is supported only for serve")
	}

	if forceReset {
		if !yesPrompt {
			if !stdinIsTerminal(int(os.Stdin.Fd())) {
				return fmt.Errorf("interactive confirmation required for init --force in non-terminal mode; pass --yes to confirm")
			}
			fmt.Printf("WARNING: init --force will overwrite existing configuration files:\n")
			fmt.Printf("  - %s\n", paths.Config)
			fmt.Printf("  - %s\n", paths.Servers)
			fmt.Printf("  - %s\n", paths.Overrides)
			proceed, err := wizardPrompter.Confirm("Are you sure you want to proceed?", false)
			if err != nil {
				pterm.Info.Println("Initialization cancelled. Existing files were not modified.")
				return fmt.Errorf("init --force confirmation: %w", err)
			}
			if !proceed {
				pterm.Info.Println("Initialization cancelled. Existing files were not modified.")
				return nil
			}
		}
	}

	return ensureInitialized(paths.Dir, paths.Config, paths.Servers, paths.Overrides, forceReset)
}

func init() {
	initCmd.Flags().BoolVarP(&forceReset, "force", "f", false, "Overwrite existing configuration files (requires confirmation or --yes)")
	initCmd.Flags().BoolVarP(&yesPrompt, "yes", "y", false, "Confirm reset without interactive prompt")
	rootCmd.AddCommand(initCmd)
}
