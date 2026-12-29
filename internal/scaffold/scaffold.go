package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/FloMorphic/plugin-dev-cli/internal/manifest"
	"github.com/FloMorphic/plugin-dev-cli/internal/xgomod"
)

//go:embed all:templates
var templatesFS embed.FS

type Data struct {
	Name        string
	IntroName   string
	Author      string
	Version     string
	Module      string
	Slug        string
	Action      string
	Actions     []string
	Description string

	XGoSDKVersion string
	InTreeSDK     bool
	InTreeRelPath string
}

// Generate writes an SDK project into dir.
func Generate(sdk manifest.SDK, dir string, m *manifest.Manifest) error {
	if sdk == manifest.SDKCLI {
		// CLI mode needs only manifest + env — no project files.
		return nil
	}
	action := "echo"
	if len(m.Actions) > 0 {
		action = m.Actions[0]
	}
	s := slug(m.Name)
	data := Data{
		Name:        m.Name,
		IntroName:   introName(m.Name),
		Author:      m.Author,
		Version:     m.Version,
		Module:      "github.com/example/" + s,
		Slug:        s,
		Action:      action,
		Actions:     m.Actions,
		Description: m.Description,
	}
	if sdk == manifest.SDKXGo {
		data.XGoSDKVersion = xgomod.DefaultVersion
		if root, rel, ok := xgomod.FindSDKRoot(dir); ok && rel != "." {
			data.InTreeSDK = true
			data.InTreeRelPath = rel
			_ = root
		}
	}

	if err := WriteTemplates(filepath.Join("templates", string(sdk)), dir, data); err != nil {
		return err
	}
	if sdk == manifest.SDKXGo && data.InTreeSDK {
		_ = os.Remove(filepath.Join(dir, "go.mod"))
		_ = os.Remove(filepath.Join(dir, "tools.go"))
	}
	return nil
}

// WriteTemplates copies an embedded templates/<root> tree into outDir.
func WriteTemplates(root, outDir string, data any) error {
	entries, err := fs.ReadDir(templatesFS, root)
	if err != nil {
		return fmt.Errorf("templates %s: %w", root, err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	return walkWrite(root, outDir, data, entries)
}

// FormData extends Data with form-specific fields.
type FormData struct {
	Data
	FormKind string
	EmptyUI  bool
	Action   string
}

func walkWrite(root, outDir string, data any, entries []fs.DirEntry) error {
	for _, e := range entries {
		rel := filepath.Join(root, e.Name())
		if e.IsDir() {
			sub, err := fs.ReadDir(templatesFS, rel)
			if err != nil {
				return err
			}
			dest := filepath.Join(outDir, e.Name())
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			if err := walkWrite(rel, dest, data, sub); err != nil {
				return err
			}
			continue
		}
		body, err := templatesFS.ReadFile(rel)
		if err != nil {
			return err
		}
		name := e.Name()
		// Templates use .tmpl suffix; strip it for the output name.
		outName := strings.TrimSuffix(name, ".tmpl")
		// Leading underscore → dotfile (embed can't easily use .env* names in some tools).
		if strings.HasPrefix(outName, "_") {
			outName = "." + strings.TrimPrefix(outName, "_")
		}
		dest := filepath.Join(outDir, outName)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if strings.HasSuffix(name, ".tmpl") {
			tmpl, err := template.New(name).Option("missingkey=zero").Parse(string(body))
			if err != nil {
				return fmt.Errorf("parse %s: %w", rel, err)
			}
			f, err := os.Create(dest)
			if err != nil {
				return err
			}
			err = tmpl.Execute(f, data)
			f.Close()
			if err != nil {
				return err
			}
		} else {
			if err := os.WriteFile(dest, body, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func introName(name string) string {
	s := strings.ToUpper(name)
	s = strings.ReplaceAll(s, "-", ".")
	s = strings.ReplaceAll(s, " ", ".")
	s = strings.ReplaceAll(s, "_", ".")
	for strings.Contains(s, "..") {
		s = strings.ReplaceAll(s, "..", ".")
	}
	s = strings.Trim(s, ".")
	if s == "" {
		return "MY.PLUGIN"
	}
	return s
}

func slug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "plugin"
	}
	return out
}
