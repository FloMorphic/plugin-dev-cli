package manifest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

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
	switch FormKind(s) {
	case FormJSONForms, FormVue, FormReact, FormVanilla:
		return FormKind(s), nil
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
	// Form describes the drawer UI scaffold under ui/.
	Form *FormSpec `yaml:"form,omitempty"`
}

// FormSpec is the UI half of a plugin project.
type FormSpec struct {
	Kind     FormKind `yaml:"kind"`
	Action   string   `yaml:"action,omitempty"`
	EmptyUI  bool     `yaml:"emptyUi,omitempty"`
	UIDir    string   `yaml:"uiDir,omitempty"` // default "ui"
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
	return &m, nil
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
