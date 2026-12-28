package cmd

import (
	"github.com/Inflowenger/plugin-dev-cli/internal/process"
	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop a detached plugin process",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		return process.Stop(dir)
	},
}
