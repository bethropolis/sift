package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bethropolis/sift/internal/app"
)

func TestDumpSplitWritesLabelledParts(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, name := range []string{"a.go", "b.go", "c.go"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("package main\n\nfunc "+name[:1]+"() { println(\"body\") }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := runSift(t, "dump", "--quiet", "--style", "xml", "--split", "--max-chunk-tokens", "12", "--output", "out.xml"); err != nil {
		t.Fatal(err)
	}
	found := 0
	for i := 1; i <= 3; i++ {
		path := filepath.Join(root, fmt.Sprintf("out.part%d.xml", i))
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		found++
		if !strings.Contains(string(data), fmt.Sprintf(`part="%d/3"`, i)) {
			t.Errorf("part %d missing label: %s", i, data)
		}
	}
	if found < 2 {
		t.Fatalf("expected multiple parts, got %d", found)
	}
}

func TestDumpPlanIsReadOnly(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	text, err := runSift(t, "dump", "--plan", "--budget", "500", root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "MODE") || !strings.Contains(text, "main.go") {
		t.Errorf("plan table missing content: %s", text)
	}
	if _, err := os.Stat(filepath.Join(root, "codebase.md")); !os.IsNotExist(err) {
		t.Errorf("--plan wrote an output file: %v", err)
	}

	jsonText, err := runSift(t, "dump", "--plan", "--plan-format", "json", "--budget", "500", root)
	if err != nil {
		t.Fatal(err)
	}
	var plan app.BudgetPlan
	if err := json.Unmarshal([]byte(jsonText), &plan); err != nil {
		t.Fatalf("invalid plan JSON: %v\n%s", err, jsonText)
	}
	if plan.Budget != 500 || len(plan.Files) != 1 || plan.Files[0].Mode != "full" {
		t.Errorf("unexpected plan: %+v", plan)
	}
}
