package xgomod

import (
	"os"
	"path/filepath"
	"strings"
)

// ModulePath is the Go module path for this SDK (see xgo-plugin-sdk/go.mod).
const ModulePath = "github.com/inflowenger/xgo-plugin-sdk"

// DefaultVersion is the semver tag plugins should require when not in-tree.
// Keep in sync with xgo-plugin-sdk/VERSION when cutting releases.
const DefaultVersion = "v0.1.0"

// FindSDKRoot walks upward from dir. If a parent contains go.mod for ModulePath,
// it returns that root and the relative path from root to dir.
func FindSDKRoot(dir string) (root, relFromRoot string, ok bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", false
	}
	for d := abs; ; d = filepath.Dir(d) {
		if isSDKModuleRoot(d) {
			rel, err := filepath.Rel(d, abs)
			if err != nil {
				return "", "", false
			}
			rel = filepath.ToSlash(rel)
			if rel == "." {
				return d, ".", true
			}
			return d, rel, true
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", "", false
		}
	}
}

func isSDKModuleRoot(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			mod := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			return mod == ModulePath
		}
	}
	return false
}