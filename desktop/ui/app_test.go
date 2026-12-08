package appui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
	"weeco/internal/desktop"
	"weeco/internal/skills"
)

func noUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside a binding, at %v", u)
	}
}

// waitFor framed the window until cond holds. Detection runs on a goroutine,
// so its result arrives through a posted callback that Frame drains.
func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s (texts %q)", what, tt.Texts())
		}
		tt.Frame()
		time.Sleep(2 * time.Millisecond)
	}
}

func waitReady(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	waitFor(t, tt, "the first report", func() bool {
		return !a.report.Peek().GeneratedAt.IsZero()
	})
}

func open(t *testing.T, m *app.Mock) (*App, *ui.Tester) {
	t.Helper()
	a := New(m.Services())
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	waitReady(t, a, tt)
	tt.Advance(200 * time.Millisecond)
	return a, tt
}

func scroll(t *testing.T, tt *ui.Tester, dy float32) {
	t.Helper()
	at := ui.Point{X: 700, Y: 420}
	tt.MoveTo(at)
	tt.Scroll(at, 0, dy)
	tt.Frame()
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v (texts %q)", label, err, tt.Texts())
	}
}

// clickSettled clicks a level card and lets the editor under it finish
// its transition before the next interaction.
func clickSettled(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	click(t, tt, label)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
}

func TestOverviewFindingsAndNormalItems(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	if !tt.HasText("Codex 的 Herdr integration 需要更新") {
		t.Fatalf("finding missing; texts %q", tt.Texts())
	}
	if !tt.HasText("警告") {
		t.Errorf("warning badge is not named 警告")
	}
	if !tt.HasText("需要处理") {
		t.Errorf("section title 需要处理 missing")
	}
	// The app reads the global file only and never mentions project
	// configuration, which does not take effect.
	if tt.HasText("忽略了项目级配置") || tt.HasText("项目配置") {
		t.Errorf("project-config notice still shows; texts %q", tt.Texts())
	}
	if tt.HasText("Herdr 与本地服务") {
		t.Errorf("normal items start expanded")
	}
	click(t, tt, "复制命令")
	if got := tt.Clipboard(); !strings.Contains(got, "herdr integration install codex") {
		t.Errorf("clipboard = %q", got)
	}
	scroll(t, tt, 900)
	click(t, tt, "正常项")
	if !tt.HasText("Herdr 与本地服务") {
		t.Errorf("normal items did not expand")
	}

	// ⌘R runs the check again and says so.
	tt.Key(ui.Cmd, ui.KeyR)
	waitFor(t, tt, "recheck toast", func() bool { return tt.HasText("检测完成") })
	if a.report.Peek().GeneratedAt.IsZero() {
		t.Errorf("report has no detection time")
	}
	noUntracked(t, tt)
}

