package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// modelProbeTimeout bounds each Agent's model-list command. The commands read
// local catalogs; a slow one must not hold the members page for long.
const modelProbeTimeout = 20 * time.Second

var errModelCLINotFound = errors.New("model command not found")

// ModelOption is one model a CLI accepts. Efforts are the CLI's native
// reasoning levels for that model, in display order. EffortsKnown is false
// when the CLI lists the model but does not say which levels it supports.
type ModelOption struct {
	Value        string
	Label        string
	Efforts      []string
	EffortsKnown bool
}

// AgentModelCatalog is one Agent's models, as its own CLI lists them.
// DefaultModel and DefaultEfforts describe the model the CLI uses when no
// --model flag is passed, when the CLI's configuration makes that knowable.
// Error is set when the list could not be read; Warning when the list was read
// but some capability (usually per-model efforts) was not available. Neither
// is ever replaced by a built-in list.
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

var modelAgentDefinitions = []struct {
	ID  string
	Bin string
}{
	{"claude", "claude"},
	{"codex", "codex"},
	{"pi", "pi"},
	{"omp", "omp"},
}

// DetectModelCatalogs asks each installed Agent CLI for the models it accepts.
// Missing CLIs, timeouts and unparseable output are returned per Agent; the
// function itself does not fail, so one broken CLI does not hide the others.
func DetectModelCatalogs(ctx context.Context, opts ...Option) []AgentModelCatalog {
	o := resolveOptions(opts)
	out := make([]AgentModelCatalog, len(modelAgentDefinitions))
	var wg sync.WaitGroup
	for i, def := range modelAgentDefinitions {
		wg.Add(1)
		go func(i int, def struct {
			ID  string
			Bin string
		}) {
			defer wg.Done()
			out[i] = discoverAgentModels(ctx, o, def.ID, def.Bin)
		}(i, def)
	}
	wg.Wait()
	return out
}

func discoverAgentModels(ctx context.Context, o *Options, agent, bin string) AgentModelCatalog {
	switch agent {
	case "claude":
		return discoverClaudeModels(ctx, o)
	case "codex":
		return discoverCodexModels(ctx, o)
	case "pi":
		return discoverPiModels(ctx, o)
	case "omp":
		return discoverOMPModels(ctx, o)
	}
	return AgentModelCatalog{Agent: bin, Error: "未知 Agent " + agent}
}

// runModelCLI resolves bin through the user's interactive login shell, then
// runs it in the same shell so node version managers and other rc-file PATH
// additions still apply. Arguments are passed positionally, never spliced into
// the shell command.
func runModelCLI(ctx context.Context, o *Options, bin string, args []string) (Result, error) {
	return runCLI(ctx, o, bin, args, modelProbeTimeout)
}

func runCLI(ctx context.Context, o *Options, bin string, args []string, timeout time.Duration) (Result, error) {
	path, shell, _, err := resolveCommandPath(ctx, o, bin, timeout)
	if err != nil {
		return Result{}, err
	}
	if path == "" {
		return Result{ExitCode: 127}, errModelCLINotFound
	}
	if runtime.GOOS == "windows" {
		name, cmdArgs := windowsCommand(path, args...)
		res, err := o.Runner.Run(ctx, name, cmdArgs, timeout)
		res.Stdout = stripControlSequences(res.Stdout)
		res.Stderr = stripControlSequences(res.Stderr)
		return res, err
	}
	if shell == "" {
		if shells := o.shellCandidates(); len(shells) > 0 {
			shell = shells[0]
		}
	}
	if shell == "" {
		shell = "/bin/sh"
	}
	shellArgs := append([]string{
		"-l", "-i", "-c",
		`cmd="$1"; shift; exec "$cmd" "$@"`,
		"weeco-model", path,
	}, args...)
	res, err := o.Runner.Run(ctx, shell, shellArgs, timeout)
	// Interactive zsh with shell integration prepends OSC 1337 metadata to
	// stdout; JSON and tables must see the command's own bytes only.
	res.Stdout = stripControlSequences(res.Stdout)
	res.Stderr = stripControlSequences(res.Stderr)
	return res, err
}

