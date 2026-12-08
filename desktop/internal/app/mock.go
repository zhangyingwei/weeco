package app

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Detector runs the environment check.
type Detector interface {
	Detect(ctx context.Context) (Report, error)
}

// SkillManager links and unlinks one canonical skill source.
type SkillManager interface {
	Detect(agent string) (SkillStatus, error)
	Link(agent string) (SkillStatus, error)
	Unlink(agent string) (SkillStatus, error)
	// ReplaceConflict backs up what is at the link path and links the
	// canonical source. The UI asks before calling it.
	ReplaceConflict(agent string) (SkillStatus, error)
	// Reveal shows a link path in the file manager.
	Reveal(agent string) error
	// Diff compares the Agent's path with the canonical skill source.
	Diff(agent string) (SkillDiff, error)
}

// ConfigStore reads and writes the one global configuration file, and
// validates a draft before saving it.
type ConfigStore interface {
	Load() (Config, string, error)
	Save(Config) error
	Defaults() Config
	Validate(Config) []Problem
	OpenConfigDir() error
	// MigrateProject copies a legacy project configuration into the global
	// file. It accepts a project directory or its .weeco/config.json.
	MigrateProject(path string) error
}

// Updater checks for a newer App version.
type Updater interface {
	Check(ctx context.Context, current string) (UpdateResult, error)
}

// Info is what the About page shows beyond the detection report.
type Info struct {
	Versions Versions
	Paths    Paths
}

// Services is everything the App binds to. Core and Install replace the mock
// implementations without changing the UI.
type Services struct {
	Detector Detector
	Skills   SkillManager
	Config   ConfigStore
	Updater  Updater
	Info     Info
	// CheckUpdates, when set, opens the real updater's window instead of
	// the in-page check. The MyGo app wires the updater plugin here.
	CheckUpdates func()
}

// Mock is an in-memory Services implementation with data that exercises
// every state of the UI: a warning finding with an L1 command, a project
// config that is ignored, a conflict, an unlinked Agent, and one Agent that
// is not installed.
type Mock struct {
	mu sync.Mutex

	report Report
	cfg    Config
	path   string

	saves        int
	links        int
	unlinks      int
	replacements int
	reveals      int
	openDirs     int
	updates      int
	updateResult UpdateResult
	detectErr    error
	detectGate   <-chan struct{}
	migrated     []string
	migrateErr   error
	diffErr      error

	// now is the mock's clock.
	now func() time.Time
}

// NewMock returns the demo environment.
func NewMock() *Mock {
	m := &Mock{
		cfg:  DefaultConfig(),
		path: "~/.weeco/config.json",
		now:  time.Now,
	}
	m.report = mockReport()
	m.cfg = Config{Levels: map[string][]Candidate{
		"senior": {
			{Agent: "claude", Model: "claude-opus-4-5", Effort: "high"},
			{Agent: "codex", Model: "gpt-5.2", Effort: "high"},
		},
		"mid": {
			{Agent: "claude", Model: "claude-sonnet-4-5", Effort: "medium"},
		},
		"junior": {
			{Agent: "claude", Model: "claude-haiku-4-5", Effort: "low"},
			{Agent: "pi", Model: "", Effort: "low"},
		},
		"temp": {
			{Agent: "claude", Model: "", Effort: "low"},
		},
	}}
	m.updateResult = UpdateResult{Current: "1.0.0", Latest: "1.0.0", Configured: true}
	return m
}

// NewMockGood returns an environment with nothing to fix, for the
// overview's empty state.
func NewMockGood() *Mock {
	m := NewMock()
	m.mu.Lock()
	defer m.mu.Unlock()
	rep := m.report
	rep.GeneratedAt = m.now()
	rep.Herdr.SessionAvailable = true
	rep.Herdr.Findings = nil
	rep.Config.IgnoredProjectConfig = ""
	rep.Findings = nil
	for i := range rep.Agents {
		a := &rep.Agents[i]
		a.Installed = true
		a.Findings = nil
		a.HerdrIntegration = IntegrationStatus{State: "current", Version: rep.Herdr.Version, Path: "~/.herdr/integrations/" + a.ID}
		a.Skill = SkillStatus{
			Agent: a.ID, State: SkillLinked,
			Path:   SkillLinkPath(a.ID),
			Target: "~/.weeco/skills/weeco",
			Detail: "已链接到唯一技能源",
		}
	}
	rep.Skills = nil
	for _, a := range rep.Agents {
		rep.Skills = append(rep.Skills, a.Skill)
	}
	m.report = rep
	return m
}

