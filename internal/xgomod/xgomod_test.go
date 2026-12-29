package xgomod

import (
	"path/filepath"
	"testing"
)

func TestFindSDKRoot(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", "..", "..", "xgo-plugin-sdk"))
	plug := filepath.Join(root, "plugv1")
	gotRoot, rel, ok := FindSDKRoot(plug)
	if !ok {
		t.Skip("xgo-plugin-sdk checkout not beside plugin-dev-cli")
	}
	if gotRoot != root {
		t.Fatalf("root=%q want %q", gotRoot, root)
	}
	if rel != "plugv1" {
		t.Fatalf("rel=%q want plugv1", rel)
	}
}