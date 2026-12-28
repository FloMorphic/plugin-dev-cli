package manifest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const FileName = ".ipd.yaml"
const FileNameLegacy = ".plugin-dev.yaml"
const PidDir = ".ipd"
const PidDirLegacy = ".plugin-dev"
const PidFile = "pid"
const EnvFile = ".env.inflow"

// SDK is the scaffold / run mode for a plugin project.
type SDK string

const (
	SDKCLI    SDK = "cli"
	SDKGo     SDK = "go"
	SDKXGo    SDK = "xgo"
	SDKNode   SDK = "node"
	SDKPython SDK = "python"
)

func ParseSDK(s string) (SDK, error) {
	switch SDK(s) {
	case SDKCLI, SDKGo, SDKXGo, SDKNode, SDKPython:
		return SDK(s), nil
	default:
		return "", fmt.Errorf("unknown sdk %q (want cli|go|xgo|node|python)", s)
	}
}

// FormKind is how the plugin drawer UI is authored.
type FormKind string

const (
	FormJSONForms FormKind = "jsonforms" // declarative JSON Schema + UI Schema
	FormVue       FormKind = "vue"
	FormReact     FormKind = "react"
	FormVanilla   FormKind = "vanilla"
)

func ParseFormKind(s string) (FormKind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "jsonforms", "jsonform", "json-forms", "json_forms", "json-schema":
		return FormJSONForms, nil
	case "vue":
		return FormVue, nil
	case "react":
		return FormReact, nil
	case "vanilla":
		return FormVanilla, nil
	default:
		return "", fmt.Errorf("unknown form kind %q (want jsonforms|vue|react|vanilla)", s)
	}
}

// Manifest is the local project state written by init/register/scaffold.
type Manifest struct {
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
	Author      string   `yaml:"author"`
	Description string   `yaml:"description,omitempty"`
	SDK         SDK      `yaml:"sdk"`
	Actions     []string `yaml:"actions"`
	ExtensionID string   `yaml:"extensionId,omitempty"`
	PluginID    string   `yaml:"pluginId,omitempty"`
	APIURL      string   `yaml:"apiUrl,omitempty"`
	Dir         string   `yaml:"dir,omitempty"`
	// Forms are per-action drawer UIs under ui/<action>/.
	Forms []FormSpec `yaml:"forms,omitempty"`
	// Form is the legacy single-form field; migrated into Forms on load/save.
	Form *FormSpec `yaml:"form,omitempty"`
}

// FormSpec is one action's drawer UI scaffold.
type FormSpec struct {
	Kind     FormKind `yaml:"kind"`
	Action   string   `yaml:"action,omitempty"`
	EmptyUI  bool     `yaml:"emptyUi,omitempty"`
	// Path is relative to the project root, e.g. "ui/echo" or legacy "ui".
	Path string `yaml:"path,omitempty"`
	// UIDir is the forms root (default "ui"). Kept for older manifests.
	UIDir string `yaml:"uiDir,omitempty"`
}

func Default() Manifest {
	return Manifest{
		Version: "v0.0.1",
		Author:  "plugin developer",
		SDK:     SDKCLI,
		Actions: []string{"echo"},
	}
}

func dirOrDot(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

func Path(dir string) string {
	return filepath.Join(dirOrDot(dir), FileName)
}

func EnvPath(dir string) string {
	return filepath.Join(dirOrDot(dir), EnvFile)
}

func PidPath(dir string) string {
	dir = dirOrDot(dir)
	p := filepath.Join(dir, PidDir, PidFile)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	legacy := filepath.Join(dir, PidDirLegacy, PidFile)
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return p
}

func Load(dir string) (*Manifest, error) {
	path := Path(dir)
	b, err := os.ReadFile(path)
	if err != nil {
		// Accept projects scaffolded before the ipd rename.
		legacy := filepath.Join(dirOrDot(dir), FileNameLegacy)
		b, err = os.ReadFile(legacy)
		if err != nil {
			return nil, err
		}
		path = legacy
	}
	var m Manifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if m.SDK == "" {
		m.SDK = SDKCLI
	}
	if len(m.Actions) == 0 {
		m.Actions = []string{"echo"}
	}
	if m.Version == "" {
		m.Version = "v0.0.1"
	}
	m.normalizeForms()
	return &m, nil
}

// normalizeForms folds the legacy single Form into Forms.
func (m *Manifest) normalizeForms() {
	if m.Form != nil {
		found := false
		for _, f := range m.Forms {
			if f.Action == m.Form.Action && f.Action != "" {
				found = true
				break
			}
		}
		if !found {
			m.Forms = append([]FormSpec{*m.Form}, m.Forms...)
		}
		m.Form = nil
	}
}

// UpsertForm replaces or appends a form entry by action name.
func (m *Manifest) UpsertForm(spec FormSpec) {
	m.normalizeForms()
	for i, f := range m.Forms {
		if f.Action == spec.Action {
			m.Forms[i] = spec
			return
		}
	}
	m.Forms = append(m.Forms, spec)
}

// EnsureAction adds action to the Actions list when missing.
func (m *Manifest) EnsureAction(action string) {
	action = strings.TrimSpace(action)
	if action == "" {
		return
	}
	for _, a := range m.Actions {
		if a == action {
			return
		}
	}
	m.Actions = append(m.Actions, action)
}

func LoadOrDefault(dir string) *Manifest {
	m, err := Load(dir)
	if err != nil {
		d := Default()
		return &d
	}
	return m
}

func (m *Manifest) Save(dir string) error {
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	m.normalizeForms()
	b, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(Path(dir), b, 0o644)
}

func WriteEnv(dir, content string) error {
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(EnvPath(dir), []byte(content), 0o600)
}

func EnsureEnv(dir string) error {
	path := EnvPath(dir)
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return fmt.Errorf("%s not found — run ipd register or ipd env first", path)
}
