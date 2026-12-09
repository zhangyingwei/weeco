// Package app is the desktop app's binding layer: the domain types the UI
// shows, the services it calls, and validation of what the user edits.
//
// The services mirror the contracts of the root module's internal/desktop,
// internal/skills and internal/config. They are interfaces so that the App
// runs on mocks until Core and Install land; the UI never reimplements
// detection, linking or configuration persistence itself.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Severity is how much a finding matters.
type Severity string

const (
	SeverityOK      Severity = "ok"
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityBlocker Severity = "blocker"
)

// Action kinds a finding offers.
const (
	ActionCopy     = "copy"
	ActionOpenURL  = "open_url"
	ActionNavigate = "navigate"
	ActionRecheck  = "recheck"
)

// Action is one thing the user can do about a finding. L1 actions only copy
// a command or open documentation; the App never runs them.
type Action struct {
	Kind  string
	Label string
	Value string
	Hint  string
}

// Finding is one line of the environment check.
type Finding struct {
	ID       string
	Title    string
	Severity Severity
	Summary  string
	Detail   string
	Evidence []string
	Actions  []Action
}

// Normal reports whether a finding needs no attention from the user.
func (f Finding) Normal() bool { return f.Severity == SeverityOK }

// IntegrationStatus is one Agent's Herdr integration.
type IntegrationStatus struct {
	State   string // current | outdated | not_installed | unknown
	Version string
	Path    string
}

// HerdrReport is the Herdr half of a detection report.
type HerdrReport struct {
	Installed         bool
	Binary            string
	Version           string
	Channel           string
	ServerRunning     bool
	ServerVersion     string
	Compatible        bool
	Protocol          int
	Socket            string
	RestartNeeded     bool
	ServerBinaryStale bool
	SessionAvailable  bool
	Integrations      map[string]IntegrationStatus
	Findings          []Finding
}

// SkillState is the state of one Agent's weeco skill link.
type SkillState string

const (
	SkillUnlinked      SkillState = "unlinked"
	SkillLinked        SkillState = "linked"
	SkillBroken        SkillState = "broken"
	SkillForeign       SkillState = "foreign"
	SkillConflict      SkillState = "conflict"
	SkillCopy          SkillState = "copy"
	SkillSourceMissing SkillState = "source_missing"
	SkillSourceStale   SkillState = "source_stale"
)

// Applied reports whether the Agent has the canonical link. A copy is not a
// link: it goes stale, and the UI asks before replacing it.
func (s SkillState) Applied() bool { return s == SkillLinked }

// SkillDiffState says how one file differs between the Agent's path and the
// canonical skill source.
type SkillDiffState string

const (
	DiffSame       SkillDiffState = "same"
	DiffDifferent  SkillDiffState = "different"
	DiffOnlyLocal  SkillDiffState = "only_local"
	DiffOnlySource SkillDiffState = "only_source"
)

// SkillDiffEntry is one file of a skill comparison.
type SkillDiffEntry struct {
	Name  string
	State SkillDiffState
}

// SkillDiff is the file-by-file comparison behind the conflict dialog.
type SkillDiff struct {
	Entries []SkillDiffEntry
}

// SkillStatus is the state of one Agent's link to the canonical skill source.
type SkillStatus struct {
	Agent      string
	State      SkillState
	Path       string
	Target     string
	Detail     string
	Backups    []string
	BackupRoot string
}

// AgentReport is the Agent half of a detection report.
type AgentReport struct {
	ID               string
	Name             string
	Installed        bool
	Version          string
	Binary           string
	Login            string
	Supported        bool
	HerdrIntegration IntegrationStatus
	Skill            SkillStatus
	Findings         []Finding
}

// ConfigReport says where the configuration came from.
type ConfigReport struct {
	Path   string
	Legacy []string
}

// Versions are the three versions the About page shows.
type Versions struct {
	App    string
	CLI    string
	Skills string
}

// Paths are the install locations the About page shows.
type Paths struct {
	CLIBinary string
	SkillDir  string
	ConfigDir string
}

// UpdateResult is the answer of a check for a new App version.
type UpdateResult struct {
	Current    string
	Latest     string
	Available  bool
	Configured bool
	Notes      string
}

// Report is one detection run.
type Report struct {
	GeneratedAt time.Time
	Herdr       HerdrReport
	Agents      []AgentReport
	Skills      []SkillStatus
	Config      ConfigReport
	Findings    []Finding
	Versions    Versions
	Problems    []string
}

