package desktop

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// modelRunner answers the login-shell path lookup and the four model
// commands from fixtures, without touching the machine's CLIs.
type modelRunner struct {
	mu       sync.Mutex
	missing  string
	claude   string
	claudeHu string
	codex    string
	pi       string
	omp      string
}

func (r *modelRunner) Run(ctx context.Context, name string, args []string, timeout time.Duration) (Result, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "command -v ") {
		bin := strings.TrimSpace(joined[strings.LastIndex(joined, "command -v ")+len("command -v "):])
		if bin == r.missing {
			return Result{ExitCode: 1}, nil
		}
		return Result{Stdout: "/fake/" + bin + "\n"}, nil
	}
	if strings.Contains(joined, "weeco-model") {
		if strings.Contains(joined, "weeco-model /fake/claude -p /model") {
			return Result{Stdout: r.claude}, nil
		}
		if strings.Contains(joined, "weeco-model /fake/claude --help") {
			return Result{Stdout: r.claudeHu}, nil
		}
		if strings.Contains(joined, "weeco-model /fake/codex debug models") {
			return Result{Stdout: r.codex}, nil
		}
		if strings.Contains(joined, "weeco-model /fake/pi --offline --list-models") {
			return Result{Stdout: r.pi}, nil
		}
		if strings.Contains(joined, "weeco-model /fake/omp models --json") {
			return Result{Stdout: r.omp}, nil
		}
	}
	return Result{}, nil
}

