package cmd

import (
	"fmt"
	"time"

	"github.com/Inflowenger/plugin-dev-cli/internal/cliplugin"
	"github.com/Inflowenger/plugin-dev-cli/internal/config"
	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/Inflowenger/plugin-dev-cli/internal/process"
	"github.com/spf13/cobra"
)

var (
	runDetach bool
	runSync   bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the plugin (CLI interactive mode or SDK process)",
	Long: `For sdk=cli, the plugin-dev binary itself connects to Infra and lets you
respond to incoming actions in the terminal.

For go/xgo/node/python, spawns the scaffolded process in --dir.
Use --detach to background it (pid stored under .plugin-dev/pid).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m, err := loadManifest(dir)
		if err != nil {
			return err
		}

		if err := manifest.EnsureEnv(dir); err != nil {
			return err
		}

		if m.SDK == manifest.SDKCLI {
			if runDetach {
				return fmt.Errorf("cli mode is interactive — run without --detach")
			}
			if runSync && m.ExtensionID != "" {
				go func() {
					time.Sleep(2 * time.Second)
					client := apiClient()
					if res, err := client.Sync(m.ExtensionID); err != nil {
						fmt.Printf("sync warning: %v\n", err)
					} else {
						fmt.Printf("synced palette: +%d ~%d -%d\n", res.Added, res.Updated, res.Removed)
					}
				}()
			}
			return cliplugin.Run(cliplugin.Options{Dir: dir, Manifest: m})
		}

		if runDetach {
			_, err := process.RunDetached(m.SDK, dir)
			if err != nil {
				return err
			}
			if runSync && m.ExtensionID != "" {
				time.Sleep(2 * time.Second)
				return syncOnce(m)
			}
			return nil
		}

		if runSync && m.ExtensionID != "" {
			go func() {
				time.Sleep(2 * time.Second)
				_ = syncOnce(m)
			}()
		}
		_ = config.Load(flagAPIURL, flagToken) // ensure env is considered
		return process.RunForeground(m.SDK, dir)
	},
}

func syncOnce(m *manifest.Manifest) error {
	client := apiClient()
	res, err := client.Sync(m.ExtensionID)
	if err != nil {
		fmt.Printf("sync warning: %v\n", err)
		return err
	}
	fmt.Printf("synced palette: +%d ~%d -%d\n", res.Added, res.Updated, res.Removed)
	return nil
}

func init() {
	runCmd.Flags().BoolVarP(&runDetach, "detach", "d", false, "run SDK process in background")
	runCmd.Flags().BoolVar(&runSync, "sync", false, "POST /extension/.../sync after the plugin is up")
}
