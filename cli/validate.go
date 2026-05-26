package cli

import (
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate configuration files without starting services",
	Long:  "Parse and validate core and service YAML configurations, reporting any errors.",
	RunE:  validateConfigurations,
}

func init() {
}

var knownProtocols = map[string]bool{
	"http": true, "ssh": true, "tcp": true, "telnet": true, "mcp": true,
}

func validateConfigurations(_ *cobra.Command, _ []string) error {
	_ = "STUB: not implemented"
	// Let log level be controlled by rootLogLevel, don't force ErrorLevel here
	// unless user didn't specify, but root command handles setting default.
	return nil
}

func printSection(title, detail string) { _ = "STUB: not implemented"; return }

func printField(name, value string) { _ = "STUB: not implemented"; return }

func formatBool(v bool) string { _ = "STUB: not implemented"; return "" }

func formatOptional(s string) string { _ = "STUB: not implemented"; return "" }
