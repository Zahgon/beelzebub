package cli

import (
	"github.com/spf13/cobra"
)

var (
	runMemLimitMiB int
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start the honeypot services",
	Long:  "Start all honeypot services defined in the configuration directory.",
	RunE:  runBeelzebub,
}

func init() {
	runCmd.Flags().IntVarP(&runMemLimitMiB, "mem-limit-mib", "m", 100, "Memory limit in MiB (-1 to disable)")
}

func runBeelzebub(cmd *cobra.Command, _ []string) error { _ = "STUB: not implemented"; return nil }
