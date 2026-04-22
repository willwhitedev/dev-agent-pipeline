package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"dev-agent-pipeline/internal/agent"
	"dev-agent-pipeline/internal/pipeline"
)

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}

	switch args[0] {
	case "run":
		return runPipeline(ctx, args[1:], stdout)
	case "-h", "--help", "help":
		printUsage(stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runPipeline(ctx context.Context, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var cfg pipeline.Config
	var specFile string
	fs.StringVar(&cfg.RepoPath, "repo", ".", "target repository path")
	fs.StringVar(&cfg.Prompt, "prompt", "", "prompt or implementation specification")
	fs.StringVar(&specFile, "spec-file", "", "path to a Markdown or text specification")
	fs.IntVar(&cfg.Threshold, "threshold", 85, "minimum plan readiness score")
	fs.IntVar(&cfg.MaxPlanIterations, "max-plan-iterations", 5, "maximum plan critique iterations")
	fs.IntVar(&cfg.MaxBuildIterations, "max-build-iterations", 10, "maximum build/test/analyze iterations")
	fs.StringVar(&cfg.BranchPrefix, "branch-prefix", "pipeline/", "prefix for generated feature branches")
	fs.StringVar(&cfg.TestCommand, "test-command", "", "test command override")
	fs.StringVar(&cfg.BuildCommand, "build-command", "", "optional build command override")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "plan and validate without branching, committing, or pushing")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if cfg.Prompt != "" && specFile != "" {
		return errors.New("use either --prompt or --spec-file, not both")
	}
	if cfg.Prompt == "" && specFile == "" {
		return errors.New("one of --prompt or --spec-file is required")
	}
	if specFile != "" {
		data, err := os.ReadFile(specFile)
		if err != nil {
			return fmt.Errorf("read spec file: %w", err)
		}
		cfg.Prompt = strings.TrimSpace(string(data))
	}

	runner := agent.NewCodexRunnerFromEnv()
	result, err := pipeline.Run(ctx, cfg, runner)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "run id: %s\n", result.RunID)
	fmt.Fprintf(stdout, "branch: %s\n", result.BranchName)
	fmt.Fprintf(stdout, "artifacts: %s\n", result.ArtifactDir)
	fmt.Fprintf(stdout, "plan score: %d\n", result.PlanScore)
	if result.DryRun {
		fmt.Fprintln(stdout, "dry run: skipped branch creation, commit, and push")
	} else {
		fmt.Fprintf(stdout, "pushed: %t\n", result.Pushed)
	}
	return nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "dev-agent-pipeline")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, `  dev-agent-pipeline run --repo <target-repo> --prompt "..."`)
	fmt.Fprintln(w, "  dev-agent-pipeline run --repo <target-repo> --spec-file path/to/spec.md")
}
