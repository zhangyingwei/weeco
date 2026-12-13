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
	"unicode"
	"unicode/utf8"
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
// link: it goes stale, shows as not applied, and turning the switch on backs
// it up and replaces it.
func (s SkillState) Applied() bool { return s == SkillLinked }

// SkillStatus is the state of one Agent's link to the canonical skill source.
type SkillStatus struct {
	Agent string
	State SkillState
	Path  string
}

// AgentReport is the Agent half of a detection report.
type AgentReport struct {
	ID               string
	Name             string
	Installed        bool
	Version          string
	Binary           string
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
}

// UpdateResult is the answer of a check for a new App version.
type UpdateResult struct {
	Current    string
	Latest     string
	Available  bool
	Configured bool
}

// Report is one detection run.
type Report struct {
	GeneratedAt time.Time
	Herdr       HerdrReport
	Agents      []AgentReport
	Config      ConfigReport
	Findings    []Finding
	Versions    Versions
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
		out.Agents[i] = a
	}
	out.Config.Legacy = append([]string(nil), r.Config.Legacy...)
	out.Findings = append([]Finding(nil), r.Findings...)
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

// BuiltinArtist is the Builtin value of the one employee that cannot be
// deleted and is always present in a valid configuration.
const BuiltinArtist = "artist"

// EmployeeScope is the Problem scope of the employee list. It is not one of
// LevelNames and never appears in the level tabs.
const EmployeeScope = "employee"

// The built-in artist's defaults, applied when the employee fields are empty.
const (
	defaultArtistName        = "画师"
	defaultArtistDescription = "插画、海报、图标等视觉素材"
	maxEmployeeNameRunes     = 40
	maxEmployeeDescription   = 500
)

// DefaultArtistDescription is what the built-in artist's empty description
// becomes, so the editor can show the same value Normalize and the CLI write.
const DefaultArtistDescription = defaultArtistDescription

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

// Employee is one named member: the always-present built-in artist or a
// custom employee the lead designates by description or name.
type Employee struct {
	Builtin     string // "" or "artist"
	Name        string
	Description string
	Agent       string
	Model       string
	Effort      string
}

// Config is the global configuration the Members page edits.
type Config struct {
	Levels    map[string][]Candidate
	Employees []Employee
}

// DefaultConfig is what weeco uses without a file: Claude's own default
// model for every level, and Codex's built-in artist.
func DefaultConfig() Config {
	c := Config{Levels: make(map[string][]Candidate, len(LevelNames))}
	for _, level := range LevelNames {
		c.Levels[level] = []Candidate{{Agent: "claude", Model: "", Effort: DefaultEfforts[level]}}
	}
	c.Employees = []Employee{{
		Builtin:     BuiltinArtist,
		Name:        defaultArtistName,
		Description: defaultArtistDescription,
		Agent:       "codex",
		Model:       "",
		Effort:      "none",
	}}
	return c
}

// Clone returns a deep copy of c.
func (c Config) Clone() Config {
	out := Config{
		Levels:    make(map[string][]Candidate, len(c.Levels)),
		Employees: append([]Employee(nil), c.Employees...),
	}
	for level, candidates := range c.Levels {
		out.Levels[level] = append([]Candidate(nil), candidates...)
	}
	return out
}

// Normalize fills in the defaults the CLI applies when a field is empty.
// It never adds a built-in artist: a missing one is a validation problem.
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
	for i := range out.Employees {
		e := &out.Employees[i]
		e.Builtin = strings.TrimSpace(e.Builtin)
		e.Name = strings.TrimSpace(e.Name)
		e.Description = strings.TrimSpace(e.Description)
		e.Agent = strings.TrimSpace(e.Agent)
		e.Model = strings.TrimSpace(e.Model)
		e.Effort = strings.TrimSpace(e.Effort)
		if e.Builtin == BuiltinArtist {
			if e.Agent == "" {
				e.Agent = "codex"
			}
			if e.Description == "" {
				e.Description = defaultArtistDescription
			}
		} else if e.Agent == "" {
			e.Agent = "claude"
		}
		if e.Effort == "" {
			e.Effort = "none"
		}
	}
	// The built-in artist is always first; custom employees keep their order.
	// Normalize is the single place the UI, history, and disk agree on order.
	sort.SliceStable(out.Employees, func(i, j int) bool {
		return out.Employees[i].Builtin == BuiltinArtist && out.Employees[j].Builtin != BuiltinArtist
	})
	return out
}

