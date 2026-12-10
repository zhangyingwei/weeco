package app

import (
	"context"
	"fmt"
	"strings"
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
}

// IntegrationManager installs one Agent's Herdr integration. The App's
// switch never removes an integration: turning off only removes the skill
// link.
type IntegrationManager interface {
	Install(ctx context.Context, agent string) error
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

// ModelCatalogService lists the models and reasoning levels each installed
// Agent CLI accepts.
type ModelCatalogService interface {
	Catalogs(ctx context.Context) (ModelCatalog, error)
}

// Services is everything the App binds to. Core and Install replace the mock
// implementations without changing the UI.
type Services struct {
	Detector     Detector
	Skills       SkillManager
	Integrations IntegrationManager
	Config       ConfigStore
	Models       ModelCatalogService
	Updater      Updater
	Info         Info
	// CheckUpdates, when set, opens the real updater's window instead of
	// the in-page check. The MyGo app wires the updater plugin here.
	CheckUpdates func()
	// RevealPath shows any local file or directory in the OS file manager
	// (Finder / Explorer / xdg-open).
	RevealPath func(path string) error
}

// Mock is an in-memory Services implementation with data that exercises
// every state of the UI: a warning finding with an L1 command, a conflict,
// an unlinked Agent, and one Agent that is not installed.
type Mock struct {
	mu sync.Mutex

	report Report
	cfg    Config
	path   string
	models ModelCatalog

	saves         int
	links         int
	unlinks       int
	replacements  int
	reveals       int
	revealedPaths []string
	updates       int
	// integrationInstalls counts the Agent switch's automatic Herdr
	// integration work.
	integrationInstalls int
	integrationErr      error
	integrationDelay    time.Duration
	updateResult        UpdateResult
	detectErr           error
	detectGate          <-chan struct{}
	diffErr             error
	modelErr            error

	// now is the mock's clock.
	now func() time.Time
}

// NewMock returns the demo environment.
func NewMock() *Mock {
	m := &Mock{
		cfg:    DefaultConfig(),
		path:   "~/.weeco/config.json",
		now:    time.Now,
		models: mockModelCatalog(),
	}
	m.report = mockReport()
	m.cfg = Config{
		Levels: map[string][]Candidate{
			"senior": {
				{Agent: "claude", Model: "opus", Effort: "high"},
				{Agent: "codex", Model: "gpt-6.2-astra", Effort: "high"},
			},
			"mid": {
				{Agent: "claude", Model: "sonnet", Effort: "medium"},
			},
			"junior": {
				{Agent: "claude", Model: "haiku", Effort: "low"},
				{Agent: "pi", Model: "gateway/deepseek/deepseek-flash", Effort: "low"},
			},
			"temp": {
				{Agent: "claude", Model: "", Effort: "low"},
			},
		},
		Artist: Candidate{Agent: "codex", Model: "", Effort: "none"},
	}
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
	return Services{Detector: m, Skills: skillBinding{m: m}, Integrations: m, Config: m, Models: m, Updater: m, RevealPath: m.RevealPath, Info: Info{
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

// SetAgentInstalled changes one Agent's Installed flag in the mock report,
// for tests that exercise availability-based choices.
func (m *Mock) SetAgentInstalled(id string, installed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.report.Agents {
		if m.report.Agents[i].ID == id {
			m.report.Agents[i].Installed = installed
			return
		}
	}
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

// Install marks the Agent's Herdr integration current, as
// `herdr integration install <agent>` would.
func (m *Mock) Install(ctx context.Context, agent string) error {
	m.mu.Lock()
	delay := m.integrationDelay
	m.mu.Unlock()
	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.integrationErr != nil {
		return m.integrationErr
	}
	if _, ok := m.agent(agent); !ok {
		return fmt.Errorf("unknown agent %q", agent)
	}
	m.integrationInstalls++
	m.setIntegration(agent, IntegrationStatus{
		State: "current", Version: m.report.Herdr.Version,
		Path: "~/.herdr/integrations/" + agent,
	})
	return nil
}

func (m *Mock) setIntegration(agent string, status IntegrationStatus) {
	for i := range m.report.Agents {
		if m.report.Agents[i].ID == agent {
			m.report.Agents[i].HerdrIntegration = status
		}
	}
	if m.report.Herdr.Integrations == nil {
		m.report.Herdr.Integrations = map[string]IntegrationStatus{}
	}
	m.report.Herdr.Integrations[agent] = status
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

// Catalogs returns the demo model catalog, or the error set for a test.
func (m *Mock) Catalogs(ctx context.Context) (ModelCatalog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.modelErr != nil {
		return ModelCatalog{}, m.modelErr
	}
	return m.models.Clone(), nil
}

// SetModelCatalog replaces the catalog the mock returns.
func (m *Mock) SetModelCatalog(catalog ModelCatalog) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.models = catalog.Clone()
}

// SetModelError makes catalog reads fail.
func (m *Mock) SetModelError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.modelErr = err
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

// IntegrationInstallCalls counts automatic integration installs.
func (m *Mock) IntegrationInstallCalls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.integrationInstalls
}

// SetIntegrationError makes the next install fail.
func (m *Mock) SetIntegrationError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.integrationErr = err
}

// SetIntegrationDelay makes the next install take d, so a test can see the
// switch's loading state.
func (m *Mock) SetIntegrationDelay(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.integrationDelay = d
}

// RevealCalls counts reveals.
func (m *Mock) RevealCalls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.reveals }

// RevealPath records that the file manager would reveal path.
func (m *Mock) RevealPath(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reveals++
	m.revealedPaths = append(m.revealedPaths, path)
	return nil
}

// RevealedPaths returns a copy of paths revealed through Services.RevealPath.
func (m *Mock) RevealedPaths() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.revealedPaths...)
}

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