// Services returns the bindings the UI uses.
func (m *Mock) Services() Services {
	return Services{Detector: m, Skills: skillBinding{m: m}, Config: m, Updater: m, Info: Info{
		Versions: Versions{App: "1.0.0", CLI: "0.12.2", Skills: "0.12.2"},
		Paths: Paths{
			CLIBinary: "~/.weeco/bin/weeco",
			SkillDir:  "~/.weeco/skills/weeco",
			ConfigDir: "~/.weeco",
		},
	}}
}

// Detect returns a copy of the mock report stamped with the current time.
func (m *Mock) Detect(ctx context.Context) (Report, error) {
	m.mu.Lock()
	gate, err := m.detectGate, m.detectErr
	m.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return Report{}, ctx.Err()
		}
	}
	if err != nil {
		return Report{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rep := m.report.Clone()
	rep.GeneratedAt = m.now()
	return rep, nil
}

// SetDetectError makes the next detections fail.
func (m *Mock) SetDetectError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.detectErr = err
}

// SetDetectGate makes detections wait for the channel to close, for a
// loading-state test. A nil gate waits for nothing.
func (m *Mock) SetDetectGate(gate <-chan struct{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.detectGate = gate
}

// skillBinding adapts the mock's skill operations to SkillManager, whose
// Detect takes an Agent while Detector's takes a context.
type skillBinding struct{ m *Mock }

func (s skillBinding) Detect(agent string) (SkillStatus, error) { return s.m.detectSkill(agent) }
func (s skillBinding) Link(agent string) (SkillStatus, error)   { return s.m.Link(agent) }
func (s skillBinding) Unlink(agent string) (SkillStatus, error) { return s.m.Unlink(agent) }
func (s skillBinding) ReplaceConflict(agent string) (SkillStatus, error) {
	return s.m.ReplaceConflict(agent)
}
func (s skillBinding) Reveal(agent string) error { return s.m.Reveal(agent) }
func (s skillBinding) Diff(agent string) (SkillDiff, error) {
	return s.m.Diff(agent)
}

// detectSkill returns the state of one Agent's skill link.
func (m *Mock) detectSkill(agent string) (SkillStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.agent(agent)
	if !ok {
		return SkillStatus{}, fmt.Errorf("unknown agent %q", agent)
	}
	return a.Skill, nil
}

// Link links the canonical skill source into the Agent's directory.
func (m *Mock) Link(agent string) (SkillStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !KnownAgent(agent) {
		return SkillStatus{}, fmt.Errorf("unknown agent %q", agent)
	}
	m.links++
	st := SkillStatus{
		Agent: agent, State: SkillLinked,
		Path:   SkillLinkPath(agent),
		Target: "~/.weeco/skills/weeco",
		Detail: "已链接到唯一技能源",
	}
	m.setSkill(agent, st)
	return st, nil
}

// Unlink removes a link this App owns, leaving real directories alone.
func (m *Mock) Unlink(agent string) (SkillStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.agent(agent); !ok {
		return SkillStatus{}, fmt.Errorf("unknown agent %q", agent)
	}
	m.unlinks++
	st := SkillStatus{Agent: agent, State: SkillUnlinked, Path: SkillLinkPath(agent), Detail: "未链接"}
	m.setSkill(agent, st)
	return st, nil
}

// ReplaceConflict backs up the existing path and links the canonical skill
// source in its place.
func (m *Mock) ReplaceConflict(agent string) (SkillStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.agent(agent); !ok {
		return SkillStatus{}, fmt.Errorf("unknown agent %q", agent)
	}
	m.replacements++
	backup := fmt.Sprintf("~/.weeco/backups/%s-%s", agent, "20261208-162233")
	st := SkillStatus{
		Agent: agent, State: SkillLinked,
		Path:    SkillLinkPath(agent),
		Target:  "~/.weeco/skills/weeco",
		Detail:  "原目录已备份并替换",
		Backups: []string{backup},
	}
	m.setSkill(agent, st)
	return st, nil
}

// Diff returns a demo comparison for the conflict dialog.
func (m *Mock) Diff(agent string) (SkillDiff, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.diffErr != nil {
		return SkillDiff{}, m.diffErr
	}
	a, ok := m.agent(agent)
	if !ok {
		return SkillDiff{}, fmt.Errorf("unknown agent %q", agent)
	}
	switch a.Skill.State {
	case SkillConflict:
		return SkillDiff{Entries: []SkillDiffEntry{
			{Name: "SKILL.md", State: DiffDifferent},
			{Name: "member-prompt.md", State: DiffSame},
			{Name: "custom-notes.md", State: DiffOnlyLocal},
		}}, nil
	case SkillCopy:
		return SkillDiff{Entries: []SkillDiffEntry{
			{Name: "SKILL.md", State: DiffSame},
			{Name: "member-prompt.md", State: DiffSame},
			{Name: "local-notes.md", State: DiffOnlyLocal},
		}}, nil
	}
	return SkillDiff{Entries: []SkillDiffEntry{
		{Name: "SKILL.md", State: DiffOnlySource},
		{Name: "member-prompt.md", State: DiffOnlySource},
	}}, nil
}

// SetDiffError makes Diff fail, for the dialog's error state.
func (m *Mock) SetDiffError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.diffErr = err
}

