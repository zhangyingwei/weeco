package appui

import (
	"context"
	"fmt"
	"runtime"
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
	id            int
	level         string
	agent         *ui.Signal[string]   // display name, Claude / Codex / Pi / OMP
	model         *ui.Signal[string]   // "" or "默认" means the CLI's own default
	efforts       *ui.Signal[[]string] // levels the selected model lists, none first
	effort        *ui.Signal[int]      // index in efforts, or -1 when invalidEffort holds an unsupported loaded value
	invalidEffort *ui.Signal[string]   // unsupported effort loaded from disk; cleared once a valid choice is picked
}

type levelState struct {
	name string
	rows *ui.Signal[[]*candidateState]
}

// employeeState is one row of the designated-employee list: the built-in
// artist or a custom employee. Agent, model and effort reuse candidateState
// so an employee row shares the candidate controls.
type employeeState struct {
	id          int
	builtin     *ui.Signal[string]
	name        *ui.Signal[string]
	description *ui.Signal[string]
	open        *ui.Signal[bool]
	cand        *candidateState
}

type agentState struct {
	id        string
	report    *ui.Signal[app.AgentReport]
	enabled   *ui.Signal[bool]   // switch state: the weeco skill is linked
	busy      *ui.Signal[bool]   // an enable/disable request is running
	err       *ui.Signal[string] // Chinese summary shown in the row
	errDetail *ui.Signal[string] // original error, kept for the tooltip/copy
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
	ErrDetail      string
}

// App is one window's state and view. Signals outlive a page: switching
// pages disposes its elements, not the draft the user was editing.
type App struct {
	svc app.Services

	page      *ui.Signal[string]
	report    *ui.Signal[app.Report]
	detectErr *ui.Signal[string]
	// detectErrDetail, cfgErrDetail and saveErrDetail keep the original
	// error for the tooltip/copy evidence; the row text stays Chinese.
	detectErrDetail *ui.Signal[string]
	detecting       bool
	detectStop      context.CancelFunc
	started         bool
	busy            *ui.Signal[bool]
	levels          []*levelState
	employees       *ui.Signal[[]*employeeState]
	levelTab        *ui.Signal[int]
	dragSource      *ui.Signal[int]
	dropMark        *ui.Signal[dropMark]
	nextID          int
	cfgPath         *ui.Signal[string]
	saved           *ui.Signal[app.Config]
	cfgErr          *ui.Signal[string]
	cfgErrDetail    *ui.Signal[string]
	saveErr         *ui.Signal[string]
	saveErrDetail   *ui.Signal[string]
	// histBase is the configuration as of the last undo step, and the two
	// stacks hold snapshots for ⌘Z / ⇧⌘Z. Edits apply and persist at once,
	// so the history exists only to take one back.
	histBase  app.Config
	undoStack []app.Config
	redoStack []app.Config

	// copied names the control whose clipboard write just succeeded, so one
	// button can say 已复制 in place for a moment instead of a window toast.
	copied *ui.Signal[string]
	// expanded is the overview check whose inline details are open.
	expanded *ui.Signal[string]
	// diagnosticsOpen says the readiness strip's diagnostics card is shown;
	// quickStartOpen says the three-act canvas is unfolded.
	diagnosticsOpen *ui.Signal[bool]
	quickStartOpen  *ui.Signal[bool]
	// agentFilter, agentSearch and missingOpen are the integrations page's
	// own view state: a filter, a live search, and whether the uninstalled
	// group is open. None of it reaches the configuration.
	agentFilter *ui.Signal[string]
	agentSearch *ui.Signal[string]
	missingOpen *ui.Signal[bool]
	// focusSearch focuses the integrations page's search field; the page
	// rewrites it on every build and ⌘F calls it only on that page.
	focusSearch func()
	// scrolls keeps where each page was scrolled, for the toolbar's
	// separator and for coming back to a page where it was left.
	scrolls map[string]*ui.ScrollState

	models       *ui.Signal[app.ModelCatalog]
	modelsKey    *ui.Signal[int]
	modelsRev    *ui.Signal[int]
	modelsBusy   *ui.Signal[bool]
	modelsLoaded *ui.Signal[bool]
	modelsAsync  *ui.Async[app.ModelCatalog]

	agents []*agentState

	update     *ui.Signal[app.UpdateResult]
	updateErr  *ui.Signal[string]
	updateBusy *ui.Signal[bool]

	agentOp  *ui.Signal[agentOp]
	agentOps *ui.Async[agentOpResult]
	agentRev int

	onStateChange func(WindowState)
}

