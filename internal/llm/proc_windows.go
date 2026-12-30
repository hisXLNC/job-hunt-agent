package llm

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// hideWindow stops a console window flashing up each time Claude Code runs.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// killTree ends a program and everything it started. Claude Code installed
// with npm is a batch file: ending that alone leaves the real program running,
// and using up the plan, with nobody waiting for its answer.
func killTree(p *os.Process) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	kill := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid))
	hideWindow(kill)
	kill.Run()
	return p.Kill()
}
