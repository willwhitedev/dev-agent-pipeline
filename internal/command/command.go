package command

import (
	"context"
	"os/exec"
	"runtime"
)

type Result struct {
	Command string
	Output  string
	Err     error
}

func RunShell(ctx context.Context, dir, command string) Result {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return Result{Command: command, Output: string(out), Err: err}
}
