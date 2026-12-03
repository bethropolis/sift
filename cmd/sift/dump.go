package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/bethropolis/sift/internal/app"
	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/format"
)

// newDumpCmd scans a directory and renders its contents.
func newDumpCmd(cfg *config.Config) *cobra.Command {
	allTargets := false
	planMode := false
	planFormat := "table"
	split := false
	maxChunkTokens := 50000
	cmd := &cobra.Command{
		Use:   "dump [path]",
		Short: "Scan a directory and render its contents",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, focusSpecs, err := splitFocusArgs(args)
			if err != nil {
				return err
			}
			if len(focusSpecs) > 0 {
				target, _ := app.ParseTarget(focusSpecs[0])
				dir := filepath.Dir(target.Path)
				if dir == "" {
					dir = "."
				}
				cfg.RootDir = dir
				cfg.Roots = nil
			} else if len(paths) > 0 {
				cfg.RootDir = paths[0]
				cfg.Roots = append([]string(nil), paths...)
			}
			if allTargets {
				if cfg.Target != "" {
					return fmt.Errorf("--all-targets cannot be combined with --target")
				}
				if len(args) > 1 {
					return fmt.Errorf("--all-targets does not support multiple roots")
				}
				initial := *cfg
				runs, err := prepareTargetRuns(initial, cmd.Flags())
				if err != nil {
					return err
				}
				defer closeTargetRuns(runs)
				return renderTargetRuns(runs, true)
			}
			if err := applyProfile(cfg, cmd); err != nil {
				return err
			}
			roots := cfg.Roots
			if len(paths) > 0 {
				roots = paths
			} else if len(roots) == 0 {
				roots = []string{cfg.RootDir}
			}
			if len(roots) > 1 {
				return renderMultiRoot(cfg, roots, true)
			}
			if len(cfg.Roots) == 1 {
				cfg.RootDir = cfg.Roots[0]
			}

			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			if len(focusSpecs) > 0 {
				target, _ := app.ParseTarget(focusSpecs[0])
				rel := target.Path
				if filepath.IsAbs(rel) {
					rel, err = filepath.Rel(cfg.RootDir, rel)
					if err != nil {
						return err
					}
				}
				application.OnlyPaths = map[string]bool{filepath.ToSlash(rel): true}
			}
			start := time.Now()
			files, skipped, err := application.Collect()
			if err != nil && !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			files, err = applyFocusSpecs(files, focusSpecs, cfg.TokenizeModel)
			if err != nil {
				return err
			}
			if planMode {
				return printBudgetPlan(cmd.OutOrStdout(), application.Plan(files, cfg.Prompt), planFormat)
			}
			if split {
				return renderSplitDump(cmd, cfg, application, files, maxChunkTokens)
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
			recordHistory(application, "dump", rendered, metrics)

			// Record the dump baseline so future delta dumps know what changed
			// since this scan. Failure to record is non-fatal.
			if err := recordRenderMetrics(cfg.RootDir, metrics, "HEAD"); err != nil {
				application.LogError("Failed to record dump state: %v", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&allTargets, "all-targets", allTargets, "Render every [[targets]] entry (rejects --target)")
	cmd.Flags().BoolVar(&planMode, "plan", false, "Preview which files fit the budget without writing output")
	cmd.Flags().StringVar(&planFormat, "plan-format", "table", "Plan output format: table or json")
	cmd.Flags().BoolVar(&split, "split", false, "Split the document into parts of at most --max-chunk-tokens")
	cmd.Flags().IntVar(&maxChunkTokens, "max-chunk-tokens", 50000, "Maximum tokens per part when --split is set")
	config.RegisterFlags(cfg, cmd.Flags())
	config.RegisterHistoryFlags(cfg, cmd.Flags())
	return cmd
}

// renderSplitDump writes one document per chunk, repeating the document header
// and labelling each part. The combined baseline is recorded once.
func renderSplitDump(cmd *cobra.Command, cfg *config.Config, application *app.App, files []format.FileEntry, maxTokens int) error {
	if maxTokens <= 0 {
		return fmt.Errorf("--max-chunk-tokens must be positive")
	}
	fitted := application.FittedFiles(files, cfg.Prompt)
	chunks := chunkFiles(fitted, maxTokens)
	if len(chunks) <= 1 {
		data, metrics, err := application.RenderFinalToBufferWithMetrics(fitted, cfg.Prompt)
		if err != nil {
			return err
		}
		if err := application.WriteOutput(data); err != nil {
			return err
		}
		recordHistory(application, "dump", data, metrics)
		return recordRenderMetrics(cfg.RootDir, metrics, "HEAD")
	}
	root, err := filepath.Abs(cfg.RootDir)
	if err != nil {
		return err
	}
	var total app.RenderMetrics
	for i, chunk := range chunks {
		application.SetParts(i+1, len(chunks))
		data, metrics, err := application.RenderFinalToBufferWithMetrics(chunk, cfg.Prompt)
		if err != nil {
			application.SetParts(0, 0)
			return err
		}
		path := partOutputPath(cfg.OutputFile, i+1)
		if path == "" {
			if _, err := cmd.OutOrStdout().Write(data); err != nil {
				application.SetParts(0, 0)
				return err
			}
		} else if err := os.WriteFile(path, data, 0o644); err != nil {
			application.SetParts(0, 0)
			return fmt.Errorf("write part %d: %w", i+1, err)
		}
		recordHistoryAt(cfg, root, path, "dump", data, metrics)
		total.Files += metrics.Files
		total.Tokens += metrics.Tokens
		total.FullCount += metrics.FullCount
		total.SigCount += metrics.SigCount
		total.OutlineCount += metrics.OutlineCount
		total.Secrets += metrics.Secrets
	}
	application.SetParts(0, 0)
	return recordRenderMetrics(root, total, "HEAD")
}

// chunkFiles packs whole files greedily up to maxTokens. A file larger than
// the limit becomes its own chunk rather than being cut mid-file.
func chunkFiles(files []format.FileEntry, maxTokens int) [][]format.FileEntry {
	chunks := make([][]format.FileEntry, 0, 1)
	current := make([]format.FileEntry, 0, len(files))
	used := 0
	for _, f := range files {
		cost := f.Tokens
		if cost <= 0 {
			cost = f.TokensFull
		}
		if len(current) > 0 && used+cost > maxTokens {
			chunks = append(chunks, current)
			current = make([]format.FileEntry, 0, len(files))
			used = 0
		}
		current = append(current, f)
		used += cost
	}
	if len(current) > 0 {
		chunks = append(chunks, current)
	}
	return chunks
}

// partOutputPath inserts .partN before the output extension. Stdout keeps an
// empty path so parts are written to the command's output stream.
func partOutputPath(output string, part int) string {
	if output == "" || output == "-" {
		return ""
	}
	ext := filepath.Ext(output)
	base := strings.TrimSuffix(output, ext)
	return fmt.Sprintf("%s.part%d%s", base, part, ext)
}

// printBudgetPlan writes a dry-run budget plan without touching output files,
// history, or the stored dump baseline.
func printBudgetPlan(w io.Writer, plan app.BudgetPlan, format string) error {
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(plan)
	}
	if format != "table" {
		return fmt.Errorf("unknown --plan-format %q (expected table or json)", format)
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "PATH\tMODE\tTOKENS\tFULL\tREASON")
	for _, f := range plan.Files {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%s\n", f.Path, f.Mode, f.Tokens, f.FullTokens, f.Reason)
	}
	fmt.Fprintf(tw, "TOTAL\t\t%d\t\tbudget %d, overhead %d\n", plan.UsedTokens, plan.Budget, plan.OverheadTokens)
	return tw.Flush()
}
