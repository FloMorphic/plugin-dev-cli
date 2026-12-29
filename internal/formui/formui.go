package formui

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/FloMorphic/plugin-dev-cli/internal/manifest"
	"github.com/FloMorphic/plugin-dev-cli/internal/scaffold"
)

const DefaultUIDir = "ui"

// Options for scaffolding a form UI into a plugin project.
type Options struct {
	Dir     string
	Kind    manifest.FormKind
	Action  string
	EmptyUI bool
	UIDir   string // forms root, default "ui"
	Name    string
	Force   bool
}

// Init scaffolds schema (+ optional framework guest) under ui/<action>/.
// Multiple actions can each have their own form without overwriting others.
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

	actionSlug := actionDirName(opts.Action)
	formRel := filepath.Join(opts.UIDir, actionSlug)
	formAbs := filepath.Join(dir, formRel)
	schemaPath := filepath.Join(formAbs, "schema.json")

	// Legacy flat layout: ui/schema.json (from the first form-init version).
	legacyFlat := filepath.Join(dir, opts.UIDir, "schema.json")
	if !opts.Force {
		if _, err := os.Stat(schemaPath); err == nil {
			return fmt.Errorf("%s already exists — pass --force to overwrite this action's form", filepath.Join(formRel, "schema.json"))
		}
		// Legacy flat ui/schema.json: only conflict when this is the same action.
		if _, err := os.Stat(legacyFlat); err == nil && !isDir(filepath.Join(dir, opts.UIDir, actionSlug)) {
			if ownsLegacyFlatForm(m, opts.Action, opts.UIDir) {
				return fmt.Errorf("%s already exists for action %q — pass --force, or choose another --action", filepath.Join(opts.UIDir, "schema.json"), opts.Action)
			}
			// Different action: write to ui/<action>/ and leave the flat files alone.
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

	if err := os.MkdirAll(formAbs, 0o755); err != nil {
		return err
	}

	shared := filepath.Join("templates", "form", "shared")
	if err := scaffold.WriteTemplates(shared, formAbs, data); err != nil {
		return err
	}
	if opts.EmptyUI {
		if err := os.WriteFile(filepath.Join(formAbs, "ui-schema.json"), []byte("{}\n"), 0o644); err != nil {
			return err
		}
	}

	switch opts.Kind {
	case manifest.FormJSONForms:
		// schema only
	case manifest.FormVue, manifest.FormReact, manifest.FormVanilla:
		kindRoot := filepath.Join("templates", "form", string(opts.Kind))
		if err := scaffold.WriteTemplates(kindRoot, formAbs, data); err != nil {
			return err
		}
		if err := ensurePackageJSON(dir, opts.Kind); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported form kind %q", opts.Kind)
	}

	sdk := manifest.SDKCLI
	if m != nil && m.SDK != "" {
		sdk = m.SDK
	}
	if err := writeWireSnippet(formAbs, formRel, sdk, opts.Kind, opts.Action); err != nil {
		return err
	}

	if m != nil {
		m.EnsureAction(opts.Action)
		m.UpsertForm(manifest.FormSpec{
			Kind:    opts.Kind,
			Action:  opts.Action,
			EmptyUI: opts.EmptyUI,
			Path:    formRel,
			UIDir:   opts.UIDir,
		})
		if err := m.Save(dir); err != nil {
			return err
		}
	}

	fmt.Printf("scaffolded %s form for action %q → %s/\n", opts.Kind, opts.Action, formRel)
	switch opts.Kind {
	case manifest.FormJSONForms:
		fmt.Printf("Next: wire %s/schema.json + ui-schema.json into the action Form (see %s/WIRE.md)\n", formRel, formRel)
	default:
		fmt.Println("Next:")
		fmt.Println("  npm install   # once per project")
		fmt.Println("  ipd form build")
		fmt.Printf("  embed %s/renderer-*.js (see %s/WIRE.md)\n", formRel, formRel)
	}
	return nil
}

// Build compiles every code-renderer guest under ui/<action>/.
func Build(dir string) error {
	if dir == "" {
		dir = "."
	}
	uiRoot := filepath.Join(dir, DefaultUIDir)
	if _, err := os.Stat(uiRoot); err != nil {
		return fmt.Errorf("no ui/ directory — run ipd form init first")
	}

	jobs := discoverCompileJobs(dir, uiRoot)
	// Also support legacy flat ui/vue/main.ts
	legacyVue := filepath.Join(uiRoot, "vue", "main.ts")
	if _, err := os.Stat(legacyVue); err == nil {
		jobs = append(jobs, compileJob{
			Entry: "ui/vue/main.ts",
			Out:   "ui/renderer-vue.js",
		})
	}
	legacyReact := filepath.Join(uiRoot, "react.ts")
	if _, err := os.Stat(legacyReact); err == nil {
		jobs = append(jobs, compileJob{
			Entry: "ui/react.ts",
			Out:   "ui/renderer-react.js",
		})
	}
	legacyVanilla := filepath.Join(uiRoot, "vanilla.ts")
	if _, err := os.Stat(legacyVanilla); err == nil {
		jobs = append(jobs, compileJob{
			Entry: "ui/vanilla.ts",
			Out:   "ui/renderer-vanilla.js",
		})
	}

	jobs = dedupeJobs(jobs)
	if len(jobs) == 0 {
		fmt.Println("no Vue/React/vanilla guests to build (jsonforms-only forms are ready as schema files)")
		return nil
	}

	bin := filepath.Join(dir, "node_modules", ".bin", "ui-compile")
	useLocal := false
	if _, err := os.Stat(bin); err == nil {
		useLocal = true
	}

	var failed int
	for _, job := range jobs {
		args := []string{job.Entry, "-o", job.Out}
		var cmd *exec.Cmd
		if useLocal {
			fmt.Printf("running: ui-compile %s -o %s\n", job.Entry, job.Out)
			cmd = exec.Command(bin, args...)
		} else {
			fmt.Printf("running: npx --yes @inflowenger/ui-compile %s -o %s\n", job.Entry, job.Out)
			cmd = exec.Command("npx", append([]string{"--yes", "@inflowenger/ui-compile"}, args...)...)
		}
		cmd.Dir = dir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "error building %s: %v\n", job.Entry, err)
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d form build(s) failed", failed)
	}
	return nil
}

