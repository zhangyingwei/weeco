package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"weeco/internal/config"
	"weeco/internal/skills"
)

// Detect aggregates Herdr, Agent, skill and configuration state. Detection
// problems are findings, not errors: a broken probe must still produce a
// report the app can show.
func Detect(ctx context.Context, opts ...Option) (Report, error) {
	o := resolveOptions(opts)
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	report := Report{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   o.Now(),
		Versions:      Versions{Weeco: o.WeecoVersion, MinHerdr: MinHerdrVersion},
	}
	report.Herdr = DetectHerdr(ctx, opts...)
	configReport, configFindings := detectConfig(o)
	report.Config = configReport
	report.Findings = append(report.Findings, report.Herdr.Findings...)
	report.Findings = append(report.Findings, configFindings...)

	skillStatuses, skillFindings := detectSkills(o)
	report.Skills = NonNil(skillStatuses)
	report.Findings = append(report.Findings, skillFindings...)
	report.Agents = detectAgents(ctx, o, report.Herdr.Integrations)
	attachAgentSkills(report.Agents, skillStatuses)
	for _, agent := range report.Agents {
		report.Findings = append(report.Findings, agent.Findings...)
	}
	report.Findings = NonNil(report.Findings)
	report.Herdr.Findings = NonNil(report.Herdr.Findings)
	report.Skills = NonNil(report.Skills)
	return report, nil
}

// AgentReportSet is the agents-only view used by `weeco agents --json` and by
// the app's Agent integration page. It does not query Herdr, so integration
// state stays unknown; Herdr findings belong to Report.
type AgentReportSet struct {
	GeneratedAt time.Time
	Agents      []AgentReport
	Skills      []skills.Status
	Findings    []Finding
}

// DetectAgentSet probes Agents and skill links without touching Herdr.
func DetectAgentSet(ctx context.Context, opts ...Option) AgentReportSet {
	o := resolveOptions(opts)
	set := AgentReportSet{GeneratedAt: o.Now()}
	set.Agents = detectAgents(ctx, o, nil)
	statuses, findings := detectSkills(o)
	set.Skills = statuses
	set.Findings = findings
	attachAgentSkills(set.Agents, statuses)
	for _, agent := range set.Agents {
		set.Findings = append(set.Findings, agent.Findings...)
	}
	set.Findings = NonNil(set.Findings)
	set.Skills = NonNil(set.Skills)
	return set
}

func detectConfig(o *Options) (ConfigReport, []Finding) {
	globalPath := config.GlobalPath()
	if o.Home != "" {
		globalPath = filepath.Join(o.Home, ".weeco", "config.json")
	}
	cfg, err := config.LoadGlobalAt(globalPath)
	if err != nil {
		report := ConfigReport{
			Path:                 globalPath,
			Valid:                false,
			Error:                err.Error(),
			Sources:              []string{},
			IgnoredProjectConfig: []string{},
			Legacy:               []string{},
			Levels:               map[string][]config.Candidate{},
		}
		if _, statErr := os.Stat(globalPath); statErr == nil {
			report.Exists = true
		}
		return report, []Finding{{
			ID:       "config.invalid",
			Title:    "全局配置无法解析",
			Severity: SeverityBlocker,
			Summary:  "weeco start 会因此失败；修正 " + globalPath + " 后重新检测。",
			Detail:   err.Error(),
			Actions: []Action{
				copyAction("复制检查命令", "weeco config check", "查看具体错误"),
				recheckAction(),
			},
		}}
	}
	report := ConfigReportOf(cfg, globalPath)
	var findings []Finding
	if len(cfg.Legacy) > 0 {
		findings = append(findings, Finding{
			ID:       "config.legacy_fields",
			Title:    "全局配置包含旧字段",
			Severity: SeverityInfo,
			Summary:  "这些字段已不接线，weeco 会忽略它们。",
			Detail:   strings.Join(cfg.Legacy, ", "),
		})
	}
	return report, findings
}

func detectSkills(o *Options) ([]skills.Status, []Finding) {
	detect := skills.DetectAll
	if o.Skills != nil {
		detect = o.Skills
	}
	found, err := detect()
	if err != nil {
		return []skills.Status{}, []Finding{{
			ID:       "skills.detect_failed",
			Title:    "无法读取 weeco 技能链接状态",
			Severity: SeverityWarning,
			Summary:  "Agent 技能状态未知；这不代表链接正常。",
			Detail:   err.Error(),
			Actions:  []Action{recheckAction()},
		}}
	}
	var findings []Finding
	for _, skill := range found {
		if finding, ok := skillFinding(skill); ok {
			findings = append(findings, finding)
		}
	}
	return found, findings
}

func evidenceList(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func attachAgentSkills(agents []AgentReport, statuses []skills.Status) {
	byAgent := make(map[skills.AgentID]skills.Status, len(statuses))
	for _, status := range statuses {
		byAgent[status.Agent] = status
	}
	for i := range agents {
		if status, ok := byAgent[skills.AgentID(agents[i].ID)]; ok {
			agents[i].Skill = status
		}
	}
}

func skillFinding(skill skills.Status) (Finding, bool) {
	severity := SeverityInfo
	switch skill.State {
	case skills.StateBroken, skills.StateForeign, skills.StateConflict, skills.StateCopy, skills.StateSourceMissing, skills.StateSourceStale:
		severity = SeverityWarning
	case skills.StateUnlinked:
		severity = SeverityInfo
	default:
		return Finding{}, false
	}
	return Finding{
		ID:       "skill." + string(skill.Agent) + "." + string(skill.State),
		Title:    "weeco 技能未就绪：" + string(skill.Agent),
		Severity: severity,
		Summary:  skill.Detail,
		Evidence: evidenceList(skill.Path, skill.Target),
	}, true
}
