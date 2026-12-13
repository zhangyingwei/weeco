// Package desktop builds the pure-Go environment report shared by the CLI and
// the MyGo app. It never depends on the GUI layer and never mutates external
// tools: detection only reads Herdr and Agent state.
package desktop

import (
	"os"
	"time"

	"weeco/internal/config"
	"weeco/internal/skills"
)

// SchemaVersion is bumped whenever the JSON report changes shape.
const SchemaVersion = 1

// MinHerdrVersion is the lowest Herdr version weeco doctor has verified.
// Older versions are blockers; an unparsable version is a warning.
const MinHerdrVersion = "0.9.3"

// Severity ranks a finding. "ok" is reserved for explicit healthy rows; a
// failed probe is never rendered as ok.
type Severity string

const (
	SeverityOK      Severity = "ok"
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityBlocker Severity = "blocker"
)

// Action kinds are copy | open_url | navigate | recheck. The app executes
// copy and open_url only; L1 fixes are never run by weeco.
type Action struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Value string `json:"value,omitempty"`
	Hint  string `json:"hint,omitempty"`
}

// Finding is one diagnosable fact with an optional fix.
type Finding struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Severity Severity `json:"severity"`
	Summary  string   `json:"summary"`
	Detail   string   `json:"detail,omitempty"`
	Evidence []string `json:"evidence,omitempty"`
	Actions  []Action `json:"actions,omitempty"`
}

// IntegrationStatus is one Agent's Herdr integration state.
type IntegrationStatus struct {
	State   string `json:"state"` // current | outdated | not_installed | unknown
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
}

// HerdrReport is everything v1 knows about the local Herdr environment.
type HerdrReport struct {
	Installed         bool                         `json:"installed"`
	Binary            string                       `json:"binary,omitempty"`
	Version           string                       `json:"version,omitempty"`
	Channel           string                       `json:"channel,omitempty"`
	ServerRunning     bool                         `json:"server_running"`
	ServerVersion     string                       `json:"server_version,omitempty"`
	Compatible        bool                         `json:"compatible"`
	Protocol          int                          `json:"protocol"`
	Socket            string                       `json:"socket,omitempty"`
	RestartNeeded     bool                         `json:"restart_needed"`
	ServerBinaryStale bool                         `json:"server_binary_stale"`
	SessionAvailable  bool                         `json:"session_available"`
	Integrations      map[string]IntegrationStatus `json:"integrations"`
	Findings          []Finding                    `json:"findings"`
}

// AgentReport is one supported Agent CLI.
type AgentReport struct {
	ID               string            `json:"id"` // claude | codex | pi | omp
	Name             string            `json:"name"`
	Installed        bool              `json:"installed"`
	Version          string            `json:"version,omitempty"`
	Binary           string            `json:"binary,omitempty"`
	Login            string            `json:"login"` // unknown unless a stable CLI query exists
	Supported        bool              `json:"supported"`
	HerdrIntegration IntegrationStatus `json:"herdr_integration"`
	Skill            skills.Status     `json:"skill"`
	Findings         []Finding         `json:"findings"`
}

// ConfigReport is the resolved global configuration plus ignored project files.
type ConfigReport struct {
	Path                 string                        `json:"path"`
	Exists               bool                          `json:"exists"`
	Valid                bool                          `json:"valid"`
	Error                string                        `json:"error,omitempty"`
	Sources              []string                      `json:"sources"`
	IgnoredProjectConfig []string                      `json:"ignored_project_config"`
	Legacy               []string                      `json:"legacy_fields"`
	Levels               map[string][]config.Candidate `json:"levels"`
	Employees            []config.Employee             `json:"employees"`
	// Artist mirrors the built-in artist employee for older readers. It is not
	// a second configuration source.
	Artist config.Candidate `json:"artist"`
}

// Versions records the versions used to produce this report.
type Versions struct {
	Weeco    string `json:"weeco"`
	MinHerdr string `json:"min_herdr"`
}

// Report is the stable doctor payload. Every CLI JSON surface embeds it or a
// subset of it and carries SchemaVersion.
type Report struct {
	SchemaVersion int             `json:"schema_version"`
	GeneratedAt   time.Time       `json:"generated_at"`
	Herdr         HerdrReport     `json:"herdr"`
	Agents        []AgentReport   `json:"agents"`
	Skills        []skills.Status `json:"skills"`
	Config        ConfigReport    `json:"config"`
	Findings      []Finding       `json:"findings"`
	Versions      Versions        `json:"versions"`
}

// NonNil returns s, or an empty slice when s is nil, so JSON carries [] rather
// than null for every list field.
func NonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// ConfigReportOf snapshots a successfully loaded configuration.
func ConfigReportOf(cfg *config.Config, path string) ConfigReport {
	report := ConfigReport{Path: path, Valid: cfg != nil}
	if _, err := os.Stat(path); err == nil {
		report.Exists = true
	}
	if cfg == nil {
		return report
	}
	report.Sources = append([]string{}, cfg.Sources...)
	report.IgnoredProjectConfig = append([]string{}, cfg.IgnoredProjectConfig...)
	report.Legacy = append([]string{}, cfg.Legacy...)
	report.Levels = make(map[string][]config.Candidate, len(cfg.Levels))
	for level, candidates := range cfg.Levels {
		report.Levels[level] = append([]config.Candidate(nil), candidates...)
	}
	report.Employees = append([]config.Employee{}, cfg.Employees...)
	if artist, ok := cfg.BuiltinArtist(); ok {
		report.Artist = config.Candidate{Agent: artist.Agent, Model: artist.Model, Effort: artist.Effort}
	}
	return report
}