// SetConfig replaces the stored configuration, for tests that start from a
// hand-edited file.
func (m *Mock) SetConfig(c Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg = c.Clone()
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
			// Linking clears the Agent's link findings, both on the Agent
			// report and in the report the overview reads.
			kept := m.report.Agents[i].Findings[:0]
			for _, f := range m.report.Agents[i].Findings {
				if !isSkillFinding(f.ID, id) {
					kept = append(kept, f)
				}
			}
			m.report.Agents[i].Findings = kept
			var top []Finding
			for _, f := range m.report.Findings {
				if !isSkillFinding(f.ID, id) {
					top = append(top, f)
				}
			}
			m.report.Findings = top
		}
		return
	}
}

func linkPath(agent string) string { return SkillLinkPath(agent) }

func isSkillFinding(id, agent string) bool {
	return strings.HasPrefix(id, "skill."+agent+".") || id == "skill-"+agent
}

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
				Target: "~/dotfiles/weeco-skills",
				Detail: "已存在真实的 weeco 目录，不是指向唯一技能源的链接",
			},
			Findings: []Finding{
				{
					ID: "skill.codex.conflict", Title: "Codex 的技能链接冲突", Severity: SeverityWarning,
					Summary: "~/.codex/skills/weeco 是另一个来源的链接。",
					Detail:  "替换前会先备份原内容，随时可以恢复。",
					Actions: []Action{
						{Kind: ActionNavigate, Label: "前往 Agent 集成", Value: "agents"},
						{Kind: ActionRecheck, Label: "重新检测"},
					},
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
			ID: "herdr.integration.codex", Severity: SeverityWarning,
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
			ID: "herdr.session.none", Severity: SeverityInfo,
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
			Compatible: true, Protocol: 3, Socket: "/tmp/herdr-example.sock",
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
			Path: "~/.weeco/config.json",
		},
		Versions: Versions{App: "1.0.0", CLI: "0.12.2", Skills: "0.12.2"},
		Skills: []SkillStatus{
			agents[0].Skill, agents[1].Skill, agents[2].Skill, agents[3].Skill,
		},
	}
	rep.Findings = append(rep.Findings, herdrFindings...)
	// Agent-local findings are also report findings, as the real detector
	// reports them; the overview reads the report-wide list.
	rep.Findings = append(rep.Findings, agents[1].Findings...)
	rep.Findings = append(rep.Findings, Finding{
		ID: "skill.pi.unlinked", Severity: SeverityInfo,
		Title:   "Pi 的技能链接尚未就绪",
		Summary: "尚未链接；在 Agent 集成页打开开关即可。",
		Actions: []Action{
			{Kind: ActionNavigate, Label: "前往 Agent 集成", Value: "agents"},
			{Kind: ActionRecheck, Label: "重新检测"},
		},
	})
	return rep
}