// integrationCommandTimeout bounds one herdr integration install/uninstall.
// It is driven by the user's switch, not by the model probe.
const integrationCommandTimeout = 60 * time.Second

// RunHerdrIntegration installs or removes one Agent's Herdr integration
// through the same login shell the probes use. The action is one of
// "install" or "uninstall"; the Agent id is passed as an argument.
func RunHerdrIntegration(ctx context.Context, action, agent string, opts ...Option) error {
	if action != "install" && action != "uninstall" {
		return fmt.Errorf("未知 integration 操作 %q", action)
	}
	agent = strings.TrimSpace(agent)
	if agent == "" {
		return errors.New("缺少 Agent id")
	}
	o := resolveOptions(opts)
	res, err := runCLI(ctx, o, "herdr", []string{"integration", action, agent}, integrationCommandTimeout)
	if errors.Is(err, errModelCLINotFound) {
		return errors.New("未找到 herdr（交互登录 shell PATH）")
	}
	if err != nil {
		return fmt.Errorf("无法启动 herdr：%w", err)
	}
	if res.TimedOut {
		return fmt.Errorf("herdr integration %s 超时（%s）", action, integrationCommandTimeout)
	}
	if res.ExitCode != 0 {
		detail := firstOutputLine(res.Stderr)
		if detail == "" {
			detail = firstOutputLine(res.Stdout)
		}
		if detail != "" {
			return fmt.Errorf("herdr integration %s 失败（退出码 %d）：%s", action, res.ExitCode, detail)
		}
		return fmt.Errorf("herdr integration %s 失败（退出码 %d）", action, res.ExitCode)
	}
	return nil
}

func cliFailure(bin string, res Result, err error) string {
	if errors.Is(err, errModelCLINotFound) {
		return fmt.Sprintf("未找到 %s（交互登录 shell PATH）", bin)
	}
	if err != nil {
		return fmt.Sprintf("无法启动 %s：%v", bin, err)
	}
	if res.TimedOut {
		return fmt.Sprintf("%s 的模型命令超时（%s）", bin, modelProbeTimeout)
	}
	if res.ExitCode != 0 {
		detail := firstOutputLine(res.Stderr)
		if detail == "" {
			detail = firstOutputLine(res.Stdout)
		}
		if detail != "" {
			return fmt.Sprintf("%s 的模型命令失败（退出码 %d）：%s", bin, res.ExitCode, detail)
		}
		return fmt.Sprintf("%s 的模型命令失败（退出码 %d）", bin, res.ExitCode)
	}
	return ""
}

func firstOutputLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(stripControlSequences(line))
		if line == "" {
			continue
		}
		runes := []rune(line)
		if len(runes) > 160 {
			line = string(runes[:160]) + "…"
		}
		return line
	}
	return ""
}

// --- Claude --------------------------------------------------------------

// claudeSettings is the part of ~/.claude/settings.json the model picker
// reads: the gateway the CLI talks to, any model list the CLI's picker
// configuration provides, and the selected model.
type claudeSettings struct {
	Model       string `json:"model"`
	ModelPicker struct {
		Options []struct {
			Label       string `json:"label"`
			Model       string `json:"model"`
			Description string `json:"description"`
		} `json:"options"`
	} `json:"modelPicker"`
	Env map[string]string `json:"env"`
}

// claudeGatewayModel is one entry of the Anthropic-compatible /v1/models
// answer. A gateway may put a picker label and per-model reasoning levels
// here; when those extension fields are absent, the standard display_name
// and the model id are used instead.
type claudeGatewayModel struct {
	ID              string   `json:"id"`
	DisplayName     string   `json:"display_name"`
	GatewayLabel    string   `json:"magpie_label"`
	ContextWindow   int64    `json:"context_window"`
	ContextLength   int64    `json:"context_length"`
	Reasoning       bool     `json:"reasoning"`
	ReasoningLevels []string `json:"reasoning_levels"`
	Supported       []struct {
		Effort string `json:"effort"`
	} `json:"supported_reasoning_levels"`
}

