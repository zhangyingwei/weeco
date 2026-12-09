package appui

import (
	"context"
	"fmt"
	"strings"
	"time"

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
	id      int
	level   string
	agent   *ui.Signal[string]   // display name, Claude / Codex / Pi / OMP
	model   *ui.Signal[string]   // "" or "默认" means the CLI's own default
	efforts *ui.Signal[[]string] // levels the selected model lists, none first
	effort  *ui.Signal[int]      // index in efforts
}

type levelState struct {
	name string
	rows *ui.Signal[[]*candidateState]
}

type agentState struct {
	id      string
	report  *ui.Signal[app.AgentReport]
	enabled *ui.Signal[bool] // switch state: the weeco skill is linked
	busy    *ui.Signal[bool] // an enable/disable request is running
	err     *ui.Signal[string]
}

// agentOp is one enable/disable request; it is the async key, so it holds
// only comparable fields. The worker reads the Agent's current report.
type agentOp struct {
	ID   string
	Want bool
	Rev  int
}

// agentOpResult is what the operation changed, applied in the UI watcher.
type agentOpResult struct {
	ID             string
	Want           bool
	Rev            int
	Skill          app.SkillStatus
	HasSkill       bool
	Integration    app.IntegrationStatus
	HasIntegration bool
	Err            string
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
	levels     []*levelState
	artist     *candidateState
	levelTab   *ui.Signal[int]
	dragSource *ui.Signal[int]
	dropMark   *ui.Signal[dropMark]
	nextID     int
	cfgPath    *ui.Signal[string]
	saved      *ui.Signal[app.Config]
	cfgErr     *ui.Signal[string]

	models       *ui.Signal[app.ModelCatalog]
	modelsKey    *ui.Signal[int]
	modelsRev    *ui.Signal[int]
	modelsBusy   *ui.Signal[bool]
	modelsLoaded *ui.Signal[bool]
	modelsAsync  *ui.Async[app.ModelCatalog]

	confirmDiscard *ui.Signal[bool]

	// Close protection: closeRequest is the close confirmation; closeProceed
	// is the close it runs once confirmed; closeAllowed lets that close
	// through while it runs, so re-entry does not ask again.
	closeRequest *ui.Signal[bool]
	closeProceed func()
	closeAllowed bool

	agents []*agentState

	update     *ui.Signal[app.UpdateResult]
	updateErr  *ui.Signal[string]
	updateBusy *ui.Signal[bool]

	agentOp  *ui.Signal[agentOp]
	agentOps *ui.Async[agentOpResult]
	agentRev int
}

// New builds the app's state from the stored configuration. Detection starts
// as the window opens, on ui.NewAsync, so a slow Herdr or Agent probe never
// blocks the main thread.
func New(svc app.Services) *App {
	a := &App{
		svc:            svc,
		page:           ui.NewSignal(PageOverview),
		report:         ui.NewSignalFunc(app.Report{}, nil),
		detectKey:      ui.NewSignal(0),
		busy:           ui.NewSignal(false),
		levelTab:       ui.NewSignal(levelTabIndex(app.DefaultLevel)),
		dragSource:     ui.NewSignal(0),
		dropMark:       ui.NewSignal(dropMark{}),
		cfgPath:        ui.NewSignal(""),
		saved:          ui.NewSignalFunc(app.Config{}, app.Config.Equal),
		cfgErr:         ui.NewSignal(""),
		models:         ui.NewSignalFunc(app.ModelCatalog{}, modelCatalogEqual),
		modelsKey:      ui.NewSignal(0),
		modelsRev:      ui.NewSignal(0),
		modelsBusy:     ui.NewSignal(true),
		modelsLoaded:   ui.NewSignal(false),
		confirmDiscard: ui.NewSignal(false),
		closeRequest:   ui.NewSignal(false),
		update:         ui.NewSignalFunc(app.UpdateResult{}, nil),
		updateErr:      ui.NewSignal(""),
		updateBusy:     ui.NewSignal(false),
		agentOp:        ui.NewSignal(agentOp{}),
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
				id:      id,
				report:  ui.NewSignalFunc(ar, nil),
				enabled: ui.NewSignal(agentReady(ar)),
				busy:    ui.NewSignal(false),
				err:     ui.NewSignal(""),
			})
		}
		return
	}
	for _, st := range a.agents {
		ar, _ := rep.Agent(st.id)
		st.report.Set(ar)
		// A running enable/disable owns the switch until it finishes; a
		// recheck that lands meanwhile must not flip it.
		if !st.busy.Peek() {
			st.enabled.Set(agentReady(ar))
		}
	}
}