// Clone returns a report that shares no maps or slices with r.
func (r Report) Clone() Report {
	out := r
	out.Herdr.Integrations = make(map[string]IntegrationStatus, len(r.Herdr.Integrations))
	for k, v := range r.Herdr.Integrations {
		out.Herdr.Integrations[k] = v
	}
	out.Herdr.Findings = append([]Finding(nil), r.Herdr.Findings...)
	out.Agents = make([]AgentReport, len(r.Agents))
	for i, a := range r.Agents {
		a.Findings = append([]Finding(nil), a.Findings...)
		a.Skill.Backups = append([]string(nil), a.Skill.Backups...)
		out.Agents[i] = a
	}
	out.Skills = append([]SkillStatus(nil), r.Skills...)
	out.Config.Legacy = append([]string(nil), r.Config.Legacy...)
	out.Findings = append([]Finding(nil), r.Findings...)
	out.Problems = append([]string(nil), r.Problems...)
	return out
}

// Agent returns the report of one Agent.
func (r Report) Agent(id string) (AgentReport, bool) {
	for _, a := range r.Agents {
		if a.ID == id {
			return a, true
		}
	}
	return AgentReport{}, false
}

// AgentIDs is the fixed set of Agents v1 knows.
var AgentIDs = []string{"claude", "codex", "pi", "omp"}

// AgentNames maps IDs to what users see.
var AgentNames = map[string]string{
	"claude": "Claude",
	"codex":  "Codex",
	"pi":     "Pi",
	"omp":    "OMP",
}

// LevelNames is the four member levels, in display order.
var LevelNames = []string{"senior", "mid", "junior", "temp"}

// LevelDescriptions says what each level suits.
var LevelDescriptions = map[string]string{
	"senior": "模糊、跨模块、根因与高风险验收",
	"mid":    "边界清晰的常规实现",
	"junior": "机械、单文件的修改",
	"temp":   "一次性探查",
}

// DefaultLevel is the level new members use.
const DefaultLevel = "mid"

// ArtistMember is the pseudo-level of the one skill member configuration.
// It is not one of LevelNames and never appears in the level tabs.
const ArtistMember = "artist"

// Efforts are the reasoning levels the current Agent CLIs document. The
// members page does not build its choices from this list: it reads each
// CLI's own catalog. The list is kept for messages and documentation.
var Efforts = []string{"none", "off", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "auto"}