type compileJob struct {
	Entry string
	Out   string
}

func discoverCompileJobs(projectDir, uiRoot string) []compileJob {
	var jobs []compileJob
	entries, err := os.ReadDir(uiRoot)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		// skip framework dirs at the flat root
		if name == "vue" || name == "node_modules" {
			continue
		}
		actionDir := filepath.Join(uiRoot, name)
		relAction := filepath.Join(DefaultUIDir, name)

		if _, err := os.Stat(filepath.Join(actionDir, "vue", "main.ts")); err == nil {
			jobs = append(jobs, compileJob{
				Entry: filepath.ToSlash(filepath.Join(relAction, "vue", "main.ts")),
				Out:   filepath.ToSlash(filepath.Join(relAction, "renderer-vue.js")),
			})
		}
		if _, err := os.Stat(filepath.Join(actionDir, "react.ts")); err == nil {
			jobs = append(jobs, compileJob{
				Entry: filepath.ToSlash(filepath.Join(relAction, "react.ts")),
				Out:   filepath.ToSlash(filepath.Join(relAction, "renderer-react.js")),
			})
		}
		if _, err := os.Stat(filepath.Join(actionDir, "vanilla.ts")); err == nil {
			jobs = append(jobs, compileJob{
				Entry: filepath.ToSlash(filepath.Join(relAction, "vanilla.ts")),
				Out:   filepath.ToSlash(filepath.Join(relAction, "renderer-vanilla.js")),
			})
		}
	}
	_ = projectDir
	return jobs
}

