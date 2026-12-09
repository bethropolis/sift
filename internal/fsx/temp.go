package fsx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// TempRoot returns the sift-owned directory under the OS temp dir: $TMPDIR/
// sift on Unix, %TEMP%\sift on Windows. The temp dir itself is resolved
// through symlinks (macOS /tmp → /private/tmp) so every path built from it is
// canonical. It does not create anything.
func TempRoot() (string, error) {
	base := os.TempDir()
	if base == "" {
		return "", errors.New("fsx: OS temp directory is empty")
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return "", fmt.Errorf("fsx: temp directory: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	return filepath.Join(filepath.Clean(abs), "sift"), nil
}

// SiftTempPath joins elems under TempRoot. Elements must stay inside the
// root: absolute elements and ".." escapes are rejected.
func SiftTempPath(elems ...string) (string, error) {
	root, err := TempRoot()
	if err != nil {
		return "", err
	}
	return joinUnder(root, elems...)
}

// EnsureSiftTempDir is SiftTempPath plus private creation (see
// ensurePrivateDir). The returned directory exists with mode 0700.
func EnsureSiftTempDir(elems ...string) (string, error) {
	path, err := SiftTempPath(elems...)
	if err != nil {
		return "", err
	}
	root, err := TempRoot()
	if err != nil {
		return "", err
	}
	if err := ensurePrivateDir(root, path); err != nil {
		return "", err
	}
	return path, nil
}

// MkdirUniqueSiftTempDir creates a unique private directory under
// TempRoot/elems and returns its path. Callers that need a destination
// directory to remain absent (git clone) should use EnsureSiftTempDir for the
// parent and join their own leaf name instead.
func MkdirUniqueSiftTempDir(pattern string, elems ...string) (string, error) {
	parent, err := EnsureSiftTempDir(elems...)
	if err != nil {
		return "", err
	}
	return mkdirUnique(parent, pattern)
}

// WriteTempDump writes doc as codebase.<ext> inside a fresh unique
// directory under TempRoot/subdir and returns the file path. The directory
// pattern base is sanitised (letters/digits/-/_ kept, everything else
// becomes '-'), ext is reduced to lowercase alphanumerics, and the file is
// written 0600. Callers own retention: track the returned directory's
// parent if they cap or clean up. On failure the partial directory is
// removed.
func WriteTempDump(subdir, patternBase, ext string, doc []byte) (string, error) {
	parent, err := EnsureSiftTempDir(subdir)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(parent, sanitizePatternBase(patternBase)+"-*")
	if err != nil {
		return "", fmt.Errorf("fsx: create temp dump directory: %w", err)
	}
	path := filepath.Join(dir, "codebase."+sanitizeExt(ext))
	if err := os.WriteFile(path, doc, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("fsx: write temp dump: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("fsx: write temp dump: %w", err)
	}
	return path, nil
}

func sanitizePatternBase(s string) string {
	s = filepath.Base(s)
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
			lastDash = r == '-'
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	name := strings.Trim(b.String(), "-")
	if name == "" {
		name = "dump"
	}
	if runes := []rune(name); len(runes) > 48 {
		name = string(runes[:48])
	}
	return name
}

func sanitizeExt(ext string) string {
	ext = strings.TrimLeft(strings.TrimSpace(strings.ToLower(ext)), ".")
	var b strings.Builder
	for _, r := range ext {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "txt"
	}
	return b.String()
}

func mkdirUnique(parent, pattern string) (string, error) {
	dir, err := os.MkdirTemp(parent, pattern)
	if err != nil {
		return "", fmt.Errorf("fsx: create unique temp directory: %w", err)
	}
	return dir, nil
}

func joinUnder(root string, elems ...string) (string, error) {
	cleanRoot := filepath.Clean(root)
	joined := cleanRoot
	for _, e := range elems {
		if e == "" {
			continue
		}
		if filepath.IsAbs(e) {
			return "", fmt.Errorf("fsx: temp path element %q must be relative", e)
		}
		joined = filepath.Join(joined, filepath.FromSlash(e))
	}
	rel, err := filepath.Rel(cleanRoot, joined)
	if err != nil {
		return "", fmt.Errorf("fsx: temp path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("fsx: temp path %q escapes %q", joined, cleanRoot)
	}
	return joined, nil
}

// ensurePrivateDir creates path (and parents) with mode 0700 and verifies
// that no component at or below root is a symlink or a non-directory.
// Existing components are checked BEFORE creation so a pre-planted symlink
// or file fails closed instead of being written through; the creation and
// check are then repeated (best-effort against a racing planter).
// Components above root are trusted (the OS temp dir itself may legitimately
// be a symlink, already resolved by TempRoot).
func ensurePrivateDir(root, path string) error {
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("fsx: temp directory: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("fsx: temp directory %q escapes %q", path, root)
	}
	if err := checkPrivateComponents(root, rel, true); err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("fsx: create temp directory %q: %w", path, err)
	}
	return checkPrivateComponents(root, rel, false)
}

// checkPrivateComponents walks the components of rel below root. With
// allowMissing, a component that does not exist yet ends the walk (creation
// has not happened); otherwise every component must exist as a real
// directory.
func checkPrivateComponents(root, rel string, allowMissing bool) error {
	if rel == "." {
		return nil
	}
	cur := filepath.Clean(root)
	for _, seg := range strings.Split(rel, string(filepath.Separator)) {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if err != nil {
			if allowMissing && os.IsNotExist(err) {
				return nil
			}
			return fmt.Errorf("fsx: stat temp directory %q: %w", cur, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("fsx: refusing symlinked temp directory %q", cur)
		}
		if !info.IsDir() {
			return fmt.Errorf("fsx: temp path %q is not a directory", cur)
		}
	}
	return nil
}
