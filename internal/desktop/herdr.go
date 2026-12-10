package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const (
	herdrVersionTimeout     = 5 * time.Second
	herdrStatusTimeout      = 10 * time.Second
	herdrIntegrationTimeout = 10 * time.Second
	herdrSnapshotTimeout    = 10 * time.Second
)

// Integration states, as `herdr integration status` reports them and as
// IntegrationStatus.State carries them. The field stays a plain string so the
// JSON payload and its documented value set do not change.
const (
	stateCurrent      = "current"
	stateOutdated     = "outdated"
	stateNotInstalled = "not_installed"
	stateUnknown      = "unknown"
)

// DetectHerdr parses `herdr --version`, `herdr status --json`,
// `herdr integration status` and `herdr api snapshot`. A failed or unparsable
// probe becomes a warning or blocker finding; it is never rendered healthy.
func DetectHerdr(ctx context.Context, opts ...Option) HerdrReport {
	o := resolveOptions(opts)
	report := HerdrReport{Integrations: map[string]IntegrationStatus{}, Findings: []Finding{}}
	add := func(f Finding) { report.Findings = append(report.Findings, f) }

	binary, shellResult, shellErr, guiResult, guiErr := resolveHerdrBinary(ctx, o)
	if binary == "" {
		add(Finding{
			ID:       "herdr.not_installed",
			Title:    "未安装 Herdr",
			Severity: SeverityBlocker,
			Summary:  "weeco 通过 Herdr 运行真实成员的 pane；GUI PATH 与登录 shell 均未找到 herdr。",
			Detail:   "GUI PATH 与登录 shell 均未找到 herdr",
			Evidence: []string{herdrProbeEvidence(o, shellResult, shellErr, guiResult, guiErr)},
			Actions: []Action{
				copyAction("复制安装命令", herdrInstallCommand(), "在终端中运行"),
				openURLAction("打开安装文档", "https://herdr.dev/tui/docs/install/"),
				recheckAction(),
			},
		})
		return report
	}
	report.Installed = true
	if filepath.IsAbs(binary) {
		report.Binary = binary
	}
	var versionCmd Result
	if binary == "herdr" && guiErr == nil {
		// The GUI PATH lookup already ran `herdr --version`.
		versionCmd = guiResult
	} else {
		var err error
		versionCmd, err = o.Runner.Run(ctx, binary, []string{"--version"}, herdrVersionTimeout)
		if err != nil {
			versionCmd = Result{}
		}
	}
	if versionCmd.ExitCode != 0 || versionCmd.TimedOut {
		add(Finding{
			ID:       "herdr.version.unavailable",
			Title:    "无法读取 Herdr 版本",
			Severity: SeverityWarning,
			Summary:  "herdr --version 返回失败，版本与协议兼容性未验证。",
			Evidence: []string{evidence("herdr --version", versionCmd.Stdout, versionCmd.Stderr)},
			Actions:  []Action{recheckAction()},
		})
	} else {
		report.Version = parseVersionToken(versionCmd.Stdout)
	}

	status, statusErr := o.Runner.Run(ctx, binary, []string{"status", "--json"}, herdrStatusTimeout)
	if statusErr != nil || status.TimedOut {
		detail := probeFailureDetail("herdr status --json", status, statusErr)
		add(Finding{
			ID:       "herdr.status.unavailable",
			Title:    "无法读取 Herdr 状态",
			Severity: SeverityWarning,
			Summary:  "服务状态未知；这不代表服务正常。",
			Detail:   detail,
			Evidence: []string{evidence("herdr status --json", status.Stdout, status.Stderr)},
			Actions:  []Action{copyAction("复制启动命令", "herdr", "启动 Herdr TUI 会拉起服务"), recheckAction()},
		})
	} else if status.ExitCode != 0 {
		add(Finding{
			ID:       "herdr.status.unavailable",
			Title:    "无法读取 Herdr 状态",
			Severity: SeverityWarning,
			Summary:  "herdr status --json 返回失败，服务状态未知。",
			Evidence: []string{evidence("herdr status --json", status.Stdout, status.Stderr)},
			Actions:  []Action{copyAction("复制启动命令", "herdr", "启动 Herdr TUI 会拉起服务"), recheckAction()},
		})
	} else if parsed, err := parseHerdrStatus(status.Stdout); err != nil {
		add(Finding{
			ID:       "herdr.status.invalid",
			Title:    "Herdr 状态无法解析",
			Severity: SeverityWarning,
			Summary:  "herdr status --json 的字段与预期不符，服务状态按未知处理。",
			Detail:   err.Error(),
			Evidence: []string{evidence("herdr status --json", status.Stdout, status.Stderr)},
			Actions:  []Action{openURLAction("查看安装与排障文档", "https://herdr.dev/tui/docs/install/"), recheckAction()},
		})
	} else {
		applyHerdrStatus(&report, parsed)
		if !report.ServerRunning {
			add(Finding{
				ID:       "herdr.server.stopped",
				Title:    "Herdr 服务未运行",
				Severity: SeverityBlocker,
				Summary:  "启动团队需要 Herdr 服务提供 Agent pane。",
				Evidence: []string{fmt.Sprintf("server.status=%q running=false", parsed.Server.Status)},
				Actions: []Action{
					copyAction("复制启动命令", "herdr", "启动 Herdr TUI 会拉起服务"),
					recheckAction(),
				},
			})
		} else if !report.Compatible {
			add(Finding{
				ID:       "herdr.protocol.incompatible",
				Title:    "Herdr 协议不兼容",
				Severity: SeverityBlocker,
				Summary:  "客户端与运行中的服务协议不一致；先更新并重启 Herdr。",
				Evidence: []string{fmt.Sprintf("client.protocol=%d server.protocol=%d compatible=%v endpoint_compatible=%v",
					parsed.Client.Protocol, parsed.Server.Protocol, parsed.Server.Compatible, parsed.Server.EndpointCompatible)},
				Actions: []Action{
					copyAction("复制更新命令", "herdr update", "更新后重启 Herdr"),
					openURLAction("查看排障文档", "https://herdr.dev/tui/docs/install/"),
					recheckAction(),
				},
			})
		}
		if report.RestartNeeded || report.ServerBinaryStale {
			add(Finding{
				ID:       "herdr.restart_needed",
				Title:    "Herdr 需要更新或重启",
				Severity: SeverityWarning,
				Summary:  "服务端二进制与客户端不一致；重启前请先结束活跃会话，它们会断开。",
				Evidence: []string{fmt.Sprintf("restart_needed=%v server_binary_stale=%v", report.RestartNeeded, report.ServerBinaryStale)},
				Actions: []Action{
					copyAction("复制更新命令", "herdr update", "更新后重启 Herdr"),
					recheckAction(),
				},
			})
		}
	}

	if report.Version != "" {
		if less, known := versionLess(report.Version, MinHerdrVersion); known && less {
			add(Finding{
				ID:       "herdr.version.unsupported",
				Title:    "Herdr 版本过低",
				Severity: SeverityBlocker,
				Summary:  fmt.Sprintf("当前 %s，至少需要 %s。", report.Version, MinHerdrVersion),
				Actions: []Action{
					copyAction("复制更新命令", "herdr update", "更新后重启 Herdr"),
					openURLAction("查看安装文档", "https://herdr.dev/tui/docs/install/"),
					recheckAction(),
				},
			})
		} else if !known {
			add(Finding{
				ID:       "herdr.version.unverified",
				Title:    "Herdr 版本未验证",
				Severity: SeverityWarning,
				Summary:  fmt.Sprintf("无法比较版本 %q 与最低版本 %s。", report.Version, MinHerdrVersion),
				Actions:  []Action{recheckAction()},
			})
		}
	} else if report.Installed {
		add(Finding{
			ID:       "herdr.version.unverified",
			Title:    "Herdr 版本未知",
			Severity: SeverityWarning,
			Summary:  "已安装 Herdr，但无法解析版本；兼容性未验证。",
			Actions:  []Action{recheckAction()},
		})
	}

	detectIntegrations(ctx, o, binary, &report, add)
	detectSnapshot(ctx, o, binary, &report, add)
	return report
}

