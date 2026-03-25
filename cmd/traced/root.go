package traced

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var cfgFile string

// RootCmd is the base command for the traced binary.
var RootCmd = &cobra.Command{
	Use:   "trace-guardian",
	Short: "Real-time failure detection for LLM multi-agent systems",
	Long: `trace-guardian ingests reasoning traces from multi-agent frameworks,
detects anomalies using contrastive embeddings, and provides root-cause
diagnosis with remediation playbooks.`,
}

func init() {
	RootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ./trace-guardian.json)")
	RootCmd.AddCommand(serveCmd)
}

// Execute runs the root command.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