func TestDetectionShowsLoadingThenData(t *testing.T) {
	m := app.NewMock()
	gate := make(chan struct{})
	m.SetDetectGate(gate)
	a := New(m.Services())
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)

	if !tt.HasText("正在检测环境") {
		t.Fatalf("loading state missing; texts %q", tt.Texts())
	}
	close(gate)
	waitReady(t, a, tt)
	if !tt.HasText("环境检查") {
		t.Errorf("real content missing after load; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestDetectionErrorOffersRetry(t *testing.T) {
	m := app.NewMock()
	m.SetDetectError(errors.New("herdr probe exploded"))
	a := New(m.Services())
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)

	waitFor(t, tt, "error pane", func() bool { return tt.HasText("检测失败") })
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "herdr probe exploded") {
		t.Errorf("error text missing; texts %q", tt.Texts())
	}
	m.SetDetectError(nil)
	click(t, tt, "重试")
	waitReady(t, a, tt)
	if !tt.HasText("环境检查") {
		t.Errorf("retry did not recover; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestOverviewAllGoodEmptyState(t *testing.T) {
	m := app.NewMockGood()
	a, tt := open(t, m)

	if len(openFindings(a.report.Peek())) != 0 {
		t.Fatalf("mock-good has findings: %+v", openFindings(a.report.Peek()))
	}
	if !tt.HasText("一切正常") {
		t.Errorf("empty state missing; texts %q", tt.Texts())
	}
	if !tt.HasText("在 Herdr 中调用 /weeco 开始协作") {
		t.Errorf("Herdr hint missing")
	}
	click(t, tt, "配置成员")
	if a.page.Peek() != PageMembers {
		t.Errorf("page = %q, want members", a.page.Peek())
	}
	noUntracked(t, tt)
}

func TestSidebarNavigationKeepsDraft(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	if a.page.Peek() != PageMembers {
		t.Fatalf("page = %q", a.page.Peek())
	}
	if !tt.HasText("高级") || !tt.HasText("画师") || !tt.HasText("思考强度") {
		t.Errorf("members page incomplete; texts %q", tt.Texts())
	}

	// Change the mid level's effort, then leave and come back: the dirty
	// bar follows the draft, not the page.
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if !a.isDirty() {
		t.Fatalf("draft not dirty after changing effort")
	}
	if !tt.HasText("有未保存的更改") {
		t.Errorf("save bar missing; texts %q", tt.Texts())
	}
	click(t, tt, "概览")
	click(t, tt, "成员配置")
	if !tt.HasText("有未保存的更改") {
		t.Errorf("draft lost across pages")
	}
	noUntracked(t, tt)
}

func TestMembersSaveAndDiscard(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if !a.isDirty() {
		t.Fatal("not dirty")
	}
	// ⌘S saves through the store.
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 1 {
		t.Fatalf("saves = %d, want 1", m.Saves())
	}
	if a.isDirty() {
		t.Errorf("still dirty after save")
	}
	if got := m.Config().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("saved mid effort = %q, want high", got)
	}
	if !tt.HasText("已保存到") {
		t.Errorf("save toast missing; texts %q", tt.Texts())
	}

	// Change again and discard through the confirmation.
	click(t, tt, "思考强度，高")
	click(t, tt, "思考强度，低")
	if !a.isDirty() {
		t.Fatal("not dirty after second edit")
	}
	click(t, tt, "放弃")
	if !tt.HasText("放弃未保存的更改？") {
		t.Fatalf("discard confirmation missing; texts %q", tt.Texts())
	}
	click(t, tt, "放弃更改")
	if a.isDirty() {
		t.Errorf("dirty after discard")
	}
	if got := a.draft().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("draft effort = %q after discard, want high", got)
	}
	noUntracked(t, tt)
}

