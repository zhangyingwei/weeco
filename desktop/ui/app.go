package appui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// Pages are the sidebar's items, in order.
const (
	PageOverview = "overview"
	PageMembers  = "members"
	PageAgents   = "agents"
	PageAbout    = "about"
)

type candidateState struct {
	id     int
	level  string
	agent  *ui.Signal[string] // display name, Claude / Codex / Pi / OMP
	model  *ui.Signal[string] // "" or "CLI 默认模型" means the CLI's own default
	effort *ui.Signal[string] // high / medium / low / none
}

type levelState struct {
	name string
	open *ui.Signal[bool]
	rows *ui.Signal[[]*candidateState]
}

type agentState struct {
	id     string
	report *ui.Signal[app.AgentReport]
	link   *ui.Signal[bool]
}

// App is one window's state and view. Signals outlive a page: switching
// pages disposes its elements, not the draft the user was editing.
type App struct {
	svc app.Services

	page       *ui.Signal[string]
	report     *ui.Signal[app.Report]
	detectKey  *ui.Signal[int]
	detection  *ui.Async[app.Report]
	rechecking bool
	busy       *ui.Signal[bool]
	normal     *ui.Signal[bool]
	levels     []*levelState
	nextID     int
	cfgPath    *ui.Signal[string]
	saved      *ui.Signal[app.Config]
	cfgErr     *ui.Signal[string]

	confirmDiscard *ui.Signal[bool]

	agents          []*agentState
	uninstalled     *ui.Signal[bool]
	conflict        *ui.Signal[string]
	conflictBad     *ui.Signal[bool]
	conflictDiff    *ui.Signal[app.SkillDiff]
	conflictDiffErr *ui.Signal[string]

	update     *ui.Signal[app.UpdateResult]
	updateErr  *ui.Signal[string]
	updateBusy *ui.Signal[bool]
}

// New builds the app's state from the stored configuration. Detection starts
// as the window opens, on ui.NewAsync, so a slow Herdr or Agent probe never
// blocks the main thread.
func New(svc app.Services) *App {
	a := &App{
		svc:             svc,
		page:            ui.NewSignal(PageOverview),
		report:          ui.NewSignalFunc(app.Report{}, nil),
		detectKey:       ui.NewSignal(0),
		busy:            ui.NewSignal(false),
		normal:          ui.NewSignal(false),
		cfgPath:         ui.NewSignal(""),
		saved:           ui.NewSignalFunc(app.Config{}, app.Config.Equal),
		cfgErr:          ui.NewSignal(""),
		confirmDiscard:  ui.NewSignal(false),
		uninstalled:     ui.NewSignal(false),
		conflict:        ui.NewSignal(""),
		conflictBad:     ui.NewSignal(false),
		conflictDiff:    ui.NewSignalFunc(app.SkillDiff{}, nil),
		conflictDiffErr: ui.NewSignal(""),
		update:          ui.NewSignalFunc(app.UpdateResult{}, nil),
		updateErr:       ui.NewSignal(""),
		updateBusy:      ui.NewSignal(false),
	}

	// Agent rows exist before the first report so linking has signals to
	// write when it lands.
	a.setReport(app.Report{})

	cfg, path, err := svc.Config.Load()
	if err != nil {
		a.cfgErr.Set("读取失败：" + err.Error())
		cfg = svc.Config.Defaults()
	}
	a.cfgPath.Set(path)
	cfg = fillLevels(cfg.Normalize())
	a.setSaved(cfg)
	a.setDraft(cfg)
	for _, level := range a.levels {
		level.open.Set(level.name == app.DefaultLevel)
	}
	return a
}

// fillLevels gives every known level at least the shape the UI edits. The
// real loader fills missing levels from built-ins; this keeps the view
// whole if a service hands over a partial config.
func fillLevels(cfg app.Config) app.Config {
	out := cfg.Clone()
	if out.Levels == nil {
		out.Levels = map[string][]app.Candidate{}
	}
	defaults := app.DefaultConfig()
	for _, level := range app.LevelNames {
		if len(out.Levels[level]) == 0 {
			out.Levels[level] = defaults.Levels[level]
		}
	}
	return out
}

