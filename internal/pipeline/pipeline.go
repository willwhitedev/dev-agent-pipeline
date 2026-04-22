package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"dev-agent-pipeline/internal/agent"
	"dev-agent-pipeline/internal/artifacts"
	"dev-agent-pipeline/internal/command"
	"dev-agent-pipeline/internal/gitutil"
	"dev-agent-pipeline/internal/project"
	"dev-agent-pipeline/internal/scoring"
)

type Config struct {
	RepoPath           string
	Prompt             string
	Threshold          int
	MaxPlanIterations  int
	MaxBuildIterations int
	BranchPrefix       string
	TestCommand        string
	BuildCommand       string
	DryRun             bool
}

type Result struct {
	RunID       string
	BranchName  string
	ArtifactDir string
	PlanScore   int
	DryRun      bool
	Pushed      bool
}

type Manifest struct {
	RunID        string       `json:"runId"`
	BranchName   string       `json:"branchName"`
	DryRun       bool         `json:"dryRun"`
	Repo         string       `json:"repo"`
	BaseBranch   string       `json:"baseBranch"`
	BaseCommit   string       `json:"baseCommit"`
	Project      project.Info `json:"project"`
	TestCommand  string       `json:"testCommand"`
	BuildCommand string       `json:"buildCommand,omitempty"`
	StartedAt    time.Time    `json:"startedAt"`
	FinishedAt   time.Time    `json:"finishedAt"`
}

func Run(ctx context.Context, cfg Config, runner agent.Runner) (Result, error) {
	cfg = withDefaults(cfg)
	if runner == nil {
		return Result{}, errors.New("agent runner is required")
	}

	repoAbs, err := filepath.Abs(cfg.RepoPath)
	if err != nil {
		return Result{}, err
	}
	gitInfo, err := gitutil.Preflight(ctx, repoAbs)
	if err != nil {
		return Result{}, err
	}

	projectInfo := project.Detect(repoAbs)
	testCommand := choose(cfg.TestCommand, projectInfo.TestCommand)
	buildCommand := choose(cfg.BuildCommand, projectInfo.BuildCommand)
	if testCommand == "" {
		return Result{}, errors.New("no test command detected; pass --test-command to define the final verification gate")
	}

	runID := newRunID()
	branchName := cfg.BranchPrefix + runID
	store := artifacts.New(repoAbs, runID)
	if !cfg.DryRun {
		if err := gitutil.CreateBranch(ctx, repoAbs, branchName); err != nil {
			return Result{}, fmt.Errorf("create feature branch: %w", err)
		}
	}

	manifest := Manifest{
		RunID:        runID,
		BranchName:   branchName,
		DryRun:       cfg.DryRun,
		Repo:         repoAbs,
		BaseBranch:   gitInfo.BaseBranch,
		BaseCommit:   gitInfo.BaseCommit,
		Project:      projectInfo,
		TestCommand:  testCommand,
		BuildCommand: buildCommand,
		StartedAt:    time.Now().UTC(),
	}

	plan, assessment, err := planLoop(ctx, cfg, runner, repoAbs, projectInfo, testCommand)
	if err != nil {
		writePartialArtifacts(store, manifest, plan, assessment)
		return Result{}, err
	}
	if err := writePlanArtifacts(store, manifest, plan, assessment); err != nil {
		return Result{}, err
	}

	testReport, discoveries, todo, err := buildLoop(ctx, cfg, runner, repoAbs, plan, buildCommand, testCommand)
	if err != nil {
		_ = store.WriteText("test-report.md", testReport)
		_ = store.WriteText("discoveries.md", discoveries)
		_ = store.WriteText("todo.md", todo)
		return Result{}, err
	}
	if err := store.WriteText("build-log.md", discoveries); err != nil {
		return Result{}, err
	}
	if err := store.WriteText("test-report.md", testReport); err != nil {
		return Result{}, err
	}
	if err := store.WriteText("discoveries.md", discoveries); err != nil {
		return Result{}, err
	}
	if err := store.WriteText("todo.md", todo); err != nil {
		return Result{}, err
	}

	manifest.FinishedAt = time.Now().UTC()
	if err := store.WriteJSON("manifest.json", manifest); err != nil {
		return Result{}, err
	}

	pushed := false
	if !cfg.DryRun {
		if err := gitutil.CommitAll(ctx, repoAbs, "Run agentic pipeline "+runID); err != nil {
			return Result{}, fmt.Errorf("commit pipeline result: %w", err)
		}
		if err := gitutil.PushBranch(ctx, repoAbs, branchName); err != nil {
			return Result{}, fmt.Errorf("push feature branch: %w", err)
		}
		pushed = true
	}

	return Result{
		RunID:       runID,
		BranchName:  branchName,
		ArtifactDir: store.Root,
		PlanScore:   assessment.Score,
		DryRun:      cfg.DryRun,
		Pushed:      pushed,
	}, nil
}

func withDefaults(cfg Config) Config {
	if cfg.RepoPath == "" {
		cfg.RepoPath = "."
	}
	if cfg.Threshold == 0 {
		cfg.Threshold = 85
	}
	if cfg.MaxPlanIterations == 0 {
		cfg.MaxPlanIterations = 5
	}
	if cfg.MaxBuildIterations == 0 {
		cfg.MaxBuildIterations = 10
	}
	if cfg.BranchPrefix == "" {
		cfg.BranchPrefix = "pipeline/"
	}
	return cfg
}

