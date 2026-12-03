package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateConfigFile_Valid(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
default_profile = "full"

[sift]
style = "xml"
output = "codebase.xml"
budget = "150k"
compress_mode = "full"
fallback_mode = "signatures"
fallback_threshold = 0.9
ignore = ["vendor/**", "build/**"]

[modes]
full = ["cmd/**", "internal/**"]
signatures = ["web/**"]
skip = ["**/*.test.js"]

[profiles.full]
budget = "200k"

[profiles.tests]
extends = ["full"]
ignore = ["testdata/**"]

[[targets]]
name = "guidance"
profile = "full"
style = "markdown"
output = "guidance.md"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatalf("ValidateConfigFile failed: %v", err)
	}

	if !result.Valid {
		t.Fatalf("expected valid config, got issues: %v", result.Issues)
	}

	if result.Summary.DefaultProfile != "full" {
		t.Errorf("expected default_profile 'full', got %q", result.Summary.DefaultProfile)
	}
	if len(result.Summary.Profiles) != 2 {
		t.Errorf("expected 2 profiles, got %d", len(result.Summary.Profiles))
	}
	if len(result.Summary.Targets) != 1 {
		t.Errorf("expected 1 target, got %d", len(result.Summary.Targets))
	}
	if result.Summary.Modes == nil || result.Summary.Modes.FullCount != 2 {
		t.Errorf("expected modes summary with 2 full globs, got %v", result.Summary.Modes)
	}
}

func TestValidateConfigTokenizersAndOutlineSummary(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")
	content := `
[modes]
outline = ["docs/**"]

[profiles.bad]
tokenize_model = "definitely-not-a-model"

[[targets]]
name = "bad"
output = "out.md"
tokenize_model = "definitely-not-a-model"
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatal("expected invalid tokenizer config")
	}
	fields := map[string]bool{}
	for _, issue := range result.Issues {
		fields[issue.Field] = true
	}
	for _, field := range []string{"profiles.bad.tokenize_model", "target \"bad\".tokenize_model"} {
		if !fields[field] {
			t.Errorf("missing validation issue for %q: %+v", field, result.Issues)
		}
	}
	if result.Summary.Modes == nil || result.Summary.Modes.OutlineCount != 1 {
		t.Fatalf("modes summary = %+v, want one outline pattern", result.Summary.Modes)
	}
}

func TestValidateConfigFile_TableOrdering(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	// Misplaced default_profile after table header
	content := `
[sift]
style = "xml"

default_profile = "full"

[profiles.full]
budget = 100000
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatalf("ValidateConfigFile: %v", err)
	}

	if result.Valid {
		t.Errorf("expected invalid config due to misplaced default_profile")
	}

	foundOrderError := false
	for _, issue := range result.Errors() {
		if issue.Field == "default_profile" {
			foundOrderError = true
			break
		}
	}
	if !foundOrderError {
		t.Errorf("expected default_profile table order error, got: %v", result.Issues)
	}
}

func TestValidateConfigFile_MissingDefaultProfile(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
default_profile = "nonexistent"

[profiles.full]
budget = 100000
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatalf("ValidateConfigFile: %v", err)
	}

	if result.Valid {
		t.Errorf("expected invalid config for missing default_profile target")
	}
}

func TestValidateConfigFile_CircularExtends(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
[profiles.a]
extends = ["b"]

[profiles.b]
extends = ["a"]
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatalf("ValidateConfigFile: %v", err)
	}

	if result.Valid {
		t.Errorf("expected circular extends to fail validation")
	}
}

func TestValidateConfigFile_ConflictingPrompt(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
[sift]
prompt = "hello"
prompt_file = "prompt.md"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatalf("ValidateConfigFile: %v", err)
	}

	if result.Valid {
		t.Errorf("expected conflicting prompt/prompt_file to fail validation")
	}
}

