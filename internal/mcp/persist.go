package mcp

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/fsx"
	"github.com/bethropolis/sift/internal/history"
	"github.com/bethropolis/sift/internal/tokenize"
)

// maxMCPTempDumps caps the temp dump directories one MCP server process
// keeps; older ones are deleted first. Crashes leave dirs for the OS temp
// cleaner.
const maxMCPTempDumps = 20

// persistMCPDump writes a rendered MCP document under <TEMP>/sift/web/ and
// records it in local history when the resolved config enables history
// (the default). It never fails the tool call and never writes into the
// scanned tree: the returned text is unchanged either way.
//
// Gates: unredacted configs (secrets scan off or forced) persist nothing,
// so secrets are never archived verbatim; history recording additionally
// respects HistoryEnabled/--no-history via runCfg. Failures go to stderr
// (stdout is the JSON-RPC transport).
func (s *session) persistMCPDump(runCfg *config.Config, root, cmd string, doc []byte, tokens, files int) {
	if len(doc) == 0 || !runCfg.SecretScan || runCfg.ForceSecrets {
		return
	}
	output, err := fsx.WriteTempDump("web", "mcp-"+filepath.Base(root), history.StyleExtension(runCfg.EffectiveStyle()), doc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sift mcp: write temp dump: %v\n", err)
		return
	}
	s.trackDumpDir(filepath.Dir(output))
	if !runCfg.HistoryEnabled || runCfg.NoHistory {
		return
	}
	locs, err := history.ResolveLocations()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sift mcp: history locations: %v\n", err)
		return
	}
	if _, err := history.RecordRender(locs, history.RecordOptions{
		Root:   root,
		Output: output,
		Cmd:    cmd,
		Style:  runCfg.EffectiveStyle(),
		Doc:    doc,
		Tokens: tokens,
		Files:  files,
		Keep:   runCfg.HistoryKeep,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "sift mcp: history record: %v\n", err)
	}
}

func (s *session) trackDumpDir(dir string) {
	s.dumpMu.Lock()
	s.dumpDirs = append(s.dumpDirs, dir)
	var evicted []string
	for len(s.dumpDirs) > maxMCPTempDumps {
		evicted = append(evicted, s.dumpDirs[0])
		s.dumpDirs = s.dumpDirs[1:]
	}
	s.dumpMu.Unlock()
	for _, d := range evicted {
		_ = os.RemoveAll(d)
	}
}

// countTokens best-effort token count for renders without metrics (raw
// patch output). Returns 0 when the tokenizer cannot be built.
func countTokens(text string, cfg *config.Config) int {
	tz, err := tokenize.New(cfg.TokenizeModel)
	if err != nil {
		return 0
	}
	n, err := tz.Count([]byte(text))
	if err != nil {
		return 0
	}
	return n
}
