package process

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/FloMorphic/plugin-dev-cli/internal/manifest"
	"github.com/FloMorphic/plugin-dev-cli/internal/xgomod"
)

// StartCommand returns the argv and working directory to run a scaffolded plugin.
func StartCommand(sdk manifest.SDK, dir string) (name string, args []string, workDir string, err error) {
	workDir = dir
	switch sdk {
	case manifest.SDKGo:
		return "go", []string{"run", "."}, dir, nil
	case manifest.SDKXGo:
		if root, rel, ok := xgomod.FindSDKRoot(dir); ok && rel != "." {
			return "xgo", []string{"run", "./" + rel}, root, nil
		}
		return "xgo", []string{"run", "."}, dir, nil
	case manifest.SDKNode:
		if _, e := os.Stat(filepath.Join(dir, "package.json")); e == nil {
			return "npm", []string{"start"}, dir, nil
		}
		return "npx", []string{"tsx", "src/main.ts"}, dir, nil
	case manifest.SDKPython:
		venv := filepath.Join(dir, ".venv", "bin", "python")
		if _, e := os.Stat(venv); e == nil {
			return venv, []string{"main.py"}, dir, nil
		}
		// Windows venv layout
		venvWin := filepath.Join(dir, ".venv", "Scripts", "python.exe")
		if _, e := os.Stat(venvWin); e == nil {
			return venvWin, []string{"main.py"}, dir, nil
		}
		return "python3", []string{"main.py"}, dir, nil
	case manifest.SDKCLI:
		return "", nil, "", fmt.Errorf("cli mode runs inside ipd — use ipd run")
	default:
		return "", nil, "", fmt.Errorf("unsupported sdk %q", sdk)
	}
}

// RunForeground starts the SDK process attached to this terminal.
func RunForeground(sdk manifest.SDK, dir string) error {
	name, args, workDir, err := StartCommand(sdk, dir)
	if err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	cmd.Dir = workDir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()
	fmt.Printf("running: %s %s (in %s)\n", name, strings.Join(args, " "), workDir)
	return cmd.Run()
}

// RunDetached starts the process in the background and writes a pid file.
func RunDetached(sdk manifest.SDK, dir string) (int, error) {
	name, args, workDir, err := StartCommand(sdk, dir)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Join(dir, manifest.PidDir), 0o755); err != nil {
		return 0, err
	}
	logPath := filepath.Join(dir, manifest.PidDir, "plugin.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return 0, err
	}

	cmd := exec.Command(name, args...)
	cmd.Dir = workDir
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Env = os.Environ()
	configureDetached(cmd)

	if err := cmd.Start(); err != nil {
		logFile.Close()
		return 0, err
	}
	pid := cmd.Process.Pid
	if err := os.WriteFile(manifest.PidPath(dir), []byte(strconv.Itoa(pid)+"\n"), 0o644); err != nil {
		_ = cmd.Process.Kill()
		logFile.Close()
		return 0, err
	}
	go func() {
		_ = cmd.Wait()
		logFile.Close()
	}()
	fmt.Printf("started pid %d (log: %s)\n", pid, logPath)
	return pid, nil
}

// Stop kills the process recorded in the pid file.
func Stop(dir string) error {
	path := manifest.PidPath(dir)
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("no running plugin found (%s)", path)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 0 {
		return fmt.Errorf("invalid pid file %s", path)
	}
	if err := stopPID(pid); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("stop pid %d: %w", pid, err)
	}
	_ = os.Remove(path)
	fmt.Printf("stopped pid %d\n", pid)
	return nil
}