func (m claudeGatewayModel) option() ModelOption {
	value := m.ID
	context := m.ContextWindow
	if context == 0 {
		context = m.ContextLength
	}
	if context >= 1_000_000 {
		value += "[1m]"
	}
	label := firstNonEmptyString(m.GatewayLabel, m.DisplayName, m.ID)
	var efforts []string
	known := false
	switch {
	case m.Supported != nil:
		known = true
		for _, level := range m.Supported {
			efforts = append(efforts, level.Effort)
		}
	case m.ReasoningLevels != nil:
		known = true
		efforts = append(efforts, m.ReasoningLevels...)
	case !m.Reasoning:
		known = true
	}
	return ModelOption{
		Value: value, Label: label,
		Efforts: normalizeModelEfforts(efforts), EffortsKnown: known,
	}
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// stripContextSuffix drops the [1m] selector suffix so a picker value can be
// matched to the gateway's plain model id.
func stripContextSuffix(value string) string {
	if strings.HasSuffix(strings.ToLower(value), "[1m]") {
		return value[:len(value)-4]
	}
	return value
}

func claudeConfigDir(home string) string {
	if dir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); dir != "" {
		return os.ExpandEnv(dir)
	}
	return filepath.Join(home, ".claude")
}

func loadClaudeSettings(home string) (claudeSettings, string, error) {
	path := filepath.Join(claudeConfigDir(home), "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return claudeSettings{}, path, err
	}
	var settings claudeSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return claudeSettings{}, path, fmt.Errorf("parse %s: %w", path, err)
	}
	return settings, path, nil
}

func claudeEnv(settings claudeSettings, key string) string {
	if value := strings.TrimSpace(settings.Env[key]); value != "" {
		return value
	}
	return strings.TrimSpace(os.Getenv(key))
}

