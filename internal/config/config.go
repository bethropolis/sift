package config

import (
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/spf13/pflag"

	"github.com/bethropolis/sift/internal/smart"
)

// Version is the release version embedded in the binary. It defaults to
// "dev" for plain `go build` runs and is stamped at build time via:
//
//	go build -ldflags "-X github.com/bethropolis/sift/internal/config.Version=v1.2.0"
//
// GoReleaser, the justfile build recipe, and scripts/install.sh all pass
// the current git tag this way, so no source edit is needed per release.
var Version = "dev"

// Config holds all application configuration settings.
type Config struct {
	// Directory settings
	RootDir    string
	ConfigFile string
	// Roots lists additional scan roots for multi-root dumps. A single root
	// keeps the historical RootDir behavior and unnamespaced paths.
	Roots []string

	// Logging settings
	Verbose     bool
	Quiet       bool
	LogLevel    string
	NoColor     bool
	UseColors   bool
	Highlight   bool
	NoHighlight bool
	Theme       string
	// UITheme is the persisted interactive picker palette. It is separate
	// from Theme, which controls syntax highlighting.
	UITheme            string
	UIThemeFile        string
	HighlightMaxBytes  int
	WindowTitle        string
	NoWindowTitle      bool
	OutputFile         string
	OutputFileExplicit bool
	ShowSkipped        bool

	// Processing settings
	Concurrent    bool
	MaxWorkers    int
	MaxFileSizeMB int64
	ShowProgress  bool
	Timeout       time.Duration

	// NoCache disables the persistent on-disk signature cache.
	NoCache bool

	// Filtering settings
	IgnoreHidden  bool
	IgnoreGit     bool
	CustomIgnore  string
	Extensions    string
	IncludeBinary bool
	// SmartFilter skips generated/lock/minified artifacts and oversized files.
	SmartFilter    bool
	SmartMaxTokens int

	// Output format
	Style          string
	JSONOutput     bool
	MarkdownOutput bool
	// NoNerdFonts forces ASCII glyphs in the interactive picker.
	NoNerdFonts bool

	// Modes holds path-based compression and filtering rules.
	Modes ModesConfig

	// Scoring tunes the relevance and selection optimizer. Zero fields mean
	// "use the default"; the shared engine fills them in. Values are loaded
	// from a [scoring] section and apply to both rank scoring and the utility
	// optimizer, so no tuning numbers are hardcoded outside internal/lang.
	Scoring Scoring

	// Profile selection
	Profile string
	// Target selection (named [[targets]] entry)
	Target string

	// Token and context settings
	Budget        int
	TokenizeModel string
	Mode          string
	// FallbackMode is the compression mode used when budget is exceeded (e.g. "signatures").
	FallbackMode string
	// FallbackThreshold is the fraction of budget (0.0 to 1.0) before fallback compression activates (default: 1.0).
	FallbackThreshold float64
	// MaxDepth bounds dependency expansion from the selected set
	// (0 = disabled, -1 = unlimited).
	MaxDepth int
	// Prompt is an optional task/directive section prepended to the output.
	Prompt string
	// PromptRef names a [prompts.NAME] entry to use as the prompt.
	PromptRef string
	// IncludeGraph emits a compact directory-level dependency map in the
	// document header.
	IncludeGraph bool
	// CollapseTests renders test files as signatures in dump output while
	// leaving non-test files full.
	CollapseTests bool

	// Safety
	SecretScan          bool
	ForceSecrets        bool
	SecretAllowlist     []string
	SecretExtraPatterns []string
	Clipboard           bool
	CopyOnGenerate      bool

	// Automation holds optional hook settings from [automation].
	Automation Automation

	// History holds local dump history settings. Enabled by default; opt out
	// with [history] enabled = false or --no-history.
	HistoryEnabled bool
	HistoryKeep    int
	// NoHistory is the per-run opt-out, set by --no-history.
	NoHistory bool

	// Version info
	ShowVersion bool
	Version     string
}

// New returns a Config populated with built-in defaults.
func New() *Config {
	return &Config{
		// Normalize the leading "v" off git tags so `sift version`
		// prints "1.2.0" whether the tag was "v1.2.0" or not.
		Version:           strings.TrimPrefix(Version, "v"),
		IgnoreHidden:      true,
		IgnoreGit:         true,
		SecretScan:        true,
		Style:             "markdown",
		OutputFile:        "codebase.md",
		Concurrent:        true,
		MaxWorkers:        runtime.NumCPU(),
		SmartMaxTokens:    smart.DefaultMaxTokens,
		Highlight:         true,
		Theme:             "auto",
		HighlightMaxBytes: 256 * 1024,
		WindowTitle:       "",
		MaxDepth:          2,
		FallbackThreshold: 1.0,
		NoCache:           os.Getenv("SIFT_NO_CACHE") == "1",
		// History defaults to enabled with a 20-entry retention.
		HistoryEnabled: true,
		HistoryKeep:    20,
	}
}