func dedupeJobs(jobs []compileJob) []compileJob {
	seen := map[string]bool{}
	out := make([]compileJob, 0, len(jobs))
	for _, j := range jobs {
		if seen[j.Entry] {
			continue
		}
		seen[j.Entry] = true
		out = append(out, j)
	}
	return out
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ownsLegacyFlatForm reports whether the flat ui/schema.json belongs to action.
func ownsLegacyFlatForm(m *manifest.Manifest, action, uiDir string) bool {
	if m == nil {
		return false
	}
	if m.Form != nil && m.Form.Action == action {
		return true
	}
	for _, f := range m.Forms {
		if f.Action != action {
			continue
		}
		if f.Path == "" || f.Path == uiDir {
			return true
		}
	}
	// Pre-Forms manifests: flat layout was for the first action.
	if len(m.Forms) == 0 && m.Form == nil && len(m.Actions) > 0 && m.Actions[0] == action {
		return true
	}
	return false
}

func actionDirName(action string) string {
	s := slug(action)
	// keep dots as path-safe dashes already handled by slug
	if s == "" {
		return "action"
	}
	return s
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
	// Prefer ipd form build so per-action -o paths are correct.
	scripts["build:ui"] = "ipd form build"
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

func writeWireSnippet(formAbs, formRel string, sdk manifest.SDK, kind manifest.FormKind, action string) error {
	var body string
	switch sdk {
	case manifest.SDKGo, manifest.SDKXGo, manifest.SDKCLI:
		body = goWire(kind, action, formRel)
	case manifest.SDKNode:
		body = nodeWire(kind, action, formRel)
	case manifest.SDKPython:
		body = pythonWire(kind, action, formRel)
	default:
		body = goWire(kind, action, formRel)
	}
	return os.WriteFile(filepath.Join(formAbs, "WIRE.md"), []byte(body), 0o644)
}

func goWire(kind manifest.FormKind, action, formRel string) string {
	schema := filepath.ToSlash(filepath.Join(formRel, "schema.json"))
	ui := filepath.ToSlash(filepath.Join(formRel, "ui-schema.json"))
	base := fmt.Sprintf(`# Wiring this form (Go / XGo / CLI) — action %q

Schema files:
- `+"`%s`"+` → FormBuilder.Jsonschema
- `+"`%s`"+` → FormBuilder.Jsonui (may be `+"`{}`"+`)

`+"```go"+`
import (
    "embed"
    "github.com/Inflowenger/go-plugin-sdk/formkit"
    "github.com/Inflowenger/go-plugin-sdk/sdkv1"
)

//go:embed %s
var schemaJSON []byte

//go:embed %s
var uiJSON []byte
`, action, schema, ui, schema, ui)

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
		bundle := filepath.ToSlash(filepath.Join(formRel, "renderer-vue.js"))
		return base + fmt.Sprintf(`
//go:embed %s
var rendererBundle embed.FS

form := formkit.New("%s").Add(
    formkit.Text("message", "Message").Required(),
).Renderer(
    formkit.MustRendererFS(rendererBundle, "%s",
        formkit.Framework("vue"),
    ),
).Build()

p.AddAction(sdkv1.Action{Method: "%s", Form: form, RequestHandler: handler})
`+"```"+`

Build: `+"`ipd form build`"+` → `+"`%s`"+`.
`, bundle, action, bundle, action, bundle)
	case manifest.FormReact:
		bundle := filepath.ToSlash(filepath.Join(formRel, "renderer-react.js"))
		return base + fmt.Sprintf(`
//go:embed %s
var rendererBundle embed.FS

form := formkit.New("%s").Add(
    formkit.Text("message", "Message").Required(),
).Renderer(
    formkit.MustRendererFS(rendererBundle, "%s",
        formkit.Framework("react"),
    ),
).Build()

p.AddAction(sdkv1.Action{Method: "%s", Form: form, RequestHandler: handler})
`+"```"+`

Build: `+"`ipd form build`"+` → `+"`%s`"+`.
`, bundle, action, bundle, action, bundle)
	default:
		bundle := filepath.ToSlash(filepath.Join(formRel, "renderer-vanilla.js"))
		return base + fmt.Sprintf(`
//go:embed %s
var rendererBundle embed.FS

form := formkit.New("%s").Add(
    formkit.Text("message", "Message").Required(),
).Renderer(
    formkit.MustRendererFS(rendererBundle, "%s",
        formkit.Framework("vanilla"),
    ),
).Build()

p.AddAction(sdkv1.Action{Method: "%s", Form: form, RequestHandler: handler})
`+"```"+`

Build: `+"`ipd form build`"+` → `+"`%s`"+`.
`, bundle, action, bundle, action, bundle)
	}
}

func nodeWire(kind manifest.FormKind, action, formRel string) string {
	schema := filepath.ToSlash(filepath.Join(formRel, "schema.json"))
	ui := filepath.ToSlash(filepath.Join(formRel, "ui-schema.json"))
	s := fmt.Sprintf(`# Wiring this form (Node) — action %q

`+"```ts"+`
import { readFileSync } from "node:fs";
import { formkit } from "@inflowenger/node-plugin-sdk";

const schema = readFileSync("%s", "utf8");
const ui = readFileSync("%s", "utf8");
`, action, schema, ui)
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
	file := filepath.ToSlash(filepath.Join(formRel, "renderer-vue.js"))
	fw := "vue"
	switch kind {
	case manifest.FormReact:
		file, fw = filepath.ToSlash(filepath.Join(formRel, "renderer-react.js")), "react"
	case manifest.FormVanilla:
		file, fw = filepath.ToSlash(filepath.Join(formRel, "renderer-vanilla.js")), "vanilla"
	}
	return s + fmt.Sprintf(`
const form = formkit.form("%s")
  .add(formkit.text("message", "Message").required())
  .renderer(formkit.mustRendererFile("%s", { framework: "%s" }))
  .build();

p.addAction({ method: "%s", form, requestHandler: async (job) => { /* ... */ } });
`+"```"+`

Run `+"`ipd form build`"+` before starting the plugin.
`, action, file, fw, action)
}

func pythonWire(kind manifest.FormKind, action, formRel string) string {
	schema := filepath.ToSlash(filepath.Join(formRel, "schema.json"))
	ui := filepath.ToSlash(filepath.Join(formRel, "ui-schema.json"))
	s := fmt.Sprintf(`# Wiring this form (Python) — action %q

`+"```python"+`
from pathlib import Path
import formkit

schema = Path("%s").read_text()
ui = Path("%s").read_text()
`, action, schema, ui)
	if kind == manifest.FormJSONForms {
		return s + `
# Attach schema/ui on the Action form fields for your SDK version.
` + "```" + `
`
	}
	file := filepath.ToSlash(filepath.Join(formRel, "renderer-vue.js"))
	fw := "vue"
	switch kind {
	case manifest.FormReact:
		file, fw = filepath.ToSlash(filepath.Join(formRel, "renderer-react.js")), "react"
	case manifest.FormVanilla:
		file, fw = filepath.ToSlash(filepath.Join(formRel, "renderer-vanilla.js")), "vanilla"
	}
	return s + fmt.Sprintf(`
form = (
    formkit.form("%s")
    .add(formkit.text("message", "Message").required())
    .renderer(formkit.must_renderer_file("%s", framework="%s"))
    .build()
)
`+"```"+`

Run `+"`ipd form build`"+` first.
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
