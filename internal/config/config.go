// Package config loads the small user-facing model configuration.
//
// Two things are configurable: the model candidates for each level and the
// single artist candidate. Defaults, retry policy, guard files and the other
// role presets stay in code so a mistyped user file cannot silently change
// runtime behavior.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"weeco/internal/store"
	"weeco/internal/sysutil"
)

const DefaultLevel = "mid"

var LevelNames = []string{"senior", "mid", "junior", "temp"}

var defaultEffort = map[string]string{
	"senior": "high",
	"mid":    "medium",
	"junior": "low",
	"temp":   "low",
}

var validAgents = map[string]bool{"claude": true, "codex": true, "pi": true, "omp": true}

// effortPattern accepts the shape of a CLI reasoning level. The set is not
// closed: different Agent CLIs expose different levels, and a newer CLI may add
// one. The members page validates against the live per-model catalog; this
// loader only rejects values that cannot be a level at all.
var effortPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,23}$`)

func validEffort(e string) bool { return effortPattern.MatchString(e) }

// Candidate is one model attempt for a level. Agent defaults to claude.
type Candidate struct {
	Agent  string `json:"agent,omitempty"`
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

// Config is the resolved set of level candidates and the artist candidate.
type Config struct {
	Levels map[string][]Candidate
	// Artist is the one skill member, chosen by work type rather than level.
	// It is a single candidate, not a fallback chain.
	Artist  Candidate
	Sources []string
	Legacy  []string
	// IgnoredProjectConfig lists project configuration files that exist but
	// are not read. v1 reads the global configuration only; the list exists so
	// callers can warn once and offer `weeco config migrate`.
	IgnoredProjectConfig []string
}

type fileConfig struct {
	Levels map[string][]Candidate `json:"levels"`
	// Artist configures the one skill member. Missing means the built-in
	// Codex artist, so an existing file keeps working unchanged.
	Artist *Candidate `json:"artist,omitempty"`

	// Fields written by v0.11 and earlier. They are accepted so an existing
	// ~/.weeco/config.json does not block startup, but they are ignored: the
	// current runtime uses its own defaults for these settings.
	WorktreeRoot           any    `json:"worktree_root,omitempty"`
	AgentKind              string `json:"agent_kind,omitempty"`
	ReadyTimeoutMS         int    `json:"ready_timeout_ms,omitempty"`
	WaitTimeoutS           int    `json:"wait_timeout_s,omitempty"`
	TeamLeadPermissionMode string `json:"team_lead_permission_mode,omitempty"`
}

// Builtin is the behavior of weeco without any configuration file: Claude with
// the CLI's own default model and no extra model flags; the artist is Codex
// with its own default model.
func Builtin() *Config {
	c := &Config{Levels: make(map[string][]Candidate, len(LevelNames))}
	for _, level := range LevelNames {
		c.Levels[level] = []Candidate{{Agent: "claude", Model: "", Effort: "none"}}
	}
	c.Artist = Candidate{Agent: "codex", Model: "", Effort: "none"}
	return c
}

// GlobalPath is the one configuration file v1 reads.
func GlobalPath() string { return filepath.Join(store.Home(), "config.json") }

// ProjectPath is the legacy per-project configuration file for a directory.
func ProjectPath(dir string) string { return filepath.Join(dir, ".weeco", "config.json") }

// Load reads the global configuration only. An existing project configuration
// is recorded in IgnoredProjectConfig and never merged. Missing files are
// fine; malformed global files are not.
func Load(projectDir string) (*Config, error) {
	projectPath := ""
	if projectDir != "" {
		projectPath = ProjectPath(projectDir)
	}
	return LoadFiles(GlobalPath(), projectPath)
}

// LoadGlobal reads ~/.weeco/config.json and never looks at the current
// directory. Use it where project configuration must not even be reported,
// such as `weeco config show` and the desktop app.
func LoadGlobal() (*Config, error) { return LoadGlobalAt(GlobalPath()) }

// LoadGlobalAt is LoadGlobal with an explicit path, used by tests and when the
// home directory is injected.
func LoadGlobalAt(path string) (*Config, error) { return LoadFiles(path, "") }

// LoadFiles is Load with explicit paths, used by tests and config check. The
// project file is only checked for existence: its contents never affect the
// result.
func LoadFiles(globalPath, projectPath string) (*Config, error) {
	cfg := Builtin()
	if globalPath != "" {
		fc, err := readFile(globalPath)
		if err != nil {
			return nil, err
		}
		if fc != nil {
			if err := validateFile(globalPath, fc); err != nil {
				return nil, err
			}
			cfg.Legacy = append(cfg.Legacy, legacyFields(fc)...)
			for level, candidates := range fc.Levels {
				cfg.Levels[level] = applyDefaults(level, candidates)
			}
			if fc.Artist != nil {
				cfg.Artist = *fc.Artist
			}
			cfg.Sources = append(cfg.Sources, globalPath)
		}
	}
	if projectPath != "" {
		if _, err := os.Stat(projectPath); err == nil {
			cfg.IgnoredProjectConfig = append(cfg.IgnoredProjectConfig, projectPath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s: %w", projectPath, err)
		}
	}
	return cfg, nil
}

// SaveGlobal validates cfg and writes it atomically to GlobalPath. An existing
// file is copied to config.json.bak first; a failed write leaves it intact.
func SaveGlobal(cfg *Config) error {
	artist := cfg.Artist
	fc := &fileConfig{Levels: make(map[string][]Candidate, len(cfg.Levels)), Artist: &artist}
	for level, candidates := range cfg.Levels {
		fc.Levels[level] = candidates
	}
	path := GlobalPath()
	if err := validateFile(path, fc); err != nil {
		return err
	}
	return writeFileConfig(path, fc)
}

// MigrateProject copies the levels of a legacy project configuration into the
// global file, replacing the same level names. It accepts a project directory
// or the configuration file itself and never deletes the old file.
func MigrateProject(projectPath string) error {
	path := projectPath
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		path = ProjectPath(path)
	}
	fc, err := readFile(path)
	if err != nil {
		return err
	}
	if fc == nil {
		return fmt.Errorf("%s: no project configuration to migrate", path)
	}
	if err := validateFile(path, fc); err != nil {
		return err
	}

	global := &fileConfig{Levels: make(map[string][]Candidate)}
	globalPath := GlobalPath()
	if existing, err := readFile(globalPath); err != nil {
		return err
	} else if existing != nil {
		if err := validateFile(globalPath, existing); err != nil {
			return err
		}
		global = existing
		if global.Levels == nil {
			global.Levels = make(map[string][]Candidate)
		}
	}
	for level, candidates := range fc.Levels {
		global.Levels[level] = candidates
	}
	return writeFileConfig(globalPath, global)
}

// writeFileConfig does not validate; callers validate first. The backup is
// written before the replacement, and sysutil.AtomicWrite keeps the original
// file on any write failure.
func writeFileConfig(path string, fc *fileConfig) error {
	data, err := json.MarshalIndent(fc, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := sysutil.AtomicWrite(path+".bak", old); err != nil {
			return fmt.Errorf("backup %s: %w", path+".bak", err)
		}
	case errors.Is(err, os.ErrNotExist):
	default:
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := sysutil.AtomicWrite(path, data); err != nil {
		return err
	}
	return nil
}

func readFile(path string) (*fileConfig, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%s: config file is empty", path)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var fc fileConfig
	if err := dec.Decode(&fc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: unexpected data after the config object", path)
	}
	return &fc, nil
}

func validateFile(path string, fc *fileConfig) error {
	for level, candidates := range fc.Levels {
		if !validLevel(level) {
			return fmt.Errorf("%s: unknown level %q (allowed: %s)", path, level, strings.Join(LevelNames, ", "))
		}
		if len(candidates) == 0 {
			return fmt.Errorf("%s: level %q has no candidates", path, level)
		}
		for i, candidate := range candidates {
			if candidate.Agent == "" {
				candidate.Agent = "claude"
			}
			if !validAgents[candidate.Agent] {
				return fmt.Errorf("%s: levels.%s[%d].agent must be claude, codex, pi or omp", path, level, i)
			}
			if candidate.Effort != "" && !validEffort(candidate.Effort) {
				return fmt.Errorf("%s: levels.%s[%d].effort must be a lowercase CLI level such as low, medium, high, xhigh, max, ultra, minimal, off or none", path, level, i)
			}
			fc.Levels[level][i] = candidate
		}
	}
	if fc.Artist != nil {
		artist := *fc.Artist
		if artist.Agent == "" {
			artist.Agent = "codex"
		}
		if !validAgents[artist.Agent] {
			return fmt.Errorf("%s: artist.agent must be claude, codex, pi or omp", path)
		}
		if artist.Effort == "" {
			artist.Effort = "none"
		}
		if !validEffort(artist.Effort) {
			return fmt.Errorf("%s: artist.effort must be a lowercase CLI level such as low, medium, high, xhigh, max, ultra, minimal, off or none", path)
		}
		fc.Artist = &artist
	}
	return nil
}

func applyDefaults(level string, candidates []Candidate) []Candidate {
	out := make([]Candidate, len(candidates))
	for i, candidate := range candidates {
		if candidate.Agent == "" {
			candidate.Agent = "claude"
		}
		if candidate.Effort == "" {
			candidate.Effort = defaultEffort[level]
		}
		out[i] = candidate
	}
	return out
}

func legacyFields(fc *fileConfig) []string {
	var fields []string
	if fc.WorktreeRoot != nil {
		fields = append(fields, "worktree_root")
	}
	if fc.AgentKind != "" {
		fields = append(fields, "agent_kind")
	}
	if fc.ReadyTimeoutMS != 0 {
		fields = append(fields, "ready_timeout_ms")
	}
	if fc.WaitTimeoutS != 0 {
		fields = append(fields, "wait_timeout_s")
	}
	if fc.TeamLeadPermissionMode != "" {
		fields = append(fields, "team_lead_permission_mode")
	}
	return fields
}

func validLevel(level string) bool {
	for _, name := range LevelNames {
		if name == level {
			return true
		}
	}
	return false
}

// ValidLevel reports whether level is one of the four built-in names.
func ValidLevel(level string) bool { return validLevel(level) }

// Resolve returns the ordered candidates for a level, optionally filtered by
// agent and model. It fails rather than silently falling back to a different
// model when an explicit filter has no match.
func (c *Config) Resolve(level, agent, model string) ([]Candidate, error) {
	if level == "" {
		level = DefaultLevel
	}
	candidates, ok := c.Levels[level]
	if !ok || len(candidates) == 0 {
		return nil, fmt.Errorf("unknown level %q (allowed: %s)", level, strings.Join(LevelNames, ", "))
	}
	var out []Candidate
	for _, candidate := range candidates {
		if agent != "" && candidate.Agent != agent {
			continue
		}
		if model != "" && candidate.Model != model {
			continue
		}
		out = append(out, candidate)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no candidate in level %q matches agent=%q model=%q; available: %s",
			level, agent, model, FormatCandidates(candidates))
	}
	return out, nil
}

// FormatCandidates renders candidates for errors and config check.
func FormatCandidates(candidates []Candidate) string {
	parts := make([]string, 0, len(candidates))
	for i, candidate := range candidates {
		parts = append(parts, FormatCandidate(candidate, i > 0))
	}
	return strings.Join(parts, " -> ")
}

// FormatCandidate renders one candidate. fallback marks non-first entries.
func FormatCandidate(candidate Candidate, fallback bool) string {
	model := candidate.Model
	if model == "" {
		model = "<CLI default>"
	}
	suffix := ""
	if fallback {
		suffix = ", fallback"
	}
	return fmt.Sprintf("%s (agent=%s, effort=%s%s)", model, candidate.Agent, candidate.Effort, suffix)
}

// Describe is the human-readable result of config check.
func (c *Config) Describe() string {
	source := "built-in"
	if len(c.Sources) > 0 {
		source = strings.Join(c.Sources, " + ")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "source: %s\n", source)
	if len(c.IgnoredProjectConfig) > 0 {
		fmt.Fprintf(&b, "ignored: %s (project configuration is not read; use `weeco config migrate --project` to copy it)\n",
			strings.Join(c.IgnoredProjectConfig, ", "))
	}
	if len(c.Legacy) > 0 {
		fmt.Fprintf(&b, "legacy: ignored fields: %s\n", strings.Join(c.Legacy, ", "))
	}
	for _, level := range LevelNames {
		fmt.Fprintf(&b, "%-7s %s\n", level+":", FormatCandidates(c.Levels[level]))
	}
	fmt.Fprintf(&b, "%-7s %s\n", "artist:", FormatCandidate(c.Artist, false))
	return b.String()
}

// Template is written by config init. It is intentionally valid: an empty
// levels map means "use the built-in defaults".
func Template() []byte {
	artist := Candidate{Agent: "codex", Effort: "none"}
	data, _ := json.MarshalIndent(fileConfig{Levels: map[string][]Candidate{}, Artist: &artist}, "", "  ")
	return append(data, '\n')
}

// Example prints a copyable shape without writing invalid placeholder values.
const Example = `{
  "levels": {
    "senior": [
      { "model": "<模型名>", "effort": "high" },
      { "agent": "codex", "model": "<另一个模型名>" }
    ],
    "mid":    [ { "model": "<模型名>", "effort": "medium" } ],
    "junior": [ { "model": "<模型名>", "effort": "low" } ],
    "temp":   [ { "agent": "omp", "model": "<模型名>" } ]
  },
  "artist": { "agent": "codex", "model": "<模型名>", "effort": "none" }
}`
