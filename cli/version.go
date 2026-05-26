package cli

import (
	"github.com/spf13/cobra"
)

// These vars are overridden at build time via -ldflags.
var (
	Version   = "dev"
	CommitSHA = "unknown"
	BuildDate = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run:   printVersion,
}

func printVersion(_ *cobra.Command, _ []string) { _ = "STUB: not implemented"; return }

// Fall back to module build info when not set via ldflags.
