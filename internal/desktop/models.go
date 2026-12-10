package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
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

// DetectModelCatalogs asks each installed Agent CLI for the models it accepts.
// Missing CLIs, timeouts and unparseable output are returned per Agent; the
// function itself does not fail, so one broken CLI does not hide the others.
func DetectModelCatalogs(ctx context.Context, opts ...Option) []AgentModelCatalog {
	o := resolveOptions(opts)
	out := make([]AgentModelCatalog, len(agentDefinitions))
	var wg sync.WaitGroup
	for i, def := range agentDefinitions {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = def.discover(ctx, o)
		}()
	}
	wg.Wait()
	return out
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
		if detail := failureDetail(res); detail != "" {
			return fmt.Errorf("herdr integration %s 失败（退出码 %d）：%s", action, res.ExitCode, detail)
		}
		return fmt.Errorf("herdr integration %s 失败（退出码 %d）", action, res.ExitCode)
	}
	return nil
}

// failureDetail is the one line a failed command offers as its reason: stderr
// first, stdout second, nothing when both are empty.
func failureDetail(res Result) string {
	if detail := firstOutputLine(res.Stderr); detail != "" {
		return detail
	}
	return firstOutputLine(res.Stdout)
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
		if detail := failureDetail(res); detail != "" {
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

// isEffortToken reports whether value names a reasoning level a CLI documents.
// "none" is accepted too: some CLIs accept it without listing it.
func isEffortToken(value string) bool {
	return value == "none" || slices.Contains(effortOrder, value)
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

// effortRank orders known levels by effortOrder; unknown values sort last.
func effortRank(value string) int {
	if i := slices.Index(effortOrder, value); i >= 0 {
		return i
	}
	return len(effortOrder)
}
