package gitutil

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Info struct {
	Root       string
	OriginURL  string
	BaseBranch string
	BaseCommit string
}

func Preflight(ctx context.Context, repoPath string) (Info, error) {
	root, err := git(ctx, repoPath, "rev-parse", "--show-toplevel")
	if err != nil {
		return Info{}, errors.New("target path is not a git repository")
	}
	origin, err := git(ctx, repoPath, "remote", "get-url", "origin")
	if err != nil {
		return Info{}, errors.New("target repository must have an origin remote")
	}
	status, err := git(ctx, repoPath, "status", "--porcelain")
	if err != nil {
		return Info{}, fmt.Errorf("git status: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return Info{}, errors.New("target repository worktree must be clean")
	}
	branch, err := git(ctx, repoPath, "branch", "--show-current")
	if err != nil {
		return Info{}, fmt.Errorf("read current branch: %w", err)
	}
	commit, err := git(ctx, repoPath, "rev-parse", "HEAD")
	if err != nil {
		return Info{}, fmt.Errorf("read HEAD: %w", err)
	}
	return Info{
		Root:       strings.TrimSpace(root),
		OriginURL:  strings.TrimSpace(origin),
		BaseBranch: strings.TrimSpace(branch),
		BaseCommit: strings.TrimSpace(commit),
	}, nil
}

func CreateBranch(ctx context.Context, repoPath, branchName string) error {
	_, err := git(ctx, repoPath, "checkout", "-b", branchName)
	return err
}

func HasChanges(ctx context.Context, repoPath string) (bool, error) {
	status, err := git(ctx, repoPath, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(status) != "", nil
}

func CommitAll(ctx context.Context, repoPath, message string) error {
	if _, err := git(ctx, repoPath, "add", "-A"); err != nil {
		return err
	}
	changed, err := HasChanges(ctx, repoPath)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}
	_, err = git(ctx, repoPath, "commit", "-m", message)
	return err
}

func PushBranch(ctx context.Context, repoPath, branchName string) error {
	_, err := git(ctx, repoPath, "push", "-u", "origin", branchName)
	return err
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