func TestDetectModelCatalogsReadsEachCLI(t *testing.T) {
	home := t.TempDir()
	for _, dir := range []string{
		filepath.Join(home, ".pi", "agent"),
		filepath.Join(home, ".codex"),
		filepath.Join(home, ".omp", "agent"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	piConfig := `{"providers":{"magpie":{"models":[
		{"id":"deepseek/deepseek-flash","name":"DeepSeek Flash","reasoning":true,
		 "thinkingLevelMap":{"off":"none","low":"low","medium":null,"high":"high","max":"max"}}
	]}}}`
	if err := os.WriteFile(filepath.Join(home, ".pi", "agent", "models.json"), []byte(piConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".pi", "agent", "settings.json"),
		[]byte(`{"defaultModel":"deepseek/deepseek-flash","defaultProvider":"magpie"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".codex", "config.toml"),
		[]byte("model = \"gpt-6.2-astra\"\nmodel_reasoning_effort = \"high\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".omp", "agent", "config.yml"),
		[]byte("modelRoles:\n  default: magpie/deepseek/deepseek-flash:high\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := &modelRunner{
		claude: "Current model: x\nUsage: /model <name>. Available: sonnet, opus, haiku, fable, best, sonnet[1m], opus[1m], fable[1m], opusplan, default, or a full model ID.\n",
		claudeHu: `Options:
  --effort <level>                      Effort level for the current session
                                        (low, medium, high, xhigh, max)
`,
		codex: `{"models":[
			{"slug":"gpt-6.2-astra","display_name":"GPT-6.2-Astra","visibility":"list",
			 "supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"}]},
			{"slug":"secret","display_name":"Secret","visibility":"hide",
			 "supported_reasoning_levels":[{"effort":"low"}]}
		]}`,
		pi: `provider   model                               context  max-out  thinking  images
magpie     deepseek/deepseek-flash             1M       128K     yes       yes
anthropic  claude-sonnet-4-5                   200K     64K      yes       yes
`,
		omp: `{"models":[
			{"provider":"magpie","id":"deepseek/deepseek-flash","selector":"magpie/deepseek/deepseek-flash",
			 "name":"DeepSeek Flash","kind":"chat","reasoning":true,"thinking":["low","high","max"]},
			{"provider":"zcode","id":"GLM-5-Turbo","selector":"zcode/GLM-5-Turbo",
			 "name":"GLM Turbo","kind":"chat","reasoning":true,"thinking":["high"]}
		]}`,
	}
	catalogs := DetectModelCatalogs(context.Background(), WithRunner(runner), WithHome(home))
	byAgent := map[string]AgentModelCatalog{}
	for _, cat := range catalogs {
		byAgent[cat.Agent] = cat
	}

	claude := byAgent["claude"]
	if claude.Error != "" || len(claude.Models) != 10 {
		t.Fatalf("claude catalog = %+v", claude)
	}
	if claude.Models[0].Value != "" || claude.Models[0].Label != "默认" {
		t.Errorf("claude default = %+v", claude.Models[0])
	}
	if got := claude.Models[1]; got.Value != "sonnet" || !got.EffortsKnown || len(got.Efforts) != 5 {
		t.Errorf("claude sonnet = %+v", got)
	}
	if !claude.DefaultEffortsKnown || len(claude.DefaultEfforts) != 5 {
		t.Errorf("claude default efforts = %+v known=%v", claude.DefaultEfforts, claude.DefaultEffortsKnown)
	}

	codex := byAgent["codex"]
	if codex.Error != "" || len(codex.Models) != 1 || codex.Models[0].Value != "gpt-6.2-astra" {
		t.Fatalf("codex catalog = %+v", codex)
	}
	if got := codex.Models[0]; !got.EffortsKnown || strings.Join(got.Efforts, ",") != "low,medium,high" {
		t.Errorf("codex efforts = %+v", got)
	}
	if codex.DefaultModel != "gpt-6.2-astra" || !codex.DefaultEffortsKnown ||
		strings.Join(codex.DefaultEfforts, ",") != "low,medium,high" {
		t.Errorf("codex default = %+v", codex)
	}

	pi := byAgent["pi"]
	if pi.Error != "" || len(pi.Models) != 2 {
		t.Fatalf("pi catalog = %+v", pi)
	}
	if got := pi.Models[0]; got.Value != "magpie/deepseek/deepseek-flash" || got.Label != "DeepSeek Flash · magpie" {
		t.Errorf("pi model = %+v", got)
	}
	if got := pi.Models[0]; !got.EffortsKnown || strings.Join(got.Efforts, ",") != "off,low,high,max" {
		t.Errorf("pi efforts = %+v", got)
	}
	if pi.DefaultModel != "magpie/deepseek/deepseek-flash" || !pi.DefaultEffortsKnown ||
		strings.Join(pi.DefaultEfforts, ",") != "off,low,high,max" {
		t.Errorf("pi default = %+v", pi)
	}

	omp := byAgent["omp"]
	if omp.Error != "" || len(omp.Models) != 2 || omp.Models[0].Value != "magpie/deepseek/deepseek-flash" {
		t.Fatalf("omp catalog = %+v", omp)
	}
	if got := omp.Models[0]; strings.Join(got.Efforts, ",") != "low,high,max" {
		t.Errorf("omp efforts = %+v", got)
	}
	if omp.DefaultModel != "magpie/deepseek/deepseek-flash" || !omp.DefaultEffortsKnown ||
		strings.Join(omp.DefaultEfforts, ",") != "low,high,max" {
		t.Errorf("omp default = %+v", omp)
	}
}

func TestClaudeModelsUseModelPickerAndGateway(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q, want /v1/models", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer magpie" {
			t.Errorf("authorization = %q", got)
		}
		fmt.Fprint(w, `{"data":[
			{"id":"group/smart-split","magpie_label":"难题给强模型，简单的给便宜模型 · routing group",
			 "context_window":1000000,"reasoning":true,"reasoning_levels":["none","low","high","max"]},
			{"id":"minimax-cn/MiniMax-M3.1-Flash","magpie_label":"MiniMax-M3.1-Flash · MiniMax (China)",
			 "context_window":1000000,"reasoning":true,
			 "supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]}
		]}`)
	}))
	defer gateway.Close()
	settings := fmt.Sprintf(`{
		"model":"group/smart-split[1m]",
		"env":{"ANTHROPIC_BASE_URL":%q,"ANTHROPIC_AUTH_TOKEN":"magpie"},
		"modelPicker":{"options":[
			{"label":"难题给强模型，简单的给便宜模型 · routing group","model":"group/smart-split[1m]","description":"via magpie"},
			{"label":"MiniMax-M3.1-Flash · MiniMax (China)","model":"minimax-cn/MiniMax-M3.1-Flash[1m]","description":"via magpie"}
		]}
	}`, gateway.URL)
	if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}

	catalogs := DetectModelCatalogs(context.Background(), WithRunner(&modelRunner{}), WithHome(home))
	var claude AgentModelCatalog
	for _, cat := range catalogs {
		if cat.Agent == "claude" {
			claude = cat
		}
	}
	if claude.Error != "" || claude.Warning != "" {
		t.Fatalf("claude catalog error=%q warning=%q", claude.Error, claude.Warning)
	}
	if len(claude.Models) != 2 {
		t.Fatalf("models = %+v", claude.Models)
	}
	if got := claude.Models[0]; got.Value != "group/smart-split[1m]" ||
		got.Label != "难题给强模型，简单的给便宜模型 · routing group" ||
		!got.EffortsKnown || strings.Join(got.Efforts, ",") != "low,high,max" {
		t.Errorf("first model = %+v", got)
	}
	if got := claude.Models[1]; got.Value != "minimax-cn/MiniMax-M3.1-Flash[1m]" ||
		strings.Join(got.Efforts, ",") != "low,medium,high,xhigh,max" {
		t.Errorf("second model = %+v", got)
	}
	if claude.DefaultModel != "group/smart-split[1m]" || !claude.DefaultEffortsKnown ||
		strings.Join(claude.DefaultEfforts, ",") != "low,high,max" {
		t.Errorf("default = %+v", claude)
	}
	if !strings.Contains(claude.Source, "modelPicker") || !strings.Contains(claude.Source, "/v1/models") {
		t.Errorf("source = %q", claude.Source)
	}
}

func TestClaudeModelsFallBackToGatewayWithoutPicker(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[
			{"id":"auto/gpt-6-luna","magpie_label":"GPT-6 Luna · routing group",
			 "context_window":272000,"reasoning":true,"supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}]},
			{"id":"deepseek/deepseek-flash","display_name":"DeepSeek-V4.1-Flash · DeepSeek",
			 "context_window":1000000,"reasoning":true,"reasoning_levels":["none","low","high","max"]}
		]}`)
	}))
	defer gateway.Close()
	settings := fmt.Sprintf(`{
		"model":"deepseek/deepseek-flash[1m]",
		"env":{"ANTHROPIC_BASE_URL":%q,"ANTHROPIC_AUTH_TOKEN":"magpie"}
	}`, gateway.URL)
	if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}

	catalogs := DetectModelCatalogs(context.Background(), WithRunner(&modelRunner{}), WithHome(home))
	var claude AgentModelCatalog
	for _, cat := range catalogs {
		if cat.Agent == "claude" {
			claude = cat
		}
	}
	if claude.Error != "" || len(claude.Models) != 2 {
		t.Fatalf("claude catalog = %+v", claude)
	}
	if got := claude.Models[0]; got.Value != "auto/gpt-6-luna" ||
		strings.Join(got.Efforts, ",") != "low,high" {
		t.Errorf("first model = %+v", got)
	}
	if got := claude.Models[1]; got.Value != "deepseek/deepseek-flash[1m]" ||
		got.Label != "DeepSeek-V4.1-Flash · DeepSeek" {
		t.Errorf("second model = %+v", got)
	}
	if claude.DefaultModel != "deepseek/deepseek-flash[1m]" ||
		strings.Join(claude.DefaultEfforts, ",") != "low,high,max" {
		t.Errorf("default = %+v", claude)
	}
}

