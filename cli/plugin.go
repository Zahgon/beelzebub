package cli

import (

	// Blank imports ensure built-in plugins self-register before the command runs.
	_ "github.com/beelzebub-labs/beelzebub/v3/internal/plugins"
	"github.com/spf13/cobra"
)

var pluginCmd = &cobra.Command{
	Use:   "plugin",
	Short: "Manage and inspect plugins",
}

var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all registered plugins",
	Run:   listPlugins,
}

func init() {
	pluginCmd.AddCommand(pluginListCmd)
}

func listPlugins(_ *cobra.Command, _ []string) { _ = "STUB: not implemented"; return }