// fetchClaudeGatewayModels asks the same local/Anthropic-compatible endpoint
// Claude Code uses for its model picker. It never logs or returns the token.
func fetchClaudeGatewayModels(ctx context.Context, settings claudeSettings) ([]claudeGatewayModel, string, error) {
	base := claudeEnv(settings, "ANTHROPIC_BASE_URL")
	if base == "" {
		return nil, "", errors.New("Claude 设置没有配置 ANTHROPIC_BASE_URL")
	}
	token := claudeEnv(settings, "ANTHROPIC_AUTH_TOKEN")
	apiKey := claudeEnv(settings, "ANTHROPIC_API_KEY")
	if token == "" && apiKey == "" {
		return nil, "", errors.New("Claude 设置没有配置 API 凭据")
	}
	endpoint := strings.TrimRight(base, "/")
	if !strings.HasSuffix(endpoint, "/v1") {
		endpoint += "/v1"
	}
	endpoint += "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, endpoint, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else {
		req.Header.Set("x-api-key", apiKey)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, endpoint, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, endpoint, err
	}
	if resp.StatusCode != http.StatusOK {
		detail := firstOutputLine(string(data))
		if detail == "" {
			detail = resp.Status
		}
		return nil, endpoint, fmt.Errorf("%s 返回 %s：%s", endpoint, resp.Status, detail)
	}
	var doc struct {
		Data []claudeGatewayModel `json:"data"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, endpoint, fmt.Errorf("解析 %s 失败：%w", endpoint, err)
	}
	if len(doc.Data) == 0 {
		return nil, endpoint, fmt.Errorf("%s 没有返回模型", endpoint)
	}
	return doc.Data, endpoint, nil
}

func discoverClaudeModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "claude"}
	settings, settingsPath, settingsErr := loadClaudeSettings(modelHome(o))
	var picker []ModelOption
	if settingsErr == nil {
		for _, option := range settings.ModelPicker.Options {
			value := strings.TrimSpace(option.Model)
			if value == "" {
				continue
			}
			label := strings.TrimSpace(option.Label)
			if label == "" {
				label = value
			}
			picker = append(picker, ModelOption{Value: value, Label: label})
		}
	}

	var gateway []claudeGatewayModel
	var gatewayEndpoint string
	var gatewayErr error
	if settingsErr == nil {
		gateway, gatewayEndpoint, gatewayErr = fetchClaudeGatewayModels(ctx, settings)
	} else {
		gatewayErr = fmt.Errorf("读取 %s 失败：%w", settingsPath, settingsErr)
	}
	byBase := map[string]ModelOption{}
	for _, model := range gateway {
		option := model.option()
		if _, exists := byBase[stripContextSuffix(option.Value)]; !exists {
			byBase[stripContextSuffix(option.Value)] = option
		}
	}

	switch {
	case len(picker) > 0:
		cat.Source = "Claude settings.json modelPicker"
		if len(gateway) > 0 {
			cat.Source += " + " + gatewayEndpoint
		}
		missing := 0
		for i := range picker {
			option, found := byBase[stripContextSuffix(picker[i].Value)]
			if !found {
				missing++
				continue
			}
			picker[i].Efforts = option.Efforts
			picker[i].EffortsKnown = option.EffortsKnown
			if picker[i].Label == "" {
				picker[i].Label = option.Label
			}
		}
		cat.Models = picker
		if gatewayErr != nil {
			cat.Warning = "Claude 设置里有模型列表，但读取思考强度失败：" + gatewayErr.Error()
		} else if missing > 0 {
			cat.Warning = fmt.Sprintf("%d 个模型的思考强度未在 %s 中找到", missing, gatewayEndpoint)
		}
	case len(gateway) > 0:
		cat.Source = gatewayEndpoint
		seen := map[string]bool{}
		for _, model := range gateway {
			option := model.option()
			if seen[option.Value] {
				continue
			}
			seen[option.Value] = true
			cat.Models = append(cat.Models, option)
		}
	default:
		// No picker and no gateway: a stock Claude Code still has its alias
		// list, but it is not the TUI's model list. Say so.
		cat.Source = `claude -p "/model"`
		res, err := runModelCLI(ctx, o, "claude", []string{"-p", "/model"})
		if failure := cliFailure("claude", res, err); failure != "" {
			cat.Error = failure
			return cat
		}
		models, ok := parseClaudeModels(res.Stdout + "\n" + res.Stderr)
		if !ok {
			cat.Error = "无法从 claude 的 /model 输出解析模型列表"
			return cat
		}
		help, helpErr := runModelCLI(ctx, o, "claude", []string{"--help"})
		if failure := cliFailure("claude", help, helpErr); failure != "" {
			cat.Warning = "未找到 Claude 模型列表设置，只显示 /model 别名；" + failure
		} else if efforts, ok := parseClaudeEfforts(help.Stdout); ok {
			for i := range models {
				models[i].Efforts = append([]string(nil), efforts...)
				models[i].EffortsKnown = true
			}
			cat.DefaultEfforts = append([]string(nil), efforts...)
			cat.DefaultEffortsKnown = true
			cat.Warning = "未找到 Claude 模型列表设置，只显示 /model 别名，可能与 TUI 模型选择器不同"
		} else {
			cat.Warning = "未找到 Claude 模型列表设置，只显示 /model 别名，可能与 TUI 模型选择器不同"
		}
		cat.Models = models
	}

	if len(cat.Models) == 0 {
		cat.Error = "没有读取到 Claude 可选择的模型"
		return cat
	}
	// The selected model the TUI shows as Default. Match through the [1m]
	// suffix so settings.model and the picker entry agree.
	if settings.Model != "" {
		setCatalogDefault(&cat, settings.Model)
	}
	return cat
}

// parseClaudeModels reads the aliases after "Available:" in
// `claude -p "/model"`. The CLI's "default" alias becomes the empty model,
// which weeco passes by omitting --model.
func parseClaudeModels(text string) ([]ModelOption, bool) {
	text = stripControlSequences(text)
	for _, line := range strings.Split(text, "\n") {
		i := strings.Index(line, "Available:")
		if i < 0 {
			continue
		}
		rest := line[i+len("Available:"):]
		if j := strings.Index(rest, ", or a full model ID"); j >= 0 {
			rest = rest[:j]
		}
		var out []ModelOption
		seen := map[string]bool{}
		defaultAlias := false
		for _, field := range strings.Split(rest, ",") {
			value := strings.Trim(strings.TrimSpace(field), "`'\".")
			if value == "" || strings.Contains(strings.ToLower(value), "full model id") {
				continue
			}
			if value == "default" {
				defaultAlias = true
				continue
			}
			if seen[value] {
				continue
			}
			seen[value] = true
			out = append(out, ModelOption{Value: value, Label: claudeAliasLabel(value)})
		}
		if len(out) == 0 && !defaultAlias {
			return nil, false
		}
		label := "默认"
		if !defaultAlias {
			label = "默认（不指定模型）"
		}
		return append([]ModelOption{{Value: "", Label: label}}, out...), true
	}
	return nil, false
}

