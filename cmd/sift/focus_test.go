package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDumpFocusSpec(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	source := `package main

// Focused does the thing we want.
func Focused() {
	println("focused marker")
}

func Other() {
	println("other marker")
}
`
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runSift(t, "dump", "--quiet", "main.go#Focused", "--output", "out.md"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "out.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "Focused") {
		t.Errorf("focused output missing symbol:\n%s", text)
	}
	if strings.Contains(text, "other marker") {
		t.Errorf("focused output kept unrelated body:\n%s", text)
	}
}
