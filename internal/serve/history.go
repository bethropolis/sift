package serve

import (
	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/history"
)

// persistPack writes a rendered serve document to the temp web dumps dir and
// records it in history when the resolved per-request config enables history
// (the default). It is the single gate for both side effects:
//
//   - pair mode: never (a read-only paired session must not mutate server
//     state);
//   - unredacted renders: never (the temp file and history archive would
//     persist secrets verbatim);
//   - history disabled or --no-history: the temp file is still written, only
//     the history record is skipped.
//
// Failures are logged and swallowed: the UI still receives its document.
// Returns the temp output path ("" if none) and the history entry ID (""
// if not recorded).
func (s *Server) persistPack(cfg *config.Config, root, cmd string, doc []byte, tokens, files int, redact bool) (string, string) {
	if s.cfg.Pair || !redact || len(doc) == 0 {
		return "", ""
	}
	output, err := s.writeWebDump(root, cfg, doc)
	if err != nil {
		s.log.Warn("web dump write failed", "err", err)
		return "", ""
	}
	return output, s.recordServeHistory(cfg, root, output, cmd, doc, tokens, files)
}

// recordServeHistory archives doc in local dump history under the same rules
// as the CLI, plus an identical-pack guard: re-recording the newest entry
// for this root and command with identical bytes returns the existing ID
// instead of consuming a retention slot. Failures are logged, never fatal.
func (s *Server) recordServeHistory(cfg *config.Config, root, output, cmd string, doc []byte, tokens, files int) string {
	if cfg == nil || !cfg.HistoryEnabled || cfg.NoHistory || len(doc) == 0 {
		return ""
	}
	if s.historyErr != nil {
		s.log.Warn("history unavailable", "err", s.historyErr)
		return ""
	}
	id, err := history.RecordRender(s.historyLoc, history.RecordOptions{
		Root:   root,
		Output: output,
		Cmd:    cmd,
		Style:  cfg.EffectiveStyle(),
		Doc:    doc,
		Tokens: tokens,
		Files:  files,
		Keep:   cfg.HistoryKeep,
	})
	if err != nil {
		s.log.Warn("history record failed", "err", err)
		return ""
	}
	return id
}
