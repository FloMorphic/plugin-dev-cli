package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Inflowenger/plugin-dev-cli/internal/config"
	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/Inflowenger/plugin-dev-cli/internal/prompt"
	"github.com/Inflowenger/plugin-dev-cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	initName    string
	initVersion string
	initAuthor  string
	initSDK     string
	initActions []string
	initDesc    string
	initYes     bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactive wizard: scaffold + register + write .env.inflow",
	Long: `Create a plugin project (default SDK: cli), register it with FloMorphic,
and write .env.inflow so you can run immediately.

CLI mode keeps everything in the current directory — the plugin-dev binary
itself becomes the live plugin. Other SDKs generate a project folder.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		m := manifest.Default()
		cfg := config.Load(flagAPIURL, flagToken)

		interactive := !initYes && initName == ""

		if interactive {
			fmt.Println("plugin-dev init — create and register a plugin")
			fmt.Println()
			fmt.Printf("API: %s\n", cfg.APIURL)
			if cfg.Token == "" {
				fmt.Println("(no FLOMORPHIC_API_TOKEN — ok when AUTH_ENABLED=false)")
			}
			fmt.Println()
		}

		name := initName
		if name == "" {
			if interactive {
				name = prompt.AskRequired("Plugin name", "my-plugin")
			} else {
				return fmt.Errorf("--name is required with --yes")
			}
		}
		m.Name = name

		if initVersion != "" {
			m.Version = initVersion
		} else if interactive {
			m.Version = prompt.Ask("Version", m.Version)
		}

		if initAuthor != "" {
			m.Author = initAuthor
		} else if interactive {
			m.Author = prompt.Ask("Author", m.Author)
		}

		if initDesc != "" {
			m.Description = initDesc
		} else if interactive {
			m.Description = prompt.Ask("Description", "Scaffolded by plugin-dev")
		} else if m.Description == "" {
			m.Description = "Scaffolded by plugin-dev"
		}

		sdkStr := initSDK
		if sdkStr == "" {
			if interactive {
				sdkStr = prompt.Ask("SDK (cli|go|xgo|node|python)", string(manifest.SDKCLI))
			} else {
				sdkStr = string(manifest.SDKCLI)
			}
		}
		sdk, err := manifest.ParseSDK(sdkStr)
		if err != nil {
			return err
		}
		m.SDK = sdk

		if len(initActions) > 0 {
			m.Actions = initActions
		} else if interactive {
			m.Actions = prompt.AskList("Actions (comma-separated)", m.Actions)
		}

		dir := flagDir
		if dir == "" {
			if sdk == manifest.SDKCLI {
				dir = "."
			} else {
				dir = filepath.Join(".", slug(m.Name))
				if interactive {
					dir = prompt.Ask("Project directory", dir)
				}
			}
		}
		m.Dir = dir

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}

		if sdk != manifest.SDKCLI {
			fmt.Printf("scaffolding %s project in %s…\n", sdk, dir)
			if err := scaffold.Generate(sdk, dir, &m); err != nil {
				return err
			}
		}

		// Persist local state before the API call so a failed register can be retried.
		if err := m.Save(dir); err != nil {
			return err
		}
		fmt.Printf("wrote %s\n", manifest.Path(dir))

		doRegister := true
		if interactive {
			doRegister = prompt.Confirm("Register with FloMorphic API now?", true)
		}
		if doRegister {
			if err := registerAndWriteEnv(&m, dir); err != nil {
				return fmt.Errorf("%w\n(manifest saved — fix API access and run: plugin-dev register --dir %s)", err, dir)
			}
		} else {
			fmt.Println("skipped register — run: plugin-dev register --dir", dir)
		}

		fmt.Println()
		fmt.Println("Next:")
		if sdk == manifest.SDKCLI {
			fmt.Printf("  cd %s && plugin-dev run\n", dir)
		} else {
			fmt.Printf("  cd %s && plugin-dev run\n", dir)
		}
		fmt.Println("  After the plugin is live: plugin-dev sync")
		return nil
	},
}

func init() {
	initCmd.Flags().StringVar(&initName, "name", "", "plugin name")
	initCmd.Flags().StringVar(&initVersion, "version", "", "plugin version (default v0.0.1)")
	initCmd.Flags().StringVar(&initAuthor, "author", "", "plugin author")
	initCmd.Flags().StringVar(&initSDK, "sdk", "", "cli|go|xgo|node|python (default cli)")
	initCmd.Flags().StringArrayVar(&initActions, "action", nil, "action method (repeatable)")
	initCmd.Flags().StringVar(&initDesc, "description", "", "plugin description")
	initCmd.Flags().BoolVarP(&initYes, "yes", "y", false, "non-interactive (requires --name)")
}
