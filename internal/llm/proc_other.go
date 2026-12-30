//go:build !windows

package llm

import (
	"os"
	"os/exec"
)

func hideWindow(cmd *exec.Cmd) {}

func killTree(p *os.Process) error { return p.Kill() }
