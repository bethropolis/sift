package serve

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/bethropolis/sift/internal/history"
)

type packResponse struct {
	Document  string `json:"document"`
	Output    string `json:"output"`
	HistoryID string `json:"historyId"`
}

func postPack(t *testing.T, srv *Server, cookies []*http.Cookie, root string, extra map[string]any) packResponse {
	t.Helper()
	body := map[string]any{
		"root":       root,
		"selections": map[string]string{"main.go": "full"},
	}
	for k, v := range extra {
		body[k] = v
	}
	rec := do(srv, "POST", "/api/pack", body, cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("pack = %d: %s", rec.Code, rec.Body)
	}
	var out packResponse
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatalf("decode pack: %v", err)
	}
	return out
}

func historyEntries(t *testing.T) []history.Entry {
	t.Helper()
	locs, err := history.ResolveLocations()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := locs.Store(0).List(0)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestPackWritesTempDumpAndHistory(t *testing.T) {
	srv, root := testServer(t)
	t.Cleanup(srv.webDumps.removeAll)
	cookies := loginCookies(t, srv)

	res := postPack(t, srv, cookies, root, nil)
	if res.Document == "" {
		t.Fatal("empty document")
	}
	if res.Output == "" {
		t.Fatal("output path missing")
	}
	// <TEMP>/sift/web/<dump>/codebase.<ext>
	dir := filepath.Dir(res.Output)
	if filepath.Base(filepath.Dir(dir)) != "web" ||
		filepath.Base(filepath.Dir(filepath.Dir(dir))) != "sift" {
		t.Errorf("output %q not under TEMP/sift/web/", res.Output)
	}
	data, err := os.ReadFile(res.Output)
	if err != nil {
		t.Fatalf("read dump: %v", err)
	}
	if string(data) != res.Document {
		t.Error("dump file content differs from returned document")
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(res.Output)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("dump mode = %o, want 600", info.Mode().Perm())
		}
	}

	if res.HistoryID == "" {
		t.Fatal("historyId missing (history is on by default)")
	}
	entries := historyEntries(t)
	if len(entries) != 1 || entries[0].ID != res.HistoryID || entries[0].Cmd != "serve-pack" {
		t.Fatalf("history entries = %+v", entries)
	}
	if entries[0].Output != res.Output {
		t.Errorf("history output = %q, want %q", entries[0].Output, res.Output)
	}

	// Identical re-pack: same history entry (dedupe), fresh temp file.
	res2 := postPack(t, srv, cookies, root, nil)
	if res2.HistoryID != res.HistoryID {
		t.Errorf("identical pack historyId = %q, want %q", res2.HistoryID, res.HistoryID)
	}
	if got := len(historyEntries(t)); got != 1 {
		t.Errorf("history entries after identical pack = %d, want 1", got)
	}
}

func TestPackHistoryDisabledByProjectConfig(t *testing.T) {
	srv, root := testServer(t)
	t.Cleanup(srv.webDumps.removeAll)
	cookies := loginCookies(t, srv)
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte("[history]\nenabled = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := postPack(t, srv, cookies, root, nil)
	if res.Output == "" {
		t.Error("temp dump should still be written when history is off")
	}
	if res.HistoryID != "" {
		t.Errorf("historyId = %q, want empty", res.HistoryID)
	}
	if got := len(historyEntries(t)); got != 0 {
		t.Errorf("history entries = %d, want 0", got)
	}
}

func TestPackUnredactedSkipsPersist(t *testing.T) {
	srv, root := testServer(t)
	t.Cleanup(srv.webDumps.removeAll)
	cookies := loginCookies(t, srv)

	res := postPack(t, srv, cookies, root, map[string]any{"redact": false})
	if res.Document == "" {
		t.Fatal("empty document")
	}
	if res.Output != "" || res.HistoryID != "" {
		t.Errorf("unredacted pack persisted: output=%q history=%q", res.Output, res.HistoryID)
	}
	if got := len(historyEntries(t)); got != 0 {
		t.Errorf("history entries = %d, want 0", got)
	}
}

func TestPackHistoryFailureIsNonFatal(t *testing.T) {
	srv, root := testServer(t)
	t.Cleanup(srv.webDumps.removeAll)
	cookies := loginCookies(t, srv)

	// Point history at a file where a directory is expected.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.historyLoc.DataDir = blocker
	srv.historyErr = nil

	res := postPack(t, srv, cookies, root, nil)
	if res.Document == "" {
		t.Fatal("document lost on history failure")
	}
	if res.Output == "" {
		t.Error("temp dump should still be written when history fails")
	}
	if res.HistoryID != "" {
		t.Errorf("historyId = %q, want empty", res.HistoryID)
	}
}

func TestDiffWritesTempDumpAndHistory(t *testing.T) {
	root := diffRepo(t, true)
	srv := diffServer(t, root)
	t.Cleanup(srv.webDumps.removeAll)
	cookies := loginCookies(t, srv)

	rec := do(srv, "POST", "/api/diff", map[string]any{"root": root, "patch": true}, cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("diff = %d: %s", rec.Code, rec.Body)
	}
	var res packResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.Document == "" {
		t.Fatal("empty diff document")
	}
	if res.Output == "" || res.HistoryID == "" {
		t.Fatalf("diff not persisted: output=%q history=%q", res.Output, res.HistoryID)
	}
	entries := historyEntries(t)
	if len(entries) != 1 || entries[0].Cmd != "serve-diff" {
		t.Fatalf("history entries = %+v", entries)
	}
}

func TestPersistPackSkipsPairMode(t *testing.T) {
	srv, root := testServer(t)
	srv.cfg.Pair = true
	cfg, err := srv.engineConfigFor(root)
	if err != nil {
		t.Fatal(err)
	}
	// engineConfigFor applies pair policy (redaction on); persist must still
	// refuse every side effect in pair mode.
	output, id := srv.persistPack(cfg, root, "serve-pack", []byte("doc"), 1, 1, true)
	if output != "" || id != "" {
		t.Errorf("pair persist = %q/%q, want empty", output, id)
	}
}
