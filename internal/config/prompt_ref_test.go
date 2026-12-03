package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func writePromptConfig(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestResolvePromptRefLayers(t *testing.T) {
	root := writePromptConfig(t, `
[sift]
prompt_ref = "review"

[prompts.review]
text = "REVIEW PROMPT"

[prompts.docs]
text = "DOCS PROMPT"

[profiles.docs]
prompt_ref = "docs"

[[targets]]
name = "guided"
prompt_ref = "docs"
`)

	tests := []struct {
		name    string
		profile string
		target  string
		want    string
	}{
		{"sift default", "", "", "REVIEW PROMPT"},
		{"profile overrides sift", "docs", "", "DOCS PROMPT"},
		{"target overrides default", "", "guided", "DOCS PROMPT"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := New()
			cfg.RootDir = root
			cfg.Profile = tc.profile
			cfg.Target = tc.target
			var opts []ResolveOption
			if tc.target != "" {
				opts = append(opts, WithTarget(tc.target))
			}
			if err := ResolveConfig(cfg, nil, opts...); err != nil {
				t.Fatal(err)
			}
			if cfg.Prompt != tc.want {
				t.Errorf("prompt = %q, want %q", cfg.Prompt, tc.want)
			}
		})
	}
}

func TestResolvePromptRefLocalOverridesGlobalPrompt(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	if err := os.MkdirAll(filepath.Join(configHome, "sift"), 0o755); err != nil {
		t.Fatal(err)
	}
	global := filepath.Join(configHome, "sift", "config.toml")
	if err := os.WriteFile(global, []byte("[sift]\nprompt = \"GLOBAL PROMPT\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte(`
[sift]
prompt_ref = "review"

[prompts.review]
text = "LOCAL REF PROMPT"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := New()
	cfg.RootDir = root
	if err := ResolveConfig(cfg, nil); err != nil {
		t.Fatal(err)
	}
	if cfg.Prompt != "LOCAL REF PROMPT" {
		t.Errorf("prompt = %q, want local prompt_ref to win", cfg.Prompt)
	}
}

func TestResolvePromptRefFlagPrecedence(t *testing.T) {
	root := writePromptConfig(t, `
[sift]
prompt = "CONFIG PROMPT"

[prompts.review]
text = "FLAG REF PROMPT"
`)

	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	RegisterFlags(New(), flags)
	if err := flags.Set("prompt-ref", "review"); err != nil {
		t.Fatal(err)
	}
	cfg := New()
	cfg.RootDir = root
	cfg.PromptRef = "review"
	if err := ResolveConfig(cfg, flags, WithPromptRef("review")); err != nil {
		t.Fatal(err)
	}
	if cfg.Prompt != "FLAG REF PROMPT" {
		t.Errorf("explicit --prompt-ref lost: %q", cfg.Prompt)
	}

	flags = pflag.NewFlagSet("test", pflag.ContinueOnError)
	RegisterFlags(New(), flags)
	if err := flags.Set("prompt", "EXPLICIT PROMPT"); err != nil {
		t.Fatal(err)
	}
	cfg = New()
	cfg.RootDir = root
	cfg.Prompt = "EXPLICIT PROMPT"
	if err := ResolveConfig(cfg, flags, WithPromptRef("review")); err != nil {
		t.Fatal(err)
	}
	if cfg.Prompt != "EXPLICIT PROMPT" {
		t.Errorf("explicit --prompt lost: %q", cfg.Prompt)
	}
}

func TestResolvePromptRefErrors(t *testing.T) {
	root := writePromptConfig(t, `
[sift]
prompt = "inline"
prompt_ref = "missing"

[prompts.review]
text = "ok"
`)
	cfg := New()
	cfg.RootDir = root
	err := ResolveConfig(cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "only one") {
		t.Fatalf("conflicting sources error = %v", err)
	}

	root = writePromptConfig(t, "[sift]\nprompt_ref = \"missing\"\n")
	cfg = New()
	cfg.RootDir = root
	err = ResolveConfig(cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing ref error = %v", err)
	}
}

func TestCheckValidatesPromptRef(t *testing.T) {
	root := writePromptConfig(t, `
[sift]
prompt_ref = "missing"

[[targets]]
name = "docs"
prompt = "inline"
prompt_ref = "missing"
`)
	result, err := ValidateConfigFile(filepath.Join(root, ".sift.toml"), root)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatal("invalid prompt_refs passed sift check")
	}
	want := 0
	for _, issue := range result.Errors() {
		if strings.HasSuffix(issue.Field, ".prompt_ref") {
			want++
		}
	}
	if want != 2 {
		t.Errorf("prompt_ref issues = %d, want 2: %v", want, result.Issues)
	}
}
