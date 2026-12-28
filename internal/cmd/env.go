package cmd

import (
	"fmt"

	"github.com/Inflowenger/plugin-dev-cli/internal/config"
	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Re-fetch .env.inflow from FloMorphic (mint fresh credentials)",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m, err := loadManifest(dir)
		if err != nil {
			return err
		}
		if m.ExtensionID == "" {
			return fmt.Errorf("no extensionId in manifest — run plugin-dev register first")
		}
		client := apiClient()
		cfg := config.Load(flagAPIURL, flagToken)
		fmt.Printf("fetching env from %s…\n", cfg.APIURL)
		env, err := client.FetchEnv(m.ExtensionID)
		if err != nil {
			return err
		}
		if env.PluginID != "" {
			m.PluginID = env.PluginID
		}
		m.APIURL = cfg.APIURL
		if err := manifest.WriteEnv(dir, env.Env); err != nil {
			return err
		}
		if err := m.Save(dir); err != nil {
			return err
		}
		fmt.Printf("wrote %s (pluginId=%s)\n", manifest.EnvPath(dir), m.PluginID)
		return nil
	},
}