// WindowState is the subset of window state the desktop shell reflects in
// native chrome: window title, document-edited indicator, and menu items.
type WindowState struct {
	Page             string
	Title            string
	HasPendingErrors bool
	CanUndo          bool
	CanRedo          bool
}

// New builds the app's state from the stored configuration. Detection starts
// as the window opens, on ui.NewAsync, so a slow Herdr or Agent probe never
// blocks the main thread.
func New(svc app.Services) *App {
	a := &App{
		svc:             svc,
		page:            ui.NewSignal(PageOverview),
		report:          ui.NewSignalFunc(app.Report{}, nil),
		detectErr:       ui.NewSignal(""),
		detectErrDetail: ui.NewSignal(""),
		busy:            ui.NewSignal(true),
		employees:       ui.NewSignalFunc[[]*employeeState](nil, employeesEqual),
		levelTab:        ui.NewSignal(levelTabIndex(app.DefaultLevel)),
		dragSource:      ui.NewSignal(0),
		dropMark:        ui.NewSignal(dropMark{}),
		cfgPath:         ui.NewSignal(""),
		saved:           ui.NewSignalFunc(app.Config{}, app.Config.Equal),
		cfgErr:          ui.NewSignal(""),
		cfgErrDetail:    ui.NewSignal(""),
		saveErr:         ui.NewSignal(""),
		saveErrDetail:   ui.NewSignal(""),
		copied:          ui.NewSignal(""),
		expanded:        ui.NewSignal(""),
		diagnosticsOpen: ui.NewSignal(true),
		quickStartOpen:  ui.NewSignal(true),
		agentFilter:     ui.NewSignal(agentFilterAll),
		agentSearch:     ui.NewSignal(""),
		missingOpen:     ui.NewSignal(true),
		scrolls:         map[string]*ui.ScrollState{},
		models:          ui.NewSignalFunc(app.ModelCatalog{}, modelCatalogEqual),
		modelsKey:       ui.NewSignal(0),
		modelsRev:       ui.NewSignal(0),
		modelsBusy:      ui.NewSignal(true),
		modelsLoaded:    ui.NewSignal(false),
		update:          ui.NewSignalFunc(app.UpdateResult{}, nil),
		updateErr:       ui.NewSignal(""),
		updateBusy:      ui.NewSignal(false),
		agentOp:         ui.NewSignal(agentOp{}),
	}
	for _, page := range []string{PageOverview, PageMembers, PageAgents, PageAbout} {
		a.scrolls[page] = ui.NewScrollState()
	}

	// Agent rows exist before the first report so linking has signals to
	// write when it lands.
	a.setReport(app.Report{})

	cfg, path, err := svc.Config.Load()
	if err != nil {
		a.cfgErr.Set("读取配置失败；当前显示内置默认值。请检查配置文件权限与格式，修复后重新打开 App。")
		a.cfgErrDetail.Set(err.Error())
		cfg = svc.Config.Defaults()
	}
	a.cfgPath.Set(path)
	if svc.Models == nil {
		a.modelsLoaded.Set(true)
		a.modelsBusy.Set(false)
	}
	cfg = fillLevels(cfg.Normalize())
	a.setSaved(cfg)
	a.setDraft(cfg)
	a.histBase = a.draftPeek()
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
	known := make(map[string]bool, len(a.agents))
	for _, st := range a.agents {
		known[st.id] = true
	}
	if len(a.agents) == 0 {
		for _, id := range app.AgentIDs {
			ar, _ := rep.Agent(id)
			a.agents = append(a.agents, newAgentState(id, ar))
			known[id] = true
		}
	}
	// A report may name Agents this build did not know when the window
	// opened. The list follows the detection, so a newer CLI's Agent appears
	// as soon as the probe finds it instead of being dropped.
	for _, ar := range rep.Agents {
		if ar.ID == "" || known[ar.ID] {
			continue
		}
		a.agents = append(a.agents, newAgentState(ar.ID, ar))
		known[ar.ID] = true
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

func newAgentState(id string, ar app.AgentReport) *agentState {
	return &agentState{
		id:        id,
		report:    ui.NewSignalFunc(ar, nil),
		enabled:   ui.NewSignal(agentReady(ar)),
		busy:      ui.NewSignal(false),
		err:       ui.NewSignal(""),
		errDetail: ui.NewSignal(""),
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
	// Employees are a ui.For list, so a restored snapshot rebuilds the rows.
	// An expanded row stays expanded in place, which keeps an undo from
	// folding the editor the user is looking at.
	prev := a.employees.Peek()
	list := make([]*employeeState, 0, len(cfg.Employees))
	for i, e := range cfg.Employees {
		st := a.newEmployee(e)
		if i < len(prev) && prev[i].open.Peek() {
			st.open.Set(true)
		}
		list = append(list, st)
	}
	a.employees.Set(list)
}

// newEmployee builds one employee row from the configuration.
func (a *App) newEmployee(e app.Employee) *employeeState {
	cand := a.newCandidate(app.EmployeeScope, app.Candidate{
		Agent: e.Agent, Model: e.Model, Effort: e.Effort,
	})
	return &employeeState{
		id:          cand.id,
		builtin:     ui.NewSignal(strings.TrimSpace(e.Builtin)),
		name:        ui.NewSignal(strings.TrimSpace(e.Name)),
		description: ui.NewSignal(strings.TrimSpace(e.Description)),
		open:        ui.NewSignal(false),
		cand:        cand,
	}
}

func employeesEqual(x, y []*employeeState) bool {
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

func employeeValue(st *employeeState) app.Employee {
	return app.Employee{
		Builtin:     st.builtin.Get(),
		Name:        st.name.Get(),
		Description: st.description.Get(),
		Agent:       app.AgentID(st.cand.agent.Get()),
		Model:       strings.TrimSpace(st.cand.model.Get()),
		Effort:      currentEffortReactive(st.cand),
	}
}

func employeeValuePeek(st *employeeState) app.Employee {
	return app.Employee{
		Builtin:     st.builtin.Peek(),
		Name:        st.name.Peek(),
		Description: st.description.Peek(),
		Agent:       app.AgentID(st.cand.agent.Peek()),
		Model:       strings.TrimSpace(st.cand.model.Peek()),
		Effort:      currentEffort(st.cand),
	}
}

func (a *App) newCandidate(level string, c app.Candidate) *candidateState {
	a.nextID++
	efforts := baseEfforts(c.Effort)
	row := &candidateState{
		id:            a.nextID,
		level:         level,
		agent:         ui.NewSignal(app.AgentLabel(c.Agent)),
		model:         ui.NewSignal(strings.TrimSpace(c.Model)),
		efforts:       ui.NewSignalFunc(efforts, sameChoices),
		effort:        ui.NewSignal(effortIndex(efforts, c.Effort)),
		invalidEffort: ui.NewSignal(""),
	}
	a.syncEfforts(row, false)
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

// draft reads every editable field as the configuration it would save. It
// subscribes, so view bindings that show the draft follow an edit.
func (a *App) draft() app.Config {
	out := app.Config{Levels: make(map[string][]app.Candidate, len(app.LevelNames))}
	for _, level := range a.levels {
		var candidates []app.Candidate
		for _, row := range level.rows.Get() {
			candidates = append(candidates, candidateValue(row))
		}
		out.Levels[level.name] = candidates
	}
	for _, st := range a.employees.Get() {
		out.Employees = append(out.Employees, employeeValue(st))
	}
	return out.Normalize()
}

// draftPeek is draft for a place that is not a binding: an edit handler, a
// state snapshot, or a test. Reading outside a binding without subscribing
// is what keeps those reads from waking the view they do not feed.
func (a *App) draftPeek() app.Config {
	out := app.Config{Levels: make(map[string][]app.Candidate, len(app.LevelNames))}
	for _, level := range a.levels {
		var candidates []app.Candidate
		for _, row := range level.rows.Peek() {
			candidates = append(candidates, candidateValuePeek(row))
		}
		out.Levels[level.name] = candidates
	}
	for _, st := range a.employees.Peek() {
		out.Employees = append(out.Employees, employeeValuePeek(st))
	}
	return out.Normalize()
}

func candidateValuePeek(row *candidateState) app.Candidate {
	return app.Candidate{
		Agent:  app.AgentID(row.agent.Peek()),
		Model:  strings.TrimSpace(row.model.Peek()),
		Effort: currentEffort(row),
	}
}

func candidateValue(row *candidateState) app.Candidate {
	return app.Candidate{
		Agent:  app.AgentID(row.agent.Get()),
		Model:  strings.TrimSpace(row.model.Get()),
		Effort: currentEffortReactive(row),
	}
}

func (a *App) isDirty() bool {
	return !a.draftPeek().Equal(a.saved.Peek().Normalize())
}

func (a *App) problems() []app.Problem {
	cfg := a.draft()
	catalog := a.models.Get()
	problems := a.svc.Config.Validate(cfg)
	return append(problems, app.ValidateEfforts(cfg, catalog)...)
}

// problemsPeek is problems for event handlers, state snapshots and tests.
func (a *App) problemsPeek() []app.Problem {
	cfg := a.draftPeek()
	catalog := a.models.Peek()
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
	return pageTitleFor(a.page.Get())
}

func pageTitleFor(page string) string {
	switch page {
	case PageMembers:
		return "成员"
	case PageAgents:
		return "集成"
	case PageAbout:
		return "关于"
	}
	return "概览"
}

// Page returns the current page ID without subscribing a signal tracker.
func (a *App) Page() string { return a.page.Peek() }

// PageTitle returns the current page display title without subscribing.
func (a *App) PageTitle() string { return pageTitleFor(a.page.Peek()) }

// Recheck triggers a fresh environment and model catalog detection.
func (a *App) Recheck() { a.recheck() }

// Undo reverses the last member configuration edit when available on the
// Members page. Pressing ⌘Z on Overview, Agents or About never mutates or
// writes ~/.weeco/config.json behind the user's back.
func (a *App) Undo() {
	if a.page.Peek() != PageMembers || len(a.undoStack) == 0 {
		return
	}
	cur := a.draftPeek()
	target := a.undoStack[len(a.undoStack)-1]
	a.undoStack = a.undoStack[:len(a.undoStack)-1]
	a.pushRedo(cur)
	a.restoreDraft(target)
}

// Redo reapplies the last undone member configuration edit when available on
// the Members page.
func (a *App) Redo() {
	if a.page.Peek() != PageMembers || len(a.redoStack) == 0 {
		return
	}
	cur := a.draftPeek()
	target := a.redoStack[len(a.redoStack)-1]
	a.redoStack = a.redoStack[:len(a.redoStack)-1]
	a.pushUndo(cur)
	a.restoreDraft(target)
}

// CanUndo reports whether a member configuration edit can be undone on the
// current page.
func (a *App) CanUndo() bool { return a.page.Peek() == PageMembers && len(a.undoStack) > 0 }

// CanRedo reports whether a member configuration edit can be redone on the
// current page.
func (a *App) CanRedo() bool { return a.page.Peek() == PageMembers && len(a.redoStack) > 0 }

const maxHistory = 50

func (a *App) pushUndo(cfg app.Config) {
	a.undoStack = append(a.undoStack, cfg)
	if len(a.undoStack) > maxHistory {
		a.undoStack = a.undoStack[len(a.undoStack)-maxHistory:]
	}
}

func (a *App) pushRedo(cfg app.Config) {
	a.redoStack = append(a.redoStack, cfg)
	if len(a.redoStack) > maxHistory {
		a.redoStack = a.redoStack[len(a.redoStack)-maxHistory:]
	}
}

// restoreDraft puts a history snapshot back into the mounted editor and
// applies it the same way a user edit is applied: validate, then write the
// file when the configuration is valid and differs from it.
func (a *App) restoreDraft(cfg app.Config) {
	a.setDraft(cfg)
	a.histBase = a.draftPeek()
	a.persist()
	a.emitState()
}

// settleEdit closes one user edit: it records the previous configuration in
// the undo history, applies the new one to disk when it is valid, and tells
// the desktop shell what changed. Every member control calls it once, after
// it wrote its signals, so a whole interaction is one undo step.
func (a *App) settleEdit() {
	after := a.draftPeek()
	if len(a.problemsPeek()) > 0 {
		// An invalid draft is never a history step: it is not on disk, and
		// recording it would make one ⌘Z restore that illegal state. The next
		// valid edit records the last legal configuration as its undo step.
		a.emitState()
		return
	}
	if after.Equal(a.histBase) {
		a.emitState()
		return
	}
	a.pushUndo(a.histBase)
	a.histBase = after
	a.redoStack = nil
	a.persist()
	a.emitState()
}

// persist writes the current configuration when it is valid and differs
// from the file. An invalid configuration stays in the editor, red inline,
// and never reaches the disk; a write failure stays on the page with a
// retry until a later write succeeds.
func (a *App) persist() {
	if a.cfgErr.Peek() != "" {
		return
	}
	if len(a.problemsPeek()) > 0 {
		a.saveErr.Set("")
		a.saveErrDetail.Set("")
		return
	}
	cfg := a.draftPeek()
	if cfg.Equal(a.saved.Peek().Normalize()) {
		a.saveErr.Set("")
		a.saveErrDetail.Set("")
		return
	}
	if err := a.svc.Config.Save(cfg); err != nil {
		a.saveErr.Set("保存失败：无法写入配置文件；请检查 " + a.cfgPath.Peek() + " 的权限后重试。")
		a.saveErrDetail.Set(err.Error())
		return
	}
	a.saved.Set(cfg.Normalize())
	a.saveErr.Set("")
	a.saveErrDetail.Set("")
}

// retrySave is the retry action of the page's persistent save error.
func (a *App) retrySave() {
	a.persist()
	a.emitState()
}

// emitState tells the desktop shell when the window chrome must follow the
// app: the page title, the pending validation errors, or undo availability.
func (a *App) emitState() {
	if a.onStateChange != nil {
		a.onStateChange(a.State())
	}
}

// copyToClipboard writes text and lights the named control with 已复制 for
// a moment. There is no window-level toast for a copy.
func (a *App) copyToClipboard(key, text string) {
	ui.Current().WriteClipboard(text)
	a.copied.Set(key)
	ui.Current().After(1500*time.Millisecond, func() {
		if a.copied.Peek() == key {
			a.copied.Set("")
		}
	})
}

// revealPath shows a local file or directory in the platform's file
// manager, when the desktop shell provides that binding.
func (a *App) revealPath(path string) {
	if path == "" || a.svc.RevealPath == nil {
		return
	}
	_ = a.svc.RevealPath(path)
}

// scrollFor is one page's scroll position.
func (a *App) scrollFor(page string) *ui.ScrollState {
	if s := a.scrolls[page]; s != nil {
		return s
	}
	s := ui.NewScrollState()
	a.scrolls[page] = s
	return s
}

// checkOpen reports whether the overview check with id is expanded. It is
// read by bindings, so it subscribes to the expanded signal.
func (a *App) checkOpen(id string) bool { return a.expanded.Get() == id }

// toggleCheck expands a check and closes the one that was open.
func (a *App) toggleCheck(id string) {
	if a.expanded.Peek() == id {
		a.expanded.Set("")
		return
	}
	a.expanded.Set(id)
}

// State snapshots the window chrome state for the desktop shell.
func (a *App) State() WindowState {
	page := a.page.Peek()
	return WindowState{
		Page:             page,
		Title:            pageTitleFor(page),
		HasPendingErrors: len(a.problemsPeek()) > 0,
		CanUndo:          a.CanUndo(),
		CanRedo:          a.CanRedo(),
	}
}

// SetOnStateChange registers a callback fired when page, title, pending
// validation error state, or undo/redo availability changes.
func (a *App) SetOnStateChange(fn func(WindowState)) { a.onStateChange = fn }

// Report returns the last applied detection report without subscribing.
func (a *App) Report() app.Report { return a.report.Peek() }

// SetReport applies a detection report, as the screenshot tool does to show
// a specific failure state without changing the demo data.
func (a *App) SetReport(rep app.Report) { a.setReport(rep) }

// ReportTime is when the last applied detection ran, for tools that wait
// for the first frame with data.
func (a *App) ReportTime() time.Time { return a.report.Peek().GeneratedAt }

// ModelsLoaded reports whether the first model catalog has landed, for tools
// that wait for a stable frame before rendering or clicking a model menu.
func (a *App) ModelsLoaded() bool { return a.modelsLoaded.Peek() }

// SetPage shows a page. The screenshot tool and tests use it before the
// first frame; the sidebar writes the same signal.
func (a *App) SetPage(page string) {
	a.page.Set(page)
	a.emitState()
}

// navigate switches pages, and is called from click handlers.
func (a *App) navigate(page string) {
	if page == "" {
		return
	}
	a.page.Set(page)
	a.emitState()
}

// reportValue is the latest applied report. It follows the report signal,
// which the Watch in View fills from the async detection; pages never read the
// Async themselves, so an error boundary handles a failed probe once.
func (a *App) reportValue() app.Report { return a.report.Get() }

// reportPeek is the latest report without subscribing, for work built inside
// a branch or an edit handler.
func (a *App) reportPeek() app.Report { return a.report.Peek() }

// recheck asks for a new detection. The fetch runs off the main thread; the
// result is posted back, so the window never stops drawing while it runs.
func (a *App) recheck() {
	if a.busy.Peek() {
		return
	}
	a.startDetection()
	a.refreshModels()
}

// startDetection runs the environment probe in the background. Pages read
// the last applied report and detections never hold the render: Members and
// About show their local configuration and versions on the first frame.
func (a *App) startDetection() {
	if a.detecting {
		return
	}
	a.detecting = true
	a.busy.Set(true)
	a.detectErr.Set("")
	a.detectErrDetail.Set("")
	if a.detectStop != nil {
		a.detectStop()
	}
	ctx, stop := context.WithCancel(context.Background())
	a.detectStop = stop
	c := ui.Current()
	go func() {
		rep, err := a.svc.Detector.Detect(ctx)
		c.Post(func() {
			a.detecting = false
			a.busy.Set(false)
			if err != nil {
				a.detectErr.Set("环境检测未完成；请确认 Herdr 与各 Agent CLI 已安装并可运行，然后重试。")
				a.detectErrDetail.Set(err.Error())
				a.emitState()
				return
			}
			a.detectErr.Set("")
			a.detectErrDetail.Set("")
			a.setReport(rep)
			a.emitState()
		})
	}()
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

func (a *App) addCandidate(level *levelState) {
	// Start with an Agent this machine can actually run. Before detection
	// lands the full list is available, so the first entry stays Claude.
	agent := "claude"
	if options := a.availableAgentOptions(); len(options) > 0 {
		agent = app.AgentID(options[0])
	}
	c := app.Candidate{Agent: agent, Model: "", Effort: app.DefaultEfforts[level.name]}
	row := a.newCandidate(level.name, c)
	a.syncEfforts(row, true)
	rows := append(append([]*candidateState(nil), level.rows.Peek()...), row)
	level.rows.Set(rows)
	a.settleEdit()
}

func (a *App) removeCandidate(level *levelState, id int) {
	rows := level.rows.Peek()
	if len(rows) <= 1 {
		return
	}
	out := make([]*candidateState, 0, len(rows)-1)
	for _, row := range rows {
		if row.id != id {
			out = append(out, row)
		}
	}
	level.rows.Set(out)
	a.settleEdit()
}

// addEmployee appends an empty custom employee and expands it. The empty
// name and description fail validation on purpose: nothing is written until
// the user fills both fields.
func (a *App) addEmployee() {
	agent := "claude"
	if options := a.availableAgentOptions(); len(options) > 0 {
		agent = app.AgentID(options[0])
	}
	st := a.newEmployee(app.Employee{Agent: agent, Effort: "none"})
	st.open.Set(true)
	list := append(append([]*employeeState(nil), a.employees.Peek()...), st)
	a.employees.Set(list)
	a.settleEdit()
}

// removeEmployee deletes a custom employee. The built-in artist has no delete.
func (a *App) removeEmployee(st *employeeState) {
	if st == nil || st.builtin.Peek() != "" {
		return
	}
	list := make([]*employeeState, 0, len(a.employees.Peek()))
	for _, row := range a.employees.Peek() {
		if row.id != st.id {
			list = append(list, row)
		}
	}
	a.employees.Set(list)
	a.settleEdit()
}

// toggleEmployee expands or folds one employee row in place.
func (a *App) toggleEmployee(st *employeeState) { st.open.Set(!st.open.Peek()) }

// commitEmployeeText trims the two text fields and applies them once, as
// Enter or blur closes the edit; typing itself never writes the file.
func (a *App) commitEmployeeText(st *employeeState) {
	st.name.Set(strings.TrimSpace(st.name.Peek()))
	st.description.Set(strings.TrimSpace(st.description.Peek()))
	if st.builtin.Peek() == app.BuiltinArtist && st.description.Peek() == "" {
		// The CLI fills the built-in artist's description with this default;
		// show it here too so the editor and the saved file agree.
		st.description.Set(app.DefaultArtistDescription)
	}
	a.settleEdit()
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
		a.settleEdit()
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
	a.settleEdit()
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
	a.requestAgent(st, st.enabled.Peek())
}

// requestAgent applies one enable or disable request, from the switch or a
// context menu. The switch keeps showing its previous state (with a spinner
// in the thumb) until the work succeeds, and is corrected on failure.
func (a *App) requestAgent(st *agentState, want bool) {
	if st.busy.Peek() {
		return
	}
	if st.enabled.Peek() != !want {
		st.enabled.Set(!want)
	}
	st.err.Set("")
	st.errDetail.Set("")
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
			res.Err, res.ErrDetail = agentOperationFailure(op.ID, "关闭", "技能链接", err)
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
			res.Err, res.ErrDetail = agentOperationFailure(op.ID, "启用", "weeco 技能", err)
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
			res.Err, res.ErrDetail = agentOperationFailure(op.ID, "安装", "Herdr integration", err)
			return res
		}
		integration := rep.HerdrIntegration
		integration.State = "current"
		res.Integration, res.HasIntegration = integration, true
	}
	return res
}

// agentOperationFailure puts the user's action and the next step first and
// keeps the original error for the row's tooltip and copy action.
func agentOperationFailure(id, verb, object string, err error) (string, string) {
	name := app.AgentLabel(id)
	summary := fmt.Sprintf("%s %s 的 %s 失败；请检查该技能目录与 ~/.herdr 的权限后重试。", verb, name, object)
	if object == "Herdr integration" {
		summary = fmt.Sprintf("%s %s 的 Herdr integration 失败；请确认 herdr 可用后重试。", verb, name)
	}
	return summary, err.Error()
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
		return
	}
	a.updateErr.Set("")
	a.update.Set(res)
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
	a.copyToClipboard("diagnostics", a.diagnostics())
}

// revealLabel is the platform's wording for showing an item in its file
// manager.
func revealLabel() string {
	switch runtime.GOOS {
	case "darwin":
		return "在 Finder 中显示"
	case "windows":
		return "在文件资源管理器中显示"
	default:
		return "在文件管理器中显示"
	}
}

func orDash(v string) string {
	if v == "" {
		return "—"
	}
	return v
}

// detailTooltip shows the original error when present and falls back to the
// Chinese summary. The row keeps the summary; the full error stays reachable
// through the tooltip (and a copy action where one exists).
func detailTooltip(summary, detail *ui.Signal[string]) func() string {
	return func() string {
		if text := detail.Get(); text != "" {
			return text
		}
		return summary.Get()
	}
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return "尚未检测"
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

// View makes the window: sidebar, toolbar, the page shown, and the async
// work that fills it. Detection never blocks the render: Members and About
// paint their local configuration on the first frame.
func (a *App) View() {
	c := ui.Current()
	c.SetThemes(newTheme(false), newTheme(true))
	// A window with a native material (macOS sidebar vibrancy, Windows Mica)
	// must let it show: the root goes transparent and the sidebar keeps only
	// a thin tint. Without a material the same surfaces stay solid.
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(contentBG)
	}))

	ui.Shortcut(ui.Cmd, ui.Key1, func() { a.navigate(PageOverview) })
	ui.Shortcut(ui.Cmd, ui.Key2, func() { a.navigate(PageMembers) })
	ui.Shortcut(ui.Cmd, ui.Key3, func() { a.navigate(PageAgents) })
	ui.Shortcut(ui.Cmd, ui.Key4, func() { a.navigate(PageAbout) })
	ui.Shortcut(ui.Cmd, ui.KeyR, a.recheck)
	ui.Shortcut(ui.Cmd, ui.KeyZ, a.Undo)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, a.Redo)
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		if a.page.Peek() == PageAgents && a.focusSearch != nil {
			a.focusSearch()
		}
	})

	if !a.started {
		a.started = true
		// Detection runs as a posted handler, so the first frame is laid
		// out before the probe's goroutine starts.
		c.Post(a.startDetection)
	}
	ui.OnCleanup(func() {
		if a.detectStop != nil {
			a.detectStop()
		}
	})

	// Model catalogs are an independent async question: a slow CLI must not
	// hold any page, and its failure is shown per Agent.
	a.modelsAsync = ui.NewAsync(func() int { return a.modelsKey.Get() },
		func(ctx context.Context, _ int) (app.ModelCatalog, error) {
			if a.svc.Models == nil {
				return app.ModelCatalog{}, nil
			}
			catalog, err := a.svc.Models.Catalogs(ctx)
			if err != nil {
				return app.ModelCatalog{Error: "无法读取模型目录；请确认对应 Agent CLI 已安装并可运行，然后点击「重新读取」。原始错误：" + err.Error()}, nil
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
			a.emitState()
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
			if res.Err != "" {
				st.err.Set(res.Err)
				st.errDetail.Set(res.ErrDetail)
				st.enabled.Set(!res.Want)
				a.emitState()
				return
			}
			st.err.Set("")
			st.errDetail.Set("")
			st.enabled.Set(res.Want)
			a.emitState()
		}, nil)

	bar := c.TitleBar()
	ui.Column().Style(appColumnStyle).Label("Weeco").Children(func() {
		// Windows and most Linux desktops put the caption buttons at the
		// top right. The title band then runs above both columns, so the
		// sidebar and the content start on the same line.
		a.titleBand(bar, vibrant)
		ui.Row().Style(appStyle).Children(func() {
			a.sidebar(bar, vibrant)
			ui.Column().Style(mainStyle).Children(func() {
				a.toolbar()
				ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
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
	})
}

// pageWrap fills the space below the toolbar and scrolls one page.
var pageWrap = s.Of(
	s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical),
	pageEnter,
)

// toolbar is the shared top line: the page title on the left, a drag region,
// and the transient state that belongs to the window. A hairline appears
// under it only while the page is scrolled, so the content has a boundary.
func (a *App) toolbar() {
	active := ui.Current().WindowActive()
	size := ui.Current().Size()
	ui.Row().Style(
		headerBar,
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			if size.Get().Width < 820 {
				return s.Padding(0, 20)
			}
			return s.Padding(0, 28)
		}),
		s.BorderWidth(0, 0, 1, 0),
		s.Dynamic(func() s.Attr {
			if a.scrollFor(a.page.Get()).Y() > 0 {
				return s.BorderColor(separator)
			}
			return s.BorderColor(s.Transparent)
		}),
	).DragWindow().Children(func() {
		// The title and right-side status share the content column's own
		// width and edges, so 700, 1024 and 1440 all line up with the cards.
		ui.Row().Style(
			innerMax, s.Height(s.Fill),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		).Children(func() {
			ui.Text(func() string { return a.pageTitle() }).Style(
				pageTitleStyle,
				s.Dynamic(func() s.Attr {
					if active.Get() {
						return s.TextColor(s.Palette.Text)
					}
					return s.TextColor(mutedFg)
				}),
			)
			// The empty part of the toolbar drags the window, as the title
			// bar of a hidden-title-bar window does; controls keep their
			// clicks.
			ui.Row().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()
			ui.Show(func() bool { return len(a.problems()) > 0 }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.NoShrink(true), s.Background(dangerFg))
					ui.Text(func() string {
						return fmt.Sprintf("%d 处问题未落盘", len(a.problems()))
					}).Style(captionStyle, s.TextColor(dangerFg), s.NoShrink(true))
					ui.Row().Style(s.Width(8), s.Height(1))
				})
			})
			ui.DynamicOn(a.page.Get, func(page string) {
				// The model catalog's transient loading or failure belongs
				// to the window rather than to one group on the Members page.
				if page != PageMembers {
					return
				}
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
			})
		})
	})
}