func (a *App) setSaved(cfg app.Config) { a.saved.Set(cfg.Normalize()) }

func (a *App) setDraft(cfg app.Config) {
	cfg = fillLevels(cfg.Normalize())
	if len(a.levels) == 0 {
		for _, level := range app.LevelNames {
			a.levels = append(a.levels, &levelState{
				name: level,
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
	// The artist editor is a single fixed element, not a ui.For list, so
	// update its signals in place: replacing the pointer would leave the
	// mounted rows bound to the old draft after a discard.
	if a.artist == nil {
		a.artist = a.newCandidate(app.ArtistMember, cfg.Artist)
	} else {
		a.artist.agent.Set(app.AgentLabel(cfg.Artist.Agent))
		a.artist.model.Set(strings.TrimSpace(cfg.Artist.Model))
		a.artist.efforts.Set(baseEfforts(cfg.Artist.Effort))
		a.artist.effort.Set(effortIndex(baseEfforts(cfg.Artist.Effort), cfg.Artist.Effort))
		a.syncEfforts(a.artist)
	}
}

func (a *App) newCandidate(level string, c app.Candidate) *candidateState {
	a.nextID++
	efforts := baseEfforts(c.Effort)
	row := &candidateState{
		id:      a.nextID,
		level:   level,
		agent:   ui.NewSignal(app.AgentLabel(c.Agent)),
		model:   ui.NewSignal(strings.TrimSpace(c.Model)),
		efforts: ui.NewSignalFunc(efforts, sameChoices),
		effort:  ui.NewSignal(effortIndex(efforts, c.Effort)),
	}
	a.syncEfforts(row)
	return row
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
			candidates = append(candidates, candidateValue(row))
		}
		out.Levels[level.name] = candidates
	}
	if a.artist != nil {
		out.Artist = candidateValue(a.artist)
	}
	return out.Normalize()
}

func candidateValue(row *candidateState) app.Candidate {
	effort := "none"
	if choices := row.efforts.Get(); len(choices) > 0 {
		index := row.effort.Get()
		if index >= 0 && index < len(choices) {
			effort = choices[index]
		}
	}
	return app.Candidate{
		Agent:  app.AgentID(row.agent.Get()),
		Model:  strings.TrimSpace(row.model.Get()),
		Effort: effort,
	}
}

func (a *App) isDirty() bool {
	return !a.draft().Equal(a.saved.Get().Normalize())
}

func (a *App) problems() []app.Problem {
	cfg := a.draft()
	catalog := a.models.Get()
	problems := a.svc.Config.Validate(cfg)
	return append(problems, app.ValidateEfforts(cfg, catalog)...)
}

// levelTabIndex finds a level's position in the tabs.
func levelTabIndex(name string) int {
	for i, level := range app.LevelNames {
		if level == name {
			return i
		}
	}
	return 0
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

// ModelsLoaded reports whether the first model catalog has landed, for tools
// that wait for a stable frame before rendering or clicking a model menu.
func (a *App) ModelsLoaded() bool { return a.modelsLoaded.Peek() }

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
	a.refreshModels()
}

// refreshModels asks every CLI for its current model list again. The old
// catalog stays visible until the new one lands; a failure is shown per Agent,
// never replaced by a built-in list.
func (a *App) refreshModels() {
	if a.svc.Models == nil {
		return
	}
	a.modelsBusy.Set(true)
	a.modelsKey.Update(func(n int) int { return n + 1 })
}

func (a *App) save() {
	if a.page.Peek() != PageMembers {
		return
	}
	if !a.isDirty() {
		ui.Current().Toast("没有需要保存的更改")
		return
	}
	if a.cfgErr.Peek() != "" {
		ui.Current().Toast("配置读取失败，未保存；请修复配置文件后重新打开 App")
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

// ConfirmClose reports whether a window close or quit may go on now. A clean
// draft may. A dirty one opens the close confirmation and keeps proceed for
// its "放弃更改并关闭" button; the close that runs it is let through by
// closeAllowed, so the window's own OnClose cannot ask a second time.
//
// The window's close button and ⌘Q can arrive together, and the discard
// confirmation may already be up: a second request while any dialog is open
// is refused rather than stacked.
func (a *App) ConfirmClose(proceed func()) bool {
	if a.closeAllowed || !a.isDirty() {
		return true
	}
	if a.closeRequest.Peek() || a.confirmDiscard.Peek() {
		return false
	}
	a.closeProceed = proceed
	a.closeRequest.Set(true)
	return false
}

// confirmClose runs the close the user just confirmed. The draft is dropped,
// as the confirmation says, so the close it starts finds nothing left to ask
// about; closeAllowed covers a close that runs on this thread.
func (a *App) confirmClose() {
	a.closeAllowed = true
	proceed := a.closeProceed
	a.closeProceed = nil
	a.setDraft(a.saved.Peek())
	if proceed != nil {
		proceed()
	}
	a.closeAllowed = false
}

// cancelClose keeps editing: the pending close is dropped, not run later.
func (a *App) cancelClose() { a.closeProceed = nil }

func (a *App) addCandidate(level *levelState) {
	// Start with an Agent this machine can actually run. Before detection
	// lands the full list is available, so the first entry stays Claude.
	agent := "claude"
	if options := a.availableAgentOptions(); len(options) > 0 {
		agent = app.AgentID(options[0])
	}
	c := app.Candidate{Agent: agent, Model: "", Effort: app.DefaultEfforts[level.name]}
	rows := append(append([]*candidateState(nil), level.rows.Peek()...), a.newCandidate(level.name, c))
	level.rows.Set(rows)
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

// dropMark is where a dragged candidate would land: on which card, and on
// which side of it. Set is false while nothing is dragged over a card.
type dropMark struct {
	Level string
	ID    int
	After bool
	Set   bool
}

func (a *App) clearDrag() {
	a.dragSource.Set(0)
	a.dropMark.Set(dropMark{})
}

// moveRelative moves one candidate before or after another. The target's
// position is read after the source is taken out, so the two orders agree
// whether the source was above or below the target.
func (a *App) moveRelative(level *levelState, sourceID, targetID int, after bool) {
	if sourceID == targetID {
		return
	}
	rows := level.rows.Peek()
	source := (*candidateState)(nil)
	rest := make([]*candidateState, 0, len(rows))
	for _, row := range rows {
		if row.id == sourceID {
			source = row
			continue
		}
		rest = append(rest, row)
	}
	if source == nil {
		return
	}
	at := len(rest)
	for i, row := range rest {
		if row.id == targetID {
			at = i
			if after {
				at++
			}
			break
		}
	}
	out := make([]*candidateState, 0, len(rows))
	out = append(out, rest[:at]...)
	out = append(out, source)
	out = append(out, rest[at:]...)
	level.rows.Set(out)
}

func (a *App) setSkill(st *agentState, status app.SkillStatus) {
	rep := st.report.Peek()
	rep.Skill = status
	rep.Findings = withoutSkillFindings(rep.Findings, st.id)
	st.report.Set(rep)
	whole := a.report.Peek()
	for i := range whole.Agents {
		if whole.Agents[i].ID == st.id {
			whole.Agents[i].Skill = status
			whole.Agents[i].Findings = withoutSkillFindings(whole.Agents[i].Findings, st.id)
		}
	}
	whole.Findings = withoutSkillFindings(whole.Findings, st.id)
	a.report.Set(whole)
}

// setIntegration records a successful install. The switch only reads as on
// when both the skill link and the integration are ready.
func (a *App) setIntegration(st *agentState, status app.IntegrationStatus) {
	rep := st.report.Peek()
	rep.HerdrIntegration = status
	rep.Findings = withoutFindingPrefix(rep.Findings, "herdr.integration."+st.id)
	st.report.Set(rep)

	whole := a.report.Peek()
	for i := range whole.Agents {
		if whole.Agents[i].ID == st.id {
			whole.Agents[i].HerdrIntegration = status
		}
	}
	if whole.Herdr.Integrations == nil {
		whole.Herdr.Integrations = map[string]app.IntegrationStatus{}
	}
	whole.Herdr.Integrations[st.id] = status
	whole.Findings = withoutFindingPrefix(whole.Findings, "herdr.integration."+st.id)
	a.report.Set(whole)
}

// agentReady is what the switch shows: the skill is linked and the Herdr
// integration is current. Turning the switch on is the only place the App
// checks and fixes both.
func agentReady(rep app.AgentReport) bool {
	return rep.Skill.State.Applied() && rep.HerdrIntegration.State == "current"
}

func withoutSkillFindings(findings []app.Finding, id string) []app.Finding {
	out := make([]app.Finding, 0, len(findings))
	for _, f := range findings {
		if f.ID == "skill-"+id || strings.HasPrefix(f.ID, "skill."+id+".") {
			continue
		}
		out = append(out, f)
	}
	return out
}

func withoutFindingPrefix(findings []app.Finding, prefix string) []app.Finding {
	out := make([]app.Finding, 0, len(findings))
	for _, f := range findings {
		if strings.HasPrefix(f.ID, prefix) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// toggleAgent runs after the switch flipped. The switch is put back at once
// and replaced by a spinner; the operation runs in agentOps and its result
// is applied on the UI thread, so the switch changes only when it succeeds.
func (a *App) toggleAgent(st *agentState) {
	if st.busy.Peek() {
		return
	}
	want := st.enabled.Peek()
	st.enabled.Set(!want)
	st.err.Set("")
	st.busy.Set(true)
	a.agentRev++
	a.agentOp.Set(agentOp{ID: st.id, Want: want, Rev: a.agentRev})
}

// runAgentOp does the blocking skill and integration work. It runs on the
// async worker, never on the UI thread, and only returns what changed.
func (a *App) runAgentOp(ctx context.Context, op agentOp) agentOpResult {
	res := agentOpResult{ID: op.ID, Want: op.Want, Rev: op.Rev}
	if op.Rev == 0 {
		return res
	}
	st := a.agentByID(op.ID)
	if st == nil {
		res.Err = "未知 Agent " + op.ID
		return res
	}
	rep := st.report.Peek()
	if !op.Want {
		if !rep.Skill.State.Applied() {
			return res
		}
		if a.svc.Skills == nil {
			res.Err = "技能服务不可用"
			return res
		}
		status, err := a.svc.Skills.Unlink(op.ID)
		if err != nil {
			res.Err = err.Error()
			return res
		}
		res.Skill, res.HasSkill = status, true
		return res
	}
	if agentReady(rep) {
		return res
	}
	if !rep.Skill.State.Applied() {
		if a.svc.Skills == nil {
			res.Err = "技能服务不可用"
			return res
		}
		var (
			status app.SkillStatus
			err    error
		)
		switch rep.Skill.State {
		case app.SkillConflict, app.SkillForeign, app.SkillCopy:
			// The switch is the whole interaction: back up what is there
			// and put the canonical link in its place.
			status, err = a.svc.Skills.ReplaceConflict(op.ID)
		default:
			status, err = a.svc.Skills.Link(op.ID)
		}
		if err != nil {
			res.Err = err.Error()
			return res
		}
		res.Skill, res.HasSkill = status, true
	}
	if rep.HerdrIntegration.State != "current" {
		if a.svc.Integrations == nil {
			res.Err = "Herdr integration 服务不可用"
			return res
		}
		if err := a.svc.Integrations.Install(ctx, op.ID); err != nil {
			res.Err = err.Error()
			return res
		}
		integration := rep.HerdrIntegration
		integration.State = "current"
		res.Integration, res.HasIntegration = integration, true
	}
	return res
}

func (a *App) agentByID(id string) *agentState {
	for _, st := range a.agents {
		if st.id == id {
			return st
		}
	}
	return nil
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

	// Model catalogs are a second, independent async question: a slow CLI
	// must not hold the pages behind the environment check.
	a.modelsAsync = ui.NewAsync(func() int { return a.modelsKey.Get() },
		func(ctx context.Context, _ int) (app.ModelCatalog, error) {
			if a.svc.Models == nil {
				return app.ModelCatalog{}, nil
			}
			catalog, err := a.svc.Models.Catalogs(ctx)
			if err != nil {
				return app.ModelCatalog{Error: err.Error()}, nil
			}
			return catalog, nil
		})
	ui.WatchFunc(func() app.ModelCatalog { return a.modelsAsync.Get() },
		func(catalog app.ModelCatalog, _ app.ModelCatalog) {
			a.models.Set(catalog)
			a.modelsRev.Update(func(n int) int { return n + 1 })
			a.modelsBusy.Set(false)
			a.modelsLoaded.Set(true)
			a.reconcileEfforts()
		}, nil)

	// Agent enable/disable is its own async question: a slow Herdr
	// integration install must not freeze the window. The result is applied
	// here, on the UI thread, so the switch changes only when it succeeds.
	a.agentOps = ui.NewAsync(func() agentOp { return a.agentOp.Get() },
		func(ctx context.Context, op agentOp) (agentOpResult, error) {
			return a.runAgentOp(ctx, op), nil
		})
	ui.WatchFunc(func() agentOpResult { return a.agentOps.Get() },
		func(res agentOpResult, _ agentOpResult) {
			if res.Rev == 0 {
				return
			}
			st := a.agentByID(res.ID)
			if st == nil {
				return
			}
			if res.HasSkill {
				a.setSkill(st, res.Skill)
			}
			if res.HasIntegration {
				a.setIntegration(st, res.Integration)
			}
			st.busy.Set(false)
			verb := "启用"
			if !res.Want {
				verb = "停用"
			}
			if res.Err != "" {
				st.err.Set(res.Err)
				ui.Current().Toast("无法" + verb + " " + app.AgentLabel(st.id) + "：" + res.Err)
				return
			}
			st.err.Set("")
			st.enabled.Set(res.Want)
			ui.Current().Toast("已" + verb + " " + app.AgentLabel(st.id))
		}, nil)

	bar := c.TitleBar()
	ui.Column().Style(appColumnStyle).Label("Weeco").Children(func() {
		ui.Row().Style(appStyle).Children(func() {
			a.sidebar(bar)
			ui.Column().Style(mainStyle).Children(func() {
				// Only the content needs to clear the native caption
				// buttons; the sidebar runs to the top of the window.
				a.titleBand(bar)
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
							a.loadingFallback()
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
	})

	ui.AlertDialog(a.confirmDiscard, "放弃未保存的更改？",
		"草稿会丢失，~/.weeco/config.json 保持原样。",
		ui.AlertButton{Label: "继续编辑"},
		ui.AlertButton{Label: "放弃更改", Destructive: true, OnClick: a.discard},
	)

	ui.AlertDialog(a.closeRequest, "放弃未保存的更改？",
		"关闭后草稿会丢失，~/.weeco/config.json 保持原样。",
		ui.AlertButton{Label: "继续编辑", OnClick: a.cancelClose},
		ui.AlertButton{Label: "放弃更改并关闭", Destructive: true, OnClick: a.confirmClose},
	)
}

// loadingPane is the first frame for pages without a useful skeleton: the
// window is up, the probe is not.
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

// loadingFallback gives the overview its own list with a loading line on
// each check row; other pages keep the centered progress pane.
func (a *App) loadingFallback() {
	ui.DynamicOn(a.page.Get, func(page string) {
		switch page {
		case PageOverview:
			a.overviewLoading()
		case PageAgents:
			a.agentsLoading()
		default:
			a.loadingPane()
		}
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
		// The empty part of the toolbar drags the window, as the title bar
		// of a hidden-title-bar window does; controls keep their clicks.
		ui.Row().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()
		ui.DynamicOn(a.page.Get, func(page string) {
			switch page {
			case PageMembers:
				// Editing is in place; the page has no toolbar action except
				// the model catalog's loading or failure status.
				ui.Show(func() bool { return a.modelsStatusNotice() != "" }, func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						ui.Show(func() bool { return a.modelsLoading() }, func() {
							ui.Spinner().Style(s.Width(13), s.Height(13))
						})
						ui.Show(func() bool { return !a.modelsLoading() }, func() {
							ui.Icon(iconWarning).Style(
								s.Width(13), s.Height(13), s.TextColor(warningFg),
							)
						})
						ui.Text(func() string { return a.modelsStatusNotice() }).Style(
							captionStyle, s.TextColor(s.Palette.TextMuted),
							s.MaxWidth(420), s.SingleLine(true),
							s.Grow(1), s.MinWidth(0),
						).TooltipTruncated()
						ui.Show(func() bool { return a.modelsCanRefresh() }, func() {
							ui.Button("重新读取").Style(catalogRefreshButton, s.NoShrink(true)).OnClick(a.refreshModels)
						})
					})
				})
			case PageAbout:
				ui.Button("重新检测").Style(buttonStyle).Disabled(a.busy).OnClick(a.recheck)
			case PageAgents:
				a.agentsStatus()
				a.recheckButton()
			case PageOverview:
				a.overviewStatus()
				a.recheckButton()
			default:
				a.recheckButton()
			}
		})
	})
}

// recheckButton is the toolbar's one action: run the same probe again.
func (a *App) recheckButton() {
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

// titleBand reserves the native window controls on platforms that put them
// at the top right (Windows and most Linux desktops). It covers the content
// column only: the sidebar runs to the top of the window, and the toolbar
// below the band never runs under the buttons. macOS has no right-side
// controls, keeps its traffic lights over the sidebar, and gets no band.
func (a *App) titleBand(bar ui.Reader[ui.TitleBar]) {
	ui.Show(func() bool { return bar.Get().Right > 0 }, func() {
		ui.Row().Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			return s.Of(s.Width(s.Fill), s.Height(b.Height), s.Direction(s.Horizontal), s.Background(contentBG))
		})).Label("窗口标题栏").DragWindow()
	})
}

func (a *App) sidebar(bar ui.Reader[ui.TitleBar]) {
	ui.Column().Style(sidebarStyle).Children(func() {
		// With a hidden title bar the traffic lights sit over the sidebar
		// top; reserve their room and let it drag the window. When the
		// native controls are at the top right, titleBand already reserved
		// them, so the nav starts right below it instead of adding a second
		// toolbar-height gap.
		ui.Row().Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			h := b.Height
			if b.Right > 0 {
				h = 0
			}
			return s.Of(s.Width(s.Fill), s.Height(h))
		})).DragWindow()
		ui.Sidebar(a.page, func() {
			// Every sidebar label is two Chinese characters, so the column
			// keeps one rhythm. The accessible labels stay the full page
			// names for assistive technology and tests.
			ui.SidebarItem(PageOverview, iconOverview, "概览").Children(func() {
				ui.Show(func() bool { return len(overviewFindings(a.reportValue())) > 0 }, func() {
					ui.Badge(func() string { return fmt.Sprint(len(overviewFindings(a.reportValue()))) }).
						Style(badgeStyle, s.Background(warningBG), s.TextColor(warningFg))
				})
			})
			ui.SidebarItem(PageMembers, iconMembers, "成员").Label("成员配置").Children(func() {
				ui.Show(func() bool { return a.isDirty() }, func() {
					ui.Badge("未保存").Label("成员配置有未保存的更改").
						Style(badgeStyle, s.Background(warningBG), s.TextColor(warningFg))
				})
			})
			ui.SidebarItem(PageAgents, iconAgents, "集成").Label("Agent 集成")
			ui.SidebarItem(PageAbout, iconAbout, "关于")
		}).Label("页面").Style(s.Grow(1), s.Padding(12, 10), s.Background(s.Transparent))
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

// overviewFinding reports whether a finding belongs to the basic environment
// the overview owns. Agent CLIs, skill links, Herdr integrations and the
// active Herdr session belong to the Agent integration feature and are
// handled there, so the overview does not repeat them.
func overviewFinding(f app.Finding) bool {
	id := f.ID
	return !strings.HasPrefix(id, "agent.") &&
		!strings.HasPrefix(id, "skill.") &&
		!strings.HasPrefix(id, "skill-") &&
		!strings.HasPrefix(id, "herdr.integration.") &&
		!strings.HasPrefix(id, "herdr.session.") &&
		!strings.HasPrefix(id, "herdr.snapshot.")
}

func overviewFindings(rep app.Report) []app.Finding {
	out := make([]app.Finding, 0, len(rep.Findings))
	for _, f := range openFindings(rep) {
		if overviewFinding(f) {
			out = append(out, f)
		}
	}
	return out
}

func (a *App) saveBar() {
	ui.Row().Style(saveBarStyle).Children(func() {
		statusDot(tone{label: "未保存", fg: warningFg})
		ui.Text("有未保存的更改").Style(bodyStyle, s.FontWeight(s.Medium))
		ui.Show(func() bool { return len(a.problems()) > 0 }, func() {
			ui.Text(func() string {
				return fmt.Sprintf("%d 处问题需修正", len(a.problems()))
			}).Style(captionStyle, s.TextColor(dangerFg))
		})
		ui.Spacer()
		ui.Button("放弃").Style(buttonStyle).OnClick(func() { a.confirmDiscard.Set(true) })
		ui.PrimaryButton("保存").Style(buttonStyle).
			Disabled(func() bool { return len(a.problems()) > 0 }).
			OnClick(a.save)
	})
}
