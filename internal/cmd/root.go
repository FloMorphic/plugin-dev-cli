package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is set via -ldflags at release build time.
var Version = "dev"

var (
	flagAPIURL string
	flagToken  string
	flagDir    string
)

var rootCmd = &cobra.Command{
	Use:           "plugin-dev",
	Short:         "Scaffold, register, and run Inflowenger / FloMorphic plugins",
	SilenceUsage:  true,
	SilenceErrors: true,
	Long: `plugin-dev helps plugin developers:

  • register a plugin with FloMorphic API and write .env.inflow
  • run an interactive CLI-mode plugin (default) to learn inflowv1
  • scaffold go / xgo / node / python sample plugins
  • scaffold drawer UI (JSON Forms / Vue / React / vanilla) and build guests
  • run / stop / sync palette actions

Environment:
  FLOMORPHIC_API_URL    default http://localhost:8025
  FLOMORPHIC_API_TOKEN  Bearer token when AUTH_ENABLED on the API`,
}

func Execute() error {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	return err
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagAPIURL, "api-url", "", "FloMorphic API base URL (env FLOMORPHIC_API_URL)")
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "API bearer token (env FLOMORPHIC_API_TOKEN)")
	rootCmd.PersistentFlags().StringVar(&flagDir, "dir", "", "project directory (default: . or ./<name>)")

	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(registerCmd)
	rootCmd.AddCommand(scaffoldCmd)
	rootCmd.AddCommand(formCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(envCmd)
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print plugin-dev version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(Version)
		},
	})
}