// EffectiveStyle returns the resolved output style, honoring the legacy
// --json and --markdown flags.
func (c *Config) EffectiveStyle() string {
	switch {
	case c.JSONOutput:
		return "json"
	case c.MarkdownOutput:
		return "markdown"
	case c.Style != "":
		return c.Style
	default:
		return "plain"
	}
}

// DefaultOutputFile returns the default output filename for a given style.
func DefaultOutputFile(style string) string {
	switch strings.ToLower(style) {
	case "xml":
		return "codebase.xml"
	case "json":
		return "codebase.json"
	case "plain", "text":
		return "codebase.txt"
	default:
		return "codebase.md"
	}
}

// ResolveOutputFile sets OutputFile to the default filename for the effective style
// unless an explicit output file was configured or set via flags.
func (c *Config) ResolveOutputFile() {
	if !c.OutputFileExplicit && c.OutputFile != "-" {
		if c.OutputFile == "" || strings.HasPrefix(c.OutputFile, "codebase.") {
			c.OutputFile = DefaultOutputFile(c.EffectiveStyle())
		}
	}
}

// ResolveColors determines whether colored output should be used.
func (c *Config) ResolveColors() {
	terminalOutput := c.OutputFile == "" || c.OutputFile == "-"
	c.UseColors = !c.NoColor && terminalOutput && isatty.IsTerminal(os.Stdout.Fd())
}

