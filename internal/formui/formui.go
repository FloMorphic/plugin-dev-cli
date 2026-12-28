package formui

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/Inflowenger/plugin-dev-cli/internal/scaffold"
)

const DefaultUIDir = "ui"

// Options for scaffolding a form UI into a plugin project.
type Options struct {
	Dir     string
	Kind    manifest.FormKind
	Action  string
	EmptyUI bool
	UIDir   string // relative, default "ui"
	Name    string
	Force   bool
}

// Init scaffolds schema (+ optional framework guest) under ui/.
func Init(opts Options, m *manifest.Manifest) error {
	if opts.UIDir == "" {
		opts.UIDir = DefaultUIDir
	}
	if opts.Action == "" {
		if m != nil && len(m.Actions) > 0 {
			opts.Action = m.Actions[0]
		} else {
			opts.Action = "echo"
		}
	}
	if opts.Kind == "" {
		opts.Kind = manifest.FormJSONForms
	}
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}
	uiRoot := filepath.Join(dir, opts.UIDir)

	if !opts.Force {
		if _, err := os.Stat(filepath.Join(uiRoot, "schema.json")); err == nil {
			return fmt.Errorf("%s already exists — pass --force to overwrite", filepath.Join(opts.UIDir, "schema.json"))
		}
	}

	name := opts.Name
	if name == "" && m != nil {
		name = m.Name
	}
	if name == "" {
		name = "plugin"
	}

	data := scaffold.FormData{
		Data: scaffold.Data{
			Name:      name,
			IntroName: strings.ToUpper(strings.ReplaceAll(name, "-", ".")),
			Action:    opts.Action,
			Slug:      slug(name),
		},
		FormKind: string(opts.Kind),
		EmptyUI:  opts.EmptyUI,
		Action:   opts.Action,
	}

	// Always write the declarative contract first (data + fallback UI).
	shared := filepath.Join("templates", "form", "shared")
	if err := scaffold.WriteTemplates(shared, uiRoot, data); err != nil {
		return err
	}
	if opts.EmptyUI {
		if err := os.WriteFile(filepath.Join(uiRoot, "ui-schema.json"), []byte("{}\n"), 0o644); err != nil {
			return err
		}
	}

	switch opts.Kind {
	case manifest.FormJSONForms:
		// shared schema only
	case manifest.FormVue, manifest.FormReact, manifest.FormVanilla:
		kindRoot := filepath.Join("templates", "form", string(opts.Kind))
		if err := scaffold.WriteTemplates(kindRoot, uiRoot, data); err != nil {
			return err
		}
		if err := ensurePackageJSON(dir, opts.Kind); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported form kind %q", opts.Kind)
	}

	// Wiring snippets for the plugin SDK in use.
	sdk := manifest.SDKCLI
	if m != nil && m.SDK != "" {
		sdk = m.SDK
	}
	if err := writeWireSnippet(dir, uiRoot, sdk, opts.Kind, opts.Action); err != nil {
		return err
	}

	if m != nil {
		m.Form = &manifest.FormSpec{
			Kind:    opts.Kind,
			Action:  opts.Action,
			EmptyUI: opts.EmptyUI,
			UIDir:   opts.UIDir,
		}
		if err := m.Save(dir); err != nil {
			return err
		}
	}

	fmt.Printf("scaffolded %s form in %s/\n", opts.Kind, opts.UIDir)
	switch opts.Kind {
	case manifest.FormJSONForms:
		fmt.Println("Next: wire ui/schema.json + ui/ui-schema.json into your action Form (see ui/WIRE.md)")
	default:
		fmt.Println("Next:")
		fmt.Println("  npm install")
		fmt.Println("  plugin-dev form build")
		fmt.Println("  embed ui/renderer-*.js (see ui/WIRE.md)")
	}
	return nil
}

