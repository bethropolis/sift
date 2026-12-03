package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffCommitRange(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	runGit(t, root, "init", "-q")
	runGit(t, root, "checkout", "-q", "-b", "main")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc old() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-qm", "base")
	runGit(t, root, "checkout", "-qb", "feature")
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc new() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-qm", "change")

	cfgText := "[sift]\nstyle = \"plain\"\npatch = true\n"
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte(cfgText), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	if _, err := runSift(t, "diff", "main..feature", "--with-context", "--quiet"); err != nil {
		t.Fatal(err)
	}
	if _, err := runSift(t, "diff", "main...feature", "--with-context", "--quiet", "--output", "out.md"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "out.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "-func old()") || !strings.Contains(text, "+func new()") {
		t.Errorf("range diff missing patch:\n%s", text)
	}
}
