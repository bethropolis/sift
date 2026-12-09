package history

import "bytes"

// RecordOptions describes one render to archive. Callers compute Enabled
// from their config (HistoryEnabled && !NoHistory) and apply their own
// policy gates (pair mode, redaction); RecordRender only archives.
type RecordOptions struct {
	Root   string
	Output string
	Cmd    string
	Style  string
	Doc    []byte
	Tokens int
	Files  int
	Keep   int
}

// RecordRender archives Doc under locs, with an identical-render guard: if
// the newest entry for Root+Cmd holds identical bytes, its ID is returned
// instead of consuming a retention slot. Returns the entry ID.
func RecordRender(locs Locations, opts RecordOptions) (string, error) {
	store := locs.Store(opts.Keep)
	if entries, err := store.ListForRoot(opts.Root, 0); err == nil {
		for _, e := range entries {
			if e.Cmd != opts.Cmd {
				continue
			}
			if prev, err := store.Read(e); err == nil && bytes.Equal(prev, opts.Doc) {
				return e.ID, nil
			}
			break
		}
	}
	entry, err := store.Record(opts.Root, opts.Cmd, opts.Style, opts.Output, opts.Doc, opts.Tokens, opts.Files)
	if err != nil {
		return "", err
	}
	return entry.ID, nil
}
