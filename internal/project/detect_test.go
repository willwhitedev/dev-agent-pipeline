package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectGoProject(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.26\n")

	info := Detect(dir)
	if info.Type != "go" {
		t.Fatalf("Type = %q, want go", info.Type)
	}
	if info.TestCommand != "go test ./..." {
		t.Fatalf("TestCommand = %q, want go test ./...", info.TestCommand)
	}
	if info.BuildCommand != "go build ./..." {
		t.Fatalf("BuildCommand = %q, want go build ./...", info.BuildCommand)
	}
}

func TestDetectNodeScripts(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "package.json"), `{"scripts":{"test":"vitest","build":"vite build"}}`)

	info := Detect(dir)
	if info.Type != "node" {
		t.Fatalf("Type = %q, want node", info.Type)
	}
	if info.TestCommand != "npm test" {
		t.Fatalf("TestCommand = %q, want npm test", info.TestCommand)
	}
	if info.BuildCommand != "npm run build" {
		t.Fatalf("BuildCommand = %q, want npm run build", info.BuildCommand)
	}
}

func TestDetectUnknownProject(t *testing.T) {
	info := Detect(t.TempDir())
	if info.Type != "unknown" {
		t.Fatalf("Type = %q, want unknown", info.Type)
	}
	if info.TestCommand != "" {
		t.Fatalf("TestCommand = %q, want empty", info.TestCommand)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