func applyHerdrStatus(report *HerdrReport, status *herdrStatusOutput) {
	if report.Binary == "" {
		report.Binary = status.Client.Binary
	}
	if report.Version == "" {
		report.Version = status.Client.Version
	}
	report.Channel = status.Client.Channel
	if status.Client.Protocol != 0 {
		report.Protocol = status.Client.Protocol
	}
	report.ServerRunning = status.Server.Running && status.Server.Status == "running"
	report.ServerVersion = status.Server.Version
	report.Socket = status.Server.Socket
	report.RestartNeeded = status.Server.RestartNeeded || status.Update.RestartNeeded
	report.ServerBinaryStale = status.Server.ServerBinaryStale || status.Update.ServerBinaryStale
	if report.ServerRunning {
		report.Compatible = status.Server.Compatible && status.Server.EndpointCompatible
	}
	if status.Server.Protocol != 0 {
		report.Protocol = status.Server.Protocol
	}
}

// probeFailureDetail explains why one Herdr probe produced no usable output.
func probeFailureDetail(command string, res Result, err error) string {
	if err != nil {
		return err.Error()
	}
	if res.TimedOut {
		return command + " 超时"
	}
	return command + " 执行失败"
}

func detectIntegrations(ctx context.Context, o *Options, binary string, report *HerdrReport, add func(Finding)) {
	res, err := o.Runner.Run(ctx, binary, []string{"integration", "status"}, herdrIntegrationTimeout)
	if err != nil || res.TimedOut || res.ExitCode != 0 {
		detail := probeFailureDetail("herdr integration status", res, err)
		add(Finding{
			ID:       "herdr.integration.unavailable",
			Title:    "无法读取 Herdr integration 状态",
			Severity: SeverityWarning,
			Summary:  "integration 状态未知；Agent 是否上报状态未验证。",
			Detail:   detail,
			Evidence: []string{evidence("herdr integration status", res.Stdout, res.Stderr)},
			Actions:  []Action{recheckAction()},
		})
		return
	}
	integrations, parseErr := ParseIntegrationStatus(res.Stdout)
	report.Integrations = integrations
	if parseErr != nil {
		add(Finding{
			ID:       "herdr.integration.unparsed",
			Title:    "Herdr integration 输出无法解析",
			Severity: SeverityWarning,
			Summary:  "输出格式与预期不符；integration 状态按未知处理。",
			Detail:   parseErr.Error(),
			Evidence: []string{evidence("herdr integration status", res.Stdout, res.Stderr)},
			Actions:  []Action{recheckAction()},
		})
	}
	for _, def := range agentDefinitions {
		id := def.ID
		status, ok := integrations[id]
		if !ok {
			continue
		}
		if status.State == stateOutdated || status.State == stateNotInstalled || status.State == stateUnknown {
			label := "未安装"
			switch status.State {
			case stateOutdated:
				label = "已过期"
			case stateUnknown:
				label = "状态未知"
			}
			add(Finding{
				ID:       "herdr.integration." + id,
				Title:    "Herdr integration " + label + "：" + id,
				Severity: SeverityWarning,
				Summary:  id + " 无法向 Herdr 上报 Agent 状态。",
				Evidence: []string{fmt.Sprintf("%s state=%s version=%s path=%s", id, status.State, status.Version, status.Path)},
				Actions: []Action{
					copyAction("复制安装命令", "herdr integration install "+id, "在终端中运行"),
					recheckAction(),
				},
			})
		}
	}
}