func (a *App) setReport(rep app.Report) {
	if rep.Versions.App == "" {
		rep.Versions = a.svc.Info.Versions
	}
	a.report.Set(rep)
	a.syncAgents(rep)
}

func (a *App) syncAgents(rep app.Report) {
	if len(a.agents) == 0 {
		for _, id := range app.AgentIDs {
			ar, _ := rep.Agent(id)
			a.agents = append(a.agents, &agentState{
				id:     id,
				report: ui.NewSignalFunc(ar, nil),
				link:   ui.NewSignal(ar.Skill.State.Applied()),
			})
		}
		return
	}
	for _, st := range a.agents {
		ar, _ := rep.Agent(st.id)
		st.report.Set(ar)
		st.link.Set(ar.Skill.State.Applied())
	}
}

func (a *App) setSaved(cfg app.Config) { a.saved.Set(cfg.Normalize()) }

func (a *App) setDraft(cfg app.Config) {
	cfg = fillLevels(cfg.Normalize())
	if len(a.levels) == 0 {
		for _, level := range app.LevelNames {
			a.levels = append(a.levels, &levelState{
				name: level,
				open: ui.NewSignal(false),
				rows: ui.NewSignalFunc[[]*candidateState](nil, candidatesEqual),
			})
		}
	}
	for i, level := range app.LevelNames {
		l := a.levels[i]
		var rows []*candidateState
		for _, c := range cfg.Levels[level] {
			rows = append(rows, a.newCandidate(l.name, c))
		}
		l.rows.Set(rows)
	}
}

func (a *App) newCandidate(level string, c app.Candidate) *candidateState {
	a.nextID++
	return &candidateState{
		id:     a.nextID,
		level:  level,
		agent:  ui.NewSignal(app.AgentLabel(c.Agent)),
		model:  ui.NewSignal(displayModel(c.Model)),
		effort: ui.NewSignal(effortLabel(c.Effort)),
	}
}

func candidatesEqual(x, y []*candidateState) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// draft reads every editable field as the configuration it would save.
func (a *App) draft() app.Config {
	out := app.Config{Levels: make(map[string][]app.Candidate, len(app.LevelNames))}
	for _, level := range a.levels {
		var candidates []app.Candidate
		for _, row := range level.rows.Get() {
			candidates = append(candidates, app.Candidate{
				Agent:  app.AgentID(row.agent.Get()),
				Model:  modelValue(row.model.Get()),
				Effort: effortValue(row.effort.Get()),
			})
		}
		out.Levels[level.name] = candidates
	}
	return out.Normalize()
}

func (a *App) isDirty() bool {
	return !a.draft().Equal(a.saved.Get().Normalize())
}

func (a *App) problems() []app.Problem { return a.svc.Config.Validate(a.draft()) }

func displayModel(model string) string {
	if strings.TrimSpace(model) == "" {
		return "CLI 默认模型"
	}
	return model
}

func modelValue(display string) string {
	if display == "CLI 默认模型" || display == "<CLI default>" {
		return ""
	}
	return strings.TrimSpace(display)
}

var effortLabels = map[string]string{
	"low": "低", "medium": "中", "high": "高", "none": "无",
}

func effortLabel(effort string) string {
	if label, ok := effortLabels[effort]; ok {
		return label
	}
	return effort
}

func effortValue(label string) string {
	for id, l := range effortLabels {
		if l == label {
			return id
		}
	}
	return label
}

// pageTitle is the toolbar's title.
func (a *App) pageTitle() string {
	switch a.page.Get() {
	case PageMembers:
		return "成员配置"
	case PageAgents:
		return "Agent 集成"
	case PageAbout:
		return "关于"
	}
	return "概览"
}

