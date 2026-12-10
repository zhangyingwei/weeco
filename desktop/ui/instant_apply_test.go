package appui

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// TestMembersEditAppliesImmediately checks the core interaction change:
// a valid edit is written at once, with no save bar and no ⌘S.
func TestMembersEditAppliesImmediately(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")

	if m.Saves() != 1 {
		t.Fatalf("saves = %d, want 1 for one valid edit", m.Saves())
	}
	if got := m.Config().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("saved mid effort = %q, want high", got)
	}
	if !a.CanUndo() {
		t.Error("a change is not undoable")
	}
	if a.isDirty() {
		t.Error("draft still differs from the saved file after an instant apply")
	}
	if tt.HasText("有未保存的更改") || tt.HasText("保存") {
		t.Errorf("legacy save UI still shows; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestMembersInvalidEditNeverReachesDisk checks that an invalid edit stays
// in the editor, red, and that fixing it applies automatically.
func TestMembersInvalidEditNeverReachesDisk(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "添加备选")
	if m.Saves() != 1 {
		t.Fatalf("saves after a valid add = %d, want 1", m.Saves())
	}
	click(t, tt, "添加备选")
	if len(a.problemsPeek()) == 0 {
		t.Fatal("duplicate candidates were not rejected")
	}
	if m.Saves() != 1 {
		t.Errorf("invalid configuration was written: saves = %d", m.Saves())
	}
	if !a.State().HasPendingErrors {
		t.Error("window state does not report the pending errors")
	}
	if !tt.HasText("1 处问题未落盘") {
		t.Errorf("toolbar does not state the unpersisted problem; texts %q", tt.Texts())
	}
	if got := len(m.Config().Levels["mid"]); got != 2 {
		t.Errorf("file has %d mid candidates, want the last valid 2", got)
	}

	// Fixing the duplicate applies the fixed configuration at once. Two
	// deletions are needed: one duplicate is already what the file holds.
	click(t, tt, "候选 3 删除")
	click(t, tt, "候选 2 删除")
	if len(a.problemsPeek()) != 0 {
		t.Fatalf("problems after fixing: %+v", a.problemsPeek())
	}
	if m.Saves() != 2 {
		t.Errorf("saves after the fix = %d, want 2", m.Saves())
	}
	if got := len(m.Config().Levels["mid"]); got != 1 {
		t.Errorf("file has %d mid candidates after the fix, want 1", got)
	}
	if a.State().HasPendingErrors {
		t.Error("window state still reports pending errors after the fix")
	}
	noUntracked(t, tt)
}

// TestMembersUndoRedoApplies checks ⌘Z and ⇧⌘Z: the snapshot comes back
// into the editor and is written the same way a normal edit is.
func TestMembersUndoRedoApplies(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if got := a.draftPeek().Levels["mid"][0].Effort; got != "high" {
		t.Fatalf("effort = %q, want high", got)
	}

	tt.Key(ui.Cmd, ui.KeyZ)
	if got := a.draftPeek().Levels["mid"][0].Effort; got != "medium" {
		t.Fatalf("effort after undo = %q, want medium", got)
	}
	if got := m.Config().Levels["mid"][0].Effort; got != "medium" {
		t.Errorf("file after undo = %q, want medium", got)
	}
	if !a.CanRedo() {
		t.Error("undo did not leave a redo step")
	}

	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if got := a.draftPeek().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("effort after redo = %q, want high", got)
	}
	if got := m.Config().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("file after redo = %q, want high", got)
	}
	if m.Saves() != 3 {
		t.Errorf("saves = %d, want edit, undo and redo each written", m.Saves())
	}
	noUntracked(t, tt)
}