// RegisterFlags binds every config option to fs, using the current field
// values as flag defaults.
func RegisterFlags(c *Config, fs *pflag.FlagSet) {
	fs.StringVar(&c.RootDir, "dir", c.RootDir, "The root directory to scan")
	fs.StringVar(&c.ConfigFile, "config", c.ConfigFile, "Path to custom configuration file (overrides .sift.toml)")
	fs.BoolVarP(&c.Verbose, "verbose", "v", c.Verbose, "Enable verbose debug logging")
	fs.BoolVarP(&c.Quiet, "quiet", "q", c.Quiet, "Quiet mode - minimal output")
	fs.StringVar(&c.LogLevel, "log-level", c.LogLevel, "Set the logging level (DEBUG, INFO, WARN, ERROR)")
	fs.BoolVar(&c.Concurrent, "concurrent", c.Concurrent, "Enable concurrent file processing")
	fs.IntVar(&c.MaxWorkers, "workers", c.MaxWorkers, "Max number of concurrent workers (defaults to number of CPU cores)")
	fs.Int64Var(&c.MaxFileSizeMB, "max-size", c.MaxFileSizeMB, "Max file size to process in MB (0 = no limit)")
	fs.BoolVar(&c.IgnoreHidden, "hidden", c.IgnoreHidden, "Ignore hidden files/directories (starting with '.')")
	fs.BoolVar(&c.IgnoreGit, "git", c.IgnoreGit, "Honor .gitignore rules")
	fs.StringVar(&c.CustomIgnore, "ignore", c.CustomIgnore, "Custom ignore patterns (comma-separated, gitignore syntax)")
	fs.StringVar(&c.Extensions, "ext", c.Extensions, "Only include files with these extensions (comma-separated, e.g., 'go,md,txt')")
	fs.BoolVar(&c.IncludeBinary, "binary", c.IncludeBinary, "Include binary files in output (default: skipped)")
	fs.BoolVar(&c.SmartFilter, "smart", c.SmartFilter, "Skip generated, lockfile, minified, and oversized files")
	fs.BoolVar(&c.NoCache, "no-cache", c.NoCache, "Disable the persistent on-disk signature cache")
	fs.BoolVar(&c.IncludeGraph, "include-graph", c.IncludeGraph, "Emit a compact directory-level dependency map in the header")
	fs.BoolVar(&c.CollapseTests, "collapse-tests", c.CollapseTests, "Render test files as signatures while keeping other files full")
	fs.IntVar(&c.SmartMaxTokens, "smart-max-tokens", c.SmartMaxTokens, "Per-file token ceiling for the smart filter (default: 15000)")
	fs.BoolVar(&c.NoColor, "no-color", c.NoColor, "Disable color output")
	fs.BoolVar(&c.Highlight, "highlight", c.Highlight, "Enable syntax highlighting for terminal output")
	fs.BoolVar(&c.NoHighlight, "no-highlight", c.NoHighlight, "Disable syntax highlighting")
	fs.StringVar(&c.Theme, "theme", c.Theme, "Terminal color theme: auto, none, dark, light")
	fs.StringVar(&c.UIThemeFile, "ui-theme-file", c.UIThemeFile, "TOML file containing custom picker themes")
	fs.IntVar(&c.HighlightMaxBytes, "highlight-max-bytes", c.HighlightMaxBytes, "Maximum file bytes to syntax-highlight")
	fs.StringVar(&c.WindowTitle, "window-title", c.WindowTitle, "Terminal title for the interactive picker")
	fs.BoolVar(&c.NoWindowTitle, "no-window-title", c.NoWindowTitle, "Disable interactive terminal title updates")
	fs.StringVarP(&c.OutputFile, "output", "o", c.OutputFile, "Output file (use \"-\" for stdout)")
	fs.BoolVar(&c.ShowProgress, "progress", c.ShowProgress, "Show progress information")
	fs.DurationVar(&c.Timeout, "timeout", c.Timeout, "Maximum execution time (e.g., '30s', '5m')")
	fs.BoolVar(&c.ShowSkipped, "show-skipped", c.ShowSkipped, "Show a list of skipped files/directories and reasons at the end")
	fs.BoolVar(&c.ShowVersion, "version", c.ShowVersion, "Show version information")
	fs.BoolVar(&c.JSONOutput, "json", c.JSONOutput, "Output results in JSON format")
	fs.BoolVar(&c.MarkdownOutput, "markdown", c.MarkdownOutput, "Output results in Markdown format")

	// Output style, profiles, and LLM context settings
	fs.StringVar(&c.Style, "style", c.Style, "Output style: plain, markdown, json, xml")
	fs.StringVarP(&c.Style, "format", "f", c.Style, "Output style: plain, markdown, json, xml (alias for --style)")
	fs.BoolVar(&c.NoNerdFonts, "no-nerd-fonts", c.NoNerdFonts, "Use plain ASCII glyphs in the interactive picker")
	fs.StringVar(&c.Profile, "profile", c.Profile, "Config profile to use (see config.toml)")
	fs.StringVar(&c.Target, "target", c.Target, "Target to use from .sift.toml (see [[targets]])")
	fs.Var(&budgetFlag{val: &c.Budget}, "budget", "Maximum token budget (0 = no limit, supports '200k', '1.5M')")
	fs.StringVar(&c.TokenizeModel, "tokenize-model", c.TokenizeModel, "Tokenizer model encoding (default: cl100k_base)")
	fs.StringVar(&c.Mode, "mode", c.Mode, "Compression mode: full, signatures, outline")
	fs.StringVar(&c.FallbackMode, "fallback-mode", c.FallbackMode, "Fallback compression mode when budget exceeded (e.g. 'signatures')")
	fs.Float64Var(&c.FallbackThreshold, "fallback-threshold", c.FallbackThreshold, "Threshold of budget before switching to fallback mode (default: 1.0)")
	fs.IntVar(&c.MaxDepth, "max-depth", c.MaxDepth, "Dependency expansion depth from selected files (0 = disabled, -1 = unlimited)")
	fs.StringVarP(&c.Prompt, "prompt", "p", c.Prompt, "Task/instruction directives prepended to the output")
	fs.StringVar(&c.PromptRef, "prompt-ref", c.PromptRef, "Name of a [prompts.NAME] entry from config")
	fs.BoolVar(&c.SecretScan, "secrets", c.SecretScan, "Scan output for secrets and redact them")
	fs.BoolVar(&c.ForceSecrets, "force-secrets", c.ForceSecrets, "Include secrets in output instead of redacting")
	fs.BoolVar(&c.Clipboard, "clipboard", c.Clipboard, "Copy the rendered output to the system clipboard")
	fs.BoolVar(&c.CopyOnGenerate, "copy-on-generate", c.CopyOnGenerate, "Copy every generated context document to the clipboard")
}

// RegisterHistoryFlags adds the per-run history opt-out. Only commands that
// can record history should call it.
func RegisterHistoryFlags(c *Config, fs *pflag.FlagSet) {
	fs.BoolVar(&c.NoHistory, "no-history", c.NoHistory, "Do not record this render in local dump history")
}