// Build runs @inflowenger/ui-compile against the project's ui/ directory.
func Build(dir string) error {
	if dir == "" {
		dir = "."
	}
	uiDir := filepath.Join(dir, DefaultUIDir)
	if m, err := manifest.Load(dir); err == nil && m.Form != nil && m.Form.UIDir != "" {
		uiDir = filepath.Join(dir, m.Form.UIDir)
	}
	if _, err := os.Stat(uiDir); err != nil {
		return fmt.Errorf("no ui/ directory — run plugin-dev form init first")
	}

	relUI := filepath.Base(uiDir)
	if rel, err := filepath.Rel(dir, uiDir); err == nil {
		relUI = rel
	}

	// Prefer a locally installed ui-compile binary after npm install.
	localBin := filepath.Join(dir, "node_modules", ".bin", "ui-compile")
	if _, err := os.Stat(localBin); err == nil {
		fmt.Printf("running: %s %s\n", localBin, relUI)
		cmd := exec.Command(localBin, relUI)
		cmd.Dir = dir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	fmt.Printf("running: npx --yes @inflowenger/ui-compile %s\n", relUI)
	cmd := exec.Command("npx", "--yes", "@inflowenger/ui-compile", relUI)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func ensurePackageJSON(dir string, kind manifest.FormKind) error {
	path := filepath.Join(dir, "package.json")
	var pkg map[string]any
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &pkg); err != nil {
			return fmt.Errorf("parse package.json: %w", err)
		}
	} else {
		pkg = map[string]any{
			"name":    "plugin-ui",
			"private": true,
			"type":    "module",
		}
	}

	scripts, _ := pkg["scripts"].(map[string]any)
	if scripts == nil {
		scripts = map[string]any{}
	}
	scripts["build:ui"] = "ui-compile ./ui"
	pkg["scripts"] = scripts

	dev, _ := pkg["devDependencies"].(map[string]any)
	if dev == nil {
		dev = map[string]any{}
	}
	dev["@inflowenger/ui-compile"] = "^0.1.1"
	dev["@inflowenger/plugin-sandbox"] = "^0.1.1"
	dev["typescript"] = "^5.6.0"
	if kind == manifest.FormReact {
		dev["react"] = "^19.0.0"
		dev["react-dom"] = "^19.0.0"
		dev["@types/react"] = "^19.0.0"
		dev["@types/react-dom"] = "^19.0.0"
	}
	if kind == manifest.FormVue {
		dev["vue"] = "^3.5.0"
		dev["vite"] = "^8.0.0"
		dev["@vitejs/plugin-vue"] = "^6.0.0"
	}
	pkg["devDependencies"] = dev

	b, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func writeWireSnippet(dir, uiRoot string, sdk manifest.SDK, kind manifest.FormKind, action string) error {
	var body string
	switch sdk {
	case manifest.SDKGo, manifest.SDKXGo, manifest.SDKCLI:
		body = goWire(kind, action)
	case manifest.SDKNode:
		body = nodeWire(kind, action)
	case manifest.SDKPython:
		body = pythonWire(kind, action)
	default:
		body = goWire(kind, action)
	}
	return os.WriteFile(filepath.Join(uiRoot, "WIRE.md"), []byte(body), 0o644)
}

func goWire(kind manifest.FormKind, action string) string {
	base := fmt.Sprintf(`# Wiring this form (Go / CLI / XGo)

Schema files:
- `+"`ui/schema.json`"+` → FormBuilder.Jsonschema (data contract)
- `+"`ui/ui-schema.json`"+` → FormBuilder.Jsonui (layout; may be `+"`{}`"+`)

`+"```go"+`
import (
    "embed"
    "github.com/Inflowenger/go-plugin-sdk/formkit"
    "github.com/Inflowenger/go-plugin-sdk/sdkv1"
)

//go:embed ui/schema.json
var schemaJSON []byte

//go:embed ui/ui-schema.json
var uiJSON []byte
`)

	switch kind {
	case manifest.FormJSONForms:
		return base + fmt.Sprintf(`
p.AddAction(sdkv1.Action{
    Method: "%s",
    Title:  "%s",
    Form: sdkv1.FormBuilder{
        Jsonschema: string(schemaJSON),
        Jsonui:     string(uiJSON),
    },
    RequestHandler: handler,
})
`+"```"+`
`, action, action)
	case manifest.FormVue:
		return base + fmt.Sprintf(`
//go:embed ui/renderer-vue.js
var rendererBundle embed.FS

form := formkit.New("%s").Add(
    formkit.Text("message", "Message").Required(),
).Renderer(
    formkit.MustRendererFS(rendererBundle, "ui/renderer-vue.js",
        formkit.Framework("vue"),
    ),
).Build()
// Or hand-wire Jsonschema/Jsonui from the embed bytes above + Renderer.

p.AddAction(sdkv1.Action{Method: "%s", Form: form, RequestHandler: handler})
`+"```"+`

Build the bundle first: `+"`plugin-dev form build`"+` → `+"`ui/renderer-vue.js`"+`.
`, action, action)
	case manifest.FormReact:
		return base + fmt.Sprintf(`
//go:embed ui/renderer-react.js
var rendererBundle embed.FS

form := formkit.New("%s").Add(
    formkit.Text("message", "Message").Required(),
).Renderer(
    formkit.MustRendererFS(rendererBundle, "ui/renderer-react.js",
        formkit.Framework("react"),
    ),
).Build()

p.AddAction(sdkv1.Action{Method: "%s", Form: form, RequestHandler: handler})
`+"```"+`

Build: `+"`plugin-dev form build`"+` → `+"`ui/renderer-react.js`"+`.
`, action, action)
	default: // vanilla
		return base + fmt.Sprintf(`
//go:embed ui/renderer-vanilla.js
var rendererBundle embed.FS

form := formkit.New("%s").Add(
    formkit.Text("message", "Message").Required(),
).Renderer(
    formkit.MustRendererFS(rendererBundle, "ui/renderer-vanilla.js",
        formkit.Framework("vanilla"),
    ),
).Build()

p.AddAction(sdkv1.Action{Method: "%s", Form: form, RequestHandler: handler})
`+"```"+`

Build: `+"`plugin-dev form build`"+` → `+"`ui/renderer-vanilla.js`"+`.
`, action, action)
	}
}

func nodeWire(kind manifest.FormKind, action string) string {
	s := fmt.Sprintf(`# Wiring this form (Node)

`+"```ts"+`
import { readFileSync } from "node:fs";
import { formkit } from "@inflowenger/node-plugin-sdk";

const schema = readFileSync("ui/schema.json", "utf8");
const ui = readFileSync("ui/ui-schema.json", "utf8");
`)
	if kind == manifest.FormJSONForms {
		return s + fmt.Sprintf(`
p.addAction({
  method: "%s",
  form: { jsonschema: schema, jsonui: ui },
  requestHandler: async (job) => { /* ... */ },
});
`+"```"+`
`, action)
	}
	file := "ui/renderer-vue.js"
	fw := "vue"
	switch kind {
	case manifest.FormReact:
		file, fw = "ui/renderer-react.js", "react"
	case manifest.FormVanilla:
		file, fw = "ui/renderer-vanilla.js", "vanilla"
	}
	return s + fmt.Sprintf(`
const form = formkit.form("%s")
  .add(formkit.text("message", "Message").required())
  .renderer(formkit.mustRendererFile("%s", { framework: "%s" }))
  .build();

p.addAction({ method: "%s", form, requestHandler: async (job) => { /* ... */ } });
`+"```"+`

Run `+"`plugin-dev form build`"+` before starting the plugin.
`, action, file, fw, action)
}

func pythonWire(kind manifest.FormKind, action string) string {
	s := `# Wiring this form (Python)

` + "```python" + `
from pathlib import Path
import formkit

schema = Path("ui/schema.json").read_text()
ui = Path("ui/ui-schema.json").read_text()
`
	if kind == manifest.FormJSONForms {
		return s + fmt.Sprintf(`
# Attach schema/ui on the Action form fields for your SDK version.
`+"```"+`
`)
	}
	file := "ui/renderer-vue.js"
	fw := "vue"
	switch kind {
	case manifest.FormReact:
		file, fw = "ui/renderer-react.js", "react"
	case manifest.FormVanilla:
		file, fw = "ui/renderer-vanilla.js", "vanilla"
	}
	return s + fmt.Sprintf(`
form = (
    formkit.form("%s")
    .add(formkit.text("message", "Message").required())
    .renderer(formkit.must_renderer_file("%s", framework="%s"))
    .build()
)
`+"```"+`

Run `+"`plugin-dev form build`"+` first.
`, action, file, fw)
}

func slug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prev := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prev = false
			continue
		}
		if !prev {
			b.WriteByte('-')
			prev = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "plugin"
	}
	return out
}
