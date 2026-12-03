package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/bethropolis/sift/internal/fsx"
)

// maxConfigFileBytes caps .sift.toml / config.toml reads. Real configs are a
// few kilobytes; anything larger is either corruption or abuse, and the
// parser must never allocate unbounded memory on a hostile repo's file.
const maxConfigFileBytes = 1 << 20 // 1 MiB

// readConfigFileCapped reads path with the size cap applied, returning a
// zero value when the file does not exist.
func readConfigFileCapped(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > maxConfigFileBytes {
		return nil, fmt.Errorf("config file %q exceeds %d bytes", path, maxConfigFileBytes)
	}
	// Bound the read itself: the size could change between Stat and Read.
	data := make([]byte, 0, min(info.Size()+1, maxConfigFileBytes+1))
	buf := make([]byte, 32*1024)
	for {
		n, readErr := f.Read(buf)
		if n > 0 {
			data = append(data, buf[:n]...)
			if len(data) > maxConfigFileBytes {
				return nil, fmt.Errorf("config file %q exceeds %d bytes", path, maxConfigFileBytes)
			}
		}
		if readErr != nil {
			break
		}
	}
	return data, nil
}

// escapesRoot reports whether p (a config-declared path) resolves outside
// root: absolute paths, ..-traversals, and symlinks that point outside are all
// rejected.
func escapesRoot(root, p string) bool {
	return fsx.Escapes(root, p)
}

// parseConfigBytes decodes a v2 config file from memory for inspection.
func parseConfigBytes(data []byte) (configFile, error) {
	var cf configFile
	if err := toml.Unmarshal(data, &cf); err != nil {
		return cf, err
	}
	if err := cf.normalize(); err != nil {
		return cf, err
	}
	if cf.Profiles == nil {
		cf.Profiles = map[string]Profile{}
	}
	if cf.Prompts == nil {
		cf.Prompts = map[string]PromptRef{}
	}
	return cf, nil
}

// CheckProjectConfig inspects the .sift.toml in root (the same file
// ResolveConfig would load) and reports declarations that would read or
// write outside the project: prompt_file / prompts.*.file / ui_theme_file
// reads and output writes. CLI commands keep their historical behavior; the
// serve frontend refuses projects whose configs escape, with a generic 403
// that names nothing about the filesystem.
func CheckProjectConfig(root string) []string {
	var issues []string
	path := filepath.Join(root, ".sift.toml")
	data, err := readConfigFileCapped(path)
	if err != nil || len(data) == 0 {
		if err != nil {
			issues = append(issues, "unreadable .sift.toml")
		}
		return issues
	}
	cf, err := parseConfigBytes(data)
	if err != nil {
		issues = append(issues, "unparsable .sift.toml")
		return issues
	}
	return checkParsedConfig(cf, root)
}

// checkParsedConfig applies the escape checks to an already-parsed config
// file, so `sift check <custom.toml>` validates the file it was given instead
// of reloading <root>/.sift.toml.
func checkParsedConfig(cf configFile, root string) []string {
	return checkParsedConfigAt(cf, root, root, true)
}

// checkParsedConfigAt checks paths declared in a config file against the
// project root. baseDir is the directory the config declares relative paths
// from; includeTargets is false for target configs because their [[targets]]
// are ignored during resolution.
func checkParsedConfigAt(cf configFile, baseDir, root string, includeTargets bool) []string {
	if baseDir == "" {
		baseDir = root
	}
	var issues []string
	check := func(where, p string) {
		if escapesFrom(root, baseDir, p) {
			issues = append(issues, where+" escapes the project root")
		}
	}
	checkList := func(where string, paths StringList) {
		for i, p := range paths {
			check(fmt.Sprintf("%s[%d]", where, i), p)
		}
	}
	if cf.Sift != nil {
		check("[sift] prompt_file", cf.Sift.PromptFile)
		check("[sift] output", cf.Sift.Output)
		check("[sift] ui_theme_file", cf.Sift.UIThemeFile)
		checkList("[sift] roots", cf.Sift.Roots)
	}
	for name, p := range cf.Profiles {
		check("profile "+name+" prompt_file", p.PromptFile)
		check("profile "+name+" output", p.Output)
		check("profile "+name+" ui_theme_file", p.UIThemeFile)
		checkList("profile "+name+" roots", p.Roots)
	}
	for name, p := range cf.Prompts {
		check("prompt "+name+" file", p.File)
	}
	if !includeTargets {
		return issues
	}
	for _, t := range cf.Targets {
		configBase := baseDir
		if t.sourceDir != "" {
			configBase = t.sourceDir
		}
		if escapesFrom(root, configBase, t.Config) {
			issues = append(issues, "target "+t.Name+" config escapes the project root")
		}
		check("target "+t.Name+" prompt_file", t.PromptFile)
		check("target "+t.Name+" output", t.Output)
		check("target "+t.Name+" ui_theme_file", t.UIThemeFile)
		checkList("target "+t.Name+" roots", t.Roots)

		if t.Config == "" || escapesFrom(root, configBase, t.Config) {
			continue
		}
		path := filepath.Join(configBase, filepath.FromSlash(t.Config))
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(filepath.FromSlash(rel)) {
			issues = append(issues, "target "+t.Name+" config is unreadable")
			continue
		}
		data, err := fsx.ReadFile(root, rel)
		if err != nil {
			issues = append(issues, "target "+t.Name+" config is unreadable")
			continue
		}
		moduleCF, err := parseConfigBytes(data)
		if err != nil {
			issues = append(issues, "target "+t.Name+" config is unparsable")
			continue
		}
		issues = append(issues, checkParsedConfigAt(moduleCF, filepath.Dir(path), root, false)...)
	}
	return issues
}

// escapesFrom reports whether p, resolved from baseDir, escapes root.
func escapesFrom(root, baseDir, p string) bool {
	if p == "" {
		return false
	}
	clean := filepath.Clean(filepath.FromSlash(p))
	if filepath.IsAbs(clean) {
		return true
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return true
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return true
	}
	target := filepath.Join(absBase, clean)
	rel, err := filepath.Rel(absRoot, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return true
	}
	return fsx.Escapes(absRoot, rel)
}
