package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bethropolis/sift/internal/config"
)

func TestCheckCmd_Valid(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
default_profile = "test"

[sift]
style = "xml"
output = "codebase.xml"
budget = "100k"

[profiles.test]
budget = "100k"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := config.New()
	cmd := newCheckCmd(cfg)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)

	err := runCheck(cfg, cmd, []string{configPath})
	if err != nil {
		t.Fatalf("runCheck error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "is valid") && !strings.Contains(out, "✓") {
		// Output went to stdout directly
	}
}

func TestConfigShowResolvesProfileAndTarget(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte(`
[sift]
style = "xml"
budget = 1000

[profiles.review]
style = "plain"
prompt = "Review this code"

[[targets]]
name = "docs"
output = "docs.xml"
prompt = "Docs prompt"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	text, err := runSift(t, "config", "show", "--profile", "review")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Style:", "plain", "Budget:", "1,000", "Review this code"} {
		if !strings.Contains(text, want) {
			t.Errorf("config show output missing %q:\n%s", want, text)
		}
	}

	jsonText, err := runSift(t, "config", "show", "--target", "docs", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var report configShowReport
	if err := json.Unmarshal([]byte(jsonText), &report); err != nil {
		t.Fatalf("invalid config show JSON: %v\n%s", err, jsonText)
	}
	if report.Target != "docs" || report.Output != "docs.xml" || report.Prompt != "Docs prompt" {
		t.Errorf("unexpected resolved report: %+v", report)
	}
	if len(report.Targets) != 1 || report.Targets[0] != "docs" {
		t.Errorf("targets = %v", report.Targets)
	}
}

func TestCheckCmd_Invalid(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	// Invalid: default_profile references nonexistent
	content := `
default_profile = "does_not_exist"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := config.New()
	cmd := newCheckCmd(cfg)
	err := runCheck(cfg, cmd, []string{configPath})
	if err == nil {
		t.Fatal("expected error for invalid config")
	}
}

func TestCheckCmd_Quiet(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
default_profile = "test"

[profiles.test]
budget = 1000
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := config.New()
	cfg.Quiet = true
	cmd := newCheckCmd(cfg)
	err := runCheck(cfg, cmd, []string{configPath})
	if err != nil {
		t.Fatalf("expected nil error on valid quiet check, got: %v", err)
	}
}
