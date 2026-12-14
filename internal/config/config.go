// Package config loads the small user-facing model configuration.
//
// The model candidates for each level, the employee list and the workflow
// policy are configurable. The team protocol, retry policy, guard
// files and role presets stay in code so a mistyped user file cannot silently
// change runtime behavior; workflow values only supply defaults and gates the
// Skill reads.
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
	"unicode"
	"unicode/utf8"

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

const (
	// BuiltinArtist marks the one employee that cannot be deleted.
	BuiltinArtist = "artist"

	defaultArtistName        = "画师"
	defaultArtistDescription = "插画、海报、图标等视觉素材"
	maxEmployeeNameRunes     = 40
	maxEmployeeDescription   = 500
)

// reservedCustomEmployeeNames are level and team words a custom employee may
// not use as a name; reservedArtistNames is the same set without 画师, so the
// built-in artist may keep its default name.
var (
	reservedCustomEmployeeNames = map[string]bool{
		"lead": true, "all": true, "senior": true, "mid": true,
		"junior": true, "temp": true, "artist": true, "画师": true,
	}
	reservedArtistNames = map[string]bool{
		"lead": true, "all": true, "senior": true, "mid": true,
		"junior": true, "temp": true, "artist": true,
	}
)

// Workflow is the policy the Skill follows. It does not change the team
// protocol: it supplies defaults for decisions that otherwise need a question
// (execution ceiling, prototype, workspace) and gates the lead's judgment
// (independent check, code_gc, doc_evolve, stop conditions).
type Workflow struct {
	ExecutionCeiling string   `json:"execution_ceiling"`
	Prototype        string   `json:"prototype"`
	Workspace        string   `json:"workspace"`
	IndependentCheck string   `json:"independent_check"`
	CodeGC           string   `json:"code_gc"`
	DocEvolve        string   `json:"doc_evolve"`
	DefaultLevel     string   `json:"default_level"`
	Language         string   `json:"language"`
	StopBefore       []string `json:"stop_before"`
	WaitTimeoutS     int      `json:"wait_timeout_s"`
	ReadyTimeoutMS   int      `json:"ready_timeout_ms"`
}

// DefaultWorkflow keeps the Skill's previous behavior when no workflow block
// is configured.
func DefaultWorkflow() Workflow {
	return Workflow{
		ExecutionCeiling: "ask",
		Prototype:        "ask",
		Workspace:        "ask",
		IndependentCheck: "risky",
		CodeGC:           "major",
		DocEvolve:        "auto",
		DefaultLevel:     DefaultLevel,
		Language:         "zh-CN",
		StopBefore:       []string{},
		WaitTimeoutS:     120,
		ReadyTimeoutMS:   60000,
	}
}

var (
	validExecutionCeilings = map[string]bool{"ask": true, "P0": true, "P1": true, "P2": true, "all": true}
	validPrototypes        = map[string]bool{"ask": true, "always": true, "never": true}
	validWorkspaces        = map[string]bool{"ask": true, "worktree": true, "current": true}
	validIndependentChecks = map[string]bool{"risky": true, "always": true, "never": true}
	validCodeGCs           = map[string]bool{"major": true, "ask": true, "always": true, "never": true}
	validDocEvolves        = map[string]bool{"auto": true, "ask": true, "never": true}
)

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

