package cmd

import (
	"fmt"

	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/spf13/cobra"
)

var (
	regName    string
	regVersion string
	regAuthor  string
	regSDK     string
	regActions []string
	regDesc    string
)

var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Register (or update) a plugin and write .env.inflow",
	Long: `POSTs /extension to FloMorphic, then GETs /extension/id/:id/env and
writes .env.inflow + updates .plugin-dev.yaml.

Uses an existing manifest when present; flags override fields.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m := manifest.LoadOrDefault(dir)

		if regName != "" {
			m.Name = regName
		}
		if m.Name == "" {
			return fmt.Errorf("plugin name required (--name or %s)", manifest.FileName)
		}
		if regVersion != "" {
			m.Version = regVersion
		}
		if regAuthor != "" {
			m.Author = regAuthor
		}
		if regDesc != "" {
			m.Description = regDesc
		}
		if regSDK != "" {
			sdk, err := manifest.ParseSDK(regSDK)
			if err != nil {
				return err
			}
			m.SDK = sdk
		}
		if len(regActions) > 0 {
			m.Actions = regActions
		}
		m.Dir = dir

		return registerAndWriteEnv(m, dir)
	},
}

func init() {
	registerCmd.Flags().StringVar(&regName, "name", "", "plugin name")
	registerCmd.Flags().StringVar(&regVersion, "version", "", "plugin version")
	registerCmd.Flags().StringVar(&regAuthor, "author", "", "plugin author")
	registerCmd.Flags().StringVar(&regSDK, "sdk", "", "cli|go|xgo|node|python")
	registerCmd.Flags().StringArrayVar(&regActions, "action", nil, "action method (repeatable)")
	registerCmd.Flags().StringVar(&regDesc, "description", "", "plugin description")
}
