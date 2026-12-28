package formui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
)

func TestInitJSONForms(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	m.SDK = manifest.SDKGo
	m.Actions = []string{"echo"}

	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, Action: "echo"}, &m); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"schema.json", "ui-schema.json", "WIRE.md", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, "ui", f)); err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
	}
	if m.Form == nil || m.Form.Kind != manifest.FormJSONForms {
		t.Fatalf("manifest form %+v", m.Form)
	}
}

func TestInitEmptyUI(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, EmptyUI: true}, &m); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "ui", "ui-schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "{}\n" {
		t.Fatalf("ui-schema %q", b)
	}
}

func TestInitVue(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	m.SDK = manifest.SDKGo
	if err := Init(Options{Dir: dir, Kind: manifest.FormVue, Action: "echo"}, &m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "vue", "main.ts")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "vue", "App.vue")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "package.json")); err != nil {
		t.Fatal(err)
	}
}

func TestInitNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms}, &m); err != nil {
		t.Fatal(err)
	}
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms}, &m); err == nil {
		t.Fatal("expected overwrite error")
	}
}