func detectSnapshot(ctx context.Context, o *Options, binary string, report *HerdrReport, add func(Finding)) {
	res, err := o.Runner.Run(ctx, binary, []string{"api", "snapshot"}, herdrSnapshotTimeout)
	if err != nil || res.TimedOut || res.ExitCode != 0 {
		detail := probeFailureDetail("herdr api snapshot", res, err)
		add(Finding{
			ID:       "herdr.snapshot.unavailable",
			Title:    "无法读取 Herdr 会话快照",
			Severity: SeverityWarning,
			Summary:  "是否有可用会话未知；这不代表有会话。",
			Detail:   detail,
			Evidence: []string{evidence("herdr api snapshot", res.Stdout, res.Stderr)},
			Actions:  []Action{recheckAction()},
		})
		return
	}
	count, err := CountSnapshotAgents(res.Stdout)
	if err != nil {
		add(Finding{
			ID:       "herdr.snapshot.invalid",
			Title:    "Herdr 会话快照无法解析",
			Severity: SeverityWarning,
			Summary:  "快照字段与预期不符；会话状态按未知处理。",
			Detail:   err.Error(),
			Evidence: []string{evidence("herdr api snapshot", res.Stdout, res.Stderr)},
			Actions:  []Action{recheckAction()},
		})
		return
	}
	report.SessionAvailable = count > 0
	if count == 0 {
		add(Finding{
			ID:       "herdr.session.none",
			Title:    "当前没有 Herdr 会话",
			Severity: SeverityInfo,
			Summary:  "配置可以直接使用；启动团队需要 Herdr 的 Agent pane。",
		})
	}
}