func TestDetectModelCatalogsReportsMissingAndBrokenCLIs(t *testing.T) {
	runner := &modelRunner{
		missing:  "omp",
		claude:   "Usage: /model <name>. Available: sonnet, or a full model ID.\n",
		claudeHu: `--effort <level> (low, medium)`,
		codex:    "not json",
		pi:       "provider model context max-out thinking images\n",
	}
	catalogs := DetectModelCatalogs(context.Background(), WithRunner(runner), WithHome(t.TempDir()))
	byAgent := map[string]AgentModelCatalog{}
	for _, cat := range catalogs {
		byAgent[cat.Agent] = cat
	}
	if got := byAgent["omp"]; got.Error == "" || !strings.Contains(got.Error, "未找到") {
		t.Errorf("missing omp error = %q", got.Error)
	}
	if got := byAgent["codex"]; got.Error == "" {
		t.Errorf("broken codex did not report an error")
	}
	if got := byAgent["pi"]; got.Error == "" {
		t.Errorf("empty pi table did not report an error")
	}
	if got := byAgent["claude"]; got.Error != "" || len(got.Models) != 2 {
		t.Errorf("claude catalog = %+v", got)
	}
}

type integrationRunner struct {
	missing bool
	exit    int
	stderr  string
	calls   []string
}