func TestMembersValidationBlocksSave(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	// Two Claude candidates with the CLI default model in mid are a
	// duplicate: failure transfer would repeat the same attempt. The cards
	// push the row below the first screen, so follow it as it moves.
	click(t, tt, "添加候选")
	scroll(t, tt, 220)
	click(t, tt, "添加候选")
	scroll(t, tt, 260)
	if len(a.problems()) == 0 {
		t.Fatalf("duplicate candidates were not rejected")
	}
	if !tt.HasText("处问题") {
		t.Errorf("inline problem missing; texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 0 {
		t.Fatalf("saves = %d, want 0 while invalid", m.Saves())
	}
	if !tt.HasText("问题需要修正") {
		t.Errorf("blocked-save toast missing; texts %q", tt.Texts())
	}
	// Removing the extra duplicate clears the error and lets ⌘S through.
	click(t, tt, "候选 3 操作")
	click(t, tt, "删除")
	if len(a.problems()) != 0 {
		t.Fatalf("problems after removing duplicate: %+v", a.problems())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 1 {
		t.Errorf("saves = %d, want 1 after fixing", m.Saves())
	}
	noUntracked(t, tt)
}

// TestMembersCardsFitAndAdapt checks that the four levels stay in one
// horizontal row and share the window width, at the narrow minimum and
// when the window grows.
func TestMembersCardsFitAndAdapt(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	narrow := levelCardXs(t, tt)
	for i := 1; i < len(narrow); i++ {
		if narrow[i] <= narrow[i-1] {
			t.Fatalf("level cards are out of order: xs=%v", narrow)
		}
	}
	if narrow[3] >= 1024 {
		t.Errorf("fourth card is outside the 1024 window: x=%v", narrow[3])
	}

	tt.Resize(1440, 900)
	tt.Frame()
	wide := levelCardXs(t, tt)
	for i := 1; i < len(wide); i++ {
		if wide[i] <= wide[i-1] {
			t.Fatalf("level cards are out of order after growing: xs=%v", wide)
		}
	}
	if wide[3] <= narrow[3] {
		t.Errorf("cards did not grow with the window: narrow=%v wide=%v", narrow[3], wide[3])
	}
	if wide[3] >= 1440 {
		t.Errorf("fourth card is outside the 1440 window: x=%v", wide[3])
	}

	tt.Resize(820, 560)
	tt.Frame()
	small := levelCardXs(t, tt)
	for i := 1; i < len(small); i++ {
		if small[i] <= small[i-1] {
			t.Fatalf("level cards are out of order at the minimum: xs=%v", small)
		}
	}
	if small[3] >= 820 {
		t.Errorf("fourth card is outside the 820 window: x=%v", small[3])
	}
	noUntracked(t, tt)
}

// levelCardXs returns the x of the four level names in order.
func levelCardXs(t *testing.T, tt *ui.Tester) []float32 {
	t.Helper()
	names := []string{"高级", "常规", "轻量", "临时"}
	xs := make([]float32, len(names))
	for i, name := range names {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("%s card missing; texts %q", name, tt.Texts())
		}
		xs[i] = r.X
	}
	return xs
}

func TestMembersCardsSwitchLevels(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	if tt.HasText("更多") || tt.HasText("全局生效") {
		t.Fatalf("removed members controls still show; texts %q", tt.Texts())
	}
	if !tt.HasText("高级") || !tt.HasText("常规") || !tt.HasText("轻量") || !tt.HasText("临时") {
		t.Fatalf("level cards missing; texts %q", tt.Texts())
	}
	// Members are grouped by complexity (等级成员) and by work type
	// (技能成员), where the fixed artist lives.
	if !tt.HasText("等级成员") || !tt.HasText("技能成员") || !tt.HasText("画师") {
		t.Fatalf("member categories missing; texts %q", tt.Texts())
	}
	if tt.HasText("内置员工") {
		t.Errorf("artist is not an employee category; texts %q", tt.Texts())
	}
	// Every card summarizes its level, whether or not it is the one shown.
	if !tt.HasText("高级，2 个候选") || !tt.HasText("常规，1 个候选") {
		t.Fatalf("level card counts missing; texts %q", tt.Texts())
	}
	// Mid is the default level, so its header shows and Senior's does not.
	if !tt.HasText("常规成员") || tt.HasText("高级成员") {
		t.Fatalf("default level content wrong; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "高级")
	if !tt.HasText("高级成员") || tt.HasText("常规成员") {
		t.Errorf("senior card content wrong; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "常规")
	if !tt.HasText("常规成员") || tt.HasText("高级成员") {
		t.Errorf("mid card did not come back; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentLinkAndUnlink(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "Agent 集成")
	if !tt.HasText("Pi") || !tt.HasText("未链接") {
		t.Fatalf("agents page incomplete; texts %q", tt.Texts())
	}
	click(t, tt, "为 Pi 应用 weeco 技能")
	if m.LinkCalls() != 1 {
		t.Fatalf("link calls = %d", m.LinkCalls())
	}
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Pi skill = %s, want linked", got)
	}
	if !tt.HasText("已链接 weeco 技能到 Pi") {
		t.Errorf("link toast missing")
	}

	// Unlink from the same check box.
	if err := tt.Click("为 Pi 应用 weeco 技能"); err != nil {
		t.Fatalf("unlink click: %v", err)
	}
	if m.UnlinkCalls() != 1 {
		t.Fatalf("unlink calls = %d", m.UnlinkCalls())
	}
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillUnlinked {
		t.Errorf("Pi skill = %s, want unlinked", got)
	}
	noUntracked(t, tt)
}

func TestAgentCopyIsNotAppliedAndReplacesAfterConfirm(t *testing.T) {
	m := app.NewMock()
	m.SetAgentSkill("pi", app.SkillCopy)
	a, tt := open(t, m)

	click(t, tt, "Agent 集成")
	if tt.Checked("为 Pi 应用 weeco 技能") {
		t.Errorf("a copy is checked as applied")
	}
	if !tt.HasText("副本（非链接）") {
		t.Fatalf("copy state is not labeled: %q", tt.Texts())
	}
	click(t, tt, "为 Pi 应用 weeco 技能")
	if !tt.HasText("Pi 的 weeco 技能是副本") || !tt.HasText("这是副本，不是链接；替换前会备份。") {
		t.Fatalf("copy confirmation missing: %q", tt.Texts())
	}
	click(t, tt, "备份并替换")
	if m.ReplacementCalls() != 1 {
		t.Errorf("replacement calls = %d", m.ReplacementCalls())
	}
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Pi state = %s, want linked", got)
	}
	if !tt.Checked("为 Pi 应用 weeco 技能") {
		t.Errorf("checkbox not checked after replacing the copy")
	}
	noUntracked(t, tt)
}

func TestAgentAllInstalledHidesUninstalledGroup(t *testing.T) {
	m := app.NewMockGood()
	_, tt := open(t, m)
	click(t, tt, "Agent 集成")
	if tt.HasText("未安装的 Agent") {
		t.Errorf("empty uninstalled group still shows")
	}
	noUntracked(t, tt)
}

func TestAgentConflictDialog(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "Agent 集成")
	if !tt.HasText("冲突") {
		t.Fatalf("no conflict badge; texts %q", tt.Texts())
	}
	click(t, tt, "为 Codex 应用 weeco 技能")
	if !tt.HasText("Codex 的技能链接冲突") {
		t.Fatalf("conflict dialog missing; texts %q", tt.Texts())
	}
	click(t, tt, "查看差异")
	if !tt.HasText("文件比较（现有 ↔ 唯一技能源）") || !tt.HasText("SKILL.md") || !tt.HasText("不同") {
		t.Errorf("real file diff missing; texts %q", tt.Texts())
	}
	click(t, tt, "备份并替换")
	if m.ReplacementCalls() != 1 {
		t.Errorf("replacement calls = %d", m.ReplacementCalls())
	}
	if got := a.agentByID("codex").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Codex skill = %s, want linked", got)
	}
	if tt.HasText("文件比较（现有 ↔ 唯一技能源）") {
		t.Errorf("dialog still open")
	}
	noUntracked(t, tt)
}

func TestEscapeClosesConflictAndKeepsConflict(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "Agent 集成")
	click(t, tt, "为 Codex 应用 weeco 技能")
	if !tt.HasText("Codex 的技能链接冲突") {
		t.Fatalf("dialog missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Codex 的技能链接冲突") {
		t.Errorf("Escape did not close the dialog")
	}
	if got := a.agentByID("codex").report.Peek().Skill.State; got != app.SkillConflict {
		t.Errorf("Escape changed the link state to %s", got)
	}
	if a.agentByID("codex").link.Peek() {
		t.Errorf("checkbox stayed checked after cancelling")
	}
	noUntracked(t, tt)
}

func TestAgentDiffReadErrorIsShown(t *testing.T) {
	m := app.NewMock()
	m.SetDiffError(errors.New("permission denied"))
	_, tt := open(t, m)

	click(t, tt, "Agent 集成")
	click(t, tt, "为 Codex 应用 weeco 技能")
	click(t, tt, "查看差异")
	if !tt.HasText("无法读取差异：permission denied") {
		t.Errorf("diff error missing; texts %q", tt.Texts())
	}
	if tt.HasText("SKILL.md") {
		t.Errorf("fake diff rows shown after a read error")
	}
	noUntracked(t, tt)
}

func TestMembersReorderAndDelete(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	clickSettled(t, tt, "高级")
	if got := a.draft().Levels["senior"][0].Agent; got != "claude" {
		t.Fatalf("first senior agent = %q", got)
	}
	click(t, tt, "候选 1 操作")
	click(t, tt, "下移")
	if got := a.draft().Levels["senior"][0].Agent; got != "codex" {
		t.Errorf("after moving down, first senior agent = %q", got)
	}
	click(t, tt, "候选 2 操作")
	click(t, tt, "上移")
	if got := a.draft().Levels["senior"][0].Agent; got != "claude" {
		t.Errorf("after moving back, first senior agent = %q", got)
	}
	scroll(t, tt, 340)
	click(t, tt, "添加候选")
	if got := len(a.draft().Levels["senior"]); got != 3 {
		t.Fatalf("senior candidates = %d after add", got)
	}
	scroll(t, tt, 260)
	click(t, tt, "候选 3 操作")
	click(t, tt, "删除")
	if got := len(a.draft().Levels["senior"]); got != 2 {
		t.Errorf("senior candidates = %d after delete", got)
	}
	noUntracked(t, tt)
}

func TestMembersAgentMenu(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "Agent，Claude")
	click(t, tt, "Codex")
	if got := a.draft().Levels["mid"][0].Agent; got != "codex" {
		t.Errorf("mid agent = %q after the menu, want codex", got)
	}
	if !tt.HasText("Agent，Codex") {
		t.Errorf("agent row did not follow the menu; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersArtistIsConfigurable(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	if tt.HasText("只读") {
		t.Fatalf("artist is still shown as read-only; texts %q", tt.Texts())
	}
	// The artist has the same Agent menu as a level candidate. Its rows
	// sit below the cards, so bring them up first.
	scroll(t, tt, 300)
	click(t, tt, "Agent，Codex")
	click(t, tt, "Claude")
	if got := a.draft().Artist.Agent; got != "claude" {
		t.Errorf("artist agent = %q, want claude", got)
	}
	scroll(t, tt, 180)
	click(t, tt, "画师思考强度，高")
	if got := a.draft().Artist.Effort; got != "high" {
		t.Errorf("artist effort = %q, want high", got)
	}
	if !a.isDirty() {
		t.Fatal("artist edit did not dirty the draft")
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 1 {
		t.Fatalf("saves = %d, want 1", m.Saves())
	}
	if got := m.Config().Artist; got.Agent != "claude" || got.Effort != "high" {
		t.Errorf("saved artist = %+v", got)
	}

	// Discard must restore the saved values into the mounted editor, not
	// just the draft.
	click(t, tt, "画师思考强度，低")
	click(t, tt, "放弃")
	click(t, tt, "放弃更改")
	if got := a.draft().Artist.Effort; got != "high" {
		t.Errorf("artist effort = %q after discard, want high", got)
	}
	if !tt.HasText("画师思考强度，高") {
		t.Errorf("artist row did not follow the discard; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersDragReordersAndReachesTheEnd(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	clickSettled(t, tt, "高级")
	scroll(t, tt, 260)
	src, ok := tt.Find("拖动候选 1")
	if !ok {
		t.Fatalf("drag handle missing; texts %q", tt.Texts())
	}
	dst, ok := tt.Find("候选卡片 2")
	if !ok {
		t.Fatalf("second card missing; texts %q", tt.Texts())
	}
	// Dropping on the lower half of the second card puts the first
	// candidate after it, which the up and down buttons cannot do.
	tt.Drag(src.Center(), ui.Point{X: dst.X + dst.W/2, Y: dst.Y + dst.H - 3})
	if got := a.draft().Levels["senior"][0].Agent; got != "codex" {
		t.Errorf("after dragging to the end, first senior agent = %q", got)
	}
	if got := a.draft().Levels["senior"][1].Agent; got != "claude" {
		t.Errorf("after dragging to the end, second senior agent = %q", got)
	}
	if m := a.dropMark.Peek(); m.Set {
		t.Errorf("drop mark left set: %+v", m)
	}
	if a.dragSource.Peek() != 0 {
		t.Errorf("drag source left set: %d", a.dragSource.Peek())
	}
	noUntracked(t, tt)
}

func TestMembersCardsSummarizeProblems(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "添加候选")
	scroll(t, tt, 220)
	click(t, tt, "添加候选")
	// Both new candidates are Claude with the CLI default model, so the
	// third repeats the second: the mid card and the panel both say one
	// problem.
	if !tt.HasText("常规，3 个候选，1 个问题") {
		t.Fatalf("mid card summary missing; texts %q", tt.Texts())
	}
	if !tt.HasText("1 处问题") {
		t.Errorf("panel problem badge missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentNotInstalledCollapsed(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "Agent 集成")
	if tt.HasText("未检测到 CLI") {
		t.Errorf("uninstalled agents start expanded")
	}
	scroll(t, tt, 900)
	click(t, tt, "未安装的 Agent")
	if !tt.HasText("OMP") || !tt.HasText("未检测到 CLI") {
		t.Errorf("uninstalled section did not expand; texts %q", tt.Texts())
	}
	tt.Resize(1024, 1000)
	tt.Frame()
	at := ui.Point{X: 700, Y: 420}
	tt.Scroll(at, 0, -3000)
	tt.Frame()
	if err := tt.Click("安装文档"); err != nil {
		t.Fatalf("click install docs: %v", err)
	}
	if urls := tt.OpenedURLs(); len(urls) == 0 || !strings.Contains(urls[0], "herdr.dev") {
		t.Errorf("opened URLs = %v", urls)
	}
	noUntracked(t, tt)
}

func TestAboutVersionsDiagnosticsAndUpdate(t *testing.T) {
	m := app.NewMock()
	m.SetUpdateAvailable("1.1.0")
	a, tt := open(t, m)

	click(t, tt, "关于")
	if !tt.HasText("1.0.0") || !tt.HasText("0.12.2") {
		t.Errorf("versions missing; texts %q", tt.Texts())
	}
	if !tt.HasText("~/.weeco/bin/weeco") {
		t.Errorf("CLI path missing")
	}
	click(t, tt, "复制诊断信息")
	if got := tt.Clipboard(); !strings.Contains(got, "Weeco") || !strings.Contains(got, "Codex") {
		t.Errorf("diagnostics = %q", got)
	}
	click(t, tt, "检查更新")
	if m.UpdateCalls() != 1 {
		t.Errorf("update checks = %d", m.UpdateCalls())
	}
	if !tt.HasText("发现新版本 1.1.0") {
		t.Errorf("update result missing; texts %q", tt.Texts())
	}
	_ = a
	noUntracked(t, tt)
}

func TestAboutUsesUpdaterPluginWhenWired(t *testing.T) {
	m := app.NewMock()
	svc := m.Services()
	called := 0
	svc.CheckUpdates = func() { called++ }
	a := New(svc)
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	waitReady(t, a, tt)

	click(t, tt, "关于")
	click(t, tt, "检查更新")
	if called != 1 {
		t.Errorf("updater plugin called %d times", called)
	}
	if m.UpdateCalls() != 0 {
		t.Errorf("mock updater ran in the real branch")
	}
	if tt.HasText("未配置更新源") {
		t.Errorf("unconfigured message shown in plugin mode")
	}
	noUntracked(t, tt)
}

func TestPagesRenderInDarkModeAndLessMotion(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.SetDark(true)
	tt.SetReduceMotion(true)
	for _, page := range []string{PageMembers, PageAgents, PageAbout, PageOverview} {
		click(t, tt, map[string]string{
			PageOverview: "概览",
			PageMembers:  "成员配置",
			PageAgents:   "Agent 集成",
			PageAbout:    "关于",
		}[page])
		tt.Frame()
	}
	if img := tt.Image(); img == nil || img.Bounds().Dx() != 1024 {
		t.Errorf("dark frame not drawn: %v", img)
	}
	noUntracked(t, tt)
}

func TestNarrowWindowKeepsAllPages(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.Resize(820, 560)
	for _, label := range []string{"成员配置", "Agent 集成", "关于", "概览"} {
		click(t, tt, label)
		if !tt.HasText("Weeco") {
			t.Errorf("sidebar missing at narrow width")
		}
	}
	noUntracked(t, tt)
}

// missingRunner answers every probe as a missing executable, so a real
// detector runs in the UI test without touching Herdr or Agent CLIs.
type missingRunner struct{}

func (missingRunner) Run(ctx context.Context, name string, args []string, timeout time.Duration) (desktop.Result, error) {
	return desktop.Result{ExitCode: 127}, errors.New("exec: not found")
}

func realTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func resourcesFixture(t *testing.T, version string) string {
	t.Helper()
	root := filepath.Join(realTempDir(t), "resources")
	write := func(rel string, data []byte) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("version.json", []byte(`{"schema":1,"appVersion":"1.0.0","cliVersion":"`+version+`","skillsVersion":"`+version+`"}`))
	write(filepath.Join("skills", "weeco", "SKILL.md"), []byte("# weeco\n"))
	write("cli/weeco/weeco", []byte("#!/bin/sh\n"))
	return root
}

func TestRecheckReinstallsMissingSource(t *testing.T) {
	root := realTempDir(t)
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("WEECO_HOME", filepath.Join(root, "weeco"))
	t.Setenv("WEECO_BIN_DIR", filepath.Join(root, "bin"))
	t.Setenv("PATH", "")
	if err := os.MkdirAll(os.Getenv("HOME"), 0o755); err != nil {
		t.Fatal(err)
	}
	svc := app.RealServices(app.RealOptions{
		ResourcesDir: resourcesFixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       missingRunner{},
	})
	a := New(svc)
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	waitReady(t, a, tt)

	source := skills.CanonicalSkillDir()
	if err := os.RemoveAll(source); err != nil {
		t.Fatal(err)
	}
	before := a.report.Peek().GeneratedAt
	click(t, tt, "重新检测")
	waitFor(t, tt, "the reinstalled source", func() bool {
		_, err := os.Stat(filepath.Join(source, "SKILL.md"))
		return err == nil && !a.report.Peek().GeneratedAt.Equal(before)
	})
	if tt.HasText("无法安装内置的 weeco CLI 与技能源") {
		t.Errorf("recheck reported an install blocker after reinstalling")
	}
	for _, row := range a.agents {
		if row.report.Peek().Skill.State == app.SkillSourceMissing {
			t.Errorf("%s still source_missing", row.id)
		}
	}
	noUntracked(t, tt)
}

func TestMembersModelAcceptsCustomValue(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "模型")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("my-custom-model")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	if got := a.draft().Levels["mid"][0].Model; got != "my-custom-model" {
		t.Fatalf("model = %q after typing a custom value, want my-custom-model", got)
	}
	noUntracked(t, tt)
}

func TestMembersModelPullDownChooses(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "选择模型")
	click(t, tt, "claude-opus-4-5")
	if got := a.draft().Levels["mid"][0].Model; got != "claude-opus-4-5" {
		t.Fatalf("model = %q after choosing from the pull-down, want claude-opus-4-5", got)
	}
	click(t, tt, "选择模型")
	click(t, tt, "默认")
	if got := a.draft().Levels["mid"][0].Model; got != "" {
		t.Fatalf("model = %q after choosing the default, want empty", got)
	}
	noUntracked(t, tt)
}
