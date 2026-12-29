package scaffold

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FloMorphic/plugin-dev-cli/internal/manifest"
)

func TestGenerateGo(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "hello-world"
	m.Author = "tester"
	m.SDK = manifest.SDKGo
	m.Actions = []string{"echo"}

	if err := Generate(manifest.SDKGo, dir, &m); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"main.go", "go.mod", ".gitignore", ".env.inflow.example", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
	}
	body, _ := os.ReadFile(filepath.Join(dir, "main.go"))
	if !contains(string(body), "HELLO.WORLD") {
		t.Fatalf("intro name missing in %s", body)
	}
}

func TestGenerateXGo(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	m.Name = "hello-xgo"
	m.Author = "tester"
	m.SDK = manifest.SDKXGo
	m.Actions = []string{"echo"}

	if err := Generate(manifest.SDKXGo, dir, &m); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"main.xgo", "go.mod", ".gitignore", ".env.inflow.example", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
	}
	sum, _ := os.ReadFile(filepath.Join(dir, "go.sum"))
	if !contains(string(sum), "github.com/inflowenger/xgo-plugin-sdk") {
		t.Fatalf("xgo sdk missing from go.sum: %s", sum)
	}
}

func TestGenerateCLINoop(t *testing.T) {
	dir := t.TempDir()
	m := manifest.Default()
	if err := Generate(manifest.SDKCLI, dir, &m); err != nil {
		t.Fatal(err)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		})())
}