func (r *integrationRunner) Run(ctx context.Context, name string, args []string, timeout time.Duration) (Result, error) {
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "command -v herdr") {
		if r.missing {
			return Result{ExitCode: 1}, nil
		}
		return Result{Stdout: "/fake/herdr\n"}, nil
	}
	if strings.Contains(joined, "weeco-model /fake/herdr") {
		r.calls = append(r.calls, joined)
		return Result{ExitCode: r.exit, Stderr: r.stderr}, nil
	}
	return Result{}, nil
}

func TestRunHerdrIntegrationUsesTheLoginShellCommand(t *testing.T) {
	runner := &integrationRunner{}
	if err := RunHerdrIntegration(context.Background(), "install", "codex", WithRunner(runner)); err != nil {
		t.Fatalf("install: %v", err)
	}
	if len(runner.calls) != 1 || !strings.Contains(runner.calls[0], "/fake/herdr integration install codex") {
		t.Fatalf("calls = %q", runner.calls)
	}
	if err := RunHerdrIntegration(context.Background(), "uninstall", "pi", WithRunner(runner)); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if len(runner.calls) != 2 || !strings.Contains(runner.calls[1], "/fake/herdr integration uninstall pi") {
		t.Fatalf("calls = %q", runner.calls)
	}
}

func TestRunHerdrIntegrationReportsFailures(t *testing.T) {
	broken := &integrationRunner{exit: 2, stderr: "target not supported\n"}
	err := RunHerdrIntegration(context.Background(), "install", "codex", WithRunner(broken))
	if err == nil || !strings.Contains(err.Error(), "target not supported") {
		t.Fatalf("exit error = %v", err)
	}
	missing := &integrationRunner{missing: true}
	if err := RunHerdrIntegration(context.Background(), "install", "codex", WithRunner(missing)); err == nil ||
		!strings.Contains(err.Error(), "未找到 herdr") {
		t.Fatalf("missing error = %v", err)
	}
	if err := RunHerdrIntegration(context.Background(), "restart", "codex", WithRunner(broken)); err == nil {
		t.Errorf("unknown action did not fail")
	}
	if err := RunHerdrIntegration(context.Background(), "install", "  ", WithRunner(broken)); err == nil {
		t.Errorf("empty agent did not fail")
	}
}

func TestParseClaudeEffortsIgnoresSlashOnlyValues(t *testing.T) {
	efforts, ok := parseClaudeEfforts("--effort <level> (low, medium, high, xhigh, max)")
	if !ok || strings.Join(efforts, ",") != "low,medium,high,xhigh,max" {
		t.Fatalf("efforts = %v, ok = %v", efforts, ok)
	}
	if _, ok := parseClaudeEfforts("no effort option"); ok {
		t.Errorf("parsed efforts from text without --effort")
	}
}

func TestCliFailureNamesTheCause(t *testing.T) {
	if got := cliFailure("claude", Result{}, errModelCLINotFound); !strings.Contains(got, "未找到 claude") {
		t.Errorf("missing error = %q", got)
	}
	if got := cliFailure("codex", Result{TimedOut: true}, nil); !strings.Contains(got, "超时") {
		t.Errorf("timeout error = %q", got)
	}
	if got := cliFailure("pi", Result{ExitCode: 2, Stderr: "boom\n"}, nil); !strings.Contains(got, "boom") {
		t.Errorf("exit error = %q", got)
	}
}