// effortPattern accepts the shape of a CLI reasoning level. It is deliberately
// not a closed list: a newer CLI may add a level, and configuration should not
// fail before the CLI gets a chance to reject it. The members page validates
// against the discovered per-model list when one is available.
var effortPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,23}$`)

// ModelOption is one model an Agent CLI lists for its --model flag.
type ModelOption struct {
	Value        string
	Label        string
	Efforts      []string
	EffortsKnown bool
}

// AgentModelCatalog is one Agent's model list and the CLIs it came from.
// Error means the list could not be read; Warning means it was read but some
// capability, usually per-model efforts, was not available.
type AgentModelCatalog struct {
	Agent               string
	Source              string
	Models              []ModelOption
	DefaultModel        string
	DefaultEfforts      []string
	DefaultEffortsKnown bool
	Error               string
	Warning             string
}

// ModelCatalog is every Agent's model list, keyed by Agent id. Error is a
// service-level failure; per-Agent failures live in each catalog.
type ModelCatalog struct {
	Agents map[string]AgentModelCatalog
	Error  string
}

// Agent returns one Agent's catalog.
func (c ModelCatalog) Agent(id string) (AgentModelCatalog, bool) {
	cat, ok := c.Agents[id]
	return cat, ok
}

// Model finds a model by its configuration value.
func (c ModelCatalog) Model(agent, value string) (ModelOption, bool) {
	cat, ok := c.Agent(agent)
	if !ok {
		return ModelOption{}, false
	}
	for _, model := range cat.Models {
		if model.Value == value {
			return model, true
		}
	}
	return ModelOption{}, false
}

// Clone returns a copy that shares no maps or slices with c.
func (c ModelCatalog) Clone() ModelCatalog {
	out := ModelCatalog{Agents: make(map[string]AgentModelCatalog, len(c.Agents))}
	for id, cat := range c.Agents {
		models := make([]ModelOption, len(cat.Models))
		for i, model := range cat.Models {
			model.Efforts = append([]string(nil), model.Efforts...)
			models[i] = model
		}
		cat.Models = models
		cat.DefaultEfforts = append([]string(nil), cat.DefaultEfforts...)
		out.Agents[id] = cat
	}
	return out
}

// DefaultEfforts are the per-level efforts the CLI uses when the file omits
// one.
var DefaultEfforts = map[string]string{
	"senior": "high",
	"mid":    "medium",
	"junior": "low",
	"temp":   "low",
}

// Candidate is one model attempt of a level.
type Candidate struct {
	Agent  string
	Model  string
	Effort string
}

// DisplayModel is the model as the UI shows it: an empty model is the CLI's
// own default.
func (c Candidate) DisplayModel() string {
	if c.Model == "" {
		return "默认"
	}
	return c.Model
}

// Config is the global configuration the Members page edits.
type Config struct {
	Levels map[string][]Candidate
	// Artist is the skill member configured by work type. It is a single
	// candidate, not a fallback chain.
	Artist Candidate
}

// DefaultConfig is what weeco uses without a file: Claude's own default
// model for every level, and Codex's for the artist.
func DefaultConfig() Config {
	c := Config{Levels: make(map[string][]Candidate, len(LevelNames))}
	for _, level := range LevelNames {
		c.Levels[level] = []Candidate{{Agent: "claude", Model: "", Effort: DefaultEfforts[level]}}
	}
	c.Artist = Candidate{Agent: "codex", Model: "", Effort: "none"}
	return c
}

// Clone returns a deep copy of c.
func (c Config) Clone() Config {
	out := Config{Levels: make(map[string][]Candidate, len(c.Levels)), Artist: c.Artist}
	for level, candidates := range c.Levels {
		out.Levels[level] = append([]Candidate(nil), candidates...)
	}
	return out
}

// Normalize fills in the defaults the CLI applies when a field is empty.
func (c Config) Normalize() Config {
	out := c.Clone()
	for level, candidates := range out.Levels {
		for i := range candidates {
			if candidates[i].Agent == "" {
				candidates[i].Agent = "claude"
			}
			if candidates[i].Effort == "" {
				candidates[i].Effort = DefaultEfforts[level]
			}
			candidates[i].Model = strings.TrimSpace(candidates[i].Model)
		}
	}
	if out.Artist.Agent == "" {
		out.Artist.Agent = "codex"
	}
	if out.Artist.Effort == "" {
		out.Artist.Effort = "none"
	}
	out.Artist.Model = strings.TrimSpace(out.Artist.Model)
	return out
}

// Equal reports whether two configurations would be written the same.
func (c Config) Equal(other Config) bool {
	if c.Artist != other.Artist {
		return false
	}
	if len(c.Levels) != len(other.Levels) {
		return false
	}
	for level, a := range c.Levels {
		b, ok := other.Levels[level]
		if !ok || len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
	}
	return true
}

// Problem is one reason the configuration cannot be saved yet.
type Problem struct {
	Level     string
	Candidate int // index in the level, -1 for the level itself
	Field     string
	Message   string
}

// KnownAgent reports whether id is one of the four Agents.
func KnownAgent(id string) bool {
	for _, a := range AgentIDs {
		if a == id {
			return true
		}
	}
	return false
}

// validEffort accepts a CLI reasoning level token. The Agent CLI remains the
// authority; this only rejects values that cannot be a level at all.
func validEffort(e string) bool { return effortPattern.MatchString(e) }

// Validate checks a draft the way the CLI's config loader does, plus the
// one runtime rule the UI owns: a level must keep a candidate so failure
// transfer always has somewhere to go.
func Validate(c Config) []Problem {
	var problems []Problem
	for _, level := range LevelNames {
		candidates, ok := c.Levels[level]
		if !ok || len(candidates) == 0 {
			problems = append(problems, Problem{Level: level, Candidate: -1, Message: "至少保留一个候选"})
			continue
		}
		seen := make(map[string]int, len(candidates))
		for i, candidate := range candidates {
			if !KnownAgent(candidate.Agent) {
				problems = append(problems, Problem{
					Level: level, Candidate: i, Field: "agent",
					Message: fmt.Sprintf("未知 Agent %q，可用 claude、codex、pi、omp", candidate.Agent),
				})
			}
			if candidate.Effort != "" && !validEffort(candidate.Effort) {
				problems = append(problems, Problem{
					Level: level, Candidate: i, Field: "effort",
					Message: fmt.Sprintf("思考强度 %q 无效，应为小写的 CLI 级别（如 low、medium、high、xhigh、max、ultra、minimal、off、none）", candidate.Effort),
				})
			}
			key := candidate.Agent + "\x00" + candidate.Model
			if first, dup := seen[key]; dup {
				problems = append(problems, Problem{
					Level: level, Candidate: i, Field: "model",
					Message: fmt.Sprintf("与候选 %d 重复", first+1),
				})
			} else {
				seen[key] = i
			}
		}
	}
	if !KnownAgent(c.Artist.Agent) {
		problems = append(problems, Problem{
			Level: ArtistMember, Candidate: 0, Field: "agent",
			Message: fmt.Sprintf("未知 Agent %q，可用 claude、codex、pi、omp", c.Artist.Agent),
		})
	}
	if !validEffort(c.Artist.Effort) {
		problems = append(problems, Problem{
			Level: ArtistMember, Candidate: 0, Field: "effort",
			Message: fmt.Sprintf("思考强度 %q 无效，应为小写的 CLI 级别（如 low、medium、high、xhigh、max、ultra、minimal、off、none）", c.Artist.Effort),
		})
	}
	sortProblems(problems)
	return problems
}

func levelIndex(level string) int {
	for i, l := range LevelNames {
		if l == level {
			return i
		}
	}
	return len(LevelNames)
}

// ValidateEfforts adds the checks that need a live model catalog: a selected
// model that says which reasoning levels it supports must not be paired with
// another level. Anything the catalog does not know (a missing CLI, a custom
// model, the CLI's default model) is left to the CLI rather than guessed.
func ValidateEfforts(c Config, catalog ModelCatalog) []Problem {
	var problems []Problem
	check := func(level string, index int, candidate Candidate) {
		if candidate.Effort == "" || candidate.Effort == "none" {
			return
		}
		agent := catalog.Agents[candidate.Agent]
		model := strings.TrimSpace(candidate.Model)
		var (
			efforts []string
			label   string
			known   bool
		)
		if model == "" {
			if agent.Error != "" || !agent.DefaultEffortsKnown {
				return
			}
			efforts, label, known = agent.DefaultEfforts, "CLI 默认模型", true
		} else {
			for _, option := range agent.Models {
				if option.Value != model {
					continue
				}
				efforts, label, known = option.Efforts, option.Label, option.EffortsKnown
				break
			}
		}
		if !known {
			return
		}
		for _, effort := range efforts {
			if effort == candidate.Effort {
				return
			}
		}
		available := strings.Join(efforts, "、")
		if available == "" {
			available = "无"
		}
		problems = append(problems, Problem{
			Level: level, Candidate: index, Field: "effort",
			Message: fmt.Sprintf("模型 %s 不支持思考强度 %q（可用 %s）", label, candidate.Effort, available),
		})
	}
	for _, level := range LevelNames {
		for i, candidate := range c.Levels[level] {
			check(level, i, candidate)
		}
	}
	check(ArtistMember, 0, c.Artist)
	sortProblems(problems)
	return problems
}

func sortProblems(problems []Problem) {
	sort.SliceStable(problems, func(i, j int) bool {
		if problems[i].Level != problems[j].Level {
			return levelIndex(problems[i].Level) < levelIndex(problems[j].Level)
		}
		return problems[i].Candidate < problems[j].Candidate
	})
}

// ProblemFor returns the first problem of one candidate field, or "".
func ProblemFor(problems []Problem, level string, candidate int, field string) string {
	for _, p := range problems {
		if p.Level == level && p.Candidate == candidate && p.Field == field {
			return p.Message
		}
	}
	return ""
}

// LevelProblems returns the number of problems a level has.
func LevelProblems(problems []Problem, level string) int {
	n := 0
	for _, p := range problems {
		if p.Level == level {
			n++
		}
	}
	return n
}

// ArtistProblem returns the first problem of the artist configuration, or "".
func ArtistProblem(problems []Problem) string {
	for _, p := range problems {
		if p.Level == ArtistMember {
			return p.Message
		}
	}
	return ""
}

// SkillLinkPath is where an Agent's weeco skill link lives.
func SkillLinkPath(agent string) string {
	switch agent {
	case "claude":
		return "~/.claude/skills/weeco"
	case "codex":
		return "~/.codex/skills/weeco"
	case "pi":
		return "~/.pi/agent/skills/weeco"
	case "omp":
		return "~/.agents/skills/weeco"
	}
	return ""
}

// DisplayPath shortens a path under the user's home to ~, as macOS shows
// paths, while callers keep the real path for copying and opening.
func DisplayPath(path string) string {
	if path == "" {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	clean, home := filepath.Clean(path), filepath.Clean(home)
	if clean == home {
		return "~"
	}
	prefix := home + string(os.PathSeparator)
	if strings.HasPrefix(clean, prefix) {
		return "~/" + filepath.ToSlash(strings.TrimPrefix(clean, prefix))
	}
	return path
}

// AgentLabel is the display name of an Agent id.
func AgentLabel(id string) string {
	if name, ok := AgentNames[id]; ok {
		return name
	}
	return id
}

// AgentID maps a display name back to its id, accepting the id itself.
func AgentID(label string) string {
	for id, name := range AgentNames {
		if label == name || label == id {
			return id
		}
	}
	return strings.ToLower(label)
}
