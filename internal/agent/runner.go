package agent

import (
	"context"
	"os"
	"os/exec"
)

type Task struct {
	Name    string
	Prompt  string
	WorkDir string
}

type Runner interface {
	Run(context.Context, Task) (string, error)
}

type CodexRunner struct {
	Command string
	Args    []string
}

func NewCodexRunnerFromEnv() CodexRunner {
	command := os.Getenv("DEV_AGENT_PIPELINE_CODEX_CMD")
	if command == "" {
		command = "codex"
	}
	return CodexRunner{
		Command: command,
		Args:    []string{"exec", "--skip-git-repo-check"},
	}
}

func (r CodexRunner) Run(ctx context.Context, task Task) (string, error) {
	args := append([]string{}, r.Args...)
	args = append(args, task.Prompt)
	cmd := exec.CommandContext(ctx, r.Command, args...)
	cmd.Dir = task.WorkDir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

type MockRunner struct {
	Responses []string
	Calls     []Task
}

func (r *MockRunner) Run(_ context.Context, task Task) (string, error) {
	r.Calls = append(r.Calls, task)
	if len(r.Responses) == 0 {
		return defaultMockResponse(task.Name), nil
	}
	response := r.Responses[0]
	r.Responses = r.Responses[1:]
	return response, nil
}

func defaultMockResponse(name string) string {
	switch name {
	case "plan":
		return "Implementation plan\n\nRisks: none blocking.\n\nImplementation: update the target files described by the specification.\n\nTests: run the detected test command and verify behavior.\n\nTODO: capture follow-up work."
	case "build":
		return "Build iteration complete. No additional discoveries."
	default:
		return "Task complete."
	}
}
