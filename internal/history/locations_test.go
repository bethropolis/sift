package history

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveLocationsXDG(t *testing.T) {
	dataHome := t.TempDir()
	cacheHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("XDG_CACHE_HOME", cacheHome)

	locs, err := ResolveLocations()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dataHome, "sift"); locs.DataDir != want {
		t.Errorf("DataDir = %q, want %q", locs.DataDir, want)
	}
	if want := filepath.Join(cacheHome, "sift", "dumps"); locs.DumpsDir != want {
		t.Errorf("DumpsDir = %q, want %q", locs.DumpsDir, want)
	}
}

func TestResolveLocationsLinuxFallback(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux fallback paths")
	}
	home := t.TempDir()
	cacheHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	t.Setenv("HOME", home)

	locs, err := ResolveLocations()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "sift")
	if locs.DataDir != want {
		t.Errorf("DataDir = %q, want %q", locs.DataDir, want)
	}
}
