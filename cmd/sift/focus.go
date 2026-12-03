package main

import (
	"fmt"
	"path/filepath"

	"github.com/bethropolis/sift/internal/app"
	"github.com/bethropolis/sift/internal/format"
)

// splitFocusArgs separates plain paths from path#Symbol / path:start-end
// specs so dump can keep multi-root behavior for ordinary arguments.
func splitFocusArgs(args []string) (paths, specs []string, err error) {
	for _, arg := range args {
		target, parseErr := app.ParseTarget(arg)
		if parseErr != nil {
			return nil, nil, parseErr
		}
		if target.IsFocused() {
			specs = append(specs, arg)
			paths = append(paths, target.Path)
			continue
		}
		paths = append(paths, arg)
	}
	if len(specs) > 0 && len(paths) != 1 {
		return nil, nil, fmt.Errorf("focus specs require exactly one path")
	}
	return paths, specs, nil
}

// applyFocusSpecs rewrites selected entries in place with focused content.
func applyFocusSpecs(files []format.FileEntry, specs []string, tokenizeModel string) ([]format.FileEntry, error) {
	if len(specs) == 0 {
		return files, nil
	}
	byPath := make(map[string]int, len(files))
	for i, f := range files {
		byPath[filepath.ToSlash(f.Path)] = i
	}
	out := append([]format.FileEntry(nil), files...)
	for _, spec := range specs {
		target, err := app.ParseTarget(spec)
		if err != nil {
			return nil, err
		}
		key := filepath.ToSlash(target.Path)
		index, ok := byPath[key]
		if !ok {
			return nil, fmt.Errorf("focus: %q was not selected", target.Path)
		}
		focused, err := app.FocusEntry(out[index], target, tokenizeModel)
		if err != nil {
			return nil, err
		}
		out[index] = focused
	}
	return out, nil
}
