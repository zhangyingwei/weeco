package desktop

import (
	"context"
	"regexp"
	"runtime"
	"strings"
	"time"

	"weeco/internal/skills"
)

const agentProbeTimeout = 15 * time.Second

var agentVersionPattern = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?`)

// agentDefinition is the one list of Agents weeco knows: display metadata and
// the probe that reads the Agent's own model catalog.
type agentDefinition struct {
	ID       string
	Name     string
	discover func(context.Context, *Options) AgentModelCatalog
}

var agentDefinitions = []agentDefinition{
	{"claude", "Claude", discoverClaudeModels},
	{"codex", "Codex", discoverCodexModels},
	{"pi", "Pi", discoverPiModels},
	{"omp", "OMP", discoverOMPModels},
}

// DetectAgents probes Claude, Codex, Pi and OMP through the user's terminal
// environment: a login shell on Unix and the process PATH (without `where`)
// on Windows, so npm's POSIX shim is never chosen over its .cmd entry. Login
// state is reported as "unknown": none of these CLIs exposes a stable,
// documented login query.
func DetectAgents(ctx context.Context, opts ...Option) []AgentReport {
	return detectAgents(ctx, resolveOptions(opts), nil)
}

func detectAgents(ctx context.Context, o *Options, integrations map[string]IntegrationStatus) []AgentReport {
	reports := make([]AgentReport, 0, len(agentDefinitions))
	for _, def := range agentDefinitions {
		report := AgentReport{
			ID:        def.ID,
			Name:      def.Name,
			Login:     "unknown",
			Supported: true,
			HerdrIntegration: IntegrationStatus{
				State: "unknown",
			},
			Skill:    skills.Status{Agent: skills.AgentID(def.ID), State: skills.State("unknown")},
			Findings: []Finding{},
		}
		if status, ok := integrations[def.ID]; ok {
			report.HerdrIntegration = status
		}
		probeAgent(ctx, o, &report)
		reports = append(reports, report)
	}
	return reports
}

func probeAgent(ctx context.Context, o *Options, report *AgentReport) {
	path, version, err := runAgentProbe(ctx, o, report.ID)
	add := func(f Finding) { report.Findings = append(report.Findings, f) }
	if err != nil {
		add(Finding{
			ID:       "agent." + report.ID + ".unknown",
			Title:    "无法检测 " + report.Name,
			Severity: SeverityWarning,
			Summary:  "无法执行交互登录 shell 探测；是否安装未知。",
			Detail:   err.Error(),
			Evidence: []string{shellCandidateEvidence(o)},
			Actions:  []Action{recheckAction()},
		})
		return
	}
	if path == "" {
		if version.TimedOut {
			add(Finding{
				ID:       "agent." + report.ID + ".unknown",
				Title:    "检测 " + report.Name + " 超时",
				Severity: SeverityWarning,
				Summary:  "探测命令超时；是否安装未知。",
				Evidence: []string{evidence(probeDescription(report.ID), version.Stdout, version.Stderr)},
				Actions:  []Action{recheckAction()},
			})
			return
		}
		add(Finding{
			ID:       "agent." + report.ID + ".missing",
			Title:    "未安装 " + report.Name,
			Severity: SeverityInfo,
			Summary:  report.Name + " 不在交互登录 shell 的 PATH 中；该 Agent 不会出现在成员候选里。",
			Evidence: []string{evidence(probeDescription(report.ID), version.Stdout, version.Stderr)},
		})
		return
	}
	report.Installed = true
	report.Binary = path
	if version.TimedOut {
		add(Finding{
			ID:       "agent." + report.ID + ".version_unverified",
			Title:    "读取 " + report.Name + " 版本超时",
			Severity: SeverityWarning,
			Summary:  "可执行文件存在，但版本命令超时；兼容性未验证。",
			Evidence: []string{evidence("交互登录 shell: "+path+" --version", version.Stdout, version.Stderr)},
			Actions:  []Action{recheckAction()},
		})
		return
	}
	report.Version = agentVersionPattern.FindString(stripControlSequences(version.Stdout))
	if report.Version == "" {
		add(Finding{
			ID:       "agent." + report.ID + ".version_unverified",
			Title:    "无法读取 " + report.Name + " 版本",
			Severity: SeverityWarning,
			Summary:  "已找到可执行文件，但版本输出无法解析；兼容性未验证。",
			Evidence: []string{evidence("交互登录 shell: "+path+" --version", version.Stdout, version.Stderr)},
			Actions:  []Action{recheckAction()},
		})
	}
	if version.ExitCode != 0 {
		add(Finding{
			ID:       "agent." + report.ID + ".probe_failed",
			Title:    report.Name + " 版本命令失败",
			Severity: SeverityWarning,
			Summary:  "可执行文件存在，但它自己报告了失败；版本可能不可靠。",
			Evidence: []string{evidence("交互登录 shell: "+path+" --version", version.Stdout, version.Stderr)},
			Actions:  []Action{recheckAction()},
		})
	}
}

// runAgentProbe resolves the executable through an interactive login shell,
// then runs it by absolute path. That keeps shell rc output and aliases out of
// the version text and works when the GUI process PATH is incomplete.
func runAgentProbe(ctx context.Context, o *Options, bin string) (string, Result, error) {
	path, shell, resolution, err := resolveCommandPath(ctx, o, bin, agentProbeTimeout)
	if err != nil {
		return "", resolution, err
	}
	if path == "" {
		return "", resolution, nil
	}
	if runtime.GOOS == "windows" {
		name, args := windowsCommand(path, "--version")
		version, err := o.Runner.Run(ctx, name, args, agentProbeTimeout)
		return path, version, err
	}
	// Run the resolved binary inside the same interactive shell so node/nvm
	// shims get the shell PATH, not the GUI process PATH. The path is passed
	// as a positional argument to avoid quoting issues.
	version, err := o.Runner.Run(ctx, shell, []string{"-l", "-i", "-c", `exec "$1" --version`, "weeco-agent", path}, agentProbeTimeout)
	return path, version, err
}

func shellCandidateEvidence(o *Options) string {
	shells := o.shellCandidates()
	if len(shells) == 0 {
		return "交互登录 shell: (none)"
	}
	return "交互登录 shell: " + strings.Join(shells, ", ")
}

func probeDescription(bin string) string {
	return "交互登录 shell command -v " + bin
}

func looksLikePath(line string) bool {
	if line == "" {
		return false
	}
	if runtime.GOOS == "windows" {
		return (len(line) > 2 && line[1] == ':' && (line[2] == '\\' || line[2] == '/')) || strings.HasPrefix(line, `\\`)
	}
	return strings.HasPrefix(line, "/")
}
