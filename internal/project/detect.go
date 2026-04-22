package project

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Info struct {
	Type         string   `json:"type"`
	Manifests    []string `json:"manifests"`
	TestCommand  string   `json:"testCommand,omitempty"`
	BuildCommand string   `json:"buildCommand,omitempty"`
}

func Detect(repoPath string) Info {
	info := Info{Type: "unknown"}

	if exists(repoPath, "go.mod") {
		info.Type = "go"
		info.Manifests = append(info.Manifests, "go.mod")
		info.TestCommand = "go test ./..."
		info.BuildCommand = "go build ./..."
	}
	if exists(repoPath, "Cargo.toml") {
		info.Type = chooseType(info.Type, "rust")
		info.Manifests = append(info.Manifests, "Cargo.toml")
		info.TestCommand = chooseCommand(info.TestCommand, "cargo test")
		info.BuildCommand = chooseCommand(info.BuildCommand, "cargo build")
	}
	if exists(repoPath, "pyproject.toml") {
		info.Type = chooseType(info.Type, "python")
		info.Manifests = append(info.Manifests, "pyproject.toml")
		info.TestCommand = chooseCommand(info.TestCommand, "python -m pytest")
	}
	if exists(repoPath, "package.json") {
		info.Type = chooseType(info.Type, "node")
		info.Manifests = append(info.Manifests, "package.json")
		test, build := packageScripts(repoPath)
		info.TestCommand = chooseCommand(info.TestCommand, test)
		info.BuildCommand = chooseCommand(info.BuildCommand, build)
	}
	if matches, _ := filepath.Glob(filepath.Join(repoPath, "*.sln")); len(matches) > 0 {
		info.Type = chooseType(info.Type, "dotnet")
		info.Manifests = append(info.Manifests, filepath.Base(matches[0]))
		info.TestCommand = chooseCommand(info.TestCommand, "dotnet test")
		info.BuildCommand = chooseCommand(info.BuildCommand, "dotnet build")
	}

	return info
}

func chooseType(current, candidate string) string {
	if current == "" || current == "unknown" {
		return candidate
	}
	return current
}

func chooseCommand(current, candidate string) string {
	if current == "" {
		return candidate
	}
	return current
}

func exists(repoPath, name string) bool {
	_, err := os.Stat(filepath.Join(repoPath, name))
	return err == nil
}

func packageScripts(repoPath string) (string, string) {
	data, err := os.ReadFile(filepath.Join(repoPath, "package.json"))
	if err != nil {
		return "npm test", ""
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return "npm test", ""
	}
	test := ""
	build := ""
	if _, ok := pkg.Scripts["test"]; ok {
		test = "npm test"
	}
	if _, ok := pkg.Scripts["build"]; ok {
		build = "npm run build"
	}
	return test, build
}