// ReportTime is when the last applied detection ran, for tools that wait
// for the first frame with data.
func (a *App) ReportTime() time.Time { return a.report.Peek().GeneratedAt }

// SetPage shows a page. The screenshot tool and tests use it before the
// first frame; the sidebar writes the same signal.
func (a *App) SetPage(page string) { a.page.Set(page) }

// navigate switches pages, and is called from click handlers.
func (a *App) navigate(page string) {
	if page == "" {
		return
	}
	a.page.Set(page)
}

// reportValue is the latest applied report. It follows the report signal,
// which the Watch in View fills from the async detection; pages never read the
// Async themselves, so an error boundary handles a failed probe once.
func (a *App) reportValue() app.Report { return a.report.Get() }

// recheck asks for a new detection. The fetch runs off the main thread; the
// Watch in View applies the result and says it is done.
func (a *App) recheck() {
	if a.busy.Peek() {
		return
	}
	a.busy.Set(true)
	a.rechecking = true
	a.detectKey.Update(func(n int) int { return n + 1 })
}

func (a *App) save() {
	if a.page.Peek() != PageMembers {
		return
	}
	if !a.isDirty() {
		ui.Current().Toast("没有需要保存的更改")
		return
	}
	problems := a.problems()
	if len(problems) > 0 {
		ui.Current().Toast(fmt.Sprintf("还有 %d 处问题需要修正", len(problems)))
		return
	}
	cfg := a.draft()
	if err := a.svc.Config.Save(cfg); err != nil {
		ui.Current().Toast("保存失败：" + err.Error())
		return
	}
	a.setSaved(cfg)
	ui.Current().Toast("已保存到 " + a.cfgPath.Peek())
}

func (a *App) discard() {
	a.setDraft(a.saved.Peek())
	ui.Current().Toast("已放弃未保存的更改")
}

func (a *App) reloadConfig() {
	if err := a.reloadConfigQuiet(); err != nil {
		ui.Current().Toast("重新加载失败：" + err.Error())
		return
	}
	ui.Current().Toast("已重新加载配置")
}

// reloadConfigQuiet reloads the global configuration, without a toast, so
// migration can report its own outcome.
func (a *App) reloadConfigQuiet() error {
	cfg, path, err := a.svc.Config.Load()
	if err != nil {
		return err
	}
	a.cfgPath.Set(path)
	a.cfgErr.Set("")
	cfg = fillLevels(cfg.Normalize())
	a.setSaved(cfg)
	a.setDraft(cfg)
	return nil
}

// importProjectConfig opens a system dialog for a legacy project directory or
// its .weeco/config.json. The dialog blocks on its own goroutine, so the
// window keeps drawing behind it.
func (a *App) importProjectConfig(directory bool) {
	c := ui.Current()
	go func() {
		opts := mygo.OpenDialogOptions{
			Title:       "选择旧项目配置",
			ButtonLabel: "导入",
			Message:     "选择项目目录，或直接选择 .weeco/config.json。",
			Directory:   directory,
		}
		if !directory {
			opts.Filters = []mygo.FileFilter{{Name: "配置", Extensions: []string{"json"}}}
		}
		paths, err := mygo.Dialog.Open(opts)
		c.Post(func() {
			if err != nil {
				c.Toast("打开文件对话框失败：" + err.Error())
				return
			}
			if len(paths) == 0 {
				return
			}
			a.migrateProject(paths[0])
		})
	}()
}

// MigrateProject copies a legacy project configuration into the global file
// and reloads the draft. It is also the testable core of the menu action.
func (a *App) MigrateProject(path string) error {
	if err := a.svc.Config.MigrateProject(path); err != nil {
		return err
	}
	return a.reloadConfigQuiet()
}

// migrateProject is MigrateProject with the user-facing outcome.
func (a *App) migrateProject(path string) {
	if err := a.MigrateProject(path); err != nil {
		ui.Current().Toast("导入失败：" + err.Error())
		return
	}
	ui.Current().Toast("已导入旧项目配置")
}

