//go:build windows

package process

import (
	"os"
	"os/exec"
)

func configureDetached(cmd *exec.Cmd) {
	// No process-group setup on Windows for this CLI.
}

func stopPID(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Kill()
}