func planLoop(ctx context.Context, cfg Config, runner agent.Runner, repoPath string, info project.Info, testCommand string) (string, scoring.Assessment, error) {
	var plan string
	var assessment scoring.Assessment
	feedback := ""
	for i := 1; i <= cfg.MaxPlanIterations; i++ {
		prompt := planningPrompt(cfg.Prompt, info, testCommand, feedback)
		out, err := runner.Run(ctx, agent.Task{Name: "plan", Prompt: prompt, WorkDir: repoPath})
		if err != nil {
			return plan, assessment, fmt.Errorf("planning agent failed: %w", err)
		}
		plan = strings.TrimSpace(out)
		assessment = scoring.Assess(plan, cfg.Threshold)
		if assessment.Ready {
			return plan, assessment, nil
		}
		feedbackData, _ := json.MarshalIndent(assessment, "", "  ")
		feedback = "Previous plan did not pass readiness. Assessment:\n" + string(feedbackData)
	}
	return plan, assessment, fmt.Errorf("plan readiness score %d did not meet threshold %d", assessment.Score, cfg.Threshold)
}

func buildLoop(ctx context.Context, cfg Config, runner agent.Runner, repoPath, plan, buildCommand, testCommand string) (string, string, string, error) {
	var testReport strings.Builder
	var discoveries strings.Builder
	todo := "- Review generated changes and pipeline artifacts before opening a pull request.\n"

	if cfg.DryRun {
		testReport.WriteString("# Test Report\n\nDry run skipped build and final test execution.\n")
		discoveries.WriteString("# Discoveries\n\nDry run validated planning, project detection, and artifact generation only.\n")
		return testReport.String(), discoveries.String(), todo, nil
	}

	for i := 1; i <= cfg.MaxBuildIterations; i++ {
		buildOutput, err := runner.Run(ctx, agent.Task{Name: "build", Prompt: buildPrompt(plan, i), WorkDir: repoPath})
		discoveries.WriteString(fmt.Sprintf("# Build Iteration %d\n\n%s\n\n", i, strings.TrimSpace(buildOutput)))
		if err != nil {
			return testReport.String(), discoveries.String(), todo, fmt.Errorf("build agent failed on iteration %d: %w", i, err)
		}
		if buildCommand != "" {
			result := command.RunShell(ctx, repoPath, buildCommand)
			discoveries.WriteString("## Build Command\n\n```text\n" + result.Output + "\n```\n\n")
			if result.Err != nil {
				continue
			}
		}
		testResult := command.RunShell(ctx, repoPath, testCommand)
		testReport.WriteString(fmt.Sprintf("# Test Iteration %d\n\nCommand: `%s`\n\n```text\n%s\n```\n\n", i, testCommand, testResult.Output))
		if testResult.Err == nil {
			return testReport.String(), discoveries.String(), todo, nil
		}
	}
	return testReport.String(), discoveries.String(), todo, fmt.Errorf("test command did not pass after %d build iterations", cfg.MaxBuildIterations)
}

func writePlanArtifacts(store artifacts.Store, manifest Manifest, plan string, assessment scoring.Assessment) error {
	if err := store.WriteText("plan.md", plan+"\n"); err != nil {
		return err
	}
	if err := store.WriteJSON("plan-assessment.json", assessment); err != nil {
		return err
	}
	capabilities := "# Capabilities\n\nNo missing capabilities reported.\n"
	if len(assessment.MissingCapabilities) > 0 {
		capabilities = "# Capabilities\n\n"
		for _, cap := range assessment.MissingCapabilities {
			capabilities += "- " + cap + "\n"
		}
	}
	if err := store.WriteText("capabilities.md", capabilities); err != nil {
		return err
	}
	return store.WriteJSON("manifest.json", manifest)
}

func writePartialArtifacts(store artifacts.Store, manifest Manifest, plan string, assessment scoring.Assessment) {
	_ = writePlanArtifacts(store, manifest, plan, assessment)
}

func planningPrompt(spec string, info project.Info, testCommand, feedback string) string {
	return fmt.Sprintf(`Create a comprehensive, implementation-ready plan for this repo-agnostic pipeline run.

Specification:
%s

Detected project:
- type: %s
- manifests: %s
- test command: %s

The plan must include implementation steps, risks, testing strategy, expected files/modules, discoveries to watch for, and TODO handling.
If a required tool or skill is missing, include a line exactly like "Missing capability: <name>".
If an ambiguity blocks implementation, include a line containing "[blocking]".

%s`, spec, info.Type, strings.Join(info.Manifests, ", "), testCommand, feedback)
}

func buildPrompt(plan string, iteration int) string {
	return fmt.Sprintf(`Implement the accepted plan for iteration %d.

Accepted plan:
%s

Make the smallest repo-appropriate changes needed, run or prepare tests, and report discoveries or TODO items.`, iteration, plan)
}

func choose(explicit, detected string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	return detected
}

func newRunID() string {
	return time.Now().UTC().Format("20060102-150405")
}