func (a *App) restoreDefaults() {
	a.setDraft(a.svc.Config.Defaults())
	ui.Current().Toast("已恢复默认值，保存后生效")
}

func (a *App) openConfigDir() {
	if err := a.svc.Config.OpenConfigDir(); err != nil {
		ui.Current().Toast("无法打开配置目录：" + err.Error())
		return
	}
	ui.Current().Toast("已打开 " + a.cfgPath.Peek())
}

func (a *App) addCandidate(level *levelState) {
	c := app.Candidate{Agent: "claude", Model: "", Effort: app.DefaultEfforts[level.name]}
	rows := append(append([]*candidateState(nil), level.rows.Peek()...), a.newCandidate(level.name, c))
	level.rows.Set(rows)
	level.open.Set(true)
}

func (a *App) removeCandidate(level *levelState, id int) {
	rows := level.rows.Peek()
	if len(rows) <= 1 {
		ui.Current().Toast("每个等级至少保留一个候选")
		return
	}
	out := make([]*candidateState, 0, len(rows)-1)
	for _, row := range rows {
		if row.id != id {
			out = append(out, row)
		}
	}
	level.rows.Set(out)
}

func (a *App) moveCandidate(level *levelState, id, by int) {
	rows := append([]*candidateState(nil), level.rows.Peek()...)
	for i, row := range rows {
		if row.id != id {
			continue
		}
		j := i + by
		if j < 0 || j >= len(rows) {
			return
		}
		rows[i], rows[j] = rows[j], rows[i]
		level.rows.Set(rows)
		return
	}
}

// dragCandidate is the value a candidate row drags: which level it came
// from, and which row moved.
type dragCandidate struct {
	Level string
	ID    int
}

func (a *App) moveBefore(level *levelState, sourceID, targetID int) {
	rows := level.rows.Peek()
	var source *candidateState
	var out []*candidateState
	for _, row := range rows {
		if row.id == sourceID {
			source = row
			continue
		}
		if row.id == targetID && source != nil {
			out = append(out, source)
		}
		out = append(out, row)
	}
	if source == nil || len(out) != len(rows) {
		return
	}
	level.rows.Set(out)
}

func (a *App) setSkill(st *agentState, status app.SkillStatus) {
	rep := st.report.Peek()
	rep.Skill = status
	st.report.Set(rep)
	st.link.Set(status.State.Applied())
	whole := a.report.Peek()
	for i := range whole.Agents {
		if whole.Agents[i].ID == st.id {
			whole.Agents[i].Skill = status
		}
	}
	a.report.Set(whole)
}

func (a *App) toggleLink(st *agentState) {
	applied := st.link.Peek()
	rep := st.report.Peek()
	c := ui.Current()
	if rep.Skill.State == app.SkillConflict || rep.Skill.State == app.SkillForeign || rep.Skill.State == app.SkillCopy {
		a.openConflict(st.id)
		st.link.Set(false)
		return
	}
	var (
		status app.SkillStatus
		err    error
	)
	if applied {
		status, err = a.svc.Skills.Link(st.id)
	} else {
		status, err = a.svc.Skills.Unlink(st.id)
	}
	if err != nil {
		st.link.Set(!applied)
		c.Toast("操作失败：" + err.Error())
		return
	}
	a.setSkill(st, status)
	if applied {
		c.Toast("已链接 weeco 技能到 " + app.AgentLabel(st.id))
	} else {
		c.Toast("已移除 " + app.AgentLabel(st.id) + " 的 weeco 技能链接")
	}
}

// openConflict resets the diff and opens the confirmation for id.
func (a *App) openConflict(id string) {
	a.conflictDiff.Set(app.SkillDiff{})
	a.conflictDiffErr.Set("")
	a.conflictBad.Set(false)
	a.conflict.Set(id)
}