// Reveal records that the file manager would show the Agent's link path.
func (m *Mock) Reveal(agent string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.agent(agent); !ok {
		return fmt.Errorf("unknown agent %q", agent)
	}
	m.reveals++
	return nil
}

// Load returns the mock configuration.
func (m *Mock) Load() (Config, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Clone(), m.path, nil
}

// Save validates and stores a draft.
func (m *Mock) Save(c Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c = c.Normalize()
	if problems := Validate(c); len(problems) > 0 {
		return fmt.Errorf("%s", problems[0].Message)
	}
	m.cfg = c.Clone()
	m.saves++
	return nil
}

// Defaults returns the built-in configuration.
func (m *Mock) Defaults() Config { return DefaultConfig() }

// Validate checks a draft.
func (m *Mock) Validate(c Config) []Problem { return Validate(c) }

// MigrateProject records a migration request and succeeds unless
// SetMigrateError made it fail.
func (m *Mock) MigrateProject(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.migrateErr != nil {
		return m.migrateErr
	}
	m.migrated = append(m.migrated, path)
	return nil
}

// MigratedTo is the last migration path, or "".
func (m *Mock) MigratedTo() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.migrated) == 0 {
		return ""
	}
	return m.migrated[len(m.migrated)-1]
}

// SetMigrateError makes MigrateProject fail.
func (m *Mock) SetMigrateError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.migrateErr = err
}

// OpenConfigDir records that the config directory would open.
func (m *Mock) OpenConfigDir() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.openDirs++
	return nil
}

// Check answers a version check.
func (m *Mock) Check(ctx context.Context, current string) (UpdateResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.updates++
	res := m.updateResult
	if res.Current == "" {
		res.Current = current
	}
	return res, nil
}

// Saves counts successful saves.
func (m *Mock) Saves() int { m.mu.Lock(); defer m.mu.Unlock(); return m.saves }

// LinkCalls counts link operations.
func (m *Mock) LinkCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.links }

// UnlinkCalls counts unlink operations.
func (m *Mock) UnlinkCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.unlinks }

// ReplacementCalls counts conflict replacements.
func (m *Mock) ReplacementCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.replacements }

// RevealCalls counts reveals.
func (m *Mock) RevealCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.reveals }

// OpenDirCalls counts requests to open the config directory.
func (m *Mock) OpenDirCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.openDirs }

// UpdateCalls counts version checks.
func (m *Mock) UpdateCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.updates }

