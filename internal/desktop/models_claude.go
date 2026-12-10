package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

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
	// One pass over the gateway: byBase serves the picker merge (first entry per
	// base id), gatewayOptions preserves the gateway's order and drops repeated
	// values, and option() runs once per entry.
	var gatewayOptions []ModelOption
	byBase := map[string]ModelOption{}
	seen := map[string]bool{}
	for _, model := range gateway {
		option := model.option()
		if _, exists := byBase[stripContextSuffix(option.Value)]; !exists {
			byBase[stripContextSuffix(option.Value)] = option
		}
		if seen[option.Value] {
			continue
		}
		seen[option.Value] = true
		gatewayOptions = append(gatewayOptions, option)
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
		}
		cat.Models = picker
		if gatewayErr != nil {
			cat.Warning = "Claude 设置里有模型列表，但读取思考强度失败：" + gatewayErr.Error()
		} else if missing > 0 {
			cat.Warning = fmt.Sprintf("%d 个模型的思考强度未在 %s 中找到", missing, gatewayEndpoint)
		}
	case len(gateway) > 0:
		cat.Source = gatewayEndpoint
		cat.Models = gatewayOptions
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