// showDiff asks the skill service for the real file comparison. A read
// failure is shown as an error, never replaced by made-up rows.
func (a *App) showDiff(id string) {
	if a.svc.Skills == nil {
		a.conflictDiffErr.Set("技能服务不可用")
		a.conflictBad.Set(true)
		return
	}
	diff, err := a.svc.Skills.Diff(id)
	if err != nil {
		a.conflictDiffErr.Set(err.Error())
		a.conflictDiff.Set(app.SkillDiff{})
	} else {
		a.conflictDiffErr.Set("")
		a.conflictDiff.Set(diff)
	}
	a.conflictBad.Set(true)
}

func (a *App) replaceConflict(id string) {
	st := a.agentByID(id)
	if st == nil {
		a.conflict.Set("")
		return
	}
	status, err := a.svc.Skills.ReplaceConflict(id)
	if err != nil {
		ui.Current().Toast("替换失败：" + err.Error())
		return
	}
	a.setSkill(st, status)
	a.conflict.Set("")
	ui.Current().Toast("已备份原目录并替换链接")
}

func (a *App) agentByID(id string) *agentState {
	for _, st := range a.agents {
		if st.id == id {
			return st
		}
	}
	return nil
}

func (a *App) revealAgent(id string) {
	if err := a.svc.Skills.Reveal(id); err != nil {
		ui.Current().Toast("无法在文件管理器中显示：" + err.Error())
		return
	}
	ui.Current().Toast("已在文件管理器中显示 " + app.SkillLinkPath(id))
}

func (a *App) checkUpdate() {
	if a.svc.CheckUpdates != nil {
		a.svc.CheckUpdates()
		return
	}
	if a.updateBusy.Peek() {
		return
	}
	a.updateBusy.Set(true)
	res, err := a.svc.Updater.Check(context.Background(), a.svc.Info.Versions.App)
	a.updateBusy.Set(false)
	if err != nil {
		a.updateErr.Set("检查失败：" + err.Error())
		ui.Current().Toast("检查更新失败")
		return
	}
	a.updateErr.Set("")
	a.update.Set(res)
	if res.Available {
		ui.Current().Toast("发现新版本 " + res.Latest)
	} else {
		ui.Current().Toast("已是最新版本")
	}
}

// diagnostics is what "复制诊断信息" puts on the clipboard. It is text,
// never raw configuration, and never secrets.
func (a *App) diagnostics() string {
	rep := a.reportValue()
	var b strings.Builder
	fmt.Fprintf(&b, "Weeco %s\n", a.svc.Info.Versions.App)
	fmt.Fprintf(&b, "CLI %s · 技能源 %s\n", a.svc.Info.Versions.CLI, a.svc.Info.Versions.Skills)
	fmt.Fprintf(&b, "配置 %s\n", a.cfgPath.Peek())
	fmt.Fprintf(&b, "检测时间 %s\n", formatTime(rep.GeneratedAt))
	fmt.Fprintf(&b, "Herdr %s · 服务运行 %v · 协议 %d\n", rep.Herdr.Version, rep.Herdr.ServerRunning, rep.Herdr.Protocol)
	for _, st := range a.agents {
		ar := st.report.Peek()
		fmt.Fprintf(&b, "%s %s · 技能 %s · integration %s\n", ar.Name, orDash(ar.Version), ar.Skill.State, orDash(ar.HerdrIntegration.State))
	}
	fmt.Fprintf(&b, "问题 %d 项\n", len(openFindings(rep)))
	return b.String()
}

func (a *App) copyDiagnostics() {
	ui.Current().WriteClipboard(a.diagnostics())
	ui.Current().Toast("诊断信息已复制")
}

