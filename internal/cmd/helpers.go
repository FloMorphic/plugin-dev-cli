package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Inflowenger/plugin-dev-cli/internal/api"
	"github.com/Inflowenger/plugin-dev-cli/internal/config"
	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
)

func apiClient() *api.Client {
	cfg := config.Load(flagAPIURL, flagToken)
	return api.New(cfg.APIURL, cfg.Token)
}

func resolveDir(name string) string {
	if flagDir != "" {
		return flagDir
	}
	if name != "" {
		return filepath.Join(".", slug(name))
	}
	return "."
}

func loadManifest(dir string) (*manifest.Manifest, error) {
	m, err := manifest.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("no %s in %s — run plugin-dev init first", manifest.FileName, dir)
	}
	return m, nil
}

func registerAndWriteEnv(m *manifest.Manifest, dir string) error {
	client := apiClient()
	cfg := config.Load(flagAPIURL, flagToken)

	var rec *api.ExtensionRecord
	var err error
	if m.ExtensionID != "" {
		fmt.Printf("updating extension %s…\n", m.ExtensionID)
		rec, err = client.UpdatePlugin(m.ExtensionID, m.Name, m.Description, string(m.SDK))
	} else {
		fmt.Printf("registering plugin %q with %s…\n", m.Name, cfg.APIURL)
		rec, err = client.RegisterPlugin(m.Name, m.Description, string(m.SDK))
	}
	if err != nil {
		return err
	}

	m.ExtensionID = rec.ID
	m.PluginID = rec.PluginID
	m.APIURL = cfg.APIURL

	fmt.Printf("fetching credentials for pluginId=%s…\n", rec.PluginID)
	env, err := client.FetchEnv(rec.ID)
	if err != nil {
		return err
	}
	if err := manifest.WriteEnv(dir, env.Env); err != nil {
		return err
	}
	if err := m.Save(dir); err != nil {
		return err
	}

	fmt.Printf("wrote %s\n", manifest.EnvPath(dir))
	fmt.Printf("wrote %s\n", manifest.Path(dir))
	fmt.Printf("  extension id : %s\n", m.ExtensionID)
	fmt.Printf("  plugin id    : %s\n", m.PluginID)
	return nil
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

func mustExistDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	return nil
}
