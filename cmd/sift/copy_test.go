package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyUsesTargetOutput(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.WriteFile(filepath.Join(root, ".sift.toml"), []byte(`
[[targets]]
name = "docs"
output = "docs-out.md"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs-out.md"), []byte("DOCS BODY"), 0o644); err != nil {
		t.Fatal(err)
	}

	oldCopy := copyToClipboard
	var copied []byte
	copyToClipboard = func(data []byte) error {
		copied = append([]byte(nil), data...)
		return nil
	}
	t.Cleanup(func() { copyToClipboard = oldCopy })

	text, err := runSift(t, "copy", "--target", "docs")
	if err != nil {
		t.Fatal(err)
	}
	if string(copied) != "DOCS BODY" {
		t.Errorf("copied = %q, want DOCS BODY", copied)
	}
	if !strings.Contains(text, "docs-out.md") {
		t.Errorf("copy output = %q", text)
	}
}