// Equal reports whether two configurations would be written the same.
func (c Config) Equal(other Config) bool {
	if len(c.Employees) != len(other.Employees) {
		return false
	}
	for i := range c.Employees {
		if c.Employees[i] != other.Employees[i] {
			return false
		}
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
	problems = append(problems, validateEmployees(c.Employees)...)
	sortProblems(problems)
	return problems
}

// validateEmployees applies the CLI's employee rules to the draft, locating
// every problem at EmployeeScope and the employee's index.
func validateEmployees(employees []Employee) []Problem {
	var problems []Problem
	artists := 0
	seen := make(map[string]int, len(employees))
	for i, e := range employees {
		name := strings.TrimSpace(e.Name)
		description := strings.TrimSpace(e.Description)
		agent := strings.TrimSpace(e.Agent)
		effort := strings.TrimSpace(e.Effort)
		builtin := strings.TrimSpace(e.Builtin)
		if builtin != "" && builtin != BuiltinArtist {
			problems = append(problems, Problem{
				Level: EmployeeScope, Candidate: i, Field: "builtin",
				Message: fmt.Sprintf("未知内置类型 %q，只允许空或 artist", builtin),
			})
		}
		if name == "" {
			problems = append(problems, Problem{
				Level: EmployeeScope, Candidate: i, Field: "name",
				Message: "填写员工名称",
			})
		} else {
			if utf8.RuneCountInString(name) > maxEmployeeNameRunes {
				problems = append(problems, Problem{
					Level: EmployeeScope, Candidate: i, Field: "name",
					Message: fmt.Sprintf("名称最多 %d 个字符", maxEmployeeNameRunes),
				})
			}
			if strings.ContainsFunc(name, unicode.IsControl) {
				problems = append(problems, Problem{
					Level: EmployeeScope, Candidate: i, Field: "name",
					Message: "名称不能包含换行或控制字符",
				})
			}
			folded := foldASCII(name)
			if previous, dup := seen[folded]; dup {
				problems = append(problems, Problem{
					Level: EmployeeScope, Candidate: i, Field: "name",
					Message: fmt.Sprintf("与员工 %d 的重名（不区分 ASCII 大小写）", previous+1),
				})
			} else {
				seen[folded] = i
			}
			if builtin == BuiltinArtist {
				if reservedArtistNames[folded] {
					problems = append(problems, Problem{
						Level: EmployeeScope, Candidate: i, Field: "name",
						Message: fmt.Sprintf("名称 %q 是保留字", name),
					})
				}
			} else if reservedCustomEmployeeNames[folded] {
				problems = append(problems, Problem{
					Level: EmployeeScope, Candidate: i, Field: "name",
					Message: fmt.Sprintf("名称 %q 是保留字", name),
				})
			}
		}
		if builtin == BuiltinArtist {
			artists++
		} else if description == "" {
			problems = append(problems, Problem{
				Level: EmployeeScope, Candidate: i, Field: "description",
				Message: "填写使用场景",
			})
		}
		if utf8.RuneCountInString(description) > maxEmployeeDescription {
			problems = append(problems, Problem{
				Level: EmployeeScope, Candidate: i, Field: "description",
				Message: fmt.Sprintf("使用场景最多 %d 个字符", maxEmployeeDescription),
			})
		}
		if !KnownAgent(agent) {
			problems = append(problems, Problem{
				Level: EmployeeScope, Candidate: i, Field: "agent",
				Message: fmt.Sprintf("未知 Agent %q，可用 claude、codex、pi、omp", agent),
			})
		}
		if effort != "" && !validEffort(effort) {
			problems = append(problems, Problem{
				Level: EmployeeScope, Candidate: i, Field: "effort",
				Message: fmt.Sprintf("思考强度 %q 无效，应为小写的 CLI 级别（如 low、medium、high、xhigh、max、ultra、minimal、off、none）", effort),
			})
		}
	}
	if artists != 1 {
		problems = append(problems, Problem{
			Level: EmployeeScope, Candidate: -1, Field: "builtin",
			Message: fmt.Sprintf("必须且只能有一名内置画师（当前 %d 名）", artists),
		})
	}
	return problems
}

// foldASCII lowercases ASCII letters only; Chinese names and other scripts
// are compared exactly, matching the CLI's duplicate check.
func foldASCII(value string) string {
	b := []byte(value)
	for i := range b {
		if 'A' <= b[i] && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func levelIndex(level string) int {
	for i, l := range LevelNames {
		if l == level {
			return i
		}
	}
	if level == EmployeeScope {
		return len(LevelNames)
	}
	return len(LevelNames) + 1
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
	for i, employee := range c.Employees {
		check(EmployeeScope, i, Candidate{Agent: employee.Agent, Model: employee.Model, Effort: employee.Effort})
	}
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

// EmployeeProblem returns the first problem of one employee, or "". Index -1
// is the list itself (a missing or duplicated built-in artist).
func EmployeeProblem(problems []Problem, index int) string {
	for _, p := range problems {
		if p.Level == EmployeeScope && p.Candidate == index {
			return p.Message
		}
	}
	return ""
}

// EmployeeFieldProblem returns the first problem of one employee field, or "".
func EmployeeFieldProblem(problems []Problem, index int, field string) string {
	for _, p := range problems {
		if p.Level == EmployeeScope && p.Candidate == index && p.Field == field {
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
