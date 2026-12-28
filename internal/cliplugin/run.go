package cliplugin

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/Inflowenger/go-plugin-sdk/sdkv1"
	"github.com/Inflowenger/plugin-dev-cli/internal/manifest"
	"github.com/Inflowenger/plugin-dev-cli/internal/prompt"
)

// Options configures the embedded interactive plugin.
type Options struct {
	Dir      string
	Manifest *manifest.Manifest
}

// Run starts an interactive inflowv1 plugin in the foreground.
// Incoming jobs print to the terminal; the developer types a response.
func Run(opts Options) error {
	m := opts.Manifest
	if m == nil {
		return fmt.Errorf("manifest is required")
	}
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}
	envFile := manifest.EnvPath(dir)
	if err := manifest.EnsureEnv(dir); err != nil {
		return err
	}

	p, err := sdkv1.NewPlugin(sdkv1.WithDotEnv(envFile))
	if err != nil {
		return fmt.Errorf("connect plugin: %w", err)
	}

	p.Intro(sdkv1.PluginIntro{
		Name:    m.Name,
		Author:  m.Author,
		Version: m.Version,
	})

	var mu sync.Mutex // serialize interactive prompts across concurrent jobs

	actions := m.Actions
	if len(actions) == 0 {
		actions = []string{"echo"}
	}
	for _, method := range actions {
		method := method
		p.AddAction(sdkv1.Action{
			Method:      method,
			Title:       titleCase(method),
			Description: "Interactive CLI action — respond in the terminal",
			Icon:        sdkv1.Icon{Icon: "mdi-console"},
			RequestHandler: func(job sdkv1.Job) {
				handleJob(&mu, job)
			},
		})
	}

	if err := p.Start(); err != nil {
		return fmt.Errorf("start plugin: %w", err)
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║  plugin-dev CLI mode — listening for actions             ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Printf("  plugin id : %s\n", p.GetPluginId())
	fmt.Printf("  name      : %s (%s)\n", m.Name, m.Version)
	fmt.Printf("  actions   : %s\n", strings.Join(actions, ", "))
	fmt.Println()
	fmt.Println("When a flow calls this plugin, the request appears here.")
	fmt.Println("Respond with:")
	fmt.Println("  <json>                 complete with that payload")
	fmt.Println("  done <json>            same as above")
	fmt.Println("  error <message>        fail the job")
	fmt.Println("  progress <n> <title>   report progress (then prompt again)")
	fmt.Println("  <empty>                echo {\"ok\":true,\"echo\":<request>}")
	fmt.Println()
	fmt.Println("Press Ctrl-C to stop.")
	fmt.Println()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	fmt.Println("\nstopping…")
	return nil
}

func handleJob(mu *sync.Mutex, job sdkv1.Job) {
	mu.Lock()
	defer mu.Unlock()

	fmt.Println()
	fmt.Println("─── Incoming job ───────────────────────────────────────────")
	fmt.Printf("  action : %s\n", job.Action)
	fmt.Printf("  jobId  : %s\n", job.JobId)

	var pretty any
	raw := job.Req.Data
	if len(raw) == 0 {
		fmt.Println("  request: (empty)")
	} else if err := json.Unmarshal(raw, &pretty); err != nil {
		fmt.Printf("  request: %s\n", string(raw))
	} else {
		b, _ := json.MarshalIndent(pretty, "  ", "  ")
		fmt.Printf("  request:\n  %s\n", string(b))
	}
	fmt.Println("────────────────────────────────────────────────────────────")

	for {
		line, err := prompt.ReadLine("> ")
		if err != nil {
			log.Printf("stdin closed: %v", err)
			job.DoneWithError("operator disconnected")
			return
		}
		line = strings.TrimSpace(line)

		if line == "" {
			payload := map[string]any{"ok": true}
			if len(raw) > 0 {
				var echo any
				if json.Unmarshal(raw, &echo) == nil {
					payload["echo"] = echo
				} else {
					payload["echo"] = string(raw)
				}
			}
			job.Done(payload)
			fmt.Println("✓ done (echo)")
			return
		}

		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "error "):
			msg := strings.TrimSpace(line[6:])
			job.DoneWithError(msg)
			fmt.Println("✗ failed:", msg)
			return
		case strings.HasPrefix(lower, "progress "):
			rest := strings.TrimSpace(line[9:])
			parts := strings.SplitN(rest, " ", 2)
			n, err := strconv.Atoi(parts[0])
			if err != nil {
				fmt.Println("usage: progress <0-99> <title>")
				continue
			}
			title := "working"
			if len(parts) > 1 && parts[1] != "" {
				title = parts[1]
			}
			job.Progress(n, sdkv1.Frame{Title: title, Content: title})
			fmt.Printf("… progress %d%%\n", n)
			continue
		case strings.HasPrefix(lower, "done "):
			line = strings.TrimSpace(line[5:])
		}

		var data map[string]any
		if err := json.Unmarshal([]byte(line), &data); err != nil {
			fmt.Printf("invalid JSON (%v) — try again, or: error <msg>\n", err)
			continue
		}
		job.Done(data)
		fmt.Println("✓ done")
		return
	}
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '.' || r == '-' || r == '_' || r == ' '
	})
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, " ")
}
