package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/bethropolis/sift/internal/app"
	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/gitclone"
)

// These seams keep clone tests independent of network and git. Production
// always uses the real gitclone helpers.
var (
	runGitClone  = gitclone.Clone
	newCloneTemp = gitclone.NewTemp
)

// newCloneCmd shallow-clones a repository and dumps its context.
func newCloneCmd(cfg *config.Config) *cobra.Command {
	var cloneDepth int
	var cloneHere bool
	var cloneBranch string

	cmd := &cobra.Command{
		Use:   "clone <repository>",
		Short: "Shallow-clone a repository and dump its context",
		Long: `Clone a repository with limited history, then write codebase.md in the
current directory. By default the checkout is kept in a temporary directory
under the OS temp dir (sift/clone/) until the OS cleans it up. Use --here to
clone into the current directory instead.

Only remote repositories are supported (https, ssh, git, or user@host:path).
Local paths and file:// URLs are refused. Authentication is whatever your git
already does: credential helpers, ssh keys, and the ssh agent.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cloneDepth < 1 {
				return fmt.Errorf("--depth must be at least 1")
			}
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get current directory: %w", err)
			}

			// Validate before touching the disk so a bad URL never leaves a temp dir.
			if err := gitclone.ValidateURL(args[0]); err != nil {
				return err
			}
			if err := gitclone.ValidateRef(cloneBranch); err != nil {
				return err
			}

			var repoDir string
			if cloneHere {
				entries, err := os.ReadDir(cwd)
				if err != nil {
					return fmt.Errorf("inspect current directory: %w", err)
				}
				if len(entries) != 0 {
					return fmt.Errorf("--here requires an empty current directory (%s)", cwd)
				}
				repoDir = cwd
			} else {
				tmp, err := newCloneTemp(gitclone.RepoName(args[0]))
				if err != nil {
					return err
				}
				// Kept on purpose: the checkout lives under the OS temp dir
				// until the OS reclaims it. The history archive is the
				// durable record either way.
				repoDir = tmp.Repo
			}

			// Interactive: git may prompt on this terminal (credentials, host keys).
			if err := runGitClone(cmd.Context(), gitclone.Options{
				URL:         args[0],
				Branch:      cloneBranch,
				Depth:       cloneDepth,
				Dest:        repoDir,
				Interactive: true,
				Stdin:       cmd.InOrStdin(),
				Output:      cmd.ErrOrStderr(),
			}); err != nil {
				return err
			}

			// Resolve config only after the checkout exists: a temporary clone
			// must see the cloned repo's .sift.toml, never the caller's cwd one.
			// --here clones into cwd, so that file is the cloned repo's config
			// and is intentionally still honored.
			cfg.RootDir = repoDir
			if err := applyProfile(cfg, cmd); err != nil {
				return err
			}
			if cfg.OutputFile != "" && cfg.OutputFile != "-" && !filepath.IsAbs(cfg.OutputFile) {
				cfg.OutputFile = filepath.Join(cwd, cfg.OutputFile)
			}
			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			start := time.Now()
			files, skipped, err := application.Collect()
			if err != nil && !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			var metrics app.RenderMetrics
			var rendered []byte
			if historyEnabled(cfg) {
				metrics, rendered, err = application.RenderWithMetricsCaptured(files, skipped, time.Since(start), err)
			} else {
				metrics, err = application.RenderWithMetrics(files, skipped, time.Since(start), err)
			}
			if err != nil {
				return err
			}
			// Archive every clone render, including temporary checkouts: the
			// document is cached history even after the OS reclaims the
			// temporary checkout.
			recordHistoryAt(cfg, repoDir, historyOutputPath(application), "clone", rendered, metrics)
			if !cloneHere {
				fmt.Fprintf(cmd.ErrOrStderr(), "Clone kept at %s (temporary directory)\n", repoDir)
			}
			// Only a persistent --here checkout updates the delta baseline in
			// state.json; a temporary checkout may vanish at any time.
			if cloneHere {
				if err := recordRenderMetrics(repoDir, metrics, "HEAD"); err != nil {
					application.LogError("Failed to record dump state: %v", err)
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Dump written to %s\n", cfg.OutputFile)
			return nil
		},
	}
	cmd.Flags().IntVar(&cloneDepth, "depth", 1, "Git history depth to clone")
	cmd.Flags().StringVarP(&cloneBranch, "branch", "b", "", "Branch or tag to clone (default: remote's default branch)")
	cmd.Flags().BoolVar(&cloneHere, "here", false, "Clone into the current directory instead of a temporary directory")
	config.RegisterFlags(cfg, cmd.Flags())
	return cmd
}
