package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bethropolis/sift/internal/clipboard"
	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/history"
)

// historyEntriesFor returns the entries visible to a history action, honoring
// the --here filter shared by all history commands.
func historyEntriesFor(cfg *config.Config, here bool) ([]history.Entry, error) {
	store, err := historyStore(cfg)
	if err != nil {
		return nil, err
	}
	if !here {
		return store.List(0)
	}
	root := cfg.RootDir
	if root == "" {
		root = "."
	}
	return store.ListForRoot(root, 0)
}

// newHistoryShowCmd prints an archived document verbatim.
func newHistoryShowCmd(cfg *config.Config, here *bool) *cobra.Command {
	return &cobra.Command{
		Use:   "show [id]",
		Short: "Print an archived dump to stdout",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) > 0 {
				id = args[0]
			}
			entries, err := historyEntriesFor(cfg, *here)
			if err != nil {
				return err
			}
			entry, err := selectHistoryEntry(entries, id)
			if err != nil {
				return err
			}
			store, err := historyStore(cfg)
			if err != nil {
				return err
			}
			data, err := store.Read(entry)
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write(data)
			return err
		},
	}
}

// newHistoryCopyCmd re-copies an archived document to the clipboard.
func newHistoryCopyCmd(cfg *config.Config, here *bool) *cobra.Command {
	return &cobra.Command{
		Use:   "copy [id]",
		Short: "Copy an archived dump to the clipboard",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) > 0 {
				id = args[0]
			}
			entries, err := historyEntriesFor(cfg, *here)
			if err != nil {
				return err
			}
			entry, err := selectHistoryEntry(entries, id)
			if err != nil {
				return err
			}
			store, err := historyStore(cfg)
			if err != nil {
				return err
			}
			data, err := store.Read(entry)
			if err != nil {
				return err
			}
			if err := clipboard.Copy(data); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.ErrOrStderr(), "Copied %s to clipboard.\n", entry.ID)
			return err
		},
	}
}

func newHistoryDiffCmd(cfg *config.Config, here *bool) *cobra.Command {
	statOnly := false
	cmd := &cobra.Command{
		Use:   "diff [id1] [id2]",
		Short: "Show the delta between two archived dumps",
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := historyEntriesFor(cfg, *here)
			if err != nil {
				return err
			}
			if len(entries) < 2 {
				return fmt.Errorf("history: need at least two entries to diff")
			}
			olderID, newerID := "", ""
			switch len(args) {
			case 0:
				olderID, newerID = entries[1].ID, entries[0].ID
			case 1:
				olderID, newerID = args[0], entries[0].ID
			case 2:
				olderID, newerID = args[0], args[1]
			}
			older, err := selectHistoryEntry(entries, olderID)
			if err != nil {
				return err
			}
			newer, err := selectHistoryEntry(entries, newerID)
			if err != nil {
				return err
			}
			store, err := historyStore(cfg)
			if err != nil {
				return err
			}
			oldData, err := store.Read(older)
			if err != nil {
				return err
			}
			newData, err := store.Read(newer)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "%s -> %s\n", older.ID, newer.ID)
			fmt.Fprintf(out, "Tokens: %+d · Bytes: %+d · Files: %+d · Style: %s -> %s\n",
				newer.Tokens-older.Tokens, newer.Bytes-older.Bytes, newer.Files-older.Files, older.Style, newer.Style)
			if statOnly {
				return nil
			}
			_, err = fmt.Fprint(out, diffArchivedLines(oldData, newData))
			return err
		},
	}
	cmd.Flags().BoolVar(&statOnly, "stat", false, "Print only the summary header")
	return cmd
}

// selectHistoryEntry resolves an ID among entries already filtered by --here.
func selectHistoryEntry(entries []history.Entry, id string) (history.Entry, error) {
	if len(entries) == 0 {
		return history.Entry{}, fmt.Errorf("history: no entries recorded")
	}
	if id == "" || id == "latest" {
		return entries[0], nil
	}
	matches := make([]history.Entry, 0, 2)
	for _, entry := range entries {
		if entry.ID == id {
			return entry, nil
		}
		if strings.HasPrefix(entry.ID, id) || strings.HasSuffix(entry.ID, id) {
			matches = append(matches, entry)
		}
	}
	switch len(matches) {
	case 0:
		return history.Entry{}, fmt.Errorf("history: no entry matching %q", id)
	case 1:
		return matches[0], nil
	default:
		return history.Entry{}, fmt.Errorf("history: ambiguous ID %q matches %d entries", id, len(matches))
	}
}

// diffArchivedLines reports lines present in one document but not the other,
// preserving their first-seen order. It is intentionally compact: these are
// generated documents, so a set-based diff stays readable without pulling in
// a diff dependency.
func diffArchivedLines(oldData, newData []byte) string {
	oldLines := strings.Split(strings.TrimSuffix(string(oldData), "\n"), "\n")
	newLines := strings.Split(strings.TrimSuffix(string(newData), "\n"), "\n")
	oldCounts := lineCounts(oldLines)
	newCounts := lineCounts(newLines)
	var b strings.Builder
	for _, line := range uniqueOrdered(oldLines) {
		for i := oldCounts[line] - newCounts[line]; i > 0; i-- {
			fmt.Fprintf(&b, "-%s\n", line)
		}
	}
	for _, line := range uniqueOrdered(newLines) {
		for i := newCounts[line] - oldCounts[line]; i > 0; i-- {
			fmt.Fprintf(&b, "+%s\n", line)
		}
	}
	return b.String()
}

func lineCounts(lines []string) map[string]int {
	counts := make(map[string]int, len(lines))
	for _, line := range lines {
		counts[line]++
	}
	return counts
}

func uniqueOrdered(lines []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	return out
}