func orDash(v string) string {
	if v == "" {
		return "—"
	}
	return v
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return "尚未检测"
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

// View makes the window: sidebar, toolbar, the page shown, and overlays.
func (a *App) View() {
	c := ui.Current()
	c.SetThemes(newTheme(false), newTheme(true))

	ui.Shortcut(ui.Cmd, ui.KeyS, a.save)
	ui.Shortcut(ui.Cmd, ui.KeyR, a.recheck)

	a.detection = ui.NewAsync(func() int { return a.detectKey.Get() },
		func(ctx context.Context, _ int) (app.Report, error) {
			return a.svc.Detector.Detect(ctx)
		})

	ui.Row().Style(appStyle).Label("Weeco").Children(func() {
		a.sidebar()
		ui.Column().Style(mainStyle).Children(func() {
			a.toolbar()
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
				ui.Errored(func(err error, reset func()) {
					a.errorPane(err, reset)
				}, func() {
					ui.WatchFunc(func() app.Report { return a.detection.Get() },
						func(rep app.Report, _ app.Report) {
							a.setReport(rep)
							a.busy.Set(false)
							if a.rechecking {
								a.rechecking = false
								ui.Current().Toast("检测完成")
							}
						}, nil)
					ui.Loading(func() {
						a.loadingPane()
					}, func() {
						// The only reader of the Async inside content: it makes
						// Loading wait and hands a failure to Errored, while
						// pages read the applied report signal.
						ui.Text(func() string {
							a.detection.Get()
							return ""
						}).Hidden(true)
						ui.DynamicOn(a.page.Get, func(page string) {
							ui.Column().Style(pageWrap).Children(func() {
								switch page {
								case PageMembers:
									a.membersPage()
								case PageAgents:
									a.agentsPage()
								case PageAbout:
									a.aboutPage()
								default:
									a.overviewPage()
								}
							})
						})
					})
				})
			})
			ui.Show(func() bool { return a.page.Get() == PageMembers && a.isDirty() }, func() {
				a.saveBar()
			})
		})
	})

	a.conflictDialog()
	ui.AlertDialog(a.confirmDiscard, "放弃未保存的更改？",
		"草稿会丢失，~/.weeco/config.json 保持原样。",
		ui.AlertButton{Label: "继续编辑"},
		ui.AlertButton{Label: "放弃更改", Destructive: true, OnClick: a.discard},
	)
}

// loadingPane is the first frame: the window is up, the probe is not.
func (a *App) loadingPane() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(12), s.Padding(24),
	).Children(func() {
		ui.Spinner().Label("正在检测环境").Style(s.Width(26), s.Height(26))
		ui.Text("正在检测环境…").Style(s.FontSize(14), s.FontWeight(s.Medium))
		ui.Text("读取 Herdr、Agent、技能链接与全局配置").Style(captionStyle)
	})
}

// errorPane shows a failed probe and one way back: retry the same question.
func (a *App) errorPane(err error, reset func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(12), s.Padding(24),
	).Children(func() {
		ui.Icon(iconWarning).Style(s.Width(30), s.Height(30), s.TextColor(dangerFg))
		ui.Text("检测失败").Style(s.FontSize(18), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		ui.Text(err.Error()).Style(secondaryStyle, s.TextAlign(s.Center), s.MaxWidth(520), s.LineHeight(1.45))
		ui.PrimaryButton("重试").Style(buttonStyle).OnClick(func() {
			a.busy.Set(false)
			reset()
		})
		ui.Text("检测失败不会修改任何配置。").Style(captionStyle)
	})
}

// pageWrap fills the space below the toolbar and scrolls one page.
var pageWrap = s.Of(
	s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical),
	pageEnter,
)

