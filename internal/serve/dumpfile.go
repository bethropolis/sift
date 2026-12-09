package serve

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/fsx"
	"github.com/bethropolis/sift/internal/history"
)

// maxWebDumps caps the dump directories one server process keeps; older ones
// are deleted first. Directories left behind by a crash are reclaimed by the
// OS temp cleaner.
const maxWebDumps = 20

// webDumpState tracks the dump directories this process created, oldest
// first, for the cap in writeWebDump.
type webDumpState struct {
	mu   sync.Mutex
	dirs []string
}

func newWebDumpState() *webDumpState {
	return &webDumpState{}
}

// track records dir and evicts (deletes) the oldest dirs beyond the cap.
// Deletion is best-effort: a directory the OS already reclaimed is fine, and
// a locked one can wait for the temp cleaner.
func (s *webDumpState) track(dir string) {
	s.mu.Lock()
	s.dirs = append(s.dirs, dir)
	var evicted []string
	for len(s.dirs) > maxWebDumps {
		evicted = append(evicted, s.dirs[0])
		s.dirs = s.dirs[1:]
	}
	s.mu.Unlock()
	for _, d := range evicted {
		_ = os.RemoveAll(d)
	}
}

// removeAll deletes every tracked dump directory. Idempotent. Used by tests;
// production deliberately does not call it on shutdown — dumps are kept in
// the temp dir for the OS cleaner, and the history archive (in the cache
// dumps dir) is the durable copy.
func (s *webDumpState) removeAll() {
	s.mu.Lock()
	dirs := s.dirs
	s.dirs = nil
	s.mu.Unlock()
	for _, d := range dirs {
		_ = os.RemoveAll(d)
	}
}

// writeWebDump writes doc to a fresh unique directory under
// <TEMP>/sift/web/ and returns the file path. The file is mode 0600: a dump
// is source code, redacted or not.
func (s *Server) writeWebDump(root string, cfg *config.Config, doc []byte) (string, error) {
	path, err := fsx.WriteTempDump("web", filepath.Base(root), history.StyleExtension(cfg.EffectiveStyle()), doc)
	if err != nil {
		return "", fmt.Errorf("serve: write web dump: %w", err)
	}
	if s.webDumps != nil {
		s.webDumps.track(filepath.Dir(path))
	}
	return path, nil
}
