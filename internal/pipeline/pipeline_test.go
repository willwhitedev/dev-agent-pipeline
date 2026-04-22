package pipeline

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"dev-agent-pipeline/internal/agent"
)

func TestRunDryRunCreatesArtifactsWithoutPush(t *testing.T) {
	repo := newGoRepo(t)
	runner := &agent.MockRunner{}

	result, err := Run(context.Background(), Config{
		RepoPath: repo,
		Prompt:   "Add a small feature",
		DryRun:   true,
	}, runner)
	if err != nil {
		t.Fatal(err)
	}
	if !result.DryRun {
		t.Fatal("DryRun = false, want true")
	}
	if !strings.HasPrefix(result.BranchName, "pipeline/") {
		t.Fatalf("BranchName = %q, want pipeline prefix", result.BranchName)
	}
	if _, err := os.Stat(filepath.Join(result.ArtifactDir, "plan.md")); err != nil {
		t.Fatalf("plan artifact missing: %v", err)
	}
	currentBranch := gitOut(t, repo, "branch", "--show-current")
	if strings.TrimSpace(currentBranch) != "main" {
		t.Fatalf("current branch = %q, want main", strings.TrimSpace(currentBranch))
	}
}

func TestRunPushesUniqueFeatureBranch(t *testing.T) {
	if os.Getenv("DEV_AGENT_PIPELINE_TEST_PUSH") != "1" {
		t.Skip("set DEV_AGENT_PIPELINE_TEST_PUSH=1 to run local git push integration test")
	}
	repo := newGoRepo(t)
	origin := newBareRepo(t)
	git(t, repo, "remote", "set-url", "origin", fileURL(origin))
	runner := &agent.MockRunner{}

	result, err := Run(context.Background(), Config{
		RepoPath: repo,
		Prompt:   "Add a small feature",
	}, runner)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Pushed {
		t.Fatal("Pushed = false, want true")
	}
	heads := gitOut(t, repo, "ls-remote", "--heads", "origin", result.BranchName)
	if !strings.Contains(heads, result.BranchName) {
		t.Fatalf("remote branch %q not found in:\n%s", result.BranchName, heads)
	}
	if strings.TrimSpace(gitOut(t, repo, "branch", "--show-current")) != result.BranchName {
		t.Fatalf("pipeline should remain on feature branch %q", result.BranchName)
	}
}

func TestRunRequiresTestCommand(t *testing.T) {
	repo := newUnknownRepo(t)
	git(t, repo, "remote", "add", "origin", "https://example.invalid/repo.git")

	_, err := Run(context.Background(), Config{
		RepoPath: repo,
		Prompt:   "Do something",
		DryRun:   true,
	}, &agent.MockRunner{})
	if err == nil {
		t.Fatal("err = nil, want missing test command error")
	}
	if !strings.Contains(err.Error(), "no test command detected") {
		t.Fatalf("err = %v, want missing test command", err)
	}
}

func newGoRepo(t *testing.T) string {
	t.Helper()
	repo := newUnknownRepo(t)
	writeFile(t, filepath.Join(repo, "go.mod"), "module example.com/app\n\ngo 1.26\n")
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n\nfunc main() {}\n")
	writeFile(t, filepath.Join(repo, "main_test.go"), "package main\n\nimport \"testing\"\n\nfunc TestMainPackage(t *testing.T) {}\n")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "initial go project")
	git(t, repo, "remote", "add", "origin", "https://example.invalid/repo.git")
	return repo
}

func newUnknownRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	git(t, repo, "init", "-b", "main")
	git(t, repo, "config", "user.email", "test@example.com")
	git(t, repo, "config", "user.name", "Test User")
	writeFile(t, filepath.Join(repo, "README.md"), "# Test Repo\n")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "initial")
	return repo
}

func newBareRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "--bare")
	return dir
}

func fileURL(path string) string {
	return "file:///" + filepath.ToSlash(path)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, string(out))
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, string(out))
	}
	return string(out)
}
