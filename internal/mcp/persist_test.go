package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bethropolis/sift/internal/history"
)

// TestMain redirects history and temp dirs for the whole package: history is
// on by default now, so tool tests must never write the developer's real
// history or <TEMP>/sift/web dumps.
func TestMain(m *testing.M) {
	root, err := os.MkdirTemp("", "sift-mcp-tests-*")
	if err != nil {
		panic(err)
	}
	for env, sub := range map[string]string{
		"XDG_DATA_HOME":  "data",
		"XDG_CACHE_HOME": "cache",
		"TMPDIR":         "tmp",
		"TMP":            "tmp",
		"TEMP":           "tmp",
	} {
		dir := filepath.Join(root, sub)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			panic(err)
		}
		_ = os.Setenv(env, dir)
	}
	code := m.Run()
	_ = os.RemoveAll(root)
	os.Exit(code)
}

func historyForRoot(t *testing.T, root string) []history.Entry {
	t.Helper()
	locs, err := history.ResolveLocations()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := locs.Store(0).ListForRoot(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestPackContextPersistsTempDumpAndHistory(t *testing.T) {
	root, _ := writeMCPRepo(t)
	cfg := mcpTestConfig(root)

	text, err := handlePackContext(context.Background(), map[string]any{"budget": float64(10000)}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "main.go") {
		t.Fatalf("pack_context text missing main.go:\n%s", text)
	}
	// Nothing in the scanned tree.
	if _, err := os.Stat(filepath.Join(root, "codebase.md")); !os.IsNotExist(err) {
		t.Errorf("codebase.md created in scanned tree: %v", err)
	}
	entries := historyForRoot(t, root)
	if len(entries) != 1 || entries[0].Cmd != "pack_context" {
		t.Fatalf("history entries = %+v", entries)
	}
	// Temp dump under <TEMP>/sift/web/mcp-…/ holding exactly the archived doc.
	output := entries[0].Output
	if filepath.Base(filepath.Dir(filepath.Dir(output))) != "web" ||
		filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(output)))) != "sift" {
		t.Errorf("output %q not under TEMP/sift/web", output)
	}
	if filepath.Base(filepath.Dir(output)) == "" || !strings.HasPrefix(filepath.Base(filepath.Dir(output)), "mcp-") {
		t.Errorf("output dir %q lacks mcp- prefix", filepath.Dir(output))
	}
	dump, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read temp dump: %v", err)
	}
	if !strings.HasPrefix(text, string(dump)) {
		t.Error("returned text does not start with the archived document")
	}
}

func TestPackContextHistoryDisabledByConfig(t *testing.T) {
	root, _ := writeMCPRepo(t)
	cfg := mcpTestConfig(root)
	cfg.HistoryEnabled = false

	if _, err := handlePackContext(context.Background(), map[string]any{"budget": float64(10000)}, cfg); err != nil {
		t.Fatal(err)
	}
	if entries := historyForRoot(t, root); len(entries) != 0 {
		t.Fatalf("history recorded despite enabled=false: %+v", entries)
	}
}

func TestPackContextUnredactedSkipsPersist(t *testing.T) {
	root, _ := writeMCPRepo(t)
	cfg := mcpTestConfig(root)
	cfg.ForceSecrets = true

	text, err := handlePackContext(context.Background(), map[string]any{"budget": float64(10000)}, cfg)
	if err != nil || text == "" {
		t.Fatalf("pack_context = %q, %v", text, err)
	}
	if entries := historyForRoot(t, root); len(entries) != 0 {
		t.Fatalf("unredacted render recorded in history: %+v", entries)
	}
}

func TestTrackDumpDirCaps(t *testing.T) {
	s := &session{}
	var dirs []string
	for i := 0; i < maxMCPTempDumps+3; i++ {
		d := filepath.Join(t.TempDir(), "dump")
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, d)
		s.trackDumpDir(d)
	}
	for _, d := range dirs[:3] {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("oldest dump %q not evicted", d)
		}
	}
	if _, err := os.Stat(dirs[len(dirs)-1]); err != nil {
		t.Errorf("newest dump missing: %v", err)
	}
	if len(s.dumpDirs) != maxMCPTempDumps {
		t.Errorf("tracked = %d, want %d", len(s.dumpDirs), maxMCPTempDumps)
	}
}