// SetAgentSkill changes one Agent's skill state, for tests that need copy or
// another state the demo environment does not show by default.
func (m *Mock) SetAgentSkill(agent string, state SkillState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	detail := ""
	switch state {
	case SkillCopy:
		detail = "真实目录副本，不是指向唯一技能源的链接"
	case SkillConflict:
		detail = "真实目录占据技能路径"
	case SkillForeign:
		detail = "链接指向其他来源"
	case SkillLinked:
		detail = "已链接到唯一技能源"
	case SkillUnlinked:
		detail = "未链接"
	}
	st := SkillStatus{
		Agent: agent, State: state,
		Path:   SkillLinkPath(agent),
		Target: "~/.weeco/skills/weeco",
		Detail: detail,
	}
	m.setSkill(agent, st)
}

// Config returns the stored configuration.
func (m *Mock) Config() Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Clone()
}

// SetUpdateAvailable makes the next check report an update.
func (m *Mock) SetUpdateAvailable(latest string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.updateResult = UpdateResult{Current: "1.0.0", Latest: latest, Available: true, Configured: true, Notes: "修复了检测报告里的路径显示。"}
}

// SetClock changes the mock's clock.
func (m *Mock) SetClock(now func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = now
}

func (m *Mock) agent(id string) (AgentReport, bool) {
	for _, a := range m.report.Agents {
		if a.ID == id {
			return a, true
		}
	}
	return AgentReport{}, false
}

func (m *Mock) setSkill(id string, st SkillStatus) {
	for i := range m.report.Agents {
		if m.report.Agents[i].ID != id {
			continue
		}
		m.report.Agents[i].Skill = st
		for j := range m.report.Skills {
			if m.report.Skills[j].Agent == id {
				m.report.Skills[j] = st
			}
		}
		if st.State.Applied() {
			// Linking clears the Agent's link findings.
			kept := m.report.Agents[i].Findings[:0]
			for _, f := range m.report.Agents[i].Findings {
				if f.ID != "skill-"+id {
					kept = append(kept, f)
				}
			}
			m.report.Agents[i].Findings = kept
		}
		return
	}
}

func linkPath(agent string) string { return SkillLinkPath(agent) }

