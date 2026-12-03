package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bethropolis/sift/internal/gitclone"
)

// stubClone installs fake clone helpers that materialize a small repository
// without touching the network. The repo config is written by the stub so it
// only exists after the clone, matching gitclone.Clone's contract.
func stubClone(t *testing.T, repoConfig string) {
	t.Helper()
	oldClone, oldTemp := runGitClone, newCloneTemp
	newCloneTemp = func(string) (*gitclone.Temp, error) {
		dir := t.TempDir()
		return &gitclone.Temp{Dir: dir, Repo: filepath.Join(dir, "repo")}, nil
	}
	runGitClone = func(_ context.Context, o gitclone.Options) error {
		if err := os.MkdirAll(o.Dest, 0o755); err != nil {
			return err
		}
		files := map[string]string{
			"main.go":    "package main\n\nfunc main() {}\n",
			".sift.toml": repoConfig,
		}
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(o.Dest, name), []byte(body), 0o644); err != nil {
				return err
			}
		}
		return nil
	}
	t.Cleanup(func() { runGitClone, newCloneTemp = oldClone, oldTemp })
}

func TestCloneUsesClonedRepoConfigNotCwd(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	dataHome := t.TempDir()
	cacheHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte(`
[sift]
style = "xml"
prompt = "CWD PROMPT"
output = "cwd.md"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	stubClone(t, `
[sift]
style = "plain"
prompt = "CLONE PROMPT"
output = "cloned.txt"

[history]
enabled = true
`)

	if _, err := runSift(t, "clone", "https://example.com/repo.git", "--quiet"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "cloned.txt"))
	if err != nil {
		t.Fatalf("clone output not written from cloned config: %v", err)
	}
	text := string(data)
	if strings.Contains(text, "CWD PROMPT") || strings.Contains(text, "<repository") {
		t.Errorf("cwd config leaked into clone output:\n%s", text)
	}
	if !strings.Contains(text, "CLONE PROMPT") {
		t.Errorf("cloned repo config not applied:\n%s", text)
	}
	if _, err := os.Stat(filepath.Join(root, "cwd.md")); !os.IsNotExist(err) {
		t.Errorf("cwd output used instead of clone output: %v", err)
	}

	entries := readHistoryEntries(t, dataHome)
	if len(entries) != 1 || entries[0].Cmd != "clone" {
		t.Fatalf("clone history entries = %+v", entries)
	}
	if entries[0].Output != filepath.Join(root, "cloned.txt") {
		t.Errorf("history output = %q", entries[0].Output)
	}
}

func TestCloneHereUsesClonedRepoConfig(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	stubClone(t, `
[sift]
style = "plain"
prompt = "HERE PROMPT"
output = "here.txt"
`)

	if _, err := runSift(t, "clone", "https://example.com/repo.git", "--here", "--quiet"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "here.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "HERE PROMPT") {
		t.Errorf("cloned repo config was not applied with --here:\n%s", data)
	}
}