func claudeAliasLabel(alias string) string {
	switch alias {
	case "best":
		return "Best · 自动选择"
	case "opusplan":
		return "Opus Plan · 自动选择"
	}
	if alias == "" {
		return alias
	}
	runes := []rune(alias)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}

func parseClaudeEfforts(help string) ([]string, bool) {
	help = stripControlSequences(help)
	i := strings.Index(help, "--effort")
	if i < 0 {
		return nil, false
	}
	rest := help[i:]
	open := strings.Index(rest, "(")
	if open < 0 {
		return nil, false
	}
	close := strings.Index(rest[open:], ")")
	if close < 0 {
		return nil, false
	}
	return normalizeModelEfforts(strings.Split(rest[open+1:open+close], ",")), true
}

// --- Codex ---------------------------------------------------------------

func discoverCodexModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "codex", Source: "codex debug models"}
	res, err := runModelCLI(ctx, o, "codex", []string{"debug", "models"})
	if failure := cliFailure("codex", res, err); failure != "" {
		cat.Error = failure
		return cat
	}
	var doc struct {
		Models []struct {
			Slug        string `json:"slug"`
			DisplayName string `json:"display_name"`
			Visibility  string `json:"visibility"`
			Supported   []struct {
				Effort string `json:"effort"`
			} `json:"supported_reasoning_levels"`
		} `json:"models"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		cat.Error = "无法解析 codex debug models 的 JSON：" + err.Error()
		return cat
	}
	seen := map[string]bool{}
	for _, model := range doc.Models {
		if model.Slug == "" || seen[model.Slug] {
			continue
		}
		if model.Visibility != "" && model.Visibility != "list" {
			continue
		}
		seen[model.Slug] = true
		var efforts []string
		known := model.Supported != nil
		for _, level := range model.Supported {
			efforts = append(efforts, level.Effort)
		}
		label := strings.TrimSpace(model.DisplayName)
		if label == "" {
			label = model.Slug
		}
		cat.Models = append(cat.Models, ModelOption{
			Value:        model.Slug,
			Label:        label,
			Efforts:      normalizeModelEfforts(efforts),
			EffortsKnown: known,
		})
	}
	if len(cat.Models) == 0 {
		cat.Error = "codex debug models 没有列出可选择的模型"
		return cat
	}
	if model := codexDefaultModel(modelHome(o)); model != "" {
		setCatalogDefault(&cat, model)
	}
	return cat
}

// --- Pi ------------------------------------------------------------------

type piModel struct {
	ID               string             `json:"id"`
	Name             string             `json:"name"`
	Reasoning        bool               `json:"reasoning"`
	ThinkingLevelMap map[string]*string `json:"thinkingLevelMap"`
}

type piModelDetail struct {
	Name         string
	Efforts      []string
	EffortsKnown bool
}

func discoverPiModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "pi", Source: "pi --offline --list-models"}
	res, err := runModelCLI(ctx, o, "pi", []string{"--offline", "--list-models"})
	if failure := cliFailure("pi", res, err); failure != "" {
		cat.Error = failure
		return cat
	}
	models, ok := parsePiModelTable(res.Stdout)
	if !ok {
		cat.Error = "无法从 pi --list-models 解析模型列表"
		return cat
	}
	details, warning := loadPiModelDetails(modelHome(o))
	cat.Warning = warning
	for i := range models {
		detail, found := details[models[i].Value]
		if !found {
			continue
		}
		if detail.Name != "" {
			models[i].Label = detail.Name + " · " + models[i].Provider()
		}
		models[i].Efforts = detail.Efforts
		models[i].EffortsKnown = detail.EffortsKnown
	}
	cat.Models = models
	if model := piDefaultModel(cat, modelHome(o)); model != "" {
		setCatalogDefault(&cat, model)
	}
	return cat
}

// Provider is the provider half of a Pi selector, for labels.
func (m ModelOption) Provider() string {
	if i := strings.Index(m.Value, "/"); i > 0 {
		return m.Value[:i]
	}
	return ""
}

func parsePiModelTable(out string) ([]ModelOption, bool) {
	var models []ModelOption
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "provider ") || strings.HasPrefix(line, "provider\t") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		provider, model := fields[0], fields[1]
		thinking := strings.ToLower(fields[4])
		value := provider + "/" + model
		if seen[value] {
			continue
		}
		seen[value] = true
		option := ModelOption{Value: value, Label: value}
		if thinking == "no" {
			option.EffortsKnown = true
		}
		models = append(models, option)
	}
	return models, len(models) > 0
}

// loadPiModelDetails merges Pi's configured models over its cached catalog.
// Pi's --list-models table only says whether a model thinks; the per-model
// levels live in these two files.
func loadPiModelDetails(home string) (map[string]piModelDetail, string) {
	details := map[string]piModelDetail{}
	if home == "" {
		return details, "无法确定用户目录；Pi 的思考强度未知"
	}
	dir := filepath.Join(home, ".pi", "agent")
	paths := []string{
		filepath.Join(dir, "models-store.json"),
		filepath.Join(dir, "models.json"),
	}
	var missing []string
	var parseErr string
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				missing = append(missing, path)
				continue
			}
			parseErr = "读取 " + path + " 失败：" + err.Error()
			continue
		}
		models, err := parsePiModelsJSON(data)
		if err != nil {
			parseErr = "解析 " + path + " 失败：" + err.Error()
			continue
		}
		for key, model := range models {
			detail := piModelDetail{
				Name:    strings.TrimSpace(model.Name),
				Efforts: piEfforts(model),
			}
			detail.EffortsKnown = !model.Reasoning || model.ThinkingLevelMap != nil
			details[key] = detail
		}
	}
	switch {
	case parseErr != "":
		return details, parseErr + "；思考强度可能不完整"
	case len(details) == 0 && len(missing) == len(paths):
		return details, "未找到 Pi 的模型配置（~/.pi/agent/models.json 与 models-store.json）；思考强度未知"
	}
	return details, ""
}

func parsePiModelsJSON(data []byte) (map[string]piModel, error) {
	var withProviders struct {
		Providers map[string]struct {
			Models []piModel `json:"models"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(data, &withProviders); err == nil && len(withProviders.Providers) > 0 {
		out := map[string]piModel{}
		for provider, entry := range withProviders.Providers {
			for _, model := range entry.Models {
				if model.ID != "" {
					out[provider+"/"+model.ID] = model
				}
			}
		}
		return out, nil
	}
	var store map[string]struct {
		Models []piModel `json:"models"`
	}
	if err := json.Unmarshal(data, &store); err == nil && len(store) > 0 {
		out := map[string]piModel{}
		for provider, entry := range store {
			for _, model := range entry.Models {
				if model.ID != "" {
					out[provider+"/"+model.ID] = model
				}
			}
		}
		return out, nil
	}
	return nil, errors.New("unrecognized model catalog shape")
}

