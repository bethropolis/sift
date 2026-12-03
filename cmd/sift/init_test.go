package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/walker"
)

func TestInitUsesStyleOutputFile(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.Style = "xml"
	metas := []walker.FileMeta{
		{Path: "main.go", Size: 100},
		{Path: "go.mod", Size: 30},
	}
	generated := generateSiftConfig(root, metas, cfg, false)
	if !strings.Contains(generated, `"codebase.xml"`) {
		t.Errorf("XML init ignored the XML output file:\n%s", generated)
	}
	if strings.Contains(generated, `"codebase.md"`) {
		t.Errorf("XML init kept the Markdown output file:\n%s", generated)
	}
	if err := validateGenerated(root, generated); err != nil {
		t.Fatalf("generated config is invalid: %v", err)
	}
}

func TestInitEcosystemIgnores(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	metas := []walker.FileMeta{
		{Path: "package.json", Size: 100},
		{Path: "Cargo.toml", Size: 100},
		{Path: "pyproject.toml", Size: 100},
		{Path: "go.mod", Size: 30},
		{Path: "vendor/lib/lib.go", Size: 100},
	}
	generated := generateSiftConfig(root, metas, cfg, false)
	for _, want := range []string{
		`"node_modules/**"`, `".next/**"`, `"target/**"`,
		`".venv/**"`, `"__pycache__/**"`, `"vendor/**"`,
	} {
		if !strings.Contains(generated, want) {
			t.Errorf("missing ignore %s in:\n%s", want, generated)
		}
	}
	if err := validateGenerated(root, generated); err != nil {
		t.Fatalf("generated config is invalid: %v", err)
	}
}

func TestInitWorkspaceTargets(t *testing.T) {
	root := t.TempDir()
	for _, member := range []string{"services/api", "services/web"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(member)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "go.work"), []byte("go 1.26\n\nuse (\n\t./services/api\n\t./services/web\n)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.New()
	metas := []walker.FileMeta{{Path: "go.work", Size: 60}, {Path: "go.mod", Size: 30}}
	generated := generateSiftConfig(root, metas, cfg, true)
	if !strings.Contains(generated, `roots = ["services/api"]`) || !strings.Contains(generated, `roots = ["services/web"]`) {
		t.Errorf("workspace targets missing:\n%s", generated)
	}
	if err := validateGenerated(root, generated); err != nil {
		t.Fatalf("generated config is invalid: %v", err)
	}
}
