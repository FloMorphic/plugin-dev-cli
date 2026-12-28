package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Rebuild FloMorphic palette rows from the live plugin @actions",
	Long: `Calls POST /extension/id/:id/sync. The plugin must already be running
and answering @actions over NATS.`,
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
		res, err := client.Sync(m.ExtensionID)
		if err != nil {
			return err
		}
		fmt.Printf("synced %s: added=%d updated=%d removed=%d\n",
			res.PluginID, res.Added, res.Updated, res.Removed)
		return nil
	},
}