func piEfforts(model piModel) []string {
	if !model.Reasoning {
		return nil
	}
	var efforts []string
	for level, mapped := range model.ThinkingLevelMap {
		if mapped == nil || strings.TrimSpace(*mapped) == "" {
			continue
		}
		efforts = append(efforts, level)
	}
	return normalizeModelEfforts(efforts)
}

func modelHome(o *Options) string {
	if o.Home != "" {
		return o.Home
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// --- OMP -----------------------------------------------------------------

func discoverOMPModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "omp", Source: "omp models --json"}
	res, err := runModelCLI(ctx, o, "omp", []string{"models", "--json"})
	if failure := cliFailure("omp", res, err); failure != "" {
		cat.Error = failure
		return cat
	}
	var doc struct {
		Models []struct {
			Provider  string   `json:"provider"`
			ID        string   `json:"id"`
			Selector  string   `json:"selector"`
			Name      string   `json:"name"`
			Kind      string   `json:"kind"`
			Reasoning bool     `json:"reasoning"`
			Thinking  []string `json:"thinking"`
		} `json:"models"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		cat.Error = "无法解析 omp models --json 的 JSON：" + err.Error()
		return cat
	}
	seen := map[string]bool{}
	for _, model := range doc.Models {
		if model.Kind != "" && model.Kind != "chat" {
			continue
		}
		value := strings.TrimSpace(model.Selector)
		if value == "" && model.Provider != "" && model.ID != "" {
			value = model.Provider + "/" + model.ID
		}
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		known := !model.Reasoning || model.Thinking != nil
		label := strings.TrimSpace(model.Name)
		if label == "" {
			label = value
		}
		cat.Models = append(cat.Models, ModelOption{
			Value:        value,
			Label:        label,
			Efforts:      normalizeModelEfforts(model.Thinking),
			EffortsKnown: known,
		})
	}
	if len(cat.Models) == 0 {
		cat.Error = "omp models --json 没有列出可选择的模型"
		return cat
	}
	if model := ompDefaultModel(modelHome(o)); model != "" {
		setCatalogDefault(&cat, model)
	}
	return cat
}

// --- shared --------------------------------------------------------------

func setCatalogDefault(cat *AgentModelCatalog, value string) {
	base := stripContextSuffix(value)
	for _, model := range cat.Models {
		if model.Value != value && stripContextSuffix(model.Value) != base {
			continue
		}
		cat.DefaultModel = model.Value
		cat.DefaultEfforts = append([]string(nil), model.Efforts...)
		cat.DefaultEffortsKnown = model.EffortsKnown
		return
	}
}

// codexDefaultModel reads the top-level `model = "..."` from Codex's config.
// Profiles and later tables can override it, but the base model is what an
// invocation without -m uses.
func codexDefaultModel(home string) string {
	if home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".codex", "config.toml"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			break
		}
		if !strings.HasPrefix(line, "model") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != "model" {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `"'`)
	}
	return ""
}

