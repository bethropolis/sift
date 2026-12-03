package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/bethropolis/sift/internal/clipboard"
	"github.com/bethropolis/sift/internal/config"
)

// copyToClipboard is a seam for tests; production always calls clipboard.Copy.
var copyToClipboard = clipboard.Copy

// newCopyCmd copies a rendered context document to the system clipboard.
// With no explicit file it honors --config, --profile and --target, so a
// configured output can be re-copied without remembering its filename.
func newCopyCmd(cfg *config.Config) *cobra.Command {
	copyCfg := config.New()
	if cfg != nil {
		copyCfg.RootDir = cfg.RootDir
	}
	var dir, configFile, profile, target string
	cmd := &cobra.Command{
		Use:   "copy [file]",
		Short: "Copy a context document to the clipboard",
		Long: `Copy the generated context document (codebase.md, codebase.xml, etc.) to the
clipboard so it can be pasted as text. An alternate file can be provided.

Without a file, --config, --profile and --target resolve the configured output
path; if none is configured, the usual codebase.* filenames are probed.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := ""
			if len(args) > 0 {
				path = args[0]
			} else {
				copyCfg.RootDir = firstNonEmpty(dir, copyCfg.RootDir)
				copyCfg.ConfigFile = configFile
				copyCfg.Profile = profile
				copyCfg.Target = target
				if err := applyProfile(copyCfg, cmd); err != nil {
					return err
				}
				if copyCfg.OutputFile == "-" {
					return fmt.Errorf("sift copy: the configured output is stdout; pass a file explicitly or use sift history copy")
				}
				if copyCfg.OutputFile != "" {
					path = copyCfg.OutputFile
					if !filepath.IsAbs(path) {
						path = filepath.Join(copyCfg.RootDir, path)
					}
				}
			}
			if path == "" {
				root := copyCfg.RootDir
				if root == "" {
					root = "."
				}
				for _, candidate := range []string{"codebase.md", "codebase.xml", "codebase.json", "codebase.txt"} {
					full := filepath.Join(root, candidate)
					if _, err := os.Stat(full); err == nil {
						path = full
						break
					}
				}
			}
			if path == "" {
				return fmt.Errorf("sift copy: no context document found in %s", copyCfg.RootDir)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read context document %q: %w", path, err)
			}
			if err := copyToClipboard(data); err != nil {
				return fmt.Errorf("copy context document to clipboard: %w", err)
			}
			abs, _ := filepath.Abs(path)
			fmt.Fprintf(cmd.OutOrStdout(), "Copied %s to clipboard (%d bytes)\n", abs, len(data))
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Directory to read the context document from")
	cmd.Flags().StringVar(&configFile, "config", "", "Path to a specific config file")
	cmd.Flags().StringVar(&profile, "profile", "", "Profile whose output to copy")
	cmd.Flags().StringVar(&target, "target", "", "Target whose output to copy")
	return cmd
}
