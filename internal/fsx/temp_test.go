package fsx

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestJoinUnder(t *testing.T) {
	tests := []struct {
		name    string
		elems   []string
		want    string
		wantErr bool
	}{
		{name: "nested", elems: []string{"web", "proj"}, want: filepath.Join("root", "web", "proj")},
		{name: "empty", elems: nil, want: "root"},
		{name: "dotdot inside", elems: []string{"web", "..", "clone"}, want: filepath.Join("root", "clone")},
		{name: "escape", elems: []string{"..", "evil"}, wantErr: true},
		{name: "absolute", elems: []string{string(filepath.Separator) + "evil"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := joinUnder("root", tc.elems...)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("joinUnder(%v) = %q, want error", tc.elems, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("joinUnder(%v): %v", tc.elems, err)
			}
			if got != tc.want {
				t.Errorf("joinUnder(%v) = %q, want %q", tc.elems, got, tc.want)
			}
		})
	}
}

func TestEnsurePrivateDirCreatesNested(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sift", "web")
	if err := ensurePrivateDir(root, path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Fatalf("stat: %v %v", info, err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Errorf("mode = %o, want 700", info.Mode().Perm())
	}
	// Idempotent.
	if err := ensurePrivateDir(root, path); err != nil {
		t.Fatal(err)
	}
}

func TestEnsurePrivateDirRejectsFileInTheWay(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "sift")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDir(root, filepath.Join(blocker, "web")); err == nil {
		t.Fatal("want error for file where dir expected")
	}
}

func TestEnsurePrivateDirRejectsSymlinkComponent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privilege on Windows")
	}
	root := t.TempDir()
	target := t.TempDir()
	link := filepath.Join(root, "sift")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	err := ensurePrivateDir(root, filepath.Join(link, "web"))
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("err = %v, want symlink refusal", err)
	}
	if _, statErr := os.Stat(filepath.Join(target, "web")); !os.IsNotExist(statErr) {
		t.Errorf("symlink target was written through: %v", statErr)
	}
}

func TestMkdirUniqueCreatesDistinctDirs(t *testing.T) {
	parent := t.TempDir()
	a, err := mkdirUnique(parent, "dump-*")
	if err != nil {
		t.Fatal(err)
	}
	b, err := mkdirUnique(parent, "dump-*")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Errorf("unique dirs collide: %q", a)
	}
	for _, d := range []string{a, b} {
		if filepath.Dir(d) != parent {
			t.Errorf("dir %q not under parent %q", d, parent)
		}
	}
}

func TestWriteTempDump(t *testing.T) {
	// Redirect the OS temp root when the platform honours the env override.
	if runtime.GOOS != "windows" {
		t.Setenv("TMPDIR", t.TempDir())
	}
	path, err := WriteTempDump("web", "my proj/../evil", "XML", []byte("doc"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(path)) })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "doc" {
		t.Fatalf("read dump: %q %v", data, err)
	}
	if filepath.Base(path) != "codebase.xml" {
		t.Errorf("dump name = %q, want codebase.xml", filepath.Base(path))
	}
	parent := filepath.Dir(filepath.Dir(path))
	if filepath.Base(parent) != "web" || filepath.Base(filepath.Dir(parent)) != "sift" {
		t.Errorf("dump %q not under sift/web", path)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("mode err=%v info=%v", err, info)
		}
	}
	second, err := WriteTempDump("web", "my proj", "xml", []byte("doc2"))
	if err != nil {
		t.Fatal(err)
	}
	if second == path {
		t.Error("temp dumps collide")
	}
}

func TestTempRootEndsWithSift(t *testing.T) {
	root, err := TempRoot()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(root) != "sift" || !filepath.IsAbs(root) {
		t.Errorf("TempRoot = %q", root)
	}
}