// TestUndoRedoIgnoredOutsideMembersPage ensures pressing ⌘Z or ⇧⌘Z on Overview,
// Agents or About never silently mutates or writes member configuration.
func TestUndoRedoIgnoredOutsideMembersPage(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if m.Saves() != 1 || m.Config().Levels["mid"][0].Effort != "high" {
		t.Fatalf("setup failed: saves=%d effort=%q", m.Saves(), m.Config().Levels["mid"][0].Effort)
	}

	for _, page := range []string{"关于", "概览", "集成"} {
		click(t, tt, page)
		if a.CanUndo() {
			t.Errorf("on %s: CanUndo = true, want false", page)
		}
		tt.Key(ui.Cmd, ui.KeyZ)
		if m.Saves() != 1 {
			t.Fatalf("on %s: ⌘Z wrote config (saves = %d)", page, m.Saves())
		}
		if got := m.Config().Levels["mid"][0].Effort; got != "high" {
			t.Fatalf("on %s: ⌘Z changed effort to %q, want high", page, got)
		}
	}

	// Returning to Members restores undo/redo availability.
	click(t, tt, "成员")
	if !a.CanUndo() {
		t.Fatal("returning to Members lost undo history")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := m.Config().Levels["mid"][0].Effort; got != "medium" {
		t.Fatalf("effort after undo on Members = %q, want medium", got)
	}
	// Redo is also ignored outside Members.
	click(t, tt, "关于")
	if a.CanRedo() {
		t.Error("on About: CanRedo = true, want false")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if got := m.Config().Levels["mid"][0].Effort; got != "medium" {
		t.Fatalf("on About: ⇧⌘Z changed effort to %q, want medium", got)
	}
	noUntracked(t, tt)
}

// TestStateChangesReachTheShell registers the callback the desktop shell
// uses for its window title and document-edited dot.
func TestStateChangesReachTheShell(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	var last WindowState
	calls := 0
	a.SetOnStateChange(func(st WindowState) {
		last = st
		calls++
	})

	click(t, tt, "成员")
	if calls == 0 || last.Page != PageMembers || last.Title != "成员" {
		t.Fatalf("page change did not reach the shell: %+v (%d calls)", last, calls)
	}
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if !last.CanUndo {
		t.Errorf("state after an edit reports CanUndo=false: %+v", last)
	}
	click(t, tt, "添加备选")
	click(t, tt, "添加备选")
	if !last.HasPendingErrors {
		t.Errorf("state after an invalid edit reports no pending errors: %+v", last)
	}
	noUntracked(t, tt)
}

// TestShortcutPagesSwitch checks ⌘1–⌘4.
func TestShortcutPagesSwitch(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	for _, c := range []struct {
		key  ui.Key
		page string
	}{
		{ui.Key2, PageMembers},
		{ui.Key3, PageAgents},
		{ui.Key4, PageAbout},
		{ui.Key1, PageOverview},
	} {
		tt.Key(ui.Cmd, c.key)
		if got := a.Page(); got != c.page {
			t.Fatalf("⌘%d opened %q, want %q", int(c.key-ui.Key1)+1, got, c.page)
		}
	}
	noUntracked(t, tt)
}

// TestDetectionDoesNotBlockLocalPages holds the probe open and checks that
// Members and About still paint their local data on the first frame.
func TestDetectionDoesNotBlockLocalPages(t *testing.T) {
	m := app.NewMock()
	gate := make(chan struct{})
	m.SetDetectGate(gate)
	a := New(m.Services())
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	tt.Frame()
	defer close(gate)

	click(t, tt, "成员")
	for _, text := range []string{"等级梯队", "思考强度", "添加备选"} {
		if !tt.HasText(text) {
			t.Errorf("members page blocked by detection: missing %q; texts %q", text, tt.Texts())
		}
	}
	click(t, tt, "关于")
	for _, text := range []string{"0.12.3", "~/.weeco/bin/weeco"} {
		if !tt.HasText(text) {
			t.Errorf("about page blocked by detection: missing %q; texts %q", text, tt.Texts())
		}
	}
	noUntracked(t, tt)
}

// TestOverviewProblemExpandsInline checks the disclosure: the full detail
// and the fix command are in the row, not in a tooltip.
func TestOverviewProblemExpandsInline(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	// The demo environment's basic checks pass; give the Herdr check a real
	// failure with a detail and a copyable command.
	rep := a.report.Peek()
	rep.Herdr.Installed = false
	rep.Herdr.ServerRunning = false
	rep.Findings = append(rep.Findings, app.Finding{
		ID: "herdr.not_installed", Severity: app.SeverityBlocker,
		Title:   "未安装 Herdr",
		Summary: "GUI PATH 与登录 shell 均未找到 herdr。",
		Detail:  "更新后需要重新启动 Codex 的会话，正在运行的团队不会自动恢复。",
		Evidence: []string{
			"herdr --version → command not found",
		},
		Actions: []app.Action{
			{Kind: app.ActionCopy, Label: "复制命令", Value: "herdr integration install codex"},
			{Kind: app.ActionRecheck, Label: "重新检测"},
		},
	})
	a.setReport(rep)
	tt.Frame()

	// A blocked strip unfolds its diagnostics at once.
	detail := "更新后需要重新启动 Codex 的会话，正在运行的团队不会自动恢复。"
	if !tt.HasText(detail) {
		t.Fatalf("diagnostics missing; texts %q", tt.Texts())
	}
	if !tt.HasText("herdr integration install codex") {
		t.Errorf("fix command missing from the diagnostics; texts %q", tt.Texts())
	}
	if n := countExactTexts(tt.Texts(), "GUI PATH 与登录 shell 均未找到 herdr。"); n != 1 {
		t.Errorf("the diagnostics shows the summary %d times, want once; texts %q", n, tt.Texts())
	}
	if _, ok := tt.Find("复制修复命令"); !ok {
		t.Errorf("fix command has no copy action")
	}
	click(t, tt, "1 项需要处理，收起诊断")
	tt.Frame()
	if tt.HasText(detail) {
		t.Errorf("detail still shows after collapsing; texts %q", tt.Texts())
	}
	click(t, tt, "1 项需要处理，展开诊断")
	tt.Frame()
	if !tt.HasText(detail) {
		t.Errorf("detail did not return after expanding; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAboutPathsRevealAndCopy(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "关于")

	tt.RightClick("复制可执行文件路径")
	if err := tt.ChooseMenuItem("复制路径"); err != nil {
		t.Fatalf("copy path menu: %v (menu %q)", err, tt.Menu())
	}
	if got := tt.Clipboard(); got != "~/.weeco/bin/weeco" {
		t.Errorf("clipboard = %q, want the raw CLI path", got)
	}

	tt.RightClick("在 Finder 中显示 可执行文件")
	if err := tt.ChooseMenuItem("在 Finder 中显示"); err != nil {
		t.Fatalf("reveal menu: %v (menu %q)", err, tt.Menu())
	}
	if got := m.RevealedPaths(); len(got) == 0 || got[0] != "~/.weeco/bin/weeco" {
		t.Errorf("revealed paths = %q, want the CLI path", got)
	}
	noUntracked(t, tt)
}

func TestAgentsContextMenuRevealsSkill(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "集成")

	before := m.RevealCalls()
	tt.RightClick("Pi")
	if err := tt.ChooseMenuItem(revealLabel() + "技能目录"); err != nil {
		t.Fatalf("reveal skill menu: %v (menu %q)", err, tt.Menu())
	}
	if m.RevealCalls() != before+1 {
		t.Errorf("reveal calls = %d, want %d", m.RevealCalls(), before+1)
	}

	tt.RightClick("Pi")
	if err := tt.ChooseMenuItem("复制技能路径"); err != nil {
		t.Fatalf("copy skill path menu: %v (menu %q)", err, tt.Menu())
	}
	if got := tt.Clipboard(); got != "~/.pi/agent/skills/weeco" {
		t.Errorf("clipboard = %q, want the Pi skill path", got)
	}
	noUntracked(t, tt)
}

// TestOverviewContextMenuCoversFixes checks the failing check's native
// context menu: disclosure, error detail, fix command and recheck.
func TestOverviewContextMenuCoversFixes(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	rep := a.report.Peek()
	rep.Findings = append(rep.Findings, app.Finding{
		ID: "herdr.not_installed", Severity: app.SeverityBlocker,
		Title: "未安装 Herdr", Summary: "找不到 herdr。",
		Actions: []app.Action{
			{Kind: app.ActionCopy, Label: "复制命令", Value: "herdr integration install codex"},
		},
	})
	a.setReport(rep)
	tt.Frame()

	tt.RightClick("1 项需要处理，收起诊断")
	found := map[string]bool{}
	for _, item := range tt.Menu() {
		found[item] = true
	}
	for _, want := range []string{"收起诊断", "复制错误详情", "复制修复命令", "重新检测"} {
		if !found[want] {
			t.Fatalf("context menu lacks %q; menu %q", want, tt.Menu())
		}
	}
	if err := tt.ChooseMenuItem("复制修复命令"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "herdr integration install codex" {
		t.Errorf("clipboard = %q, want the fix command", got)
	}
	noUntracked(t, tt)
}

func TestMembersContextMenuMovesAndDisablesDelete(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	click(t, tt, "成员")

	tt.RightClick("候选组 1")
	if err := tt.ChooseMenuItem("删除"); err == nil {
		t.Fatal("the only candidate could be deleted from the context menu")
	}
	clickSettled(t, tt, "高级，2 个候选")
	tt.RightClick("备选 2")
	if err := tt.ChooseMenuItem("上移"); err != nil {
		t.Fatalf("move up from the context menu: %v", err)
	}
	if got := a.draftPeek().Levels["senior"][0].Agent; got != "codex" {
		t.Errorf("first senior agent = %q after moving the second up, want codex", got)
	}
	noUntracked(t, tt)
}

func TestModelFieldKeepsItsOwnUndo(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if !a.CanUndo() {
		t.Fatal("the effort change is not undoable")
	}

	click(t, tt, "模型")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("typed-model")
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if got := a.draftPeek().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("⌘Z in the field undid the config: effort = %q", got)
	}
	if got := a.draftPeek().Levels["mid"][0].Model; got == "typed-model" {
		t.Errorf("the field's own undo did not run: model = %q", got)
	}
	noUntracked(t, tt)
}

// failingConfig is a ConfigStore whose writes can be held open for the
// persistent error state.
type failingConfig struct {
	app.ConfigStore
	fail    bool
	loadErr error
}

func (f *failingConfig) Load() (app.Config, string, error) {
	if f.loadErr != nil {
		return app.Config{}, "~/.weeco/config.json", f.loadErr
	}
	return f.ConfigStore.Load()
}

func (f *failingConfig) Save(c app.Config) error {
	if f.fail {
		return errors.New("disk full")
	}
	return f.ConfigStore.Save(c)
}

// TestMembersSaveFailureIsPersistentAndRetryable checks the persistent
// write error and its retry, against a store whose Save fails.
func TestMembersSaveFailureIsPersistentAndRetryable(t *testing.T) {
	m := app.NewMock()
	svc := m.Services()
	cfg := &failingConfig{ConfigStore: svc.Config, fail: true}
	svc.Config = cfg
	a := New(svc)
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	waitReady(t, a, tt)
	waitFor(t, tt, "the model catalog", func() bool { return a.modelsLoaded.Peek() })

	click(t, tt, "成员")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if !tt.HasText("保存失败：") || !tt.HasText("请检查") || !tt.HasText("权限后重试") {
		t.Fatalf("save failure has no Chinese summary and next step; texts %q", tt.Texts())
	}
	if tt.HasText("disk full") {
		t.Fatalf("raw save error is still in the summary; texts %q", tt.Texts())
	}
	if got := a.saveErrDetail.Peek(); got != "disk full" {
		t.Fatalf("original save error not kept for the tooltip: %q", got)
	}
	if _, ok := tt.Find("重试"); !ok {
		t.Fatalf("save failure has no retry; texts %q", tt.Texts())
	}
	if !a.isDirty() {
		t.Error("failed write left the draft equal to the file")
	}

	cfg.fail = false
	click(t, tt, "重试")
	if tt.HasText("保存失败：") {
		t.Errorf("error stayed after a successful retry; texts %q", tt.Texts())
	}
	if got := a.saveErrDetail.Peek(); got != "" {
		t.Errorf("save error detail stayed after the retry: %q", got)
	}
	if a.isDirty() {
		t.Errorf("draft still unsaved after the retry")
	}
	if got := m.Config().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("saved mid effort = %q, want high", got)
	}
	noUntracked(t, tt)
}

// TestMembersConfigReadFailureIsExplained checks that a failed Load leaves a
// Chinese summary on the page and keeps the raw error only in the detail.
func TestMembersConfigReadFailureIsExplained(t *testing.T) {
	m := app.NewMock()
	svc := m.Services()
	svc.Config = &failingConfig{ConfigStore: svc.Config, loadErr: errors.New("permission denied")}
	a := New(svc)
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	waitReady(t, a, tt)

	click(t, tt, "成员")
	if !tt.HasText("读取配置失败") || !tt.HasText("当前显示内置默认值") {
		t.Fatalf("config read failure has no Chinese summary and next step; texts %q", tt.Texts())
	}
	if tt.HasText("permission denied") {
		t.Fatalf("raw read error is still in the summary; texts %q", tt.Texts())
	}
	if got := a.cfgErrDetail.Peek(); got != "permission denied" {
		t.Errorf("original read error not kept for the tooltip: %q", got)
	}
	noUntracked(t, tt)
}

// TestMembersModelCommitsOnce checks that typing a custom model stays in
// the editor and is applied once on Enter, not on every keystroke.
func TestMembersModelCommitsOnce(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "模型")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("custom-model")
	if m.Saves() != 0 {
		t.Fatalf("typing wrote the file %d times, want 0 before commit", m.Saves())
	}
	if a.CanUndo() {
		t.Error("typing created an undo step before commit")
	}
	tt.Key(0, ui.KeyEnter)
	if m.Saves() != 1 {
		t.Fatalf("saves after Enter = %d, want 1", m.Saves())
	}
	if got := m.Config().Levels["mid"][0].Model; got != "custom-model" {
		t.Errorf("saved model = %q, want custom-model", got)
	}
	tt.Key(0, ui.KeyTab)
	if m.Saves() != 1 {
		t.Errorf("blur wrote the file again: saves = %d", m.Saves())
	}
	noUntracked(t, tt)
}

// TestVibrancyKeepsLayout checks the material path: the root goes
// transparent and the sidebar keeps only a tint, with the same layout.
func TestVibrancyKeepsLayout(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.SetVibrancy(true)
	tt.Frame()
	for _, label := range []string{"概览", "成员", "集成", "关于"} {
		if !tt.HasText(label) {
			t.Errorf("nav %q missing with a material; texts %q", label, tt.Texts())
		}
	}
	if img := tt.Image(); img == nil {
		t.Error("vibrancy frame drew no image")
	}
	noUntracked(t, tt)
}

// TestInactiveWindowRenders checks the inactive-window treatment: the
// sidebar and toolbar still lay out and the full navigation names remain.
func TestInactiveWindowRenders(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.SetWindowActive(false)
	tt.Frame()
	for _, label := range []string{"概览", "成员", "集成", "关于"} {
		if !tt.HasText(label) {
			t.Errorf("nav %q missing in an inactive window; texts %q", label, tt.Texts())
		}
	}
	if img := tt.Image(); img == nil {
		t.Error("inactive window drew no frame")
	}
	noUntracked(t, tt)
}

// TestCopyFeedbackIsLocal checks that a copy briefly says 已复制 in place
// and never opens a window-level toast.
func TestCopyFeedbackIsLocal(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "关于")
	scroll(t, tt, 200)
	click(t, tt, "复制诊断信息")
	if !tt.HasText("已复制") {
		t.Fatalf("copy did not show its local confirmation; texts %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.HasText("已复制") {
		t.Errorf("local confirmation did not clear")
	}
	noUntracked(t, tt)
}