func TestValidateConfigFile_SecurityEscape(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")

	content := `
[sift]
output = "../outside.xml"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatalf("ValidateConfigFile: %v", err)
	}

	if result.Valid {
		t.Errorf("expected path escape to fail validation")
	}
}

func TestValidateConfigFile_SecretsPatterns(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")
	if err := os.WriteFile(configPath, []byte("[secrets]\nextra_patterns = [\"[\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatal("invalid secret pattern passed sift check")
	}
	if len(result.Errors()) != 1 || result.Errors()[0].Field != "[secrets].extra_patterns[0]" {
		t.Errorf("issues = %v", result.Issues)
	}
}

func TestValidateConfigFile_TargetConfigProfile(t *testing.T) {
	tempDir := t.TempDir()
	moduleDir := filepath.Join(tempDir, "services", "api")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, ".sift.toml"), []byte("[profiles.module]\nextensions = [\"go\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(tempDir, ".sift.toml")
	content := `
[[targets]]
name = "api"
config = "services/api/.sift.toml"
profile = "module"
output = "api.md"
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid {
		t.Fatalf("target config profile rejected: %v", result.Issues)
	}
}

func TestValidateConfigFile_RelativeRootReadsModuleConfig(t *testing.T) {
	tempDir := t.TempDir()
	moduleDir := filepath.Join(tempDir, "module")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, ".sift.toml"), []byte("[sift]\nstyle = \"xml\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(tempDir, ".sift.toml")
	if err := os.WriteFile(configPath, []byte("[[targets]]\nname = \"api\"\nconfig = \"module/.sift.toml\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tempDir)
	result, err := ValidateConfigFile(configPath, ".")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid {
		t.Fatalf("relative root rejected a valid module config: %v", result.Issues)
	}
}

func TestValidateConfigFile_TargetConfigSemantics(t *testing.T) {
	tempDir := t.TempDir()
	moduleDir := filepath.Join(tempDir, "services", "api")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	module := `
[sift]
style = "bogus"
tokenize_model = "no-such-model"
ui_theme_file = "missing.toml"
fallback_threshold = 2.0
prompt_file = "missing-prompt.md"
`
	if err := os.WriteFile(filepath.Join(moduleDir, ".sift.toml"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(tempDir, ".sift.toml")
	if err := os.WriteFile(configPath, []byte(`
[[targets]]
name = "api"
config = "services/api/.sift.toml"
output = "api.md"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatal("invalid module config passed sift check")
	}
	for _, field := range []string{"[sift].style", "[sift].tokenize_model", "[sift].ui_theme_file", "[sift].fallback_threshold", "[sift].prompt_file"} {
		found := false
		for _, issue := range result.Issues {
			if issue.Field == field {
				found = true
			}
		}
		if !found {
			t.Errorf("missing issue for %s in %v", field, result.Issues)
		}
	}
}

func TestValidateConfigFile_UIThemeFileEverywhere(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")
	if err := os.WriteFile(configPath, []byte(`
[profiles.p]
ui_theme_file = "missing-theme.toml"

[[targets]]
name = "docs"
ui_theme_file = "missing-target-theme.toml"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{}
	for _, issue := range result.Issues {
		fields[issue.Field] = true
	}
	for _, want := range []string{"profiles.p.ui_theme_file", `target "docs".ui_theme_file`} {
		if !fields[want] {
			t.Errorf("missing issue for %s in %v", want, result.Issues)
		}
	}
}

func TestValidateConfigFile_TargetConfigMissing(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, ".sift.toml")
	content := `
[[targets]]
name = "api"
config = "missing.toml"
output = "api.md"
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := ValidateConfigFile(configPath, tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatal("expected missing target config to fail validation")
	}
	found := false
	for _, issue := range result.Errors() {
		if issue.Field == `target "api".config` {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing target config issue: %v", result.Issues)
	}
}

func TestValidateConfigFile_Nonexistent(t *testing.T) {
	tempDir := t.TempDir()
	_, err := ValidateConfigFile("", tempDir)
	if err == nil {
		t.Errorf("expected error for nonexistent .sift.toml")
	}
}

func TestValidateConfigFile_OwnSiftToml(t *testing.T) {
	// Root of repo contains .sift.toml
	root := filepath.Join("..", "..")
	siftToml := filepath.Join(root, ".sift.toml")
	if _, err := os.Stat(siftToml); err != nil {
		t.Skip("skipping, .sift.toml not found at repo root")
	}

	res, err := ValidateConfigFile(siftToml, root)
	if err != nil {
		t.Fatalf("ValidateConfigFile failed: %v", err)
	}
	if !res.Valid {
		t.Fatalf(".sift.toml at repo root is reported invalid: %v", res.Issues)
	}
	if res.Summary.DefaultProfile != "default" {
		t.Errorf("expected default_profile 'default', got %q", res.Summary.DefaultProfile)
	}
}
