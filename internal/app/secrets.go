package app

import (
	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/secrets"
)

// scannerForConfig builds a scanner from config overrides, falling back to the
// default scanner when no overrides are present or a pattern is invalid.
func scannerForConfig(cfg *config.Config) *secrets.Scanner {
	if cfg == nil || (len(cfg.SecretAllowlist) == 0 && len(cfg.SecretExtraPatterns) == 0) {
		return secrets.Default()
	}
	scanner, err := secrets.NewWithOptions(secrets.Options{
		AllowlistPaths: cfg.SecretAllowlist,
		ExtraPatterns:  cfg.SecretExtraPatterns,
	})
	if err != nil {
		return secrets.Default()
	}
	return scanner
}

// secretScanner returns a scanner with [secrets] overrides applied. Apps
// without overrides share the process-wide scanner and its clean cache.
// Invalid patterns fall back to the default scanner; sift check reports them.
func (a *App) secretScanner() *secrets.Scanner {
	if a == nil || a.cfg == nil ||
		(len(a.cfg.SecretAllowlist) == 0 && len(a.cfg.SecretExtraPatterns) == 0) {
		return secrets.Default()
	}
	a.secretOnce.Do(func() {
		a.secretInstance = scannerForConfig(a.cfg)
	})
	return a.secretInstance
}
