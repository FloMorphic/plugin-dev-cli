package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/Inflowenger/plugin-dev-cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	scafName    string
	scafVersion string
	scafAuthor  string
	scafSDK     string
	scafActions []string
	scafDesc    string
)

var scaffoldCmd = &cobra.Command{
	Use:   "scaffold",
	Short: "Generate a plugin project without calling the API",
	Long: `Writes SDK template files into a directory and a .plugin-dev.yaml.
Does not register with FloMorphic — run plugin-dev register afterwards.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		sdkStr := scafSDK
		if sdkStr == "" {
			sdkStr = string(manifest.SDKGo)
		}
		sdk, err := manifest.ParseSDK(sdkStr)
		if err != nil {
			return err
		}
		if sdk == manifest.SDKCLI {
			return fmt.Errorf("cli mode needs no scaffold — use plugin-dev init --sdk cli")
		}
		if scafName == "" {
			return fmt.Errorf("--name is required")
		}

		m := manifest.Default()
		m.Name = scafName
		m.SDK = sdk
		if scafVersion != "" {
			m.Version = scafVersion
		}
		if scafAuthor != "" {
			m.Author = scafAuthor
		}
		if scafDesc != "" {
			m.Description = scafDesc
		} else {
			m.Description = "Scaffolded by plugin-dev"
		}
		if len(scafActions) > 0 {
			m.Actions = scafActions
		}

		dir := flagDir
		if dir == "" {
			dir = filepath.Join(".", slug(m.Name))
		}
		m.Dir = dir

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		fmt.Printf("scaffolding %s → %s\n", sdk, dir)
		if err := scaffold.Generate(sdk, dir, &m); err != nil {
			return err
		}
		if err := m.Save(dir); err != nil {
			return err
		}
		fmt.Printf("wrote %s\n", manifest.Path(dir))
		fmt.Println("Next: plugin-dev register --dir", dir)
		return nil
	},
}

func init() {
	scaffoldCmd.Flags().StringVar(&scafName, "name", "", "plugin name (required)")
	scaffoldCmd.Flags().StringVar(&scafVersion, "version", "", "plugin version")
	scaffoldCmd.Flags().StringVar(&scafAuthor, "author", "", "plugin author")
	scaffoldCmd.Flags().StringVar(&scafSDK, "sdk", "go", "go|xgo|node|python")
	scaffoldCmd.Flags().StringArrayVar(&scafActions, "action", nil, "action method (repeatable)")
	scaffoldCmd.Flags().StringVar(&scafDesc, "description", "", "plugin description")
}