type herdrStatusOutput struct {
	Client struct {
		Version  string `json:"version"`
		Channel  string `json:"channel"`
		Protocol int    `json:"protocol"`
		Binary   string `json:"binary"`
	} `json:"client"`
	Server struct {
		Status             string `json:"status"`
		Running            bool   `json:"running"`
		Version            string `json:"version"`
		Protocol           int    `json:"protocol"`
		Compatible         bool   `json:"compatible"`
		EndpointCompatible bool   `json:"endpoint_compatible"`
		Socket             string `json:"socket"`
		RestartNeeded      bool   `json:"restart_needed"`
		ServerBinaryStale  bool   `json:"server_binary_stale"`
	} `json:"server"`
	Update struct {
		RestartNeeded     bool `json:"restart_needed"`
		ServerBinaryStale bool `json:"server_binary_stale"`
	} `json:"update"`
}

func parseHerdrStatus(output string) (*herdrStatusOutput, error) {
	var status herdrStatusOutput
	if err := json.Unmarshal([]byte(output), &status); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if status.Client.Version == "" && status.Server.Status == "" {
		return nil, fmt.Errorf("missing client.version and server.status")
	}
	return &status, nil
}

var integrationLinePattern = regexp.MustCompile(`^([^:]+):\s*(.*)$`)
var parenPattern = regexp.MustCompile(`\(([^)]*)\)`)

// ParseIntegrationStatus parses the text output of `herdr integration status`,
// for example:
//
//	claude: current (v10) (/Users/me/.claude/hooks/herdr-agent-state.sh)
//	copilot: not installed (/Users/me/.copilot/hooks/herdr-agent-state.sh)
//
// Unknown states are reported as "unknown" rather than guessed healthy.
func ParseIntegrationStatus(output string) (map[string]IntegrationStatus, error) {
	result := map[string]IntegrationStatus{}
	parsed := 0
	var bad []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		match := integrationLinePattern.FindStringSubmatch(line)
		if match == nil {
			bad = append(bad, line)
			continue
		}
		name := strings.TrimSpace(match[1])
		result[name] = parseIntegrationLine(match[2])
		parsed++
	}
	if parsed == 0 {
		return result, fmt.Errorf("no integration lines recognized")
	}
	if len(bad) > 0 {
		return result, fmt.Errorf("unrecognized %d line(s): %s", len(bad), strings.Join(bad, " | "))
	}
	return result, nil
}

func parseIntegrationLine(tail string) IntegrationStatus {
	status := IntegrationStatus{State: stateUnknown}
	stateText := tail
	var parens []string
	if i := strings.Index(tail, " ("); i >= 0 {
		stateText = tail[:i]
		for _, m := range parenPattern.FindAllStringSubmatch(tail[i:], -1) {
			parens = append(parens, m[1])
		}
	}
	switch strings.ToLower(strings.TrimSpace(stateText)) {
	case "current":
		status.State = stateCurrent
	case "outdated":
		status.State = stateOutdated
	case "not installed", "not-installed", "not_installed", "missing":
		status.State = stateNotInstalled
	}
	for _, value := range parens {
		value = strings.TrimSpace(value)
		if status.Version == "" && strings.HasPrefix(value, "v") && isDigits(value[1:]) {
			status.Version = value[1:]
			continue
		}
		if status.Path == "" && (strings.HasPrefix(value, "/") || strings.Contains(value, "\\")) {
			status.Path = value
		}
	}
	return status
}