func mockReport() Report {
	herdrVersion := "0.12.4"
	docs := "https://herdr.dev/tui/docs/install/"
	agents := []AgentReport{
		{
			ID: "claude", Name: "Claude", Installed: true,
			Version: "2.0.14", Binary: "~/.local/bin/claude", Login: "unknown",
			Supported:        true,
			HerdrIntegration: IntegrationStatus{State: "current", Version: herdrVersion, Path: "~/.herdr/integrations/claude"},
			Skill: SkillStatus{
				Agent: "claude", State: SkillLinked,
				Path: "~/.claude/skills/weeco", Target: "~/.weeco/skills/weeco",
				Detail: "已链接到唯一技能源",
			},
		},
		{
			ID: "codex", Name: "Codex", Installed: true,
			Version: "0.5.2", Binary: "~/.local/bin/codex", Login: "unknown",
			Supported:        true,
			HerdrIntegration: IntegrationStatus{State: "outdated", Version: "0.8.2", Path: "~/.herdr/integrations/codex"},
			Skill: SkillStatus{
				Agent: "codex", State: SkillConflict,
				Path:   "~/.codex/skills/weeco",
				Target: "/Users/zhangyw/dotfiles/weeco-skills",
				Detail: "已存在真实的 weeco 目录，不是指向唯一技能源的链接",
			},
			Findings: []Finding{
				{
					ID: "skill-codex", Title: "Codex 的技能链接冲突", Severity: SeverityWarning,
					Summary: "~/.codex/skills/weeco 是另一个来源的链接。",
					Detail:  "替换前会先备份原内容，随时可以恢复。",
				},
			},
		},
		{
			ID: "pi", Name: "Pi", Installed: true,
			Version: "0.3.9", Binary: "~/.local/bin/pi", Login: "unknown",
			Supported:        true,
			HerdrIntegration: IntegrationStatus{State: "not_installed", Version: "", Path: ""},
			Skill: SkillStatus{
				Agent: "pi", State: SkillUnlinked,
				Path: "~/.pi/agent/skills/weeco", Detail: "未链接",
			},
		},
		{
			ID: "omp", Name: "OMP", Installed: false,
			Version: "", Binary: "", Login: "unknown",
			Supported:        true,
			HerdrIntegration: IntegrationStatus{State: "not_installed"},
			Skill:            SkillStatus{Agent: "omp", State: SkillUnlinked, Path: "~/.agents/skills/weeco"},
		},
	}

	herdrFindings := []Finding{
		{
			ID: "herdr-integration-codex", Severity: SeverityWarning,
			Title:   "Codex 的 Herdr integration 需要更新",
			Summary: "已安装 0.8.2，Herdr 0.12.4 需要 0.9 或更高。",
			Detail:  "更新后需要重新启动 Codex 的会话，正在运行的团队不会自动恢复。",
			Evidence: []string{
				"herdr integration status → codex: 0.8.2 (outdated)",
				"herdr --version → 0.12.4",
			},
			Actions: []Action{
				{Kind: ActionCopy, Label: "复制命令", Value: "herdr integration install codex", Hint: "在终端运行，然后重新检测"},
				{Kind: ActionOpenURL, Label: "打开文档", Value: docs + "#agents"},
				{Kind: ActionRecheck, Label: "重新检测"},
			},
		},
		{
			ID: "config-project-ignored", Severity: SeverityWarning,
			Title:   "忽略了项目级配置",
			Summary: "发现项目中的 .weeco/config.json；v1 只读取全局配置。",
			Detail:  "项目配置不会合并。若其中的等级候选仍需要，请手动复制到全局配置。",
			Evidence: []string{
				"~/.weeco/config.json ← 全局配置（生效）",
				"./.weeco/config.json ← 已忽略",
			},
			Actions: []Action{
				{Kind: ActionNavigate, Label: "查看成员配置", Value: "members"},
				{Kind: ActionOpenURL, Label: "了解配置规则", Value: docs + "#config"},
			},
		},
		{
			ID: "herdr-session", Severity: SeverityInfo,
			Title:   "还没有激活的 Herdr 会话",
			Summary: "环境已就绪，但启动团队需要 Herdr 中的 Agent pane。",
			Detail:  "在 Herdr 中打开一个 Agent pane，然后调用 /weeco 开始协作。",
			Actions: []Action{
				{Kind: ActionOpenURL, Label: "打开文档", Value: docs},
				{Kind: ActionRecheck, Label: "重新检测"},
			},
		},
	}

	rep := Report{
		GeneratedAt: time.Now(),
		Herdr: HerdrReport{
			Installed: true, Binary: "~/.local/bin/herdr", Version: herdrVersion,
			Channel: "stable", ServerRunning: true, ServerVersion: herdrVersion,
			Compatible: true, Protocol: 3, Socket: "/tmp/herdr-zhangyw.sock",
			SessionAvailable: false,
			Integrations: map[string]IntegrationStatus{
				"claude": {State: "current", Version: herdrVersion, Path: "~/.herdr/integrations/claude"},
				"codex":  {State: "outdated", Version: "0.8.2", Path: "~/.herdr/integrations/codex"},
				"pi":     {State: "not_installed"},
				"omp":    {State: "not_installed"},
			},
			Findings: herdrFindings,
		},
		Agents: agents,
		Config: ConfigReport{
			Path:                 "~/.weeco/config.json",
			IgnoredProjectConfig: "./.weeco/config.json",
		},
		Versions: Versions{App: "1.0.0", CLI: "0.12.2", Skills: "0.12.2"},
		Skills: []SkillStatus{
			agents[0].Skill, agents[1].Skill, agents[2].Skill, agents[3].Skill,
		},
	}
	rep.Findings = append(rep.Findings, herdrFindings...)
	rep.Findings = append(rep.Findings, Finding{
		ID: "skills-unlinked", Severity: SeverityInfo,
		Title:   "Pi 与 OMP 还没有 weeco 技能链接",
		Summary: "在 Agent 集成页勾选应用即可建立链接。",
		Actions: []Action{
			{Kind: ActionNavigate, Label: "前往 Agent 集成", Value: "agents"},
		},
	})
	return rep
}