func (a *App) toolbar() {
	ui.Row().Style(headerBar).Children(func() {
		ui.Text(func() string { return a.pageTitle() }).Style(pageTitleStyle)
		ui.Spacer()
		ui.DynamicOn(a.page.Get, func(page string) {
			switch page {
			case PageMembers:
				ui.MenuButton("更多", func(m *ui.Menu) {
					m.Item("恢复默认").OnClick(a.restoreDefaults)
					m.Item("重新加载").OnClick(a.reloadConfig)
					m.Separator()
					m.Item("导入旧项目配置…").OnClick(func() { a.importProjectConfig(true) })
					m.Item("导入 .weeco/config.json…").OnClick(func() { a.importProjectConfig(false) })
					m.Separator()
					m.Item("打开配置目录").OnClick(a.openConfigDir)
				}).Style(buttonStyle)
			case PageAbout:
				ui.Button("重新检测").Style(buttonStyle).Disabled(a.busy).OnClick(a.recheck)
			default:
				b := ui.Button("").Label("重新检测").Style(buttonStyle).Disabled(a.busy).OnClick(a.recheck)
				b.Children(func() {
					ui.Icon(iconRefresh).Style(s.Width(13), s.Height(13))
					ui.Text(func() string {
						if a.busy.Get() {
							return "检测中…"
						}
						return "重新检测"
					}).Style(s.NoWrap(true))
				})
			}
		})
	})
}

func (a *App) sidebar() {
	ui.Column().Style(sidebarStyle).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(16, 14, 12, 14), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(
				s.Width(26), s.Height(26), s.Radius(7),
				s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Text("W").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
			})
			ui.Column().Style(s.Gap(0)).Children(func() {
				ui.Text("Weeco").Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text("配置与诊断").Style(captionStyle)
			})
		})
		ui.Sidebar(a.page, func() {
			ui.SidebarItem(PageOverview, iconOverview, "概览").Children(func() {
				ui.Show(func() bool { return len(openFindings(a.reportValue())) > 0 }, func() {
					ui.Badge(func() string { return fmt.Sprint(len(openFindings(a.reportValue()))) }).
						Style(badgeStyle, s.Background(warningBG), s.TextColor(warningFg))
				})
			})
			ui.SidebarItem(PageMembers, iconMembers, "成员配置")
			ui.SidebarItem(PageAgents, iconAgents, "Agent 集成")
			ui.SidebarItem(PageAbout, iconAbout, "关于")
		}).Label("页面").Style(s.Grow(1), s.Padding(8, 10))
		ui.Column().Style(s.Padding(16, 14, 14, 14), s.Gap(3), s.BorderWidth(1, 0, 0, 0), s.BorderColor(separator)).Children(func() {
			ui.Text("Weeco " + a.version()).Style(captionStyle)
			ui.Text(func() string {
				if path := a.cfgPath.Get(); path != "" {
					return "全局配置 · " + app.DisplayPath(filepath.Dir(path))
				}
				return "全局配置"
			}).Style(captionStyle, s.SingleLine(true)).
				Tooltip(func() string {
					if path := a.cfgPath.Get(); path != "" {
						return filepath.Dir(path) + "（点击复制）"
					}
					return "配置目录"
				}).
				OnClick(func() {
					path := a.cfgPath.Peek()
					if path == "" {
						return
					}
					copyText(filepath.Dir(path), "配置目录已复制")
				})
		})
	})
}

// openFindings filters a report down to what needs the user.
func openFindings(rep app.Report) []app.Finding {
	out := make([]app.Finding, 0, len(rep.Findings))
	for _, f := range rep.Findings {
		if !f.Normal() {
			out = append(out, f)
		}
	}
	return out
}

func (a *App) saveBar() {
	ui.Row().Style(saveBarStyle).Children(func() {
		statusDot(tone{label: "未保存", fg: warningFg})
		ui.Text("有未保存的更改").Style(bodyStyle, s.FontWeight(s.Medium))
		ui.Text(func() string {
			n := len(a.problems())
			if n == 0 {
				return "全部字段有效"
			}
			return fmt.Sprintf("%d 处问题需修正", n)
		}).Style(captionStyle, s.Dynamic(func() s.Attr {
			if len(a.problems()) > 0 {
				return s.TextColor(dangerFg)
			}
			return s.TextColor(mutedFg)
		}))
		ui.Spacer()
		ui.Button("放弃").Style(buttonStyle).OnClick(func() { a.confirmDiscard.Set(true) })
		ui.PrimaryButton("保存").Style(buttonStyle).
			Disabled(func() bool { return len(a.problems()) > 0 }).
			OnClick(a.save)
	})
}