// titleBand reserves the native window controls on platforms that put them
// at the top right (Windows and most Linux desktops). It runs the full
// window width above both columns: its left segment is the sidebar's own
// surface with the app mark, and its right segment clears the caption
// buttons. macOS has no right-side controls, keeps its traffic lights over
// the sidebar, and gets no band.
func (a *App) titleBand(bar ui.Reader[ui.TitleBar], vibrant ui.Reader[bool]) {
	active := ui.Current().WindowActive()
	ui.Show(func() bool { return bar.Get().Right > 0 }, func() {
		ui.Row().Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			return s.Of(s.Width(s.Fill), s.Height(b.Height), s.Direction(s.Horizontal), s.Background(contentBG))
		})).Label("窗口标题栏").DragWindow().Children(func() {
			ui.Row().Style(
				s.Width(sidebarWidth), s.Height(s.Fill), s.Direction(s.Horizontal),
				s.Align(s.Center), s.Gap(7), s.Padding(0, 14),
				s.Dynamic(func() s.Attr {
					if vibrant.Get() {
						return s.Background(sidebarBG)
					}
					return s.Background(sidebarSolid)
				}),
				s.BorderWidth(0, 1, 0, 0), s.BorderColor(separator),
				s.NoShrink(true),
			).Children(func() {
				ui.Icon(brandMark).Style(
					s.Width(16), s.Height(16), s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						if active.Get() {
							return s.TextColor(s.Palette.Text)
						}
						return s.TextColor(mutedFg)
					}),
				)
				ui.Text("Weeco").Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.NoWrap(true),
					s.Dynamic(func() s.Attr {
						if active.Get() {
							return s.TextColor(s.Palette.Text)
						}
						return s.TextColor(mutedFg)
					}),
				)
			}).DragWindow()
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()
		})
	})
}

func (a *App) sidebar(bar ui.Reader[ui.TitleBar], vibrant ui.Reader[bool]) {
	active := ui.Current().WindowActive()
	ui.Column().Style(sidebarStyle, s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(sidebarBG)
		}
		return s.Background(sidebarSolid)
	})).Children(func() {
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
			ui.SidebarItem(PageOverview, iconOverview, "概览").Children(func() {
				ui.Show(func() bool { return len(overviewFindings(a.reportValue())) > 0 }, func() {
					ui.Badge(func() string { return fmt.Sprint(len(overviewFindings(a.reportValue()))) }).
						Style(badgeStyle, s.Background(warningBG), s.TextColor(warningFg))
				})
			})
			ui.SidebarItem(PageMembers, iconMembers, "成员")
			ui.SidebarItem(PageAgents, iconAgents, "集成")
			ui.SidebarItem(PageAbout, iconAbout, "关于")
		}).Label("页面").
			Style(s.Grow(1), s.Padding(12, 10), s.Background(s.Transparent), s.Dynamic(func() s.Attr {
				if active.Get() {
					return s.Opacity(1)
				}
				return s.Opacity(0.68)
			})).
			OnChange(a.emitState)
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
