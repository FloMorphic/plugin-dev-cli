package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	m := Default()
	m.Name = "demo"
	m.SDK = SDKGo
	m.Actions = []string{"echo", "ping"}
	m.ExtensionID = "ext-1"
	m.PluginID = "demo-id"

	if err := m.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "demo" || got.SDK != SDKGo || got.PluginID != "demo-id" {
		t.Fatalf("got %+v", got)
	}
	if len(got.Actions) != 2 {
		t.Fatalf("actions %v", got.Actions)
	}
}

func TestWriteEnv(t *testing.T) {
	dir := t.TempDir()
	if err := WriteEnv(dir, "PLUGIN_ID=x\n"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, EnvFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "PLUGIN_ID=x\n" {
		t.Fatalf("body %q", b)
	}
}

func TestParseSDK(t *testing.T) {
	if _, err := ParseSDK("nope"); err == nil {
		t.Fatal("expected error")
	}
	s, err := ParseSDK("cli")
	if err != nil || s != SDKCLI {
		t.Fatalf("%v %v", s, err)
	}
}
