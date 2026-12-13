// Command screenshots renders the App's pages and key states to PNG files,
// without a window, for design review and acceptance.
//
//	go run ./cmd/screenshots
package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
	"weeco/desktop/internal/appfont"
	appui "weeco/desktop/ui"
)

// twelveDetector widens the demo environment to twelve Agents, the size the
// integrations list was designed for. The App follows the report, so the
// extra rows need no configuration of their own.
type twelveDetector struct{ base app.Detector }

func (d twelveDetector) Detect(ctx context.Context) (app.Report, error) {
	rep, err := d.base.Detect(ctx)
	if err != nil {
		return rep, err
	}
	rep.Agents = append(rep.Agents, extraAgents()...)
	return rep, nil
}

func extraAgents() []app.AgentReport {
	names := []struct {
		id, name, version string
		installed         bool
	}{
		{"cursor", "Cursor", "0.48.7", true},
		{"windsurf", "Windsurf", "1.9.2", true},
		{"cline", "Cline", "3.4.1", true},
		{"aider", "Aider", "0.84.0", true},
		{"goose", "Goose", "1.4.2", true},
		{"amp", "Amp", "0.9.3", true},
		{"roo", "Roo Code", "3.18.0", false},
		{"opencode", "OpenCode", "1.2.5", false},
	}
	out := make([]app.AgentReport, 0, len(names))
	for _, n := range names {
		ar := app.AgentReport{ID: n.id, Name: n.name, Installed: n.installed, Version: n.version, Supported: true}
		if n.installed {
			state := app.SkillUnlinked
			if n.id == "cursor" {
				state = app.SkillLinked
			}
			ar.Skill = app.SkillStatus{
				Agent: n.id, State: state,
				Path: "~/." + n.id + "/skills/weeco",
			}
			ar.HerdrIntegration = app.IntegrationStatus{State: "not_installed"}
			if n.id == "cursor" {
				ar.HerdrIntegration = app.IntegrationStatus{State: "current", Version: "0.12.4", Path: "~/.herdr/integrations/cursor"}
			}
		}
		out = append(out, ar)
	}
	return out
}

type shot struct {
	name   string
	page   string
	dark   bool
	width  int
	height int
	setup  func(*ui.Tester)
}

// prepares runs before a shot's frames, for the states the demo environment
// does not have on its own (a failed basic check, for one).
var prepares = map[string]func(*appui.App){
	"overview-problem":        prepareOverviewProblem,
	"overview-problem-dark":   prepareOverviewProblem,
	"overview-problem-narrow": prepareOverviewProblem,
}

func prepareOverviewProblem(a *appui.App) {
	rep := a.Report()
	rep.Herdr.Installed = false
	rep.Herdr.ServerRunning = false
	rep.Findings = append(rep.Findings, app.Finding{
		ID: "herdr.not_installed", Severity: app.SeverityBlocker,
		Title:   "未安装 Herdr",
		Summary: "GUI PATH 与登录 shell 均未找到 herdr。",
		Detail:  "安装后重启终端；正在运行的团队不会自动恢复。",
		Evidence: []string{
			"herdr --version → command not found",
			"PATH=/usr/bin:/bin",
		},
		Actions: []app.Action{
			{Kind: app.ActionCopy, Label: "复制命令", Value: "curl -fsSL https://herdr.dev/install.sh | sh"},
			{Kind: app.ActionRecheck, Label: "重新检测"},
		},
	})
	a.SetReport(rep)
}

// addDemoEmployee adds one custom employee with a long name, description and
// model, so the members screenshots cover real configuration values.
func addDemoEmployee(cfg app.Config) app.Config {
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name:        "发布与回归负责人",
		Description: "负责发布前的回归、灰度与回滚演练，按发布窗口和风险等级介入。",
		Agent:       "pi",
		Model:       "gateway/auto/gpt-6-luna",
		Effort:      "high",
	})
	return cfg
}