// Employee is one named member configuration. Builtin is empty for custom
// employees and "artist" for the one built-in skill employee.
type Employee struct {
	Builtin     string `json:"builtin,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Agent       string `json:"agent,omitempty"`
	Model       string `json:"model"`
	Effort      string `json:"effort,omitempty"`
}

// Config is the resolved set of level candidates, employees and the workflow
// policy.
type Config struct {
	Levels map[string][]Candidate
	// Employees is the only employee source. A valid Config always has exactly
	// one BuiltinArtist entry.
	Employees []Employee
	// Workflow is nil only for a zero Config; use WorkflowPolicy for the
	// resolved values. Load always fills it.
	Workflow *Workflow
	Sources  []string
	Legacy   []string
	// IgnoredProjectConfig lists project configuration files that exist but
	// are not read. v1 reads the global configuration only; the list exists so
	// callers can warn once and offer `weeco config migrate`.
	IgnoredProjectConfig []string
}

type fileConfig struct {
	Levels map[string][]Candidate `json:"levels"`
	// Employees configures the named members. Nil means the field is absent or
	// null, so the legacy artist or the built-in default applies; a non-nil
	// empty slice is an explicit configuration error.
	Employees *[]Employee `json:"employees,omitempty"`
	// Artist is the legacy single skill member. It stays raw so an employees
	// config ignores it even when its values or shape are invalid; it is
	// decoded only when Employees is empty and never written by SaveGlobal.
	Artist json.RawMessage `json:"artist,omitempty"`
	// legacyArtist is filled by validateFile when Artist is the only employee
	// source. It is not part of the JSON shape.
	legacyArtist *Candidate

	// Workflow configures the Skill's policy. Missing fields use the built-in
	// defaults, so a partial block is valid.
	Workflow *Workflow `json:"workflow,omitempty"`

	// Fields written by v0.11 and earlier. ready_timeout_ms and wait_timeout_s
	// are still honored as fallbacks when the workflow block omits them; the
	// others are accepted but ignored so an existing file does not block
	// startup.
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
	c.Employees = []Employee{defaultArtist()}
	workflow := DefaultWorkflow()
	c.Workflow = &workflow
	return c
}

// defaultArtist is the employee used when no employee is configured.
func defaultArtist() Employee {
	return Employee{
		Builtin:     BuiltinArtist,
		Name:        defaultArtistName,
		Description: defaultArtistDescription,
		Agent:       "codex",
		Model:       "",
		Effort:      "none",
	}
}

// EmployeeForRole matches an employee by its current name (trimmed, ASCII
// case-insensitive). The built-in artist also answers the fixed selectors
// "artist" and "画师", so renaming it never breaks a workflow that names the
// role by kind.
func (c *Config) EmployeeForRole(role string) (Employee, bool) {
	if c == nil {
		return Employee{}, false
	}
	name := strings.TrimSpace(role)
	if name == "" {
		return Employee{}, false
	}
	folded := foldASCII(name)
	for _, employee := range c.Employees {
		if foldASCII(strings.TrimSpace(employee.Name)) == folded {
			return employee, true
		}
	}
	if folded == BuiltinArtist || name == defaultArtistName {
		return c.BuiltinArtist()
	}
	return Employee{}, false
}

// BuiltinArtist returns the employee the configuration marks as built-in.
func (c *Config) BuiltinArtist() (Employee, bool) {
	if c == nil {
		return Employee{}, false
	}
	for _, employee := range c.Employees {
		if employee.Builtin == BuiltinArtist {
			return employee, true
		}
	}
	return Employee{}, false
}

// foldASCII lowercases ASCII letters only; Chinese names and other scripts are
// compared exactly.
func foldASCII(value string) string {
	b := []byte(value)
	for i := range b {
		if 'A' <= b[i] && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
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
			switch {
			case fc.Employees != nil:
				cfg.Employees = append([]Employee(nil), (*fc.Employees)...)
				if len(bytes.TrimSpace(fc.Artist)) > 0 {
					cfg.Legacy = append(cfg.Legacy, "artist (ignored because employees is set)")
				}
			case fc.legacyArtist != nil:
				// Migrate the legacy single artist into the built-in employee
				// entry. validateFile already filled its defaults.
				cfg.Employees = []Employee{legacyArtistEmployee(*fc.legacyArtist)}
			}
			workflow := workflowFromFile(fc)
			cfg.Workflow = &workflow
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
	path := GlobalPath()
	workflow := cfg.Workflow
	employees := cfg.Employees
	if workflow == nil || employees == nil {
		existing, err := readFile(path)
		if err != nil {
			return err
		}
		if existing != nil {
			// The desktop App edits levels only. Preserve the workflow block
			// (and migrate legacy timeout fields) instead of dropping it, and
			// keep employees the caller did not load.
			if workflow == nil && fileHasWorkflow(existing) {
				resolved := workflowFromFile(existing)
				workflow = &resolved
			}
			if employees == nil {
				switch {
				case existing.Employees != nil:
					// Copy without collapsing an explicit empty slice to nil:
					// validateFile must reject "employees": [] instead of
					// silently replacing it with the default artist.
					copied := make([]Employee, len(*existing.Employees))
					copy(copied, *existing.Employees)
					employees = copied
				case len(bytes.TrimSpace(existing.Artist)) > 0:
					artist, err := decodeLegacyArtist(existing.Artist)
					if err != nil {
						return fmt.Errorf("%s: artist: %w", path, err)
					}
					if artist != nil {
						if err := normalizeLegacyArtist(artist); err != nil {
							return fmt.Errorf("%s: %w", path, err)
						}
						employees = []Employee{legacyArtistEmployee(*artist)}
					}
				}
			}
		}
	}
	if employees == nil {
		employees = []Employee{defaultArtist()}
	}
	fc := &fileConfig{Levels: make(map[string][]Candidate, len(cfg.Levels)), Employees: &employees, Workflow: workflow}
	for level, candidates := range cfg.Levels {
		fc.Levels[level] = candidates
	}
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
	if err := BackupFile(path); err != nil {
		return err
	}
	if err := sysutil.AtomicWrite(path, data); err != nil {
		return err
	}
	return nil
}

// BackupFile keeps the current content of path as path+".bak" before a
// replacement. A missing file is fine; any other read or write failure is
// returned so the caller never overwrites without its backup.
func BackupFile(path string) error {
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := sysutil.AtomicWrite(path+".bak", old); err != nil {
			return fmt.Errorf("backup %s: %w", path+".bak", err)
		}
		return nil
	case errors.Is(err, os.ErrNotExist):
		return nil
	default:
		return fmt.Errorf("%s: %w", path, err)
	}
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
	if fc.Employees != nil {
		if err := validateEmployees(path, *fc.Employees); err != nil {
			return err
		}
	}
	// The legacy artist is decoded and validated only when employees is absent
	// or null: when both are present employees wins and even a malformed artist
	// must not block.
	if fc.Employees == nil {
		artist, err := decodeLegacyArtist(fc.Artist)
		if err != nil {
			return fmt.Errorf("%s: artist: %w", path, err)
		}
		if artist != nil {
			if err := normalizeLegacyArtist(artist); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			fc.legacyArtist = artist
		}
	}
	if fc.Workflow != nil {
		workflow := normalizeWorkflow(*fc.Workflow)
		if workflow.ExecutionCeiling != "" && !validExecutionCeilings[workflow.ExecutionCeiling] {
			return fmt.Errorf("%s: workflow.execution_ceiling must be ask, P0, P1, P2 or all", path)
		}
		if workflow.Prototype != "" && !validPrototypes[workflow.Prototype] {
			return fmt.Errorf("%s: workflow.prototype must be ask, always or never", path)
		}
		if workflow.Workspace != "" && !validWorkspaces[workflow.Workspace] {
			return fmt.Errorf("%s: workflow.workspace must be ask, worktree or current", path)
		}
		if workflow.IndependentCheck != "" && !validIndependentChecks[workflow.IndependentCheck] {
			return fmt.Errorf("%s: workflow.independent_check must be risky, always or never", path)
		}
		if workflow.CodeGC != "" && !validCodeGCs[workflow.CodeGC] {
			return fmt.Errorf("%s: workflow.code_gc must be major, ask, always or never", path)
		}
		if workflow.DocEvolve != "" && !validDocEvolves[workflow.DocEvolve] {
			return fmt.Errorf("%s: workflow.doc_evolve must be auto, ask or never", path)
		}
		if workflow.DefaultLevel != "" && !validLevel(workflow.DefaultLevel) {
			return fmt.Errorf("%s: workflow.default_level must be %s", path, strings.Join(LevelNames, ", "))
		}
		if workflow.WaitTimeoutS < 0 || workflow.WaitTimeoutS > 3600 {
			return fmt.Errorf("%s: workflow.wait_timeout_s must be between 0 and 3600", path)
		}
		if workflow.ReadyTimeoutMS != 0 && (workflow.ReadyTimeoutMS < 1000 || workflow.ReadyTimeoutMS > 600000) {
			return fmt.Errorf("%s: workflow.ready_timeout_ms must be 0 or between 1000 and 600000", path)
		}
		if len(workflow.Language) > 32 || strings.ContainsAny(workflow.Language, "\r\n") {
			return fmt.Errorf("%s: workflow.language must be one line of at most 32 characters", path)
		}
		if len(workflow.StopBefore) > 20 {
			return fmt.Errorf("%s: workflow.stop_before accepts at most 20 items", path)
		}
		for _, item := range workflow.StopBefore {
			if len(item) > 200 {
				return fmt.Errorf("%s: workflow.stop_before items must be at most 200 characters", path)
			}
		}
		fc.Workflow = &workflow
	}
	if fc.ReadyTimeoutMS != 0 && (fc.ReadyTimeoutMS < 1000 || fc.ReadyTimeoutMS > 600000) {
		return fmt.Errorf("%s: ready_timeout_ms must be 0 or between 1000 and 600000", path)
	}
	if fc.WaitTimeoutS < 0 || fc.WaitTimeoutS > 3600 {
		return fmt.Errorf("%s: wait_timeout_s must be between 0 and 3600", path)
	}
	return nil
}

// decodeLegacyArtist decodes the legacy artist object. Absent and null both
// mean "not configured".
func decodeLegacyArtist(raw json.RawMessage) (*Candidate, error) {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	var artist Candidate
	if err := json.Unmarshal(raw, &artist); err != nil {
		return nil, err
	}
	return &artist, nil
}

// normalizeLegacyArtist fills the legacy artist defaults and validates it.
func normalizeLegacyArtist(artist *Candidate) error {
	if artist.Agent == "" {
		artist.Agent = "codex"
	}
	if !validAgents[artist.Agent] {
		return fmt.Errorf("artist.agent must be claude, codex, pi or omp")
	}
	if artist.Effort == "" {
		artist.Effort = "none"
	}
	if !validEffort(artist.Effort) {
		return fmt.Errorf("artist.effort must be a lowercase CLI level such as low, medium, high, xhigh, max, ultra, minimal, off or none")
	}
	return nil
}

// legacyArtistEmployee turns a validated legacy artist into the built-in
// employee entry.
func legacyArtistEmployee(artist Candidate) Employee {
	return Employee{
		Builtin:     BuiltinArtist,
		Name:        defaultArtistName,
		Description: defaultArtistDescription,
		Agent:       artist.Agent,
		Model:       artist.Model,
		Effort:      artist.Effort,
	}
}

// validateEmployees normalizes and checks the employee list in place. A valid
// list has exactly one builtin artist, unique names, and defaults filled from
// the employee kind.
func validateEmployees(path string, employees []Employee) error {
	artistCount := 0
	seen := make(map[string]int, len(employees))
	for i := range employees {
		employee := employees[i]
		employee.Builtin = strings.TrimSpace(employee.Builtin)
		employee.Name = strings.TrimSpace(employee.Name)
		employee.Description = strings.TrimSpace(employee.Description)
		employee.Agent = strings.TrimSpace(employee.Agent)
		employee.Model = strings.TrimSpace(employee.Model)
		employee.Effort = strings.TrimSpace(employee.Effort)
		if employee.Name == "" {
			return fmt.Errorf("%s: employees[%d].name is required", path, i)
		}
		if utf8.RuneCountInString(employee.Name) > maxEmployeeNameRunes {
			return fmt.Errorf("%s: employees[%d].name must be at most %d characters", path, i, maxEmployeeNameRunes)
		}
		if strings.ContainsFunc(employee.Name, unicode.IsControl) {
			return fmt.Errorf("%s: employees[%d].name must not contain control characters or a newline", path, i)
		}
		folded := foldASCII(employee.Name)
		if previous, ok := seen[folded]; ok {
			return fmt.Errorf("%s: employees[%d].name %q duplicates employees[%d].name", path, i, employee.Name, previous)
		}
		seen[folded] = i
		switch employee.Builtin {
		case "":
			if reservedCustomEmployeeNames[folded] {
				return fmt.Errorf("%s: employees[%d].name %q is reserved", path, i, employee.Name)
			}
			if employee.Description == "" {
				return fmt.Errorf("%s: employees[%d].description is required for a custom employee", path, i)
			}
			if employee.Agent == "" {
				employee.Agent = "claude"
			}
		case BuiltinArtist:
			artistCount++
			if reservedArtistNames[folded] {
				return fmt.Errorf("%s: employees[%d].name %q is reserved", path, i, employee.Name)
			}
			if employee.Description == "" {
				employee.Description = defaultArtistDescription
			}
			if employee.Agent == "" {
				employee.Agent = "codex"
			}
		default:
			return fmt.Errorf("%s: employees[%d].builtin must be empty or %q", path, i, BuiltinArtist)
		}
		if utf8.RuneCountInString(employee.Description) > maxEmployeeDescription {
			return fmt.Errorf("%s: employees[%d].description must be at most %d characters", path, i, maxEmployeeDescription)
		}
		if !validAgents[employee.Agent] {
			return fmt.Errorf("%s: employees[%d].agent must be claude, codex, pi or omp", path, i)
		}
		if employee.Effort == "" {
			employee.Effort = "none"
		}
		if !validEffort(employee.Effort) {
			return fmt.Errorf("%s: employees[%d].effort must be a lowercase CLI level such as low, medium, high, xhigh, max, ultra, minimal, off or none", path, i)
		}
		employees[i] = employee
	}
	if artistCount != 1 {
		return fmt.Errorf("%s: employees must contain exactly one builtin %q entry (found %d)", path, BuiltinArtist, artistCount)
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

// fileHasWorkflow reports whether the file carries policy data worth
// preserving. A file with none keeps its minimal shape; defaults apply at load
// time.
func fileHasWorkflow(fc *fileConfig) bool {
	return fc.Workflow != nil || fc.ReadyTimeoutMS != 0 || fc.WaitTimeoutS != 0
}

// workflowFromFile resolves the built-in defaults, the workflow block and the
// v0.11 timeout fields into one policy. Call after validateFile.
func workflowFromFile(fc *fileConfig) Workflow {
	wf := DefaultWorkflow()
	if fc.Workflow != nil {
		wf = mergeWorkflow(wf, *fc.Workflow)
	}
	if fc.ReadyTimeoutMS > 0 && (fc.Workflow == nil || fc.Workflow.ReadyTimeoutMS == 0) {
		wf.ReadyTimeoutMS = fc.ReadyTimeoutMS
	}
	if fc.WaitTimeoutS > 0 && (fc.Workflow == nil || fc.Workflow.WaitTimeoutS == 0) {
		wf.WaitTimeoutS = fc.WaitTimeoutS
	}
	return wf
}

func mergeWorkflow(base, override Workflow) Workflow {
	if override.ExecutionCeiling != "" {
		base.ExecutionCeiling = override.ExecutionCeiling
	}
	if override.Prototype != "" {
		base.Prototype = override.Prototype
	}
	if override.Workspace != "" {
		base.Workspace = override.Workspace
	}
	if override.IndependentCheck != "" {
		base.IndependentCheck = override.IndependentCheck
	}
	if override.CodeGC != "" {
		base.CodeGC = override.CodeGC
	}
	if override.DocEvolve != "" {
		base.DocEvolve = override.DocEvolve
	}
	if override.DefaultLevel != "" {
		base.DefaultLevel = override.DefaultLevel
	}
	if override.Language != "" {
		base.Language = override.Language
	}
	if override.StopBefore != nil {
		base.StopBefore = append([]string{}, override.StopBefore...)
	}
	if override.WaitTimeoutS != 0 {
		base.WaitTimeoutS = override.WaitTimeoutS
	}
	if override.ReadyTimeoutMS != 0 {
		base.ReadyTimeoutMS = override.ReadyTimeoutMS
	}
	return base
}

func normalizeWorkflow(w Workflow) Workflow {
	w.ExecutionCeiling = normalizeCeiling(w.ExecutionCeiling)
	w.Prototype = strings.ToLower(strings.TrimSpace(w.Prototype))
	w.Workspace = strings.ToLower(strings.TrimSpace(w.Workspace))
	w.IndependentCheck = strings.ToLower(strings.TrimSpace(w.IndependentCheck))
	w.CodeGC = strings.ToLower(strings.TrimSpace(w.CodeGC))
	w.DocEvolve = strings.ToLower(strings.TrimSpace(w.DocEvolve))
	w.DefaultLevel = strings.ToLower(strings.TrimSpace(w.DefaultLevel))
	w.Language = strings.TrimSpace(w.Language)
	w.StopBefore = normalizeStopBefore(w.StopBefore)
	return w
}

func normalizeCeiling(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "p0":
		return "P0"
	case "p1":
		return "P1"
	case "p2":
		return "P2"
	case "ask":
		return "ask"
	case "all":
		return "all"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeStopBefore(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.Join(strings.Fields(value), " ")
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

// WorkflowPolicy returns the resolved workflow, or the built-in defaults for a
// zero Config.
func (c *Config) WorkflowPolicy() Workflow {
	if c != nil && c.Workflow != nil {
		wf := *c.Workflow
		wf.StopBefore = append([]string{}, c.Workflow.StopBefore...)
		return wf
	}
	return DefaultWorkflow()
}

// Describe is the human-readable policy printed by `weeco policy show`.
func (w Workflow) Describe() string {
	stop := "none"
	if len(w.StopBefore) > 0 {
		stop = strings.Join(w.StopBefore, "; ")
	}
	return fmt.Sprintf("execution_ceiling: %s\nprototype: %s\nworkspace: %s\nindependent_check: %s\ncode_gc: %s\ndoc_evolve: %s\ndefault_level: %s\nlanguage: %s\nwait_timeout_s: %d\nready_timeout_ms: %d\nstop_before: %s\n",
		w.ExecutionCeiling, w.Prototype, w.Workspace, w.IndependentCheck, w.CodeGC, w.DocEvolve,
		w.DefaultLevel, w.Language, w.WaitTimeoutS, w.ReadyTimeoutMS, stop)
}

func legacyFields(fc *fileConfig) []string {
	var fields []string
	if fc.WorktreeRoot != nil {
		fields = append(fields, "worktree_root")
	}
	if fc.AgentKind != "" {
		fields = append(fields, "agent_kind")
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
		level = c.WorkflowPolicy().DefaultLevel
		if level == "" {
			level = DefaultLevel
		}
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
		parts = append(parts, formatCandidate(candidate, i > 0))
	}
	return strings.Join(parts, " -> ")
}

// formatCandidate renders one candidate. fallback marks non-first entries.
func formatCandidate(candidate Candidate, fallback bool) string {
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
	wf := c.WorkflowPolicy()
	fmt.Fprintf(&b, "workflow: execution_ceiling=%s prototype=%s workspace=%s independent_check=%s code_gc=%s doc_evolve=%s default_level=%s language=%s\n",
		wf.ExecutionCeiling, wf.Prototype, wf.Workspace, wf.IndependentCheck, wf.CodeGC, wf.DocEvolve, wf.DefaultLevel, wf.Language)
	for _, level := range LevelNames {
		fmt.Fprintf(&b, "%-7s %s\n", level+":", FormatCandidates(c.Levels[level]))
	}
	b.WriteString("employees:\n")
	for _, employee := range c.Employees {
		fmt.Fprintf(&b, "  %s\n", formatEmployee(employee))
	}
	return b.String()
}

// formatEmployee renders one employee for config check.
func formatEmployee(employee Employee) string {
	builtin := ""
	if employee.Builtin != "" {
		builtin = " [builtin: " + employee.Builtin + "]"
	}
	model := employee.Model
	if model == "" {
		model = "<CLI default>"
	}
	description := employee.Description
	if description == "" {
		description = "-"
	}
	return fmt.Sprintf("%s%s agent=%s model=%s effort=%s — %s", employee.Name, builtin, employee.Agent, model, employee.Effort, description)
}

// Template is written by config init. It is intentionally valid: an empty
// levels map means "use the built-in defaults".
func Template() []byte {
	employees := []Employee{defaultArtist()}
	workflow := DefaultWorkflow()
	data, _ := json.MarshalIndent(fileConfig{Levels: map[string][]Candidate{}, Employees: &employees, Workflow: &workflow}, "", "  ")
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
  "employees": [
    { "builtin": "artist", "name": "画师", "description": "插画、海报、图标等视觉素材", "agent": "codex", "model": "<模型名>", "effort": "none" },
    { "name": "小明", "description": "需要排查 Go 并发问题时使用", "agent": "claude", "model": "<模型名>", "effort": "high" }
  ],
  "workflow": {
    "execution_ceiling": "ask",
    "prototype": "ask",
    "workspace": "ask",
    "independent_check": "risky",
    "code_gc": "major",
    "doc_evolve": "auto",
    "default_level": "mid",
    "language": "zh-CN",
    "stop_before": [],
    "wait_timeout_s": 120,
    "ready_timeout_ms": 60000
  }
}`
