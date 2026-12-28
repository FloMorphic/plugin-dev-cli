package formui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FloMorphic/plugin-dev-cli/internal/manifest"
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
		if _, err := os.Stat(filepath.Join(dir, "ui", "echo", f)); err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
	}
	if len(m.Forms) != 1 || m.Forms[0].Kind != manifest.FormJSONForms {
		t.Fatalf("manifest forms %+v", m.Forms)
	}
}

func TestInitEmptyUI(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, Action: "echo", EmptyUI: true}, &m); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "ui", "echo", "ui-schema.json"))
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
	if _, err := os.Stat(filepath.Join(dir, "ui", "echo", "vue", "main.ts")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "echo", "vue", "App.vue")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "package.json")); err != nil {
		t.Fatal(err)
	}
}

func TestInitNoOverwriteSameAction(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, Action: "echo"}, &m); err != nil {
		t.Fatal(err)
	}
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, Action: "echo"}, &m); err == nil {
		t.Fatal("expected overwrite error")
	}
}

func TestInitSecondActionAlongsideFirst(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "demo"
	m.SDK = manifest.SDKGo
	m.Actions = []string{"echo"}

	if err := Init(Options{Dir: dir, Kind: manifest.FormVue, Action: "echo"}, &m); err != nil {
		t.Fatal(err)
	}
	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, Action: "ping"}, &m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "echo", "vue", "main.ts")); err != nil {
		t.Fatal("vue form should remain:", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "ping", "schema.json")); err != nil {
		t.Fatal("ping form missing:", err)
	}
	if len(m.Forms) != 2 {
		t.Fatalf("want 2 forms, got %+v", m.Forms)
	}
	foundPing := false
	for _, a := range m.Actions {
		if a == "ping" {
			foundPing = true
		}
	}
	if !foundPing {
		t.Fatalf("ping should be added to actions: %v", m.Actions)
	}
}

func TestInitAlongsideLegacyFlat(t *testing.T) {
	dir := t.TempDir()
	ui := filepath.Join(dir, "ui")
	if err := os.MkdirAll(ui, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ui, "schema.json"), []byte(`{"type":"object"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m := manifest.Default()
	m.Name = "demo"
	m.Actions = []string{"echo"}
	m.Form = &manifest.FormSpec{Kind: manifest.FormVue, Action: "echo", UIDir: "ui", Path: "ui"}

	if err := Init(Options{Dir: dir, Kind: manifest.FormJSONForms, Action: "ping"}, &m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "schema.json")); err != nil {
		t.Fatal("legacy flat schema should remain")
	}
	if _, err := os.Stat(filepath.Join(dir, "ui", "ping", "schema.json")); err != nil {
		t.Fatal(err)
	}
}
