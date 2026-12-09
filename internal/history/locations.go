package history

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Locations are the on-disk directories history lives in: DataDir holds
// history.jsonl, DumpsDir holds archived renders.
type Locations struct {
	DataDir  string
	DumpsDir string
}

// ResolveLocations resolves the history directories from the environment:
//
//   - DataDir:  $XDG_DATA_HOME/sift, else ~/.local/share/sift on Linux and
//     os.UserConfigDir()/sift on macOS and Windows (Application Support /
//     %APPDATA%).
//   - DumpsDir: $XDG_CACHE_HOME/sift/dumps, else os.UserCacheDir()/sift/dumps
//     (~/Library/Caches on macOS, %LocalAppData% on Windows).
//
// Linux paths are unchanged from the original XDG-only resolution, so
// existing history files keep being found.
func ResolveLocations() (Locations, error) {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		var err error
		switch runtime.GOOS {
		case "darwin", "windows":
			dataHome, err = os.UserConfigDir()
			if err != nil || dataHome == "" {
				return Locations{}, fmt.Errorf("history: resolve data home: %w", err)
			}
		default:
			home, homeErr := os.UserHomeDir()
			if homeErr != nil || home == "" {
				return Locations{}, fmt.Errorf("history: resolve data home: %w", homeErr)
			}
			dataHome = filepath.Join(home, ".local", "share")
		}
	}

	cacheHome := os.Getenv("XDG_CACHE_HOME")
	if cacheHome == "" {
		cache, err := os.UserCacheDir()
		if err != nil || cache == "" {
			return Locations{}, fmt.Errorf("history: resolve cache home: %w", err)
		}
		cacheHome = cache
	}

	absData, err := filepath.Abs(filepath.Join(dataHome, "sift"))
	if err != nil {
		return Locations{}, fmt.Errorf("history: data dir: %w", err)
	}
	absCache, err := filepath.Abs(filepath.Join(cacheHome, "sift", "dumps"))
	if err != nil {
		return Locations{}, fmt.Errorf("history: dumps dir: %w", err)
	}
	return Locations{DataDir: absData, DumpsDir: absCache}, nil
}

// Store builds a Store rooted at these locations. A non-positive keep falls
// back to DefaultKeep inside Store.
func (l Locations) Store(keep int) *Store {
	return &Store{
		DataDir:  l.DataDir,
		DumpsDir: l.DumpsDir,
		Keep:     keep,
		Now:      time.Now,
	}
}
