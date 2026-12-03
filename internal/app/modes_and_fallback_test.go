package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/format"
	"github.com/bethropolis/sift/internal/logger"
	"github.com/bethropolis/sift/internal/tokenize"
	"github.com/bethropolis/sift/internal/walker"
)

// testBudgetWithOverhead converts a desired file-body budget into the total
// --budget value, adding the prompt/tree/wrapper and per-file framing the
// renderer will charge.
func testBudgetWithOverhead(t *testing.T, a *App, want int, files []format.FileEntry) int {
	t.Helper()
	tz, err := tokenize.New("")
	if err != nil {
		t.Fatal(err)
	}
	style := format.ParseStyle(a.cfg.EffectiveStyle())
	total := want + a.overheadTokens(tz, style, a.cfg.Prompt, files)
	for _, f := range files {
		total += fileFramingTokens(style, f.Path, f.Tokens)
	}
	return total
}

func TestModesCollection(t *testing.T) {
	requireCompression(t)
	dir := t.TempDir()

	// Create test files
	dataDir := filepath.Join(dir, "pkg", "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatal(err)
	}
	repoFile := filepath.Join(dataDir, "repo.go")
	if err := os.WriteFile(repoFile, []byte("package data\n\nfunc GetData() string {\n\treturn \"data\"\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	uiDir := filepath.Join(dir, "internal", "ui")
	if err := os.MkdirAll(uiDir, 0755); err != nil {
		t.Fatal(err)
	}
	viewFile := filepath.Join(uiDir, "view.go")
	if err := os.WriteFile(viewFile, []byte("package ui\n\nfunc RenderView() string {\n\treturn \"view\"\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	testFile := filepath.Join(dataDir, "repo_test.go")
	if err := os.WriteFile(testFile, []byte("package data\n\nfunc TestGetData() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.New()
	cfg.RootDir = dir
	cfg.Modes = config.ModesConfig{
		Full:       config.StringList{"**/data/**"},
		Signatures: config.StringList{"**/ui/**"},
		Skip:       config.StringList{"**/*_test.go"},
	}

	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	files, skipped, err := app.Collect()
	if err != nil {
		t.Fatal(err)
	}

	// Verify repo_test.go was skipped
	for _, f := range files {
		if strings.HasSuffix(f.Path, "repo_test.go") {
			t.Errorf("repo_test.go should have been skipped, but was collected")
		}
	}
	foundSkipReason := false
	for _, s := range skipped {
		if strings.HasSuffix(s.Path, "repo_test.go") && s.Reason == walker.ReasonFilteredPath {
			foundSkipReason = true
			break
		}
	}
	if !foundSkipReason {
		t.Errorf("expected repo_test.go in skipped items with ReasonFilteredPath")
	}

	// Verify repo.go is Full mode
	// Verify view.go is Signatures mode
	var foundRepo, foundView bool
	for _, f := range files {
		if strings.HasSuffix(f.Path, "repo.go") {
			foundRepo = true
			if f.IsCompressed {
				t.Errorf("repo.go should be full mode, but IsCompressed = true")
			}
			if !f.PinnedFull {
				t.Errorf("repo.go should carry the [modes].full pin")
			}
		}
		if strings.HasSuffix(f.Path, "view.go") {
			foundView = true
			if !f.IsCompressed {
				t.Errorf("view.go should be signatures mode, but IsCompressed = false")
			}
		}
	}
	if !foundRepo {
		t.Errorf("repo.go was not collected")
	}
	if !foundView {
		t.Errorf("view.go was not collected")
	}
}

func TestRenderFallbackCompression(t *testing.T) {
	cfg := config.New()
	cfg.FallbackMode = "signatures"
	cfg.FallbackThreshold = 0.75
	cfg.Budget = 100

	var out bytes.Buffer

	app := &App{
		cfg:    cfg,
		log:    logger.New(&bytes.Buffer{}, false, false),
		output: &out,
	}

	// 3 files:
	// a.go: 50 tokens full, 10 tokens sig
	// b.go: 60 tokens full, 12 tokens sig -> overflows 100 budget in full, falls back to sig
	// c.go: 40 tokens full, 8 tokens sig -> fallback mode active, packed as sig
	files := []format.FileEntry{
		{
			Path:       "a.go",
			Content:    []byte("package a\n\nfunc FullA() string { return \"A\" }\n"),
			Tokens:     50,
			TokensFull: 50,
			SigContent: []byte("package a\n\nfunc FullA() string\n"),
			TokensSig:  10,
		},
		{
			Path:       "b.go",
			Content:    []byte("package b\n\nfunc FullB() string { return \"B\" }\n"),
			Tokens:     60,
			TokensFull: 60,
			SigContent: []byte("package b\n\nfunc FullB() string\n"),
			TokensSig:  12,
		},
		{
			Path:       "c.go",
			Content:    []byte("package c\n\nfunc FullC() string { return \"C\" }\n"),
			Tokens:     40,
			TokensFull: 40,
			SigContent: []byte("package c\n\nfunc FullC() string\n"),
			TokensSig:  8,
		},
	}

	app.cfg.Budget = testBudgetWithOverhead(t, app, 100, files)
	keptDebug := app.fitToBudget(files, app.cfg.Prompt)
	for _, k := range keptDebug {
		t.Logf("DEBUG kept %s tokens=%d compressed=%v budget=%d", k.Path, k.Tokens, k.IsCompressed, app.cfg.Budget)
	}
	_, err := app.renderWithPrompt(files, nil, time.Second, nil, true, app.cfg.Prompt)
	if err != nil {
		t.Fatal(err)
	}

	rendered := out.String()
	// All 3 files should be in the rendered output!
	if !strings.Contains(rendered, "a.go") {
		t.Errorf("rendered output missing a.go:\n%s", rendered)
	}
	if !strings.Contains(rendered, "b.go") {
		t.Errorf("rendered output missing b.go:\n%s", rendered)
	}
	if !strings.Contains(rendered, "c.go") {
		t.Errorf("rendered output missing c.go:\n%s", rendered)
	}

	// a.go should have its full body
	if !strings.Contains(rendered, "return \"A\"") {
		t.Errorf("rendered output missing full body for a.go:\n%s", rendered)
	}
	// b.go and c.go should be in signature mode (no return "B", return "C")
	if strings.Contains(rendered, "return \"B\"") {
		t.Errorf("b.go should have been compressed to signature, but found return B:\n%s", rendered)
	}
	if strings.Contains(rendered, "return \"C\"") {
		t.Errorf("c.go should have been compressed to signature, but found return C:\n%s", rendered)
	}
}

func TestCollectAndRenderFallbackEndToEnd(t *testing.T) {
	requireCompression(t)
	dir := t.TempDir()

	file1 := filepath.Join(dir, "alpha.go")
	file1Content := `package main

import "fmt"

func Alpha() {
	for i := 0; i < 100; i++ {
		fmt.Println("Alpha full implementation details")
	}
}
`
	if err := os.WriteFile(file1, []byte(file1Content), 0644); err != nil {
		t.Fatal(err)
	}

	file2 := filepath.Join(dir, "beta.go")
	// Beta is deliberately bulky so its full body cannot fit the same budget
	// as alpha, while its signature can.
	var beta strings.Builder
	beta.WriteString("package main\n\nimport \"fmt\"\n\nfunc Beta() {\n")
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&beta, "\tfmt.Println(\"Beta full implementation details %d\")\n", i)
	}
	beta.WriteString("}\n")
	if err := os.WriteFile(file2, []byte(beta.String()), 0644); err != nil {
		t.Fatal(err)
	}

	// First let's check token count of one file so we can set an exact budget
	cfgInit := config.New()
	cfgInit.RootDir = dir
	cfgInit.Concurrent = false
	appInit, err := New(cfgInit)
	if err != nil {
		t.Fatal(err)
	}
	filesInit, _, err := appInit.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(filesInit) != 2 {
		t.Fatalf("expected 2 files, got %d", len(filesInit))
	}

	// Each file is ~45 tokens full, and ~15 tokens signatures.
	// Setting budget = 60 means:
	// alpha (45 tokens) fits full.
	// beta (45 tokens) overflows 60, falls back to signature (~15 tokens).
	// Total tokens: ~60 tokens <= 60 budget!
	cfg := config.New()
	cfg.RootDir = dir
	cfg.Concurrent = false
	cfg.OutputFile = "-" // capture via app.output instead of a real file
	cfg.FallbackMode = "signatures"
	want := filesInit[0].Tokens + 20
	cfg.Budget = testBudgetWithOverhead(t, appInit, want, filesInit)

	var out bytes.Buffer
	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.output = &out

	files, skipped, err := app.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Render(files, skipped, time.Second, nil); err != nil {
		t.Fatal(err)
	}

	rendered := out.String()
	// Both files must be present!
	if !strings.Contains(rendered, "alpha.go") {
		t.Errorf("rendered output missing alpha.go:\n%s", rendered)
	}
	if !strings.Contains(rendered, "beta.go") {
		t.Errorf("rendered output missing beta.go:\n%s", rendered)
	}

	// The first file kept must be full fidelity, and the second file must be compressed signature
	first := files[0].Path
	second := files[1].Path
	var firstPattern, secondPattern string
	if strings.Contains(first, "alpha") {
		firstPattern = "Alpha full implementation details"
		secondPattern = "Beta full implementation details"
	} else {
		firstPattern = "Beta full implementation details"
		secondPattern = "Alpha full implementation details"
	}

	if !strings.Contains(rendered, firstPattern) {
		t.Errorf("%s should have full implementation body:\n%s", first, rendered)
	}
	if strings.Contains(rendered, secondPattern) {
		t.Errorf("%s should have signature only, but found full implementation:\n%s", second, rendered)
	}
	if !strings.Contains(rendered, "/* ... */") {
		t.Errorf("expected signature compression /* ... */ in rendered output:\n%s", rendered)
	}
}

// TestFallbackOutlineLabelsOutput proves fallback_mode = "outline" produces
// comment-free declarations and is labelled as outline in XML output.
func TestFallbackOutlineLabelsOutput(t *testing.T) {
	requireCompression(t)
	dir := t.TempDir()
	source := `package main

// BetaDoc is a doc comment that outline mode must drop.
func Beta() {
	println("beta full body marker")
}
`
	if err := os.WriteFile(filepath.Join(dir, "beta.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	cfgInit := config.New()
	cfgInit.RootDir = dir
	cfgInit.Concurrent = false
	appInit, err := New(cfgInit)
	if err != nil {
		t.Fatal(err)
	}
	files, _, err := appInit.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("collected %d files, want 1", len(files))
	}

	cfg := config.New()
	cfg.RootDir = dir
	cfg.Concurrent = false
	cfg.OutputFile = "-"
	cfg.Style = "xml"
	cfg.FallbackMode = "outline"
	cfg.FallbackThreshold = 0.5
	cfg.Budget = testBudgetWithOverhead(t, appInit, files[0].Tokens-10, files)

	var out bytes.Buffer
	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.output = &out
	collected, skipped, err := app.Collect()
	if err != nil {
		t.Fatal(err)
	}
	metrics, err := app.RenderWithMetrics(collected, skipped, time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	rendered := out.String()
	if !strings.Contains(rendered, `mode="outline"`) {
		t.Errorf("XML missing outline mode label:\n%s", rendered)
	}
	if strings.Contains(rendered, "BetaDoc") {
		t.Errorf("outline fallback kept a doc comment:\n%s", rendered)
	}
	if metrics.OutlineCount != 1 {
		t.Errorf("OutlineCount = %d, want 1", metrics.OutlineCount)
	}
}