// waitReport frames until the async mock detection and the model catalogs
// land, so a menu screenshot never catches an empty list.
func waitReport(a *appui.App, tt *ui.Tester) {
	deadline := time.Now().Add(3 * time.Second)
	for a.ReportTime().IsZero() || !a.ModelsLoaded() {
		if time.Now().After(deadline) {
			log.Fatal("detection did not land")
		}
		tt.Frame()
		time.Sleep(2 * time.Millisecond)
	}
}

// clickShown clicks a label the page shows, failing the run when it is
// missing: a screenshot that silently skips its state would lie.
func clickShown(tt *ui.Tester, label string) {
	if err := tt.Click(label); err != nil {
		log.Fatalf("click %q: %v", label, err)
	}
}

func main() {
	out := flag.String("out", "screenshots/mock", "directory for the PNGs")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := appfont.Register("resources"); err != nil {
		log.Fatalf("bundled fonts: %v", err)
	}
	shots := []shot{
		{"overview-light", appui.PageOverview, false, 960, 700, nil},
		{"overview-dark", appui.PageOverview, true, 960, 700, nil},
		{"overview-narrow", appui.PageOverview, false, 760, 580, nil},
		{"overview-wide", appui.PageOverview, false, 1200, 760, nil},
		{"overview-collapsed", appui.PageOverview, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "收起")
		}},
		{"overview-problem", appui.PageOverview, false, 960, 700, func(tt *ui.Tester) {
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 160)
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"overview-problem-dark", appui.PageOverview, true, 960, 700, func(tt *ui.Tester) {
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 160)
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"overview-problem-narrow", appui.PageOverview, false, 760, 580, func(tt *ui.Tester) {
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"members-light", appui.PageMembers, false, 960, 700, nil},
		{"members-dark", appui.PageMembers, true, 960, 700, nil},
		{"members-narrow", appui.PageMembers, false, 760, 580, nil},
		{"members-narrow-dark", appui.PageMembers, true, 760, 580, nil},
		{"members-wide", appui.PageMembers, false, 1200, 760, nil},
		{"members-senior", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "高级，2 个候选")
		}},
		{"members-problems", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "添加备选")
			clickShown(tt, "添加备选")
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"members-narrow-conflict", appui.PageMembers, false, 760, 580, func(tt *ui.Tester) {
			clickShown(tt, "添加备选")
			clickShown(tt, "添加备选")
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"members-menu", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "Agent，Claude")
		}},
		{"members-model", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "选择模型")
			tt.Key(0, ui.KeyDown)
		}},
		{"members-sidebar-clicked", appui.PageOverview, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "成员")
		}},
		{"members-dragging", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "高级，2 个候选")
			src, ok := tt.Find("拖动候选 1")
			if !ok {
				log.Fatal("drag handle missing")
			}
			dst, ok := tt.Find("候选组 2")
			if !ok {
				log.Fatal("second candidate group missing")
			}
			tt.PressButton(src.Center(), 0, 1)
			tt.MoveTo(ui.Point{X: dst.X + dst.W/2, Y: dst.Y + dst.H*0.7})
		}},
		{"members-applied", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "思考强度，中")
			clickShown(tt, "思考强度，高")
		}},
		{"members-artist-menu", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
			tt.Frame()
			clickShown(tt, "编辑员工，画师")
			tt.Frame()
			clickShown(tt, "员工 Agent，Codex")
		}},
		{"members-employees", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
			tt.Frame()
			clickShown(tt, "编辑员工，发布与回归负责人")
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"members-long-models", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
			clickShown(tt, "高级，1 个候选")
		}},
		// A saved effort the model does not list: the segment must show only
		// 无, with no unlisted-effort notice (Windows feedback round).
		{"members-no-effort", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
		}},
		{"agents-light", appui.PageAgents, false, 960, 700, nil},
		{"agents-dark", appui.PageAgents, true, 960, 700, nil},
		{"agents-narrow", appui.PageAgents, false, 760, 580, nil},
		{"agents-wide", appui.PageAgents, false, 1200, 760, nil},
		{"agents-12-light", appui.PageAgents, false, 960, 700, nil},
		{"agents-12-dark", appui.PageAgents, true, 960, 700, nil},
		{"agents-12-bottom", appui.PageAgents, false, 960, 700, func(tt *ui.Tester) {
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 400)
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"agents-filter", appui.PageAgents, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "未安装 1")
		}},
		{"agents-enabled", appui.PageAgents, false, 960, 700, func(tt *ui.Tester) {
			clickShown(tt, "为 Codex 启用 weeco 技能与 Herdr integration")
		}},
		{"about-light", appui.PageAbout, false, 960, 700, nil},
		{"about-dark", appui.PageAbout, true, 960, 700, nil},
		{"about-narrow", appui.PageAbout, false, 760, 580, nil},
		{"about-wide", appui.PageAbout, false, 1200, 760, nil},
		// Windows and most Linux desktops put minimize, maximize and close
		// at the top right; the 138x32 room is what MyGo reports there.
		{"members-windows", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138, Bottom: 32})
		}},
		{"members-windows-dark", appui.PageMembers, true, 960, 700, func(tt *ui.Tester) {
			tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138, Bottom: 32})
		}},
		// The material path: the root goes transparent and the sidebar keeps
		// a thin tint. A headless tester has no desktop behind it, so this
		// verifies layout and contrast rather than the blurred material.
		{"members-vibrancy", appui.PageMembers, false, 960, 700, func(tt *ui.Tester) {
			tt.SetVibrancy(true)
		}},
	}
	twelve := map[string]bool{
		"agents-12-light":  true,
		"agents-12-dark":   true,
		"agents-12-bottom": true,
	}
	for _, s := range shots {
		m := app.NewMock()
		if s.name == "members-long-models" {
			cfg := m.Config()
			cfg.Levels["senior"] = []app.Candidate{{Agent: "omp", Model: "magpie/remote-magpie/minimax-cn/MiniMax-M3", Effort: "high"}}
			cfg.Levels["mid"] = []app.Candidate{{Agent: "omp", Model: "deepseek/deepseek-flash-reasoning-preview", Effort: "none"}}
			cfg.Levels["junior"] = []app.Candidate{{Agent: "omp", Model: "magpie/remote-magpie/minimax-cn/MiniMax-M3", Effort: "high"}}
			cfg.Levels["temp"] = []app.Candidate{{Agent: "omp", Model: "deepseek/deepseek-flash-reasoning-preview", Effort: "high"}}
			cfg.Employees = []app.Employee{{
				Builtin: app.BuiltinArtist, Name: "画师", Description: "插画、海报、图标等视觉素材",
				Agent: "omp", Model: "magpie/remote-magpie/minimax-cn/MiniMax-M3", Effort: "none",
			}}
			m.SetConfig(cfg)
		}
		if s.name == "members-no-effort" {
			m.SetModelCatalog(app.ModelCatalog{
				Agents: map[string]app.AgentModelCatalog{
					"pi": {Agent: "pi", Models: []app.ModelOption{
						{Value: "zai/glm-4.7", Label: "zai/glm-4.7", EffortsKnown: false},
						{Value: "openai/gpt-5", Label: "openai/gpt-5", Efforts: []string{"low", "high"}, EffortsKnown: true},
					}},
				},
			})
			cfg := m.Config()
			cfg.Levels["mid"] = []app.Candidate{{Agent: "pi", Model: "zai/glm-4.7", Effort: "high"}}
			m.SetConfig(cfg)
		}
		if s.page == appui.PageMembers {
			m.SetConfig(addDemoEmployee(m.Config()))
		}
		svc := m.Services()
		if twelve[s.name] {
			svc.Detector = twelveDetector{base: svc.Detector}
		}
		a := appui.New(svc)
		a.SetPage(s.page)
		tt := ui.NewTesterWith(a.View, float32(s.width), float32(s.height), ui.TesterOptions{Dark: s.dark})
		tt.SetScale(2)
		waitReport(a, tt)
		if fn := prepares[s.name]; fn != nil {
			fn(a)
			tt.Frame()
		}
		tt.Advance(300 * time.Millisecond)
		if s.setup != nil {
			s.setup(tt)
			// Long enough for the deck's spring and the editor's enter and
			// exit to come to rest.
			tt.Advance(600 * time.Millisecond)
		}
		path := filepath.Join(*out, s.name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Println(path)
		tt.Close()
	}
}
