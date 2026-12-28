package cmd

import (
	"fmt"

	"github.com/Inflowenger/plugin-dev-cli/internal/formui"
	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/Inflowenger/plugin-dev-cli/internal/prompt"
	"github.com/spf13/cobra"
)

var formCmd = &cobra.Command{
	Use:   "form",
	Short: "Scaffold and build plugin drawer UI (JSON Forms / Vue / React / vanilla)",
	Long: `Helpers for the @form half of a plugin:

  jsonforms  — JSON Schema + UI Schema (default; no npm build)
  vue|react|vanilla — custom renderer guest + @inflowenger/ui-compile

Always ships schema.json (data contract). ui-schema.json may be empty {}.
Code renderers still keep the schema pair as fallback for plugin-sandbox hosts.`,
}

var (
	formKind    string
	formAction  string
	formEmptyUI bool
	formForce   bool
	formYes     bool
)

var formInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create ui/schema.json (+ optional Vue/React/vanilla guest)",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m := manifest.LoadOrDefault(dir)

		kindStr := formKind
		interactive := !formYes && formKind == ""
		if interactive {
			fmt.Println("plugin-dev form init — drawer UI for your plugin")
			fmt.Println()
			kindStr = prompt.Ask("Kind (jsonforms|vue|react|vanilla)", string(manifest.FormJSONForms))
		}
		if kindStr == "" {
			kindStr = string(manifest.FormJSONForms)
		}
		kind, err := manifest.ParseFormKind(kindStr)
		if err != nil {
			return err
		}

		action := formAction
		if action == "" {
			if interactive {
				def := "echo"
				if len(m.Actions) > 0 {
					def = m.Actions[0]
				}
				action = prompt.Ask("Action method this form belongs to", def)
			} else if len(m.Actions) > 0 {
				action = m.Actions[0]
			} else {
				action = "echo"
			}
		}

		emptyUI := formEmptyUI
		if interactive && !formEmptyUI {
			emptyUI = prompt.Confirm("Use empty ui-schema.json ({})?", false)
		}

		return formui.Init(formui.Options{
			Dir:     dir,
			Kind:    kind,
			Action:  action,
			EmptyUI: emptyUI,
			Name:    m.Name,
			Force:   formForce,
		}, m)
	},
}

var formBuildCmd = &cobra.Command{
	Use:   "build",
	Short: "Compile ui/ guests with @inflowenger/ui-compile → renderer-*.js",
	Long: `Runs npm run build:ui when present, otherwise:
  npx --yes @inflowenger/ui-compile ./ui

Produces embeddable ES modules (ui/renderer-vue.js, …) for formkit.MustRendererFS.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m, err := manifest.Load(dir)
		if err == nil && m.Form != nil && m.Form.Kind == manifest.FormJSONForms {
			fmt.Println("form kind is jsonforms — no JS bundle to build (schema files are ready)")
			return nil
		}
		return formui.Build(dir)
	},
}

func init() {
	formInitCmd.Flags().StringVar(&formKind, "kind", "", "jsonforms|vue|react|vanilla (default jsonforms)")
	formInitCmd.Flags().StringVar(&formAction, "action", "", "action method this form is for")
	formInitCmd.Flags().BoolVar(&formEmptyUI, "empty-ui", false, "write ui-schema.json as {}")
	formInitCmd.Flags().BoolVar(&formForce, "force", false, "overwrite existing ui/schema.json")
	formInitCmd.Flags().BoolVarP(&formYes, "yes", "y", false, "non-interactive")

	formCmd.AddCommand(formInitCmd)
	formCmd.AddCommand(formBuildCmd)
}