// piDefaultModel reads Pi's settings defaultModel/defaultProvider and turns it
// into the provider/model selector its --list-models table uses.
func piDefaultModel(cat AgentModelCatalog, home string) string {
	if home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".pi", "agent", "settings.json"))
	if err != nil {
		return ""
	}
	var settings struct {
		DefaultModel    string `json:"defaultModel"`
		DefaultProvider string `json:"defaultProvider"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return ""
	}
	model := strings.TrimSpace(settings.DefaultModel)
	if model == "" {
		return ""
	}
	candidates := []string{model}
	if provider := strings.TrimSpace(settings.DefaultProvider); provider != "" {
		candidates = append([]string{provider + "/" + model}, candidates...)
	}
	for _, candidate := range candidates {
		for _, option := range cat.Models {
			if option.Value == candidate {
				return candidate
			}
		}
	}
	// Some Pi versions store the full provider/id selector in defaultModel.
	for _, option := range cat.Models {
		if strings.HasSuffix(option.Value, "/"+model) {
			return option.Value
		}
	}
	return ""
}

// ompDefaultModel reads modelRoles.default from OMP's config. A role may carry
// an inline thinking level (`provider/model:high`); the model is what precedes
// it.
func ompDefaultModel(home string) string {
	if home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".omp", "agent", "config.yml"))
	if err != nil {
		return ""
	}
	inRoles := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if !indented {
			inRoles = trimmed == "modelRoles:"
			continue
		}
		if !inRoles {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok || strings.TrimSpace(key) != "default" {
			continue
		}
		model := strings.Trim(strings.TrimSpace(value), `"'`)
		if i := strings.LastIndex(model, ":"); i > 0 && isEffortToken(model[i+1:]) {
			model = model[:i]
		}
		return model
	}
	return ""
}

func isEffortToken(value string) bool {
	for _, known := range effortOrder {
		if value == known {
			return true
		}
	}
	return value == "none" || value == "off"
}

var effortOrder = []string{"off", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "auto"}

func normalizeModelEfforts(values []string) []string {
	seen := map[string]bool{"none": true, "": true}
	var out []string
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := effortRank(out[i]), effortRank(out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

func effortRank(value string) int {
	for i, known := range effortOrder {
		if value == known {
			return i
		}
	}
	return len(effortOrder)
}
