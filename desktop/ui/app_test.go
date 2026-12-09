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

// waitAgentIdle waits for an enable/disable request to finish and for the
// frame that shows its result: the switch is back, in its final state.
func waitAgentIdle(t *testing.T, a *App, tt *ui.Tester, ids ...string) {
	t.Helper()
	waitFor(t, tt, "the agent toggle", func() bool {
		for _, id := range ids {
			if st := a.agentByID(id); st != nil && st.busy.Peek() {
				return false
			}
		}
		return true
	})
	tt.Frame()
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
	waitFor(t, tt, "the model catalog", func() bool { return a.modelsLoaded.Peek() })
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

func countExactTexts(texts []string, want string) int {
	n := 0
	for _, text := range texts {
		if text == want {
			n++
		}
	}
	return n
}

// clickSettled clicks a level segment and lets the editor under it finish
// its transition before the next interaction.
func clickSettled(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	click(t, tt, label)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
}

func TestOverviewShowsOnlyBasicEnvironment(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	for _, text := range []string{"全局配置", "Herdr 安装与本地服务"} {
		if !tt.HasText(text) {
			t.Fatalf("basic check %q missing; texts %q", text, tt.Texts())
		}
	}
	// The App installs and owns the weeco CLI and skill source; Agent CLIs,
	// links and integrations belong to the Agent page. None are routine
	// overview rows.
	for _, text := range []string{"weeco 安装", "唯一技能源", "Claude CLI"} {
		if tt.HasText(text) {
			t.Errorf("feature-owned item %q is still a routine check", text)
		}
	}
	if !tt.HasText("一切正常") {
		t.Errorf("basic environment is not reported healthy; texts %q", tt.Texts())
	}
	// Skill links, Herdr integrations and the Herdr session belong to the
	// Agent integration page, not the overview.
	for _, text := range []string{"Codex 的技能链接", "Codex 的 Herdr integration", "Pi 的技能链接", "Herdr 会话"} {
		if tt.HasText(text) {
			t.Errorf("integration-only check %q is still on the overview", text)
		}
	}
	// The app reads the global file only and never mentions project
	// configuration, which does not take effect.
	if tt.HasText("忽略了项目级配置") || tt.HasText("项目配置") {
		t.Errorf("project-config notice still shows; texts %q", tt.Texts())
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

	// The first frame is the checklist itself, with every row loading.
	for _, text := range []string{"检查中", "全局配置", "Herdr 安装与本地服务"} {
		if !tt.HasText(text) {
			t.Fatalf("loading check list missing %q; texts %q", text, tt.Texts())
		}
	}
	close(gate)
	waitReady(t, a, tt)
	if !tt.HasText("通过") || !tt.HasText("全局配置") {
		t.Errorf("real content missing after load; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentPageShowsLoadingRows(t *testing.T) {
	m := app.NewMock()
	gate := make(chan struct{})
	m.SetDetectGate(gate)
	a := New(m.Services())
	a.SetPage(PageAgents)
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)

	if !tt.HasText("检查中") || !tt.HasText("Claude") {
		t.Fatalf("agent loading rows missing; texts %q", tt.Texts())
	}
	close(gate)
	waitReady(t, a, tt)
	if !tt.HasText("已安装") || !tt.HasText("Claude") {
		t.Errorf("agent content missing after load; texts %q", tt.Texts())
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
	if !tt.HasText("全局配置") || !tt.HasText("通过") {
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
		t.Errorf("all-good badge missing; texts %q", tt.Texts())
	}
	if !tt.HasText("检查基础环境，确认 weeco 可以开始工作。") {
		t.Errorf("overview header description missing")
	}
	// Passing checks are still listed one by one.
	if !tt.HasText("Herdr 安装与本地服务") {
		t.Errorf("passing check list missing in the all-good state")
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

// TestMembersLevelSegmentsFitAndAdapt checks that the four level segments
// stay in one horizontal row inside the window, at the narrow minimum and
// when the window grows.
func TestMembersLevelSegmentsFitAndAdapt(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	narrow := levelSegmentXs(t, tt)
	for i := 1; i < len(narrow); i++ {
		if narrow[i] <= narrow[i-1] {
			t.Fatalf("level segments are out of order: xs=%v", narrow)
		}
	}
	if narrow[3] >= 1024 {
		t.Errorf("fourth segment is outside the 1024 window: x=%v", narrow[3])
	}

	tt.Resize(1440, 900)
	tt.Frame()
	wide := levelSegmentXs(t, tt)
	for i := 1; i < len(wide); i++ {
		if wide[i] <= wide[i-1] {
			t.Fatalf("level segments are out of order after growing: xs=%v", wide)
		}
	}
	if wide[3] <= narrow[3] {
		t.Errorf("segments did not grow with the window: narrow=%v wide=%v", narrow[3], wide[3])
	}
	if wide[3] >= 1440 {
		t.Errorf("fourth segment is outside the 1440 window: x=%v", wide[3])
	}

	tt.Resize(820, 560)
	tt.Frame()
	small := levelSegmentXs(t, tt)
	for i := 1; i < len(small); i++ {
		if small[i] <= small[i-1] {
			t.Fatalf("level segments are out of order at the minimum: xs=%v", small)
		}
	}
	if small[3] >= 820 {
		t.Errorf("fourth segment is outside the 820 window: x=%v", small[3])
	}
	noUntracked(t, tt)
}

// levelSegmentXs returns the x of the four level names in order.
func levelSegmentXs(t *testing.T, tt *ui.Tester) []float32 {
	t.Helper()
	names := []string{"高级", "常规", "轻量", "临时"}
	xs := make([]float32, len(names))
	for i, name := range names {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("%s segment missing; texts %q", name, tt.Texts())
		}
		xs[i] = r.X
	}
	return xs
}

func TestMembersLevelSwitchKeepsEditorInPlace(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	before, ok := tt.Find("常规成员")
	if !ok {
		t.Fatalf("mid editor header missing; texts %q", tt.Texts())
	}
	click(t, tt, "高级")
	// Sample while the old panel is still fading and the new one entering.
	tt.Advance(60 * time.Millisecond)
	during, ok := tt.Find("高级成员")
	if !ok {
		t.Fatalf("senior editor header missing during the transition; texts %q", tt.Texts())
	}
	tt.Advance(500 * time.Millisecond)
	after, ok := tt.Find("高级成员")
	if !ok {
		t.Fatalf("senior editor header missing after the transition; texts %q", tt.Texts())
	}
	if diff := during.Y - after.Y; diff > 0.5 || diff < -0.5 {
		t.Errorf("editor moved %.1fpt vertically during the switch (%.1f -> %.1f)", diff, during.Y, after.Y)
	}
	// The panel's top is the same whichever level is selected; the level
	// row above it does not change height.
	if diff := after.Y - before.Y; diff > 0.5 || diff < -0.5 {
		t.Errorf("editor top changed between levels: %.1f -> %.1f", before.Y, after.Y)
	}
	noUntracked(t, tt)
}

func TestMembersLevelSegmentsSwitchLevels(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	if tt.HasText("更多") || tt.HasText("全局生效") {
		t.Fatalf("removed members controls still show; texts %q", tt.Texts())
	}
	if !tt.HasText("高级") || !tt.HasText("常规") || !tt.HasText("轻量") || !tt.HasText("临时") {
		t.Fatalf("level segments missing; texts %q", tt.Texts())
	}
	// Members are grouped by complexity (等级成员) and by work type
	// (技能成员), where the fixed artist lives.
	if !tt.HasText("等级成员") || !tt.HasText("技能成员") || !tt.HasText("画师") {
		t.Fatalf("member categories missing; texts %q", tt.Texts())
	}
	if tt.HasText("内置员工") {
		t.Errorf("artist is not an employee category; texts %q", tt.Texts())
	}
	// Each level segment's accessible label carries its own counts.
	if !tt.HasText("高级，2 个候选") || !tt.HasText("常规，1 个候选") {
		t.Fatalf("level segment counts missing; texts %q", tt.Texts())
	}
	// Mid is the default level, so its header shows and Senior's does not.
	if !tt.HasText("常规成员") || tt.HasText("高级成员") {
		t.Fatalf("default level content wrong; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "高级")
	if !tt.HasText("高级成员") || tt.HasText("常规成员") {
		t.Errorf("senior level content wrong; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "常规")
	if !tt.HasText("常规成员") || tt.HasText("高级成员") {
		t.Errorf("mid level did not come back; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentSwitchLinksAndOnlyUnlinks(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	const piSwitch = "为 Pi 启用 weeco 技能与 Herdr integration"

	click(t, tt, "Agent 集成")
	if !tt.HasText("Pi") {
		t.Fatalf("agents page incomplete; texts %q", tt.Texts())
	}
	if tt.Checked(piSwitch) {
		t.Fatalf("Pi switch starts on")
	}
	click(t, tt, piSwitch)
	waitAgentIdle(t, a, tt, "pi")
	if m.LinkCalls() != 1 {
		t.Fatalf("link calls = %d", m.LinkCalls())
	}
	if m.IntegrationInstallCalls() != 1 {
		t.Errorf("integration install calls = %d, want 1", m.IntegrationInstallCalls())
	}
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Pi skill = %s, want linked", got)
	}
	if got := a.agentByID("pi").report.Peek().HerdrIntegration.State; got != "current" {
		t.Errorf("Pi integration = %s, want current", got)
	}
	if !tt.Checked(piSwitch) {
		t.Errorf("switch or summary did not turn on; texts %q", tt.Texts())
	}
	if !tt.HasText("已启用 Pi") {
		t.Errorf("enable toast missing")
	}

	// Turning off only removes the skill link; Herdr integration is left
	// exactly as it was.
	click(t, tt, piSwitch)
	waitAgentIdle(t, a, tt, "pi")
	if m.UnlinkCalls() != 1 {
		t.Fatalf("unlink calls = %d", m.UnlinkCalls())
	}
	if m.IntegrationInstallCalls() != 1 {
		t.Errorf("turning off ran integration install again")
	}
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillUnlinked {
		t.Errorf("Pi skill = %s, want unlinked", got)
	}
	if got := a.agentByID("pi").report.Peek().HerdrIntegration.State; got != "current" {
		t.Errorf("turning off changed integration to %s", got)
	}
	if tt.Checked(piSwitch) {
		t.Errorf("switch or summary did not turn off; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentSwitchShowsLoadingBeforeChanging(t *testing.T) {
	m := app.NewMock()
	m.SetIntegrationDelay(250 * time.Millisecond)
	a, tt := open(t, m)
	const piSwitch = "为 Pi 启用 weeco 技能与 Herdr integration"

	click(t, tt, "Agent 集成")
	click(t, tt, piSwitch)
	tt.Frame()
	if !a.agentByID("pi").busy.Peek() {
		t.Fatal("agent toggle is not busy after the click")
	}
	if _, ok := tt.Find("正在为 Pi 切换"); !ok {
		t.Fatalf("loading indicator missing while the toggle runs; texts %q", tt.Texts())
	}
	if _, ok := tt.Find(piSwitch); !ok {
		t.Errorf("switch disappeared while the toggle runs")
	}
	if tt.Checked(piSwitch) {
		t.Errorf("switch changed before the toggle finished")
	}
	waitAgentIdle(t, a, tt, "pi")
	if !tt.Checked(piSwitch) {
		t.Errorf("switch did not turn on after the toggle finished; texts %q", tt.Texts())
	}
	if m.LinkCalls() != 1 || m.IntegrationInstallCalls() != 1 {
		t.Errorf("link/install = %d/%d", m.LinkCalls(), m.IntegrationInstallCalls())
	}
	noUntracked(t, tt)
}

func TestAgentSwitchDoesNotReinstallCurrentIntegration(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	const claudeSwitch = "为 Claude 启用 weeco 技能与 Herdr integration"

	click(t, tt, "Agent 集成")
	click(t, tt, claudeSwitch)
	waitAgentIdle(t, a, tt, "claude")
	click(t, tt, claudeSwitch)
	waitAgentIdle(t, a, tt, "claude")
	if m.LinkCalls() != 1 || m.UnlinkCalls() != 1 {
		t.Fatalf("link/unlink = %d/%d", m.LinkCalls(), m.UnlinkCalls())
	}
	if m.IntegrationInstallCalls() != 0 {
		t.Errorf("already-current integration was installed again")
	}
	if got := a.agentByID("claude").report.Peek().HerdrIntegration.State; got != "current" {
		t.Errorf("Claude integration = %s, want current", got)
	}
	noUntracked(t, tt)
}

func TestAgentSwitchLeavesOverviewToBasicChecks(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "Agent 集成")
	click(t, tt, "为 Pi 启用 weeco 技能与 Herdr integration")
	waitAgentIdle(t, a, tt, "pi")
	click(t, tt, "概览")
	if tt.HasText("Pi 的技能链接") || tt.HasText("Pi 的技能链接尚未就绪") {
		t.Errorf("skill check belongs to the Agent page, not the overview")
	}
	if !tt.HasText("一切正常") {
		t.Errorf("basic environment should stay healthy; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentRowShowsCLIProbeProblem(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	rep := a.report.Peek()
	for i := range rep.Agents {
		if rep.Agents[i].ID != "claude" {
			continue
		}
		rep.Agents[i].Findings = append(rep.Agents[i].Findings, app.Finding{
			ID: "agent.claude.probe_failed", Severity: app.SeverityWarning,
			Summary: "claude --version 探测失败。",
		})
	}
	a.setReport(rep)

	click(t, tt, "Agent 集成")
	if !tt.HasText("claude --version 探测失败。") {
		t.Errorf("CLI probe problem missing from the Agent row; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentEnableReportsIntegrationFailure(t *testing.T) {
	m := app.NewMock()
	m.SetIntegrationError(errors.New("herdr failed"))
	a, tt := open(t, m)
	const piSwitch = "为 Pi 启用 weeco 技能与 Herdr integration"

	click(t, tt, "Agent 集成")
	click(t, tt, piSwitch)
	waitAgentIdle(t, a, tt, "pi")
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Pi skill = %s, want linked", got)
	}
	if got := a.agentByID("pi").report.Peek().HerdrIntegration.State; got != "not_installed" {
		t.Errorf("failed install changed integration to %s", got)
	}
	if tt.Checked(piSwitch) {
		t.Errorf("switch stayed on although the integration is not ready")
	}
	if !tt.HasText("无法启用 Pi：herdr failed") {
		t.Errorf("integration failure toast missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentEnableAutomaticallyReplacesCopy(t *testing.T) {
	m := app.NewMock()
	m.SetAgentSkill("pi", app.SkillCopy)
	a, tt := open(t, m)
	const piSwitch = "为 Pi 启用 weeco 技能与 Herdr integration"

	click(t, tt, "Agent 集成")
	if tt.Checked(piSwitch) {
		t.Errorf("a copy is checked as applied")
	}
	click(t, tt, piSwitch)
	waitAgentIdle(t, a, tt, "pi")
	if m.ReplacementCalls() != 1 {
		t.Errorf("replacement calls = %d", m.ReplacementCalls())
	}
	if m.IntegrationInstallCalls() != 1 {
		t.Errorf("integration install calls = %d, want 1", m.IntegrationInstallCalls())
	}
	if got := a.agentByID("pi").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Pi state = %s, want linked", got)
	}
	if got := a.agentByID("pi").report.Peek().HerdrIntegration.State; got != "current" {
		t.Errorf("Pi integration = %s, want current", got)
	}
	if !tt.Checked(piSwitch) {
		t.Errorf("switch not on after replacing the copy")
	}
	if !tt.HasText("已启用 Pi") {
		t.Errorf("enable toast missing")
	}
	noUntracked(t, tt)
}

func TestAgentAllInstalledHidesUninstalledGroup(t *testing.T) {
	m := app.NewMockGood()
	_, tt := open(t, m)
	click(t, tt, "Agent 集成")
	if tt.HasText("未安装") {
		t.Errorf("empty uninstalled group still shows")
	}
	noUntracked(t, tt)
}

func TestAgentSwitchAutomaticallyResolvesConflict(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	const codexSwitch = "为 Codex 启用 weeco 技能与 Herdr integration"

	click(t, tt, "Agent 集成")
	click(t, tt, codexSwitch)
	waitAgentIdle(t, a, tt, "codex")
	if m.ReplacementCalls() != 1 {
		t.Errorf("replacement calls = %d", m.ReplacementCalls())
	}
	if m.IntegrationInstallCalls() != 1 {
		t.Errorf("integration install calls = %d, want 1", m.IntegrationInstallCalls())
	}
	if got := a.agentByID("codex").report.Peek().Skill.State; got != app.SkillLinked {
		t.Errorf("Codex skill = %s, want linked", got)
	}
	if got := a.agentByID("codex").report.Peek().HerdrIntegration.State; got != "current" {
		t.Errorf("Codex integration = %s, want current", got)
	}
	if !tt.Checked(codexSwitch) {
		t.Errorf("switch not on after resolving the conflict")
	}
	if !tt.HasText("已启用 Codex") {
		t.Errorf("enable toast missing")
	}
	if tt.HasText("冲突") || tt.HasText("备份并替换") {
		t.Errorf("the switch should not ask the user to explain or resolve the conflict; texts %q", tt.Texts())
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

// A candidate that names an Agent this machine lacks is still shown (the
// config may come from another machine), but the menu must not offer it as a
// new choice.
func TestMembersAgentMenuOffersOnlyInstalledAgents(t *testing.T) {
	m := app.NewMock()
	m.SetAgentInstalled("codex", false)
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	before := countExactTexts(tt.Texts(), "Codex")
	click(t, tt, "Agent，Claude")
	if after := countExactTexts(tt.Texts(), "Codex"); after > before {
		t.Fatalf("uninstalled Codex appears in the agent menu: %d -> %d; texts %q", before, after, tt.Texts())
	}
	click(t, tt, "Pi")
	if got := a.draft().Levels["mid"][0].Agent; got != "pi" {
		t.Errorf("mid agent = %q after choosing Pi, want pi", got)
	}
	noUntracked(t, tt)
}

func TestAddCandidateStartsWithInstalledAgent(t *testing.T) {
	m := app.NewMock()
	m.SetAgentInstalled("claude", false)
	a := New(m.Services())
	rep, err := m.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	a.report.Set(rep)

	a.addCandidate(a.level("mid"))
	rows := a.level("mid").rows.Peek()
	if len(rows) == 0 {
		t.Fatal("mid level has no rows after add")
	}
	if got := rows[len(rows)-1].agent.Peek(); got != "Codex" {
		t.Fatalf("new candidate agent = %q, want Codex (the first installed Agent)", got)
	}
}

// With no Agent installed the menu still opens, but offers no choice; the
// current (stale) value stays visible with the availability warning.
func TestMembersAgentMenuWithNoInstalledAgents(t *testing.T) {
	m := app.NewMock()
	for _, id := range app.AgentIDs {
		m.SetAgentInstalled(id, false)
	}
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "Agent，Claude")
	if !tt.HasText("未检测到已安装的 Agent") {
		t.Fatalf("empty agent menu has no explanation; texts %q", tt.Texts())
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

// The artist uses the same Agent row, so a missing Codex must disappear from
// its menu too while the saved value stays visible with the warning.
func TestMembersArtistAgentMenuOffersOnlyInstalledAgents(t *testing.T) {
	m := app.NewMock()
	m.SetAgentInstalled("codex", false)
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	scroll(t, tt, 300)
	before := countExactTexts(tt.Texts(), "Codex")
	click(t, tt, "Agent，Codex")
	if after := countExactTexts(tt.Texts(), "Codex"); after > before {
		t.Fatalf("uninstalled Codex appears in the artist menu: %d -> %d; texts %q", before, after, tt.Texts())
	}
	if err := tt.Click("OMP"); err == nil {
		t.Fatal("uninstalled OMP is selectable in the artist menu")
	}
	click(t, tt, "Claude")
	if got := a.draft().Artist.Agent; got != "claude" {
		t.Errorf("artist agent = %q after choosing Claude, want claude", got)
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
	dst, ok := tt.Find("候选组 2")
	if !ok {
		t.Fatalf("second candidate group missing; texts %q", tt.Texts())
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

func TestMembersLevelSegmentsSummarizeProblems(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "添加候选")
	scroll(t, tt, 220)
	click(t, tt, "添加候选")
	// Both new candidates are Claude with the CLI default model, so the
	// third repeats the second: the mid segment and the panel both say one
	// problem.
	if !tt.HasText("常规，3 个候选，1 个问题") {
		t.Fatalf("mid segment summary missing; texts %q", tt.Texts())
	}
	if !tt.HasText("3 个候选 · 1 个问题") {
		t.Errorf("level summary does not state the counts without the level name; texts %q", tt.Texts())
	}
	if tt.HasText("常规 · 3 个候选") {
		t.Errorf("level summary still repeats the level name; texts %q", tt.Texts())
	}
	if !tt.HasText("1 处问题") {
		t.Errorf("panel problem badge missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersLevelCopyExplainsEachLevel(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	if !tt.HasText("候选 1 为主选；启动失败后自动尝试下一个候选。") {
		t.Errorf("fallback hint missing; texts %q", tt.Texts())
	}
	if tt.HasText("失败后自动切换") {
		t.Errorf("old fallback wording still shows; texts %q", tt.Texts())
	}
	if !tt.HasText("常规：需求明确、改动局限在一个模块或接口。未指定等级时使用常规。") {
		t.Errorf("default level description missing; texts %q", tt.Texts())
	}
	if !tt.HasText("画师默认使用 Codex，可换成其他 Agent；单候选，没有备选。") {
		t.Errorf("artist hint missing; texts %q", tt.Texts())
	}
	for _, old := range []string{"资深", "中级", "初级"} {
		if tt.HasText(old) {
			t.Errorf("old level term %q still shows; texts %q", old, tt.Texts())
		}
	}

	clickSettled(t, tt, "高级")
	if !tt.HasText("高级：需求不全、跨模块、根因不明、方案设计或高风险任务。") {
		t.Errorf("senior description missing; texts %q", tt.Texts())
	}
	if tt.HasText("未指定等级时使用常规。") {
		t.Errorf("default note shows on a non-default level; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "轻量")
	if !tt.HasText("轻量：机械、单文件、规则明确。") {
		t.Errorf("junior description missing; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "临时")
	if !tt.HasText("临时：一次性信息或动作，没有可复用交付物。") {
		t.Errorf("temp description missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersLevelSegmentsShowProblemDots(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	// Make a duplicate in senior: two added Claude candidates match each
	// other, but neither matches senior's existing Claude/Opus row.
	clickSettled(t, tt, "高级")
	scroll(t, tt, 340)
	click(t, tt, "添加候选")
	scroll(t, tt, 260)
	click(t, tt, "添加候选")
	if n := a.levelProblemCount("senior"); n != 1 {
		t.Fatalf("senior problems = %d, want 1", n)
	}
	scroll(t, tt, -1200)
	clickSettled(t, tt, "常规")
	if !tt.HasText("高级有1个问题") {
		t.Fatalf("problem dot on the non-current level missing; texts %q", tt.Texts())
	}
	if tt.HasText("常规有1个问题") {
		t.Errorf("mid shows a problem dot without problems; texts %q", tt.Texts())
	}
	dot, ok := tt.Find("高级有1个问题")
	if !ok {
		t.Fatalf("problem dot has no bounds")
	}
	if dot.W > 7 || dot.H > 7 {
		t.Errorf("problem dot is %.1fx%.1f, want 6x6", dot.W, dot.H)
	}
	noUntracked(t, tt)
}

// TestMembersLevelSegmentsFitWithAllProblemDots is the widest the level row
// gets: every segment has a dot and is at least one candidate over its
// normal width. At the 700pt minimum it must still be one row inside the
// window.
func TestMembersLevelSegmentsFitWithAllProblemDots(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	for _, level := range app.LevelNames {
		candidate := app.Candidate{Agent: "claude", Model: "sonnet", Effort: "medium"}
		cfg.Levels[level] = []app.Candidate{candidate, candidate}
	}
	m.SetConfig(cfg)

	a, tt := open(t, m)
	tt.Resize(700, 560)
	tt.Frame()
	click(t, tt, "成员配置")
	tt.Frame()
	for _, level := range app.LevelNames {
		if n := a.levelProblemCount(level); n != 1 {
			t.Fatalf("%s problems = %d, want 1", level, n)
		}
	}
	labels := []string{
		"高级，2 个候选，1 个问题",
		"常规，2 个候选，1 个问题",
		"轻量，2 个候选，1 个问题",
		"临时，2 个候选，1 个问题",
	}
	firstY := float32(-1)
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("segment %q missing at 700x560; texts %q", label, tt.Texts())
		}
		if r.X < 0 || r.X+r.W > 700 {
			t.Errorf("segment %q outside the 700 window: %.1f..%.1f", label, r.X, r.X+r.W)
		}
		if firstY < 0 {
			firstY = r.Y
		} else if r.Y < firstY-1 || r.Y > firstY+1 {
			t.Errorf("segment %q is not on the level row: y=%.1f, row y=%.1f", label, r.Y, firstY)
		}
	}
	noUntracked(t, tt)
}

func TestMembersUninstalledAgentWarnsButSaves(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Levels["mid"] = []app.Candidate{{Agent: "omp", Model: "", Effort: "low"}}
	cfg.Artist = app.Candidate{Agent: "omp", Model: "", Effort: "low"}
	m.SetConfig(cfg)
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	// The saved file may name an Agent this machine lacks. The value stays
	// visible and warned about; it is simply no longer offered in the menu.
	if !tt.HasText("未检测到 OMP CLI；这个候选启动时会失败。") {
		t.Fatalf("uninstalled Agent warning missing; texts %q", tt.Texts())
	}
	if len(a.problems()) != 0 {
		t.Errorf("availability warning became a validation problem: %+v", a.problems())
	}
	// An unrelated valid edit makes the draft dirty, then saving must not be
	// blocked by the availability warning.
	click(t, tt, "思考强度，高")
	if !tt.HasText("未检测到 OMP CLI；这个候选启动时会失败。") {
		t.Errorf("warning vanished after an unrelated edit; texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 1 {
		t.Errorf("saves = %d, want 1: the warning must not block saving", m.Saves())
	}
	if got := m.Config().Levels["mid"][0].Agent; got != "omp" {
		t.Errorf("saved mid agent = %q, want omp", got)
	}

	// The artist says the same thing in its own words.
	scroll(t, tt, 400)
	if !tt.HasText("未检测到 OMP CLI；画师启动会失败。") {
		t.Errorf("artist availability warning missing; texts %q", tt.Texts())
	}
	if got := m.Config().Artist.Agent; got != "omp" {
		t.Errorf("saved artist agent = %q, want omp", got)
	}
	noUntracked(t, tt)
}

func TestAgentUninstalledAlwaysListed(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "Agent 集成")
	if !tt.HasText("未检测到 CLI") {
		t.Errorf("uninstalled agents are not listed; texts %q", tt.Texts())
	}
	scroll(t, tt, 2000)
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
	// The environment row carries the same basic-environment result the
	// overview shows.
	if !tt.HasText("一切正常") {
		t.Errorf("environment status missing on About; texts %q", tt.Texts())
	}
	if !tt.HasText("~/.weeco/bin/weeco") {
		t.Errorf("CLI path missing")
	}
	// The action group sits below the informational groups; scroll it into
	// view before pressing its rows.
	scroll(t, tt, 200)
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

func TestAboutRecheckRunsFromTheActionsGroup(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	click(t, tt, "关于")
	scroll(t, tt, 200)

	before := a.report.Peek().GeneratedAt
	click(t, tt, "重新检测")
	waitFor(t, tt, "the recheck", func() bool {
		return !a.busy.Peek() && !a.report.Peek().GeneratedAt.Equal(before)
	})
	if !tt.HasText("检测完成") {
		t.Errorf("recheck toast missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentsRecentCheckStaysInThePage(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "Agent 集成")

	recent, ok := tt.Find("最近检测")
	if !ok {
		t.Fatalf("recent-check row missing; texts %q", tt.Texts())
	}
	if !tt.HasText("3 / 4 已安装 · 1 已启用") {
		t.Errorf("installed and enabled counts missing; texts %q", tt.Texts())
	}
	recheck, ok := tt.Find("重新检测")
	if !ok {
		t.Fatalf("recheck action missing; texts %q", tt.Texts())
	}
	if center := recheck.Y + recheck.H/2; center < recent.Y || center > recent.Y+recent.H {
		t.Errorf("recheck is not on the recent-check row: center y=%.1f, row y=%.1f..%.1f",
			center, recent.Y, recent.Y+recent.H)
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
	tt.Resize(700, 560)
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
	click(t, tt, "Opus")
	if got := a.draft().Levels["mid"][0].Model; got != "opus" {
		t.Fatalf("model = %q after choosing from the pull-down, want opus", got)
	}
	click(t, tt, "选择模型")
	click(t, tt, "默认")
	if got := a.draft().Levels["mid"][0].Model; got != "" {
		t.Fatalf("model = %q after choosing the default, want empty", got)
	}
	noUntracked(t, tt)
}

func TestMembersEffortFollowsTheChosenModel(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	if _, ok := tt.Find("思考强度，极高"); !ok {
		t.Fatalf("Sonnet's high efforts missing; texts %q", tt.Texts())
	}
	click(t, tt, "选择模型")
	click(t, tt, "Haiku")
	tt.Frame()
	if _, ok := tt.Find("思考强度，极高"); ok {
		t.Errorf("Haiku still offers efforts its CLI does not list; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("思考强度，最高"); ok {
		t.Errorf("Haiku still offers max effort; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("思考强度，中"); !ok {
		t.Errorf("Haiku's supported efforts missing; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("思考强度，高"); !ok {
		t.Errorf("Haiku's high effort missing; texts %q", tt.Texts())
	}
	if got := a.draft().Levels["mid"][0].Effort; got != "medium" {
		t.Errorf("effort changed to %q after choosing Haiku, want medium", got)
	}

	click(t, tt, "选择模型")
	click(t, tt, "Opus")
	tt.Frame()
	if _, ok := tt.Find("思考强度，极高"); !ok {
		t.Errorf("Opus's efforts missing after switching back; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("思考强度，最高"); !ok {
		t.Errorf("Opus's max effort missing after switching back; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersAgentSwitchClearsAnUnknownModel(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "Agent，Claude")
	click(t, tt, "Codex")
	if got := a.draft().Levels["mid"][0].Model; got != "" {
		t.Errorf("model = %q after switching to Codex, want the CLI default", got)
	}
	if !tt.HasText("Agent，Codex") {
		t.Errorf("agent row did not follow the menu; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersCatalogFailureIsExplicit(t *testing.T) {
	m := app.NewMock()
	m.SetModelError(errors.New("claude 的模型命令超时"))
	_, tt := open(t, m)

	click(t, tt, "成员配置")
	if !tt.HasText("claude 的模型命令超时") {
		t.Fatalf("catalog failure missing; texts %q", tt.Texts())
	}
	if !tt.HasText("重新读取") {
		t.Errorf("catalog refresh action missing; texts %q", tt.Texts())
	}
	// No built-in list may appear when the CLI did not answer.
	if tt.HasText("Sonnet") || tt.HasText("Opus") || tt.HasText("Haiku") {
		t.Errorf("built-in models used after a failed catalog; texts %q", tt.Texts())
	}
	click(t, tt, "选择模型")
	if tt.HasText("Sonnet") || tt.HasText("Opus") {
		t.Errorf("failed catalog menu still lists models; texts %q", tt.Texts())
	}
	if !tt.HasText("默认") {
		t.Errorf("default option missing from the failed-catalog menu")
	}
	noUntracked(t, tt)
}

func TestMembersCatalogErrorFitsMinimumWindow(t *testing.T) {
	m := app.NewMock()
	m.SetModelError(errors.New(strings.Repeat("模型目录读取失败；", 20)))
	_, tt := open(t, m)

	tt.Resize(700, 560)
	tt.Frame()
	click(t, tt, "成员配置")
	tt.Frame()
	if !tt.HasText("重新读取") {
		t.Fatalf("catalog refresh action missing; texts %q", tt.Texts())
	}
	r, ok := tt.Find("重新读取")
	if !ok {
		t.Fatalf("catalog refresh button has no bounds")
	}
	if r.X < 0 || r.X+r.W > 700 {
		t.Fatalf("catalog refresh button outside the 700 window: %.1f..%.1f", r.X, r.X+r.W)
	}
	noUntracked(t, tt)
}

func TestMembersDynamicEffortValidationBlocksSave(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Levels["mid"] = []app.Candidate{{Agent: "claude", Model: "haiku", Effort: "max"}}
	m.SetConfig(cfg)

	a, tt := open(t, m)
	click(t, tt, "成员配置")
	if len(a.problems()) == 0 {
		t.Fatalf("a model/effort pair its CLI rejects was not flagged")
	}
	if !tt.HasText("不支持思考强度") {
		t.Errorf("inline effort problem missing; texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 0 {
		t.Fatalf("saves = %d, want 0 while the model does not support the effort", m.Saves())
	}
	noUntracked(t, tt)
}

func TestMembersCustomModelExplainsItsUnknownEfforts(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "模型")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("my-custom-model")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := a.draft().Levels["mid"][0].Model; got != "my-custom-model" {
		t.Fatalf("model = %q after typing a custom value, want my-custom-model", got)
	}
	if !tt.HasText(`模型 "my-custom-model" 不在 Claude 的 CLI 列表中`) {
		t.Errorf("custom model notice missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}
