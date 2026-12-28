package cmd

import (
	"fmt"

	"github.com/FloMorphic/plugin-dev-cli/internal/formui"
	"github.com/FloMorphic/plugin-dev-cli/internal/manifest"
	"github.com/FloMorphic/plugin-dev-cli/internal/prompt"
	"github.com/spf13/cobra"
)

var formCmd = &cobra.Command{
	Use:   "form",
	Short: "Scaffold and build plugin drawer UI (JSON Forms / Vue / React / vanilla)",
	Long: `Helpers for the @form half of a plugin.

Each action can use a different form kind:

  jsonforms         — JSON Schema + UI Schema (default; no npm build)
  vue|react|vanilla — custom renderer guest + @inflowenger/ui-compile

Layout (one folder per action):

  ui/echo/   schema + vue guest     (kind: vue)
  ui/ping/   schema only            (kind: jsonforms)
  ui/other/  schema + react guest   (kind: react)

ui-schema.json may be empty {}. Code renderers still keep the schema pair as fallback.`,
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
	Short: "Create ui/<action>/ form (kind is per-action: jsonforms|vue|react|vanilla)",
	Long: `Scaffolds a form for one action under ui/<action>/.

Kind is chosen per action — echo can be vue while ping is jsonforms.
Re-run with a new --action; other actions' forms are left alone.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m := manifest.LoadOrDefault(dir)

		kindStr := formKind
		interactive := !formYes && formKind == ""
		if interactive {
			fmt.Println("ipd form init — one form per action (kinds may differ)")
			fmt.Println()
			printForms(m)
			kindStr = prompt.Ask("Kind for this action (jsonforms|vue|react|vanilla)", string(manifest.FormJSONForms))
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
				def := nextActionSuggestion(m)
				action = prompt.Ask("Action method this form belongs to", def)
			} else if len(m.Actions) > 0 {
				action = m.Actions[0]
			} else {
				action = "echo"
			}
		}

		emptyUI := formEmptyUI
		if interactive && !formEmptyUI && kind == manifest.FormJSONForms {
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
	Short: "Compile every action's Vue/React/vanilla guest → ui/<action>/renderer-*.js",
	Long: `Finds code-renderer guests under ui/<action>/ and compiles each with
@inflowenger/ui-compile (explicit -o so different actions do not collide).

jsonforms-only actions need no build step.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return formui.Build(resolveDir(""))
	},
}

var formListCmd = &cobra.Command{
	Use:   "list",
	Short: "List action → form kind → path",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := resolveDir("")
		m, err := loadManifest(dir)
		if err != nil {
			// Still try to list from disk even without a manifest.
			m = manifest.LoadOrDefault(dir)
		}
		printForms(m)
		if len(m.Forms) == 0 && m.Form == nil {
			fmt.Println("(no forms yet — run: ipd form init --action <name> --kind <kind>)")
		}
		return nil
	},
}

func printForms(m *manifest.Manifest) {
	if m == nil {
		return
	}
	forms := m.Forms
	if len(forms) == 0 && m.Form != nil {
		forms = []manifest.FormSpec{*m.Form}
	}
	if len(forms) == 0 {
		return
	}
	fmt.Println("Existing forms (each action may use a different kind):")
	for _, f := range forms {
		path := f.Path
		if path == "" {
			path = "ui"
			if f.UIDir != "" {
				path = f.UIDir
			}
		}
		fmt.Printf("  %-16s  kind=%-10s  %s/\n", f.Action, f.Kind, path)
	}
	fmt.Println()
}

func nextActionSuggestion(m *manifest.Manifest) string {
	taken := map[string]bool{}
	for _, f := range m.Forms {
		taken[f.Action] = true
	}
	if m.Form != nil {
		taken[m.Form.Action] = true
	}
	for _, a := range m.Actions {
		if !taken[a] {
			return a
		}
	}
	if len(m.Actions) == 0 {
		return "echo"
	}
	return "ping"
}

func init() {
	formInitCmd.Flags().StringVar(&formKind, "kind", "", "jsonforms|vue|react|vanilla for THIS action (default jsonforms)")
	formInitCmd.Flags().StringVar(&formAction, "action", "", "action method this form belongs to")
	formInitCmd.Flags().BoolVar(&formEmptyUI, "empty-ui", false, "write ui-schema.json as {}")
	formInitCmd.Flags().BoolVar(&formForce, "force", false, "overwrite this action's existing form")
	formInitCmd.Flags().BoolVarP(&formYes, "yes", "y", false, "non-interactive")

	formCmd.AddCommand(formInitCmd)
	formCmd.AddCommand(formBuildCmd)
	formCmd.AddCommand(formListCmd)
}