// CountSnapshotAgents returns the number of Agent sessions in an
// `herdr api snapshot` payload. A malformed payload is an error, not zero.
func CountSnapshotAgents(output string) (int, error) {
	var payload struct {
		Result *struct {
			Snapshot *struct {
				Agents []json.RawMessage `json:"agents"`
			} `json:"snapshot"`
		} `json:"result"`
		Error any `json:"error"`
	}
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		return 0, fmt.Errorf("invalid JSON: %w", err)
	}
	if payload.Error != nil {
		return 0, fmt.Errorf("herdr returned an error: %v", payload.Error)
	}
	if payload.Result == nil || payload.Result.Snapshot == nil {
		return 0, fmt.Errorf("missing result.snapshot")
	}
	return len(payload.Result.Snapshot.Agents), nil
}

var versionPattern = regexp.MustCompile(`\d+(?:\.\d+){0,2}`)

// parseVersionToken returns the first version-like token in s.
func parseVersionToken(s string) string { return versionPattern.FindString(s) }

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func parseVersion3(s string) ([3]int, bool) {
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, part := range parts {
		n := 0
		if part == "" {
			return [3]int{}, false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return [3]int{}, false
			}
			n = n*10 + int(r-'0')
		}
		out[i] = n
	}
	return out, true
}

// versionLess compares dotted versions. The bool reports whether both parsed.
func versionLess(a, b string) (less bool, known bool) {
	av, aok := parseVersion3(a)
	bv, bok := parseVersion3(b)
	if !aok || !bok {
		return false, false
	}
	for i := range 3 {
		if av[i] != bv[i] {
			return av[i] < bv[i], true
		}
	}
	return false, true
}

// resolveHerdrBinary finds herdr through the interactive login shell first and
// only then through the GUI process PATH. Every later probe uses the resolved
// absolute path.
func resolveHerdrBinary(ctx context.Context, o *Options) (binary string, shellResult Result, shellErr error, guiResult Result, guiErr error) {
	path, _, res, err := resolveCommandPath(ctx, o, "herdr", herdrVersionTimeout)
	if path != "" {
		return path, res, nil, Result{}, nil
	}
	shellResult, shellErr = res, err
	guiResult, guiErr = o.Runner.Run(ctx, "herdr", []string{"--version"}, herdrVersionTimeout)
	if guiErr == nil {
		return "herdr", shellResult, shellErr, guiResult, nil
	}
	return "", shellResult, shellErr, guiResult, guiErr
}

func herdrProbeEvidence(o *Options, shellResult Result, shellErr error, guiResult Result, guiErr error) string {
	shells := o.shellCandidates()
	if len(shells) == 0 {
		shells = []string{"(none)"}
	}
	joined := strings.Join(shells, ", ")
	shellText := evidence("交互登录 shell ("+joined+") command -v herdr", shellResult.Stdout, shellResult.Stderr)
	if shellErr != nil {
		shellText = "交互登录 shell (" + joined + "): " + shellErr.Error()
	}
	guiText := "GUI PATH: command not found: herdr"
	if guiErr != nil {
		guiText = "GUI PATH: " + guiErr.Error()
	} else {
		guiText = evidence("GUI PATH herdr --version", guiResult.Stdout, guiResult.Stderr)
	}
	return shellText + "; " + guiText
}

// herdrInstallCommand is shown to copy; weeco never runs it.
func herdrInstallCommand() string {
	if runtime.GOOS == "windows" {
		return `powershell -ExecutionPolicy Bypass -c "irm https://herdr.dev/install.ps1 | iex"`
	}
	return "curl -fsSL https://herdr.dev/install.sh | sh"
}

func copyAction(label, value, hint string) Action {
	return Action{Kind: "copy", Label: label, Value: value, Hint: hint}
}

func openURLAction(label, url string) Action {
	return Action{Kind: "open_url", Label: label, Value: url}
}

func recheckAction() Action {
	return Action{Kind: "recheck", Label: "重新检测"}
}

// evidence compresses one command result for the report.
func evidence(command, stdout, stderr string) string {
	text := strings.TrimSpace(stdout)
	if text == "" {
		text = strings.TrimSpace(stderr)
	}
	if text == "" {
		return command + ": (no output)"
	}
	text = strings.Join(strings.Fields(stripControlSequences(text)), " ")
	return command + ": " + truncateRunes(text, 400)
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
