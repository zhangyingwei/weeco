package appui

import (
	"context"
	"errors"
	"fmt"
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

	for _, text := range []string{"环境就绪", "全局配置", "Herdr v"} {
		if !tt.HasText(text) {
			t.Fatalf("readiness strip item %q missing; texts %q", text, tt.Texts())
		}
	}
	// The App installs and owns the weeco CLI and skill source; Agent CLIs,
	// links and integrations belong to the Agent page. None are routine
	// overview items.
	for _, text := range []string{"weeco 安装", "唯一技能源", "Claude CLI"} {
		if tt.HasText(text) {
			t.Errorf("feature-owned item %q is still a routine check", text)
		}
	}
	// Skill links, Herdr integrations and the Herdr session belong to the
	// Agent integration page, not the overview.
	for _, text := range []string{"Codex 的技能链接", "Codex 的 Herdr integration", "Pi 的技能链接", "Herdr 会话"} {
		if tt.HasText(text) {
			t.Errorf("integration-only check %q is still on the overview", text)
		}
	}
	if !tt.HasText("快速上手") || !tt.HasText("接入 Agent") {
		t.Errorf("quick start is missing; texts %q", tt.Texts())
	}
	if tt.HasText("检查基础环境，确认 weeco 可以开始工作。") {
		t.Errorf("the old page intro is still rendered")
	}

	// ⌘R runs the check again, without a window toast.
	before := a.report.Peek().GeneratedAt
	tt.Key(ui.Cmd, ui.KeyR)
	waitFor(t, tt, "the recheck", func() bool {
		return !a.busy.Peek() && !a.report.Peek().GeneratedAt.Equal(before)
	})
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
	tt := ui.NewTester(a.View, 960, 700)
	t.Cleanup(tt.Close)

	// The first frame is the strip itself, saying it is still working.
	for _, text := range []string{"正在检测", "全局配置", "快速上手"} {
		if !tt.HasText(text) {
			t.Fatalf("loading strip missing %q; texts %q", text, tt.Texts())
		}
	}
	close(gate)
	waitReady(t, a, tt)
	if !tt.HasText("环境就绪") || !tt.HasText("全局配置") {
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

	waitFor(t, tt, "inline detection error", func() bool {
		return strings.Contains(strings.Join(tt.Texts(), "\n"), "检测失败：")
	})
	texts := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(texts, "检测失败：") || !strings.Contains(texts, "请确认 Herdr 与各 Agent CLI 已安装并可运行") {
		t.Errorf("detection error has no Chinese summary and next step; texts %q", tt.Texts())
	}
	if strings.Contains(texts, "herdr probe exploded") {
		t.Errorf("raw detection error is still in the summary; texts %q", tt.Texts())
	}
	if got := a.detectErrDetail.Peek(); got != "herdr probe exploded" {
		t.Errorf("original detection error not kept for the tooltip: %q", got)
	}
	if tt.HasText("检查中") {
		t.Errorf("the skeleton still spins after a failed probe; texts %q", tt.Texts())
	}
	m.SetDetectError(nil)
	click(t, tt, "重试")
	waitReady(t, a, tt)
	if !tt.HasText("环境就绪") || !tt.HasText("全局配置") {
		t.Errorf("retry did not recover; texts %q", tt.Texts())
	}
	if got := a.detectErrDetail.Peek(); got != "" {
		t.Errorf("detection error detail stayed after recovery: %q", got)
	}
	noUntracked(t, tt)
}

func TestOverviewAllGoodEmptyState(t *testing.T) {
	m := app.NewMockGood()
	a, tt := open(t, m)

	if len(openFindings(a.report.Peek())) != 0 {
		t.Fatalf("mock-good has findings: %+v", openFindings(a.report.Peek()))
	}
	if !tt.HasText("环境就绪") {
		t.Errorf("all-good state missing; texts %q", tt.Texts())
	}
	if !tt.HasText("4 / 4 Agent 已启用") {
		t.Errorf("agent count chip missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestSidebarNavigationKeepsDraft(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	if a.page.Peek() != PageMembers {
		t.Fatalf("page = %q", a.page.Peek())
	}
	if !tt.HasText("高级") || !tt.HasText("画师") || !tt.HasText("思考强度") {
		t.Errorf("members page incomplete; texts %q", tt.Texts())
	}

	// Change the mid level's effort, then leave and come back: the applied
	// value is already on disk and the editor follows it.
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if got := m.Config().Levels["mid"][0].Effort; got != "high" {
		t.Fatalf("saved mid effort = %q, want high", got)
	}
	if a.isDirty() {
		t.Errorf("draft differs from the file after an instant apply")
	}
	click(t, tt, "概览")
	click(t, tt, "成员")
	if !tt.HasText("思考强度，高") {
		t.Errorf("editor did not keep the applied value across pages; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestMembersLegacyDraftControlsAreGone checks the removed draft model: no
// save bar, no discard dialog, no ⌘S toast; an edit is already applied.
func TestMembersLegacyDraftControlsAreGone(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if m.Saves() != 1 {
		t.Fatalf("saves = %d, want 1 for the applied edit", m.Saves())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if m.Saves() != 1 {
		t.Errorf("⌘S wrote the file again: saves = %d", m.Saves())
	}
	for _, text := range []string{"有未保存的更改", "放弃未保存的更改？", "已保存到"} {
		if tt.HasText(text) {
			t.Errorf("legacy draft UI %q still shows; texts %q", text, tt.Texts())
		}
	}
	if a.isDirty() {
		t.Errorf("draft differs from the saved file")
	}
	noUntracked(t, tt)
}

// TestMembersLevelSegmentsFitAndAdapt checks that the four level segments
// stay in one horizontal row inside the window, at the narrow minimum and
// when the window grows.
func TestMembersLevelCardsFitAndAdapt(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员")
	labels := []string{"高级，2 个候选", "常规，1 个候选", "轻量，2 个候选", "临时，1 个候选"}
	wide := levelCardBoxes(t, tt, labels)
	for i := 1; i < len(wide); i++ {
		if wide[i].X <= wide[i-1].X {
			t.Fatalf("level cards are out of order: %v", wide)
		}
		if wide[i].Y != wide[0].Y {
			t.Errorf("card %q is not on the desktop row: y=%.1f, row y=%.1f", labels[i], wide[i].Y, wide[0].Y)
		}
	}
	last := wide[3]
	if last.X+last.W >= 1024+1 {
		t.Errorf("fourth card is outside the 1024 window: %.1f..%.1f", last.X, last.X+last.W)
	}

	tt.Resize(760, 580)
	tt.Frame()
	narrow := levelCardBoxes(t, tt, labels)
	if narrow[0].Y != narrow[1].Y || narrow[2].Y != narrow[3].Y {
		t.Fatalf("narrow grid is not 2×2: %v", narrow)
	}
	if narrow[2].Y <= narrow[0].Y {
		t.Errorf("the second narrow row did not move down: %v", narrow)
	}
	for i, r := range narrow {
		if r.X < 0 || r.X+r.W > 760 {
			t.Errorf("card %q outside the 760 window: %.1f..%.1f", labels[i], r.X, r.X+r.W)
		}
	}
	noUntracked(t, tt)
}

func levelCardBoxes(t *testing.T, tt *ui.Tester, labels []string) []ui.Rect {
	t.Helper()
	out := make([]ui.Rect, len(labels))
	for i, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("level card %q missing; texts %q", label, tt.Texts())
		}
		out[i] = r
	}
	return out
}

func TestMembersLevelSwitchKeepsEditorInPlace(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员")
	before, ok := tt.Find("常规候选链")
	if !ok {
		t.Fatalf("mid editor header missing; texts %q", tt.Texts())
	}
	click(t, tt, "高级，2 个候选")
	// Sample while the old panel is still fading and the new one entering.
	tt.Advance(60 * time.Millisecond)
	during, ok := tt.Find("高级候选链")
	if !ok {
		t.Fatalf("senior editor header missing during the transition; texts %q", tt.Texts())
	}
	tt.Advance(500 * time.Millisecond)
	after, ok := tt.Find("高级候选链")
	if !ok {
		t.Fatalf("senior editor header missing after the transition; texts %q", tt.Texts())
	}
	if diff := during.Y - after.Y; diff > 0.5 || diff < -0.5 {
		t.Errorf("editor moved %.1fpt vertically during the switch (%.1f -> %.1f)", diff, during.Y, after.Y)
	}
	if diff := after.Y - before.Y; diff > 0.5 || diff < -0.5 {
		t.Errorf("editor top changed between levels: %.1f -> %.1f", before.Y, after.Y)
	}
	noUntracked(t, tt)
}

func TestMembersLevelCardsSwitchLevels(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员")
	if tt.HasText("更多") || tt.HasText("全局生效") {
		t.Fatalf("removed members controls still show; texts %q", tt.Texts())
	}
	for _, text := range []string{"高级", "常规", "轻量", "临时"} {
		if !tt.HasText(text) {
			t.Fatalf("level card %q missing; texts %q", text, tt.Texts())
		}
	}
	if !tt.HasText("等级梯队") || !tt.HasText("自定义员工") || !tt.HasText("含内置画师；默认不用，负责人按描述或用户点名引入") {
		t.Fatalf("member sections missing; texts %q", tt.Texts())
	}
	if !tt.HasText("高级，2 个候选") || !tt.HasText("常规，1 个候选") {
		t.Fatalf("level card counts missing; texts %q", tt.Texts())
	}
	// Mid is the default level, so its detail card shows first.
	if !tt.HasText("常规候选链") || tt.HasText("高级候选链") {
		t.Fatalf("default level content wrong; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "高级，2 个候选")
	if !tt.HasText("高级候选链") || tt.HasText("常规候选链") {
		t.Errorf("senior level content wrong; texts %q", tt.Texts())
	}
	clickSettled(t, tt, "常规，1 个候选")
	if !tt.HasText("常规候选链") || tt.HasText("高级候选链") {
		t.Errorf("mid level did not come back; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAgentSwitchLinksAndOnlyUnlinks(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	const piSwitch = "为 Pi 启用 weeco 技能与 Herdr integration"

	click(t, tt, "集成")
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

	click(t, tt, "集成")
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

	click(t, tt, "集成")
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

	click(t, tt, "集成")
	click(t, tt, "为 Pi 启用 weeco 技能与 Herdr integration")
	waitAgentIdle(t, a, tt, "pi")
	click(t, tt, "概览")
	if tt.HasText("Pi 的技能链接") || tt.HasText("Pi 的技能链接尚未就绪") {
		t.Errorf("skill check belongs to the Agent page, not the overview")
	}
	if !tt.HasText("环境就绪") {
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

	click(t, tt, "集成")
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

	click(t, tt, "集成")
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
	if got := a.agentByID("pi").err.Peek(); !strings.Contains(got, "安装 Pi 的 Herdr integration 失败") ||
		!strings.Contains(got, "请确认 herdr 可用后重试") {
		t.Errorf("row error is not a Chinese, actionable summary: %q", got)
	}
	if got := a.agentByID("pi").errDetail.Peek(); got != "herdr failed" {
		t.Errorf("original error not kept for the tooltip: %q", got)
	}
	if tt.HasText("herdr failed") {
		t.Errorf("the raw error is still in the row summary")
	}
	noUntracked(t, tt)
}

func TestAgentEnableAutomaticallyReplacesCopy(t *testing.T) {
	m := app.NewMock()
	m.SetAgentSkill("pi", app.SkillCopy)
	a, tt := open(t, m)
	const piSwitch = "为 Pi 启用 weeco 技能与 Herdr integration"

	click(t, tt, "集成")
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
	noUntracked(t, tt)
}

func TestAgentAllInstalledHidesUninstalledGroup(t *testing.T) {
	m := app.NewMockGood()
	_, tt := open(t, m)
	click(t, tt, "集成")
	if tt.HasText("未检测到 CLI") {
		t.Errorf("empty uninstalled group still shows")
	}
	noUntracked(t, tt)
}

func TestAgentSwitchAutomaticallyResolvesConflict(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	const codexSwitch = "为 Codex 启用 weeco 技能与 Herdr integration"

	click(t, tt, "集成")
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
	if tt.HasText("冲突") || tt.HasText("备份并替换") {
		t.Errorf("the switch should not ask the user to explain or resolve the conflict; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersReorderAndDelete(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	clickSettled(t, tt, "高级，2 个候选")
	if got := a.draftPeek().Levels["senior"][0].Agent; got != "claude" {
		t.Fatalf("first senior agent = %q", got)
	}
	click(t, tt, "候选 1 下移")
	if got := a.draftPeek().Levels["senior"][0].Agent; got != "codex" {
		t.Errorf("after moving down, first senior agent = %q", got)
	}
	click(t, tt, "候选 2 上移")
	if got := a.draftPeek().Levels["senior"][0].Agent; got != "claude" {
		t.Errorf("after moving back, first senior agent = %q", got)
	}
	click(t, tt, "添加备选")
	if got := len(a.draftPeek().Levels["senior"]); got != 3 {
		t.Fatalf("senior candidates = %d after add", got)
	}
	click(t, tt, "候选 3 删除")
	if got := len(a.draftPeek().Levels["senior"]); got != 2 {
		t.Errorf("senior candidates = %d after delete", got)
	}
	noUntracked(t, tt)
}

func TestMembersAgentMenu(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "Agent，Claude")
	click(t, tt, "Codex")
	if got := a.draftPeek().Levels["mid"][0].Agent; got != "codex" {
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

	click(t, tt, "成员")
	before := countExactTexts(tt.Texts(), "Codex")
	click(t, tt, "Agent，Claude")
	if after := countExactTexts(tt.Texts(), "Codex"); after > before {
		t.Fatalf("uninstalled Codex appears in the agent menu: %d -> %d; texts %q", before, after, tt.Texts())
	}
	click(t, tt, "Pi")
	if got := a.draftPeek().Levels["mid"][0].Agent; got != "pi" {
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

	click(t, tt, "成员")
	click(t, tt, "Agent，Claude")
	if !tt.HasText("未检测到已安装的 Agent") {
		t.Fatalf("empty agent menu has no explanation; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersBuiltinArtistIsConfigurable(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 700)
	click(t, tt, "编辑员工，画师")
	tt.Frame()
	if tt.HasText("只读") {
		t.Fatalf("artist is still shown as read-only; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("删除员工 画师"); ok {
		t.Fatal("the built-in artist has a delete button")
	}
	scroll(t, tt, 120)
	click(t, tt, "员工 Agent，Codex")
	click(t, tt, "Claude")
	if got := a.draftPeek().Employees[0].Agent; got != "claude" {
		t.Errorf("artist agent = %q, want claude", got)
	}
	click(t, tt, "员工思考强度，无")
	click(t, tt, "员工思考强度，高")
	if got := a.draftPeek().Employees[0].Effort; got != "high" {
		t.Fatalf("artist effort = %q, want high", got)
	}
	if got := m.Config().Employees[0]; got.Agent != "claude" || got.Effort != "high" {
		t.Errorf("saved artist = %+v", got)
	}
	if a.isDirty() {
		t.Errorf("artist edit was not applied immediately")
	}

	// ⌘Z restores the previous effort into the mounted editor and the file.
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := a.draftPeek().Employees[0].Effort; got != "none" {
		t.Errorf("artist effort after undo = %q, want none", got)
	}
	if got := m.Config().Employees[0].Effort; got != "none" {
		t.Errorf("saved artist effort after undo = %q, want none", got)
	}
	if !tt.HasText("员工思考强度，无") {
		t.Errorf("artist row did not follow the undo; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersEmployeeAgentMenuOffersOnlyInstalledAgents(t *testing.T) {
	m := app.NewMock()
	m.SetAgentInstalled("codex", false)
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 700)
	click(t, tt, "编辑员工，画师")
	tt.Frame()
	scroll(t, tt, 120)
	before := countExactTexts(tt.Texts(), "Codex")
	click(t, tt, "员工 Agent，Codex")
	if after := countExactTexts(tt.Texts(), "Codex"); after > before {
		t.Fatalf("uninstalled Codex appears in the employee menu: %d -> %d; texts %q", before, after, tt.Texts())
	}
	if err := tt.Click("OMP"); err == nil {
		t.Fatal("uninstalled OMP is selectable in the employee menu")
	}
	click(t, tt, "Claude")
	if got := a.draftPeek().Employees[0].Agent; got != "claude" {
		t.Errorf("employee agent = %q after choosing Claude, want claude", got)
	}
	noUntracked(t, tt)
}

func TestMembersEmployeeListAlwaysShowsBuiltinArtistFirst(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	artist := cfg.Employees[0]
	cfg.Employees = []app.Employee{
		{Name: "设计", Description: "视觉素材", Agent: "claude", Model: "", Effort: "none"},
		artist,
		{Name: "文档", Description: "说明文档", Agent: "claude", Model: "", Effort: "none"},
	}
	m.SetConfig(cfg)
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	tt.Frame()
	if a.isDirty() {
		t.Errorf("normalized order made the draft dirty")
	}
	first, ok := tt.Find("编辑员工，画师")
	if !ok {
		t.Fatalf("built-in artist row missing; texts %q", tt.Texts())
	}
	second, ok := tt.Find("编辑员工，设计")
	if !ok {
		t.Fatalf("custom employee row missing; texts %q", tt.Texts())
	}
	third, ok := tt.Find("编辑员工，文档")
	if !ok {
		t.Fatalf("second custom employee row missing; texts %q", tt.Texts())
	}
	if !(first.Y < second.Y && second.Y < third.Y) {
		t.Errorf("artist is not first: %.1f %.1f %.1f", first.Y, second.Y, third.Y)
	}
	if got := a.draftPeek().Employees; got[0].Builtin != app.BuiltinArtist || got[1].Name != "设计" || got[2].Name != "文档" {
		t.Errorf("draft order = %+v", got)
	}
	noUntracked(t, tt)
}

func TestMembersEmployeeListShowsBuiltinFirstAndCollapses(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees,
		app.Employee{Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "sonnet", Effort: "high"},
		app.Employee{Name: "文档员", Description: "", Agent: "claude", Model: "", Effort: "none"},
	)
	m.SetConfig(cfg)
	_, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	tt.Frame()
	for _, text := range []string{"自定义员工", "画师", "内置", "发布负责人", "发布前的回归与回滚", "文档员", "未填写使用场景", "默认"} {
		if !tt.HasText(text) {
			t.Errorf("employee list text %q missing; texts %q", text, tt.Texts())
		}
	}
	first, ok := tt.Find("编辑员工，画师")
	if !ok {
		t.Fatalf("built-in artist row missing; texts %q", tt.Texts())
	}
	second, ok := tt.Find("编辑员工，发布负责人")
	if !ok {
		t.Fatalf("custom employee row missing; texts %q", tt.Texts())
	}
	third, ok := tt.Find("编辑员工，文档员")
	if !ok {
		t.Fatalf("third employee row missing; texts %q", tt.Texts())
	}
	if !(first.Y < second.Y && second.Y < third.Y) {
		t.Errorf("employees out of order: %.1f %.1f %.1f", first.Y, second.Y, third.Y)
	}
	if countExactTexts(tt.Texts(), "内置") != 1 {
		t.Errorf("builtin badge count = %d, want one", countExactTexts(tt.Texts(), "内置"))
	}

	// A second click folds the row and takes the editor with it.
	click(t, tt, "编辑员工，发布负责人")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("员工模型") {
		t.Fatalf("employee editor did not open; texts %q", tt.Texts())
	}
	click(t, tt, "编辑员工，发布负责人")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.HasText("员工模型") {
		t.Errorf("employee editor did not fold; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAddEmployeeStaysUnwrittenUntilFieldsAreFilled(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "添加员工")
	tt.Frame()
	if len(a.draftPeek().Employees) != 2 {
		t.Fatalf("draft employees = %+v", a.draftPeek().Employees)
	}
	if !a.employees.Peek()[1].open.Peek() {
		t.Errorf("a new employee did not expand")
	}
	if m.Saves() != 0 || len(m.Config().Employees) != 1 {
		t.Errorf("an empty employee reached disk: saves=%d config=%+v", m.Saves(), m.Config().Employees)
	}
	for _, text := range []string{"未命名", "填写员工名称", "填写使用场景", "2 处待修正"} {
		if !tt.HasText(text) {
			t.Errorf("new employee state %q missing; texts %q", text, tt.Texts())
		}
	}
	scroll(t, tt, 400)
	tt.Frame()

	// The name commits on Enter but the description is still missing, so
	// nothing is written yet.
	click(t, tt, "名称")
	tt.Type("发布负责人")
	tt.Key(0, ui.KeyEnter)
	if m.Saves() != 0 {
		t.Fatalf("a half-filled employee was written: saves = %d", m.Saves())
	}
	if tt.HasText("填写员工名称") {
		t.Errorf("name error survived a filled name; texts %q", tt.Texts())
	}
	if !tt.HasText("填写使用场景") {
		t.Errorf("description error missing; texts %q", tt.Texts())
	}

	click(t, tt, "使用场景")
	tt.Type("发布前的回归与回滚")
	tt.Key(0, ui.KeyEnter)
	if m.Saves() != 1 {
		t.Fatalf("a complete employee was not written: saves = %d, problems %+v", m.Saves(), a.problemsPeek())
	}
	got := m.Config().Employees
	if len(got) != 2 || got[1].Name != "发布负责人" || got[1].Description != "发布前的回归与回滚" {
		t.Errorf("saved employee = %+v", got)
	}
	if a.isDirty() {
		t.Errorf("employee edit not applied immediately")
	}
	noUntracked(t, tt)
}

func TestEmployeeTextCommitsOnceOnBlur(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "", Effort: "none",
	})
	m.SetConfig(cfg)
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "编辑员工，发布负责人")
	tt.Frame()
	click(t, tt, "名称")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("发布与回归")
	if m.Saves() != 0 {
		t.Fatalf("typing wrote the file per keystroke: saves = %d", m.Saves())
	}
	if got := a.draftPeek().Employees[1].Name; got != "发布与回归" {
		t.Fatalf("draft name = %q", got)
	}
	tt.Key(0, ui.KeyTab)
	if m.Saves() != 1 {
		t.Fatalf("blur did not apply the text edit: saves = %d", m.Saves())
	}
	if got := m.Config().Employees[1].Name; got != "发布与回归" {
		t.Errorf("saved name = %q", got)
	}
	tt.Frame()
	if _, ok := tt.Find("编辑员工，发布与回归"); !ok {
		t.Fatalf("summary label kept the old name; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("编辑员工，发布负责人"); ok {
		t.Errorf("old summary label still present")
	}
	if _, ok := tt.Find("删除员工 发布与回归"); !ok {
		t.Errorf("delete label did not follow the edited name; texts %q", tt.Texts())
	}

	// The description follows the same commit path and repaints the summary.
	click(t, tt, "使用场景")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("发布前的回归、灰度与回滚演练")
	tt.Key(0, ui.KeyTab)
	if m.Saves() != 2 {
		t.Fatalf("description blur did not apply once: saves = %d", m.Saves())
	}
	if got := m.Config().Employees[1].Description; got != "发布前的回归、灰度与回滚演练" {
		t.Errorf("saved description = %q", got)
	}
	tt.Frame()
	// Fold the row so the assertion can only see the summary, not the input.
	click(t, tt, "编辑员工，发布与回归")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("发布前的回归、灰度与回滚演练") {
		t.Errorf("summary description did not follow the edit; texts %q", tt.Texts())
	}
	if tt.HasText("发布前的回归与回滚") {
		t.Errorf("old summary description still shown; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestEmployeeAddUndoSkipsInvalidDraft(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "添加员工")
	tt.Frame()

	// The empty draft and the half-filled name are invalid, so neither may
	// become a history step. Only the completed employee is written.
	click(t, tt, "名称")
	tt.Type("发布负责人")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "使用场景")
	tt.Type("发布前的回归与回滚")
	tt.Key(0, ui.KeyEnter)
	// Leave the text field before ⌘Z: inside it, ⌘Z is the field's own undo.
	tt.Key(0, ui.KeyTab)
	if m.Saves() != 1 {
		t.Fatalf("saves = %d, want the one complete employee", m.Saves())
	}
	if len(a.draftPeek().Employees) != 2 || len(m.Config().Employees) != 2 {
		t.Fatalf("employee not added: draft %+v file %+v", a.draftPeek().Employees, m.Config().Employees)
	}

	tt.Key(ui.Cmd, ui.KeyZ)
	if got := a.draftPeek().Employees; len(got) != 1 {
		t.Fatalf("one undo landed on an invalid draft: %+v", got)
	}
	if got := m.Config().Employees; len(got) != 1 {
		t.Errorf("one undo left the employee on disk: %+v", got)
	}
	if len(a.problemsPeek()) != 0 {
		t.Errorf("undo restored an invalid configuration: %+v", a.problemsPeek())
	}
	if a.isDirty() {
		t.Errorf("undo left the draft dirty")
	}
	if tt.HasText("发布负责人") || tt.HasText("2 处待修正") {
		t.Errorf("undo left the invalid employee UI; texts %q", tt.Texts())
	}

	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if got := a.draftPeek().Employees; len(got) != 2 || got[1].Name != "发布负责人" {
		t.Errorf("redo did not restore the employee: %+v", got)
	}
	if got := m.Config().Employees; len(got) != 2 || got[1].Name != "发布负责人" {
		t.Errorf("redo did not write the employee: %+v", got)
	}
	if a.isDirty() {
		t.Errorf("redo left the draft dirty")
	}
	noUntracked(t, tt)
}

func TestEmployeeInvalidDescriptionFixIsOneUndoStep(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "", Effort: "none",
	})
	m.SetConfig(cfg)
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "编辑员工，发布负责人")
	tt.Frame()
	click(t, tt, "使用场景")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyTab)
	if len(a.problemsPeek()) == 0 {
		t.Fatal("an empty description was accepted")
	}
	if a.CanUndo() {
		t.Error("the invalid clear entered the undo history")
	}
	if m.Saves() != 0 {
		t.Errorf("invalid clear wrote the file: saves = %d", m.Saves())
	}
	if !a.State().HasPendingErrors {
		t.Error("window state does not report the pending error")
	}

	click(t, tt, "使用场景")
	tt.Type("新的发布检查")
	tt.Key(0, ui.KeyTab)
	if len(a.problemsPeek()) != 0 {
		t.Fatalf("fix still invalid: %+v", a.problemsPeek())
	}
	if m.Saves() != 1 {
		t.Fatalf("the legal fix was not written: saves = %d", m.Saves())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := m.Config().Employees[1].Description; got != "发布前的回归与回滚" {
		t.Errorf("one undo did not return to the last legal description: %q", got)
	}
	if a.isDirty() || len(a.problemsPeek()) != 0 {
		t.Errorf("undo left an invalid or dirty draft: dirty=%v problems=%+v", a.isDirty(), a.problemsPeek())
	}
	noUntracked(t, tt)
}

func TestEmployeeDeleteAndUndo(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "", Effort: "none",
	})
	m.SetConfig(cfg)
	_, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "编辑员工，画师")
	tt.Frame()
	if _, ok := tt.Find("删除员工 画师"); ok {
		t.Fatal("the built-in artist has a delete button")
	}
	click(t, tt, "编辑员工，画师")
	tt.Frame()
	click(t, tt, "编辑员工，发布负责人")
	tt.Frame()
	click(t, tt, "删除员工 发布负责人")
	if m.Saves() != 1 {
		t.Fatalf("delete did not persist: saves = %d", m.Saves())
	}
	if len(m.Config().Employees) != 1 {
		t.Errorf("file employees = %+v", m.Config().Employees)
	}
	if tt.HasText("发布负责人") {
		t.Errorf("deleted employee still shown; texts %q", tt.Texts())
	}

	tt.Key(ui.Cmd, ui.KeyZ)
	if !tt.HasText("发布负责人") {
		t.Errorf("undo did not restore the employee row; texts %q", tt.Texts())
	}
	if got := m.Config().Employees; len(got) != 2 || got[1].Name != "发布负责人" {
		t.Errorf("undo did not restore the file: %+v", got)
	}
	noUntracked(t, tt)
}

func TestEmployeeModelEffortAndAgentFollowTheCandidateControls(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "", Effort: "none",
	})
	m.SetConfig(cfg)
	_, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "编辑员工，发布负责人")
	tt.Frame()

	click(t, tt, "员工 Agent，Claude")
	click(t, tt, "Codex")
	if got := m.Config().Employees[1].Agent; got != "codex" {
		t.Fatalf("saved employee agent = %q, want codex", got)
	}

	click(t, tt, "员工模型")
	tt.Type("gpt-6.2-sol")
	tt.Key(0, ui.KeyEnter)
	if got := m.Config().Employees[1].Model; got != "gpt-6.2-sol" {
		t.Errorf("saved employee model = %q", got)
	}

	click(t, tt, "员工思考强度，无")
	click(t, tt, "员工思考强度，高")
	if got := m.Config().Employees[1].Effort; got != "high" {
		t.Errorf("saved employee effort = %q", got)
	}
	noUntracked(t, tt)
}

func TestEmployeeReservedOrDuplicateNameIsRejected(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "添加员工")
	tt.Frame()
	scroll(t, tt, 400)
	tt.Frame()
	click(t, tt, "名称")
	tt.Type("画师")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "使用场景")
	tt.Type("视觉素材")
	tt.Key(0, ui.KeyEnter)
	if len(a.problemsPeek()) == 0 {
		t.Fatal("reserved and duplicate name accepted")
	}
	if m.Saves() != 0 {
		t.Errorf("invalid employee was written: saves = %d", m.Saves())
	}
	if !tt.HasText("名称 \"画师\" 是保留字") && !tt.HasText("与员工 1 的重名（不区分 ASCII 大小写）") {
		t.Errorf("reserved/duplicate name error missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersEmployeeSectionHasNoWorkflowSwitches(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "", Effort: "none",
	})
	m.SetConfig(cfg)
	_, tt := open(t, m)
	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "编辑员工，发布负责人")
	tt.Frame()
	for _, text := range []string{"工作流", "独立检查", "权限", "工作类型", "代码回收", "GC", "key", "alias", "内置专业员工"} {
		if tt.HasText(text) {
			t.Errorf("out-of-scope employee control %q is shown; texts %q", text, tt.Texts())
		}
	}
	noUntracked(t, tt)
}

func TestEmployeeSectionStructureInDarkMode(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "sonnet", Effort: "high",
	})
	m.SetConfig(cfg)
	a := New(m.Services())
	tt := ui.NewTester(a.View, 1024, 720)
	t.Cleanup(tt.Close)
	tt.SetDark(true)
	waitReady(t, a, tt)
	waitFor(t, tt, "the model catalog", func() bool { return a.modelsLoaded.Peek() })
	click(t, tt, "成员")
	scroll(t, tt, 1400)
	click(t, tt, "编辑员工，发布负责人")
	tt.Frame()
	for _, text := range []string{"自定义员工", "发布负责人", "员工模型", "员工思考强度，高"} {
		if !tt.HasText(text) {
			t.Errorf("dark employee structure %q missing; texts %q", text, tt.Texts())
		}
	}
	if img := tt.Image(); img == nil || float32(img.Bounds().Dx()) != 1024 {
		t.Errorf("dark frame not drawn: %v", img)
	}
	noUntracked(t, tt)
}

func TestMembersDragReordersAndReachesTheEnd(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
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
	if got := a.draftPeek().Levels["senior"][0].Agent; got != "codex" {
		t.Errorf("after dragging to the end, first senior agent = %q", got)
	}
	if got := a.draftPeek().Levels["senior"][1].Agent; got != "claude" {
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

func TestMembersLevelCardsSummarizeProblems(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "添加备选")
	click(t, tt, "添加备选")
	// Both new candidates are Claude with the CLI default model, so the
	// third repeats the second: the mid card and the detail header both say
	// one problem.
	if !tt.HasText("常规，3 个候选") {
		t.Fatalf("mid card count missing; texts %q", tt.Texts())
	}
	if !tt.HasText("● 1") {
		t.Errorf("mid card problem count missing; texts %q", tt.Texts())
	}
	if !tt.HasText("1 处待修正") {
		t.Errorf("detail header problem count missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestMembersLevelCardsExplainTheWork(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "成员")
	for _, text := range []string{"复杂 · 跨模块", "日常 · 单模块", "机械 · 单文件", "一次性 · 快速", "自定义员工", "含内置画师；默认不用，负责人按描述或用户点名引入"} {
		if !tt.HasText(text) {
			t.Errorf("level scene %q missing; texts %q", text, tt.Texts())
		}
	}
	for _, old := range []string{"资深", "中级", "初级", "候选 1 为主选；启动失败后自动尝试下一个候选。", "画师卡片", "专职插画 · 单候选"} {
		if tt.HasText(old) {
			t.Errorf("old copy %q still shows; texts %q", old, tt.Texts())
		}
	}
	noUntracked(t, tt)
}

func TestMembersLevelCardsShowProblems(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	// Make a duplicate in senior: two added Claude candidates match each
	// other, but neither matches senior's existing Claude/Opus row.
	clickSettled(t, tt, "高级，2 个候选")
	click(t, tt, "添加备选")
	click(t, tt, "添加备选")
	if n := a.levelProblemCount("senior"); n != 1 {
		t.Fatalf("senior problems = %d, want 1", n)
	}
	clickSettled(t, tt, "常规，1 个候选")
	if !tt.HasText("高级，4 个候选") {
		t.Fatalf("senior card count did not follow the edit; texts %q", tt.Texts())
	}
	if !tt.HasText("● 1") {
		t.Fatalf("problem count on the non-current card missing; texts %q", tt.Texts())
	}
	dot, ok := tt.Find("● 1")
	if !ok {
		t.Fatalf("problem count has no bounds")
	}
	if dot.W > 30 || dot.H > 16 {
		t.Errorf("problem count is %.1fx%.1f, want a compact badge", dot.W, dot.H)
	}
	noUntracked(t, tt)
}

func TestMembersLevelCardsFitWithAllProblemDots(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	for _, level := range app.LevelNames {
		candidate := app.Candidate{Agent: "claude", Model: "sonnet", Effort: "medium"}
		cfg.Levels[level] = []app.Candidate{candidate, candidate}
	}
	m.SetConfig(cfg)

	a, tt := open(t, m)
	tt.Resize(760, 580)
	tt.Frame()
	click(t, tt, "成员")
	tt.Frame()
	for _, level := range app.LevelNames {
		if n := a.levelProblemCount(level); n != 1 {
			t.Fatalf("%s problems = %d, want 1", level, n)
		}
	}
	labels := []string{"高级，2 个候选", "常规，2 个候选", "轻量，2 个候选", "临时，2 个候选"}
	rows := levelCardBoxes(t, tt, labels)
	for i, r := range rows {
		if r.X < 0 || r.X+r.W > 760 {
			t.Errorf("card %q outside the 760 window: %.1f..%.1f", labels[i], r.X, r.X+r.W)
		}
	}
	if rows[0].Y != rows[1].Y || rows[2].Y != rows[3].Y {
		t.Errorf("cards are not a 2×2 grid at 760: %v", rows)
	}
	if !tt.HasText("● 1") {
		t.Errorf("problem counts missing")
	}
	noUntracked(t, tt)
}

func TestMembersUninstalledAgentWarnsButSaves(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Levels["mid"] = []app.Candidate{{Agent: "omp", Model: "", Effort: "low"}}
	cfg.Employees[0].Agent = "omp"
	cfg.Employees[0].Effort = "low"
	m.SetConfig(cfg)
	a, tt := open(t, m)

	click(t, tt, "成员")
	// The saved file may name an Agent this machine lacks. The value stays
	// visible and warned about; it is simply no longer offered in the menu.
	if !tt.HasText("未检测到 OMP CLI；这个候选启动时会失败。") {
		t.Fatalf("uninstalled Agent warning missing; texts %q", tt.Texts())
	}
	if len(a.problemsPeek()) != 0 {
		t.Errorf("availability warning became a validation problem: %+v", a.problemsPeek())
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

	// The employee says the same thing in its own words.
	scroll(t, tt, 800)
	click(t, tt, "编辑员工，画师")
	tt.Frame()
	if !tt.HasText("未检测到 OMP CLI；这名员工启动时会失败。") {
		t.Errorf("employee availability warning missing; texts %q", tt.Texts())
	}
	if got := m.Config().Employees[0].Agent; got != "omp" {
		t.Errorf("saved employee agent = %q, want omp", got)
	}
	noUntracked(t, tt)
}

func TestAgentUninstalledAlwaysListed(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	click(t, tt, "集成")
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
	if !tt.HasText("1.0.2") || !tt.HasText("0.12.3") {
		t.Errorf("versions missing; texts %q", tt.Texts())
	}
	if tt.HasText("环境检测") {
		t.Errorf("the About page still repeats the environment check; texts %q", tt.Texts())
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
	if !tt.HasText("点击「检查更新」打开更新窗口。") {
		t.Errorf("plugin mode leaves the update row without a real explanation; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestAboutIsFreeOfTheEnvironmentCheck(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "关于")
	scroll(t, tt, 200)

	if tt.HasText("重新检测") || tt.HasText("环境检测") {
		t.Errorf("About repeats the environment check; texts %q", tt.Texts())
	}
	for _, text := range []string{"软件更新", "诊断信息"} {
		if !tt.HasText(text) {
			t.Errorf("About action %q missing; texts %q", text, tt.Texts())
		}
	}
	noUntracked(t, tt)
}

func TestAgentsToolbarHoldsCountsAndRecheck(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "集成")

	for _, text := range []string{"全部 4", "已安装 3", "已启用 1", "未安装 1"} {
		if !tt.HasText(text) {
			t.Errorf("filter pill %q missing; texts %q", text, tt.Texts())
		}
	}
	recheck, ok := tt.Find("重新检测")
	if !ok {
		t.Fatalf("recheck action missing; texts %q", tt.Texts())
	}
	first, ok := tt.Find("Claude")
	if !ok {
		t.Fatalf("first Agent row missing; texts %q", tt.Texts())
	}
	if recheck.Y+recheck.H > first.Y {
		t.Errorf("recheck is not in the toolbar above the list: recheck y=%.1f..%.1f, row y=%.1f",
			recheck.Y, recheck.Y+recheck.H, first.Y)
	}
	noUntracked(t, tt)
}

func TestPagesHaveStructureInLightDarkAndNarrow(t *testing.T) {
	pages := []struct {
		page  string
		label string
		key   string
	}{
		{PageOverview, "概览", "环境就绪"},
		{PageMembers, "成员", "等级梯队"},
		{PageAgents, "集成", "Claude"},
		{PageAbout, "关于", "Weeco"},
	}
	cases := []struct {
		name   string
		dark   bool
		reduce bool
		width  float32
		height float32
	}{
		{"light", false, false, 1024, 720},
		{"dark", true, false, 1024, 720},
		{"narrow", false, false, 760, 580},
		{"narrow-dark", true, true, 760, 580},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := app.NewMock()
			a := New(m.Services())
			tt := ui.NewTester(a.View, c.width, c.height)
			t.Cleanup(tt.Close)
			tt.SetDark(c.dark)
			if c.reduce {
				tt.SetReduceMotion(true)
			}
			waitReady(t, a, tt)
			waitFor(t, tt, "the model catalog", func() bool { return a.modelsLoaded.Peek() })
			tt.Advance(250 * time.Millisecond)
			for _, p := range pages {
				click(t, tt, p.label)
				tt.Frame()
				if !tt.HasText(p.key) {
					t.Errorf("%s: structure text %q missing; texts %q", p.page, p.key, tt.Texts())
					continue
				}
				r, ok := tt.Find(p.key)
				if !ok {
					t.Errorf("%s: %q has no bounds", p.page, p.key)
					continue
				}
				if r.X < -0.5 || r.Y < -0.5 || r.X+r.W > c.width+0.5 || r.Y+r.H > c.height+0.5 {
					t.Errorf("%s: %q at %.1f,%.1f %.1fx%.1f overflows %.0fx%.0f",
						p.page, p.key, r.X, r.Y, r.W, r.H, c.width, c.height)
				}
				if img := tt.Image(); img == nil || float32(img.Bounds().Dx()) != c.width {
					t.Errorf("%s: frame not drawn at width %.0f: %v", p.page, c.width, img)
				}
			}
			noUntracked(t, tt)
		})
	}
}

func TestDetectionErrorStateStructure(t *testing.T) {
	cases := []struct {
		width float32
		dark  bool
	}{
		{1024, false},
		{760, false},
		{1024, true},
		{760, true},
	}
	for _, c := range cases {
		theme := "light"
		if c.dark {
			theme = "dark"
		}
		t.Run(fmt.Sprintf("%.0f-%s", c.width, theme), func(t *testing.T) {
			m := app.NewMock()
			m.SetDetectError(errors.New("herdr probe exploded"))
			a := New(m.Services())
			tt := ui.NewTester(a.View, c.width, 580)
			t.Cleanup(tt.Close)
			tt.SetDark(c.dark)
			waitFor(t, tt, "the detection error", func() bool {
				return strings.Contains(strings.Join(tt.Texts(), "\n"), "检测失败")
			})
			if !tt.HasText("检测失败") || !tt.HasText("请确认 Herdr 与各 Agent CLI 已安装并可运行") {
				t.Errorf("error state lacks its Chinese summary; texts %q", tt.Texts())
			}
			if !tt.HasText("重试") {
				t.Fatalf("error state has no retry action; texts %q", tt.Texts())
			}
			r, ok := tt.Find("重试")
			if !ok {
				t.Fatalf("retry has no bounds")
			}
			if r.X < 0 || r.Y < 0 || r.X+r.W > c.width || r.Y+r.H > 580 {
				t.Errorf("retry overflows the window: %+v", r)
			}
			if img := tt.Image(); img == nil || float32(img.Bounds().Dx()) != c.width {
				t.Errorf("frame not drawn at width %.0f: %v", c.width, img)
			}
			for _, label := range []string{"成员", "集成", "关于", "概览"} {
				click(t, tt, label)
				tt.Frame()
				if img := tt.Image(); img == nil {
					t.Errorf("%s did not render in the error state", label)
				}
			}
			noUntracked(t, tt)
		})
	}
}

func TestNarrowWindowKeepsAllPages(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.Resize(700, 560)
	for _, label := range []string{"成员", "集成", "关于", "概览"} {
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

	click(t, tt, "成员")
	click(t, tt, "模型")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("my-custom-model")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	if got := a.draftPeek().Levels["mid"][0].Model; got != "my-custom-model" {
		t.Fatalf("model = %q after typing a custom value, want my-custom-model", got)
	}
	noUntracked(t, tt)
}

func TestMembersModelPullDownChooses(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "选择模型")
	click(t, tt, "Opus")
	if got := a.draftPeek().Levels["mid"][0].Model; got != "opus" {
		t.Fatalf("model = %q after choosing from the pull-down, want opus", got)
	}
	click(t, tt, "选择模型")
	click(t, tt, "默认")
	if got := a.draftPeek().Levels["mid"][0].Model; got != "" {
		t.Fatalf("model = %q after choosing the default, want empty", got)
	}
	noUntracked(t, tt)
}

func TestMembersEffortFollowsTheChosenModel(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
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
	if got := a.draftPeek().Levels["mid"][0].Effort; got != "medium" {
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

	click(t, tt, "成员")
	click(t, tt, "Agent，Claude")
	click(t, tt, "Codex")
	if got := a.draftPeek().Levels["mid"][0].Model; got != "" {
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

	click(t, tt, "成员")
	if !tt.HasText("无法读取模型目录") || !tt.HasText("请确认对应 Agent CLI 已安装并可运行") {
		t.Fatalf("catalog failure lacks a Chinese, actionable summary; texts %q", tt.Texts())
	}
	if !tt.HasText("claude 的模型命令超时") {
		t.Fatalf("catalog failure lost the original error; texts %q", tt.Texts())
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
	click(t, tt, "成员")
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
	click(t, tt, "成员")
	if len(a.problemsPeek()) == 0 {
		t.Fatalf("a model/effort pair its CLI rejects was not flagged")
	}
	if !tt.HasText("不支持思考强度") {
		t.Errorf("inline effort problem missing; texts %q", tt.Texts())
	}
	if tt.HasText("不在该模型的支持列表中") {
		t.Errorf("duplicate catalog effort notice should not repeat the validation error; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("思考强度，最高"); ok {
		t.Errorf("unsupported effort option must not appear in the segmented control; texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if m.Saves() != 0 {
		t.Fatalf("saves = %d, want 0 while the model does not support the effort", m.Saves())
	}
	// Picking a supported effort clears the error and persists immediately.
	click(t, tt, "思考强度，高")
	if len(a.problemsPeek()) != 0 {
		t.Errorf("problems remained after choosing a supported effort: %+v", a.problemsPeek())
	}
	if got := m.Config().Levels["mid"][0].Effort; got != "high" {
		t.Errorf("saved effort = %q, want high", got)
	}
	noUntracked(t, tt)
}

func TestMembersModelSwitchResetsUnsupportedEffort(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Levels["mid"] = []app.Candidate{{Agent: "claude", Model: "sonnet", Effort: "max"}}
	m.SetConfig(cfg)

	a, tt := open(t, m)
	click(t, tt, "成员")
	click(t, tt, "选择模型")
	click(t, tt, "Haiku")
	tt.Frame()

	if got := a.draftPeek().Levels["mid"][0].Effort; got != "none" {
		t.Errorf("effort = %q after switching to Haiku (which lacks max), want none", got)
	}
	if _, ok := tt.Find("思考强度，最高"); ok {
		t.Errorf("unsupported max option still shown after switching to Haiku; texts %q", tt.Texts())
	}
	if len(a.problemsPeek()) != 0 {
		t.Errorf("unexpected validation problems after switching model: %+v", a.problemsPeek())
	}
	noUntracked(t, tt)
}

func TestMembersUnknownEffortModelNeverShowsExtraOption(t *testing.T) {
	m := app.NewMock()
	m.SetModelCatalog(app.ModelCatalog{
		Agents: map[string]app.AgentModelCatalog{
			"pi": {
				Agent: "pi",
				Models: []app.ModelOption{
					{Value: "zai/glm-4.7", Label: "zai/glm-4.7", EffortsKnown: false},
					{Value: "openai/gpt-5", Label: "GPT-5", Efforts: []string{"low", "high"}, EffortsKnown: true},
				},
			},
		},
	})
	cfg := m.Config()
	cfg.Levels["mid"] = []app.Candidate{{Agent: "pi", Model: "zai/glm-4.7", Effort: "high"}}
	m.SetConfig(cfg)

	a, tt := open(t, m)
	click(t, tt, "成员")

	// Loaded from disk: must NOT render a bogus "高" button next to "无".
	if _, ok := tt.Find("思考强度，高"); ok {
		t.Errorf("unlisted effort button '高' must not appear when model has no listed efforts; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("思考强度，无"); !ok {
		t.Fatalf("base '无' option missing; texts %q", tt.Texts())
	}
	// The model listing no efforts is normal and never announced; only the
	// stale saved value gets a short hint.
	for _, text := range tt.Texts() {
		if strings.Contains(text, "没有列出思考强度") {
			t.Errorf("unlisted-effort notice must not render, got %q", text)
		}
	}
	if !tt.HasText(`当前思考强度为 "high"，点击「无」可清除`) {
		t.Errorf("expected stale-effort hint on the loaded row; texts %q", tt.Texts())
	}
	// Clicking "无" clears the stale disk value and persists.
	click(t, tt, "思考强度，无")
	if got := m.Config().Levels["mid"][0].Effort; got != "none" {
		t.Errorf("saved effort = %q after clicking 无, want none", got)
	}
	if tt.HasText(`当前思考强度为 "high"`) {
		t.Errorf("stale-effort hint did not clear after clicking 无; texts %q", tt.Texts())
	}

	// Switch to a model with high, pick high, then switch back to zai/glm-4.7:
	// effort must auto-reset to none with no extra "高" pill.
	click(t, tt, "选择模型")
	click(t, tt, "GPT-5")
	click(t, tt, "思考强度，高")
	click(t, tt, "选择模型")
	click(t, tt, "zai/glm-4.7")
	tt.Frame()
	if got := a.draftPeek().Levels["mid"][0].Effort; got != "none" {
		t.Errorf("effort = %q after switching to model without listed efforts, want none", got)
	}
	if _, ok := tt.Find("思考强度，高"); ok {
		t.Errorf("extra '高' option leaked after switching to zai/glm-4.7; texts %q", tt.Texts())
	}
	for _, text := range tt.Texts() {
		if strings.Contains(text, "没有列出思考强度") || strings.Contains(text, "当前思考强度") {
			t.Errorf("switching to a no-effort model must render no notice, got %q", text)
		}
	}
	noUntracked(t, tt)
}

func TestAddCandidateResetsUnsupportedDefaultEffort(t *testing.T) {
	m := app.NewMock()
	m.SetModelCatalog(app.ModelCatalog{
		Agents: map[string]app.AgentModelCatalog{
			"claude": {
				Agent:               "claude",
				DefaultEfforts:      []string{"high", "max"},
				DefaultEffortsKnown: true,
				Models: []app.ModelOption{
					{Value: "glm", Label: "GLM", Efforts: []string{"high", "max"}, EffortsKnown: true},
				},
			},
		},
	})
	a, tt := open(t, m)
	click(t, tt, "成员")
	// "mid" defaults to effort "medium", which Claude's default model here does
	// not support. Adding a candidate must fall back to "none" cleanly.
	click(t, tt, "添加备选")
	tt.Frame()

	rows := a.draftPeek().Levels["mid"]
	if len(rows) < 2 {
		t.Fatalf("expected added candidate, got %d rows", len(rows))
	}
	if got := rows[len(rows)-1].Effort; got != "none" {
		t.Errorf("new candidate effort = %q, want none when level default is unsupported", got)
	}
	if _, ok := tt.Find("思考强度，中"); ok {
		t.Errorf("unsupported default '中' must not appear on newly added candidate")
	}
	noUntracked(t, tt)
}

func TestMembersCustomModelExplainsItsUnknownEfforts(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	click(t, tt, "模型")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("my-custom-model")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := a.draftPeek().Levels["mid"][0].Model; got != "my-custom-model" {
		t.Fatalf("model = %q after typing a custom value, want my-custom-model", got)
	}
	if !tt.HasText(`模型 "my-custom-model" 不在 Claude 的 CLI 列表中`) {
		t.Errorf("custom model notice missing; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestQuickStartCanvasActions checks the three-act canvas: the first act
// navigates to the integrations page, the third copies the command and says
// so in place, and the whole sheet folds and unfolds.
func TestQuickStartCanvasActions(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "前往集成")
	if a.page.Peek() != PageAgents {
		t.Fatalf("page = %q after 前往集成", a.page.Peek())
	}
	click(t, tt, "概览")

	click(t, tt, "复制 /weeco")
	if got := tt.Clipboard(); got != "/weeco " {
		t.Errorf("clipboard = %q, want the command", got)
	}
	if !tt.HasText("✓ 已复制") {
		t.Errorf("copy feedback missing; texts %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.HasText("✓ 已复制") {
		t.Errorf("copy feedback did not clear")
	}

	click(t, tt, "收起")
	tt.Frame()
	if !tt.HasText("快速上手 · 3 步开始使用 weeco") {
		t.Errorf("collapsed line missing; texts %q", tt.Texts())
	}
	if tt.HasText("接入 Agent") {
		t.Errorf("canvas still shows when collapsed; texts %q", tt.Texts())
	}
	click(t, tt, "展开")
	tt.Frame()
	if !tt.HasText("接入 Agent") {
		t.Errorf("canvas did not unfold; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestMembersCardsAndDetailStayInSync checks that an edit in the detail card
// moves the level card above it at once.
func TestMembersCardsAndDetailStayInSync(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员")
	if !tt.HasText("Claude · 中") {
		t.Fatalf("mid primary preview missing; texts %q", tt.Texts())
	}
	click(t, tt, "思考强度，高")
	if !tt.HasText("Claude · 高") {
		t.Errorf("mid card did not follow the effort edit; texts %q", tt.Texts())
	}
	click(t, tt, "添加备选")
	if !tt.HasText("常规，2 个候选") {
		t.Errorf("mid card did not follow the added candidate; texts %q", tt.Texts())
	}
	if !tt.HasText("备选 2") {
		t.Errorf("detail did not show the second candidate; texts %q", tt.Texts())
	}
	if got := len(a.draftPeek().Levels["mid"]); got != 2 {
		t.Errorf("mid candidates = %d, want 2", got)
	}
	noUntracked(t, tt)
}

// TestAgentFiltersAndSearch checks the integrations toolbar: the four state
// filters, the live search, and the empty state's clear action.
func TestAgentFiltersAndSearch(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "集成")

	click(t, tt, "未安装 1")
	tt.Frame()
	if !tt.HasText("OMP") || tt.HasText("~/.claude/skills/weeco") {
		t.Errorf("missing filter did not narrow the list; texts %q", tt.Texts())
	}
	click(t, tt, "全部 4")
	tt.Frame()
	if !tt.HasText("~/.claude/skills/weeco") {
		t.Errorf("all filter did not restore the list; texts %q", tt.Texts())
	}
	if err := tt.Focus("筛选 Agent"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("没有匹配的 Agent") {
		t.Fatalf("empty state missing; texts %q", tt.Texts())
	}
	click(t, tt, "清除筛选")
	tt.Frame()
	if !tt.HasText("Claude") || tt.HasText("没有匹配的 Agent") {
		t.Errorf("clear filter did not restore the list; texts %q", tt.Texts())
	}

	// ⌘F puts the cursor in the same search field.
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("codex")
	tt.Frame()
	if !tt.HasText("Codex") || tt.HasText("~/.claude/skills/weeco") {
		t.Errorf("⌘F did not focus the search field; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestAgentUninstalledGroupCollapses checks the uninstalled group's own
// fold, which keeps a long tail of missing CLIs out of the way.
func TestAgentUninstalledGroupCollapses(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	click(t, tt, "集成")
	tt.Frame()
	if !tt.HasText("OMP") {
		t.Fatalf("uninstalled group missing; texts %q", tt.Texts())
	}
	click(t, tt, "收起")
	tt.Frame()
	if tt.HasText("OMP") {
		t.Errorf("uninstalled group did not fold; texts %q", tt.Texts())
	}
	click(t, tt, "展开")
	tt.Frame()
	if !tt.HasText("OMP") {
		t.Errorf("uninstalled group did not unfold; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestAgentListFollowsTheReport checks the integrations list's scale: an
// Agent a newer CLI reports appears without a new build, so the same page
// holds 4 or 20 rows.
func TestAgentListFollowsTheReport(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	rep := a.report.Peek()
	rep.Agents = append(rep.Agents, app.AgentReport{
		ID: "cursor", Name: "Cursor", Installed: true, Version: "0.48.7", Supported: true,
		Skill: app.SkillStatus{Agent: "cursor", State: app.SkillLinked, Path: "~/.cursor/skills/weeco"},
	})
	a.setReport(rep)
	click(t, tt, "集成")
	if !tt.HasText("Cursor") {
		t.Fatalf("a reported Agent is missing from the list; texts %q", tt.Texts())
	}
	if !tt.HasText("已安装 4") {
		t.Errorf("filter count did not follow the report; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

// TestEmployeeRowFitsNarrow is the 760px employee row: the summary does not
// overflow, and the expanded Agent, model and effort controls wrap inside the
// card instead of pushing each other past the window edge.
func TestEmployeeRowFitsNarrow(t *testing.T) {
	m := app.NewMock()
	cfg := m.Config()
	cfg.Employees = append(cfg.Employees, app.Employee{
		Name:        strings.Repeat("发布", 10),
		Description: strings.Repeat("负责发布前的回归、灰度与回滚演练。", 12),
		Agent:       "omp",
		Model:       "magpie/remote-magpie/minimax-cn/MiniMax-M3", Effort: "high",
	})
	m.SetConfig(cfg)
	_, tt := open(t, m)
	tt.Resize(760, 580)
	tt.Frame()
	click(t, tt, "成员")
	tt.Frame()
	scroll(t, tt, 1200)
	tt.Frame()

	summary, ok := tt.Find("编辑员工，" + strings.Repeat("发布", 10))
	if !ok {
		t.Fatalf("employee summary missing; texts %q", tt.Texts())
	}
	if summary.X < 0 || summary.X+summary.W > 760 {
		t.Errorf("employee summary outside the 760 window: %.1f..%.1f", summary.X, summary.X+summary.W)
	}
	click(t, tt, "编辑员工，"+strings.Repeat("发布", 10))
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	scroll(t, tt, 200)
	tt.Frame()
	for _, label := range []string{"名称", "使用场景", "员工 Agent，OMP", "员工模型", "员工思考强度，高"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("employee control %q missing; texts %q", label, tt.Texts())
		}
		if r.X < 0 || r.X+r.W > 760+0.5 {
			t.Errorf("%q outside the 760 window: %.1f..%.1f", label, r.X, r.X+r.W)
		}
	}
	if img := tt.Image(); img == nil || float32(img.Bounds().Dx()) != 760 {
		t.Errorf("narrow employee frame not drawn: %v", img)
	}
	noUntracked(t, tt)
}

// TestSeniorCandidateRowFitsDefaultWidth verifies that a 7-effort candidate
// row (Codex on senior) never clips its trailing delete button on the default
// 960x700 window.
func TestSeniorCandidateRowFitsDefaultWidth(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.Resize(960, 700)
	tt.Frame()
	click(t, tt, "成员")
	clickSettled(t, tt, "高级，2 个候选")

	row, ok := tt.Find("候选组 2")
	if !ok {
		t.Fatalf("second senior candidate row missing; texts %q", tt.Texts())
	}
	del, ok := tt.Find("候选 2 删除")
	if !ok {
		t.Fatalf("second candidate delete button missing; texts %q", tt.Texts())
	}
	if del.X+del.W > row.X+row.W+0.5 {
		t.Errorf("delete button clipped on 960 window: %.1f..%.1f > row right %.1f",
			del.X, del.X+del.W, row.X+row.W)
	}
	noUntracked(t, tt)
}

// TestLongModelNamesStayInsideCardsAndInputs verifies that long provider/model
// IDs (as seen on OMP/Pi) truncate inside the four level cards and never paint
// underneath the clear/pull-down buttons of the model combobox.
func TestLongModelNamesStayInsideCardsAndInputs(t *testing.T) {
	const (
		longA = "magpie/remote-magpie/minimax-cn/MiniMax-M3"
		longB = "deepseek/deepseek-flash-reasoning-preview"
	)
	m := app.NewMock()
	cfg := m.Config()
	cfg.Levels["senior"] = []app.Candidate{{Agent: "omp", Model: longA, Effort: "high"}}
	cfg.Levels["mid"] = []app.Candidate{{Agent: "omp", Model: longB, Effort: "none"}}
	cfg.Levels["junior"] = []app.Candidate{{Agent: "omp", Model: longA, Effort: "high"}}
	cfg.Levels["temp"] = []app.Candidate{{Agent: "omp", Model: longB, Effort: "high"}}
	cfg.Employees[0].Agent = "omp"
	cfg.Employees[0].Model = longA
	cfg.Employees[0].Effort = "none"
	m.SetConfig(cfg)

	_, tt := open(t, m)
	tt.Resize(960, 700)
	tt.Frame()
	click(t, tt, "成员")
	clickSettled(t, tt, "高级，1 个候选")

	for _, cardLabel := range []string{"高级，1 个候选", "常规，1 个候选", "轻量，1 个候选", "临时，1 个候选"} {
		card, ok := tt.Find(cardLabel)
		if !ok {
			t.Fatalf("level card %q missing", cardLabel)
		}
		if card.X+card.W > 960 {
			t.Errorf("level card %q extends outside window: %.1f..%.1f", cardLabel, card.X, card.X+card.W)
		}
	}

	// Candidate model input sits strictly left of its clear button, and gets a
	// generous width instead of being squished by a trailing spacer.
	in, ok := tt.Find("模型")
	if !ok {
		t.Fatal("candidate model input missing")
	}
	if in.W < 220 {
		t.Errorf("candidate model input too narrow on 960 window: %.1f", in.W)
	}
	clearBtn, ok := tt.Find("恢复默认模型")
	if !ok {
		t.Fatal("clear model button missing")
	}
	if in.X+in.W > clearBtn.X+0.5 {
		t.Errorf("model input overlaps clear button: input right %.1f > clear left %.1f", in.X+in.W, clearBtn.X)
	}
	noUntracked(t, tt)
}

// TestAboutPageHasCompactTopMarginOnWindows verifies that the About page does
// not leave an oversized blank gap below the toolbar or create a phantom
// scrollbar when the Windows title band is present.
func TestAboutPageHasCompactTopMarginOnWindows(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.Resize(960, 700)
	tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
	tt.Frame()
	click(t, tt, "关于")
	tt.Frame()

	title, ok := tt.Find("Weeco")
	if !ok {
		t.Fatal("Weeco title missing on About page")
	}
	if title.Y > 200 {
		t.Errorf("About page pushed too far down: Weeco y=%.1f, want <= 200", title.Y)
	}
	before, ok := tt.Find("配置文件")
	if !ok {
		t.Fatal("config path row missing on About page")
	}
	tt.Scroll(ui.Point{X: 600, Y: 400}, 0, 200)
	tt.Frame()
	after, ok := tt.Find("配置文件")
	if !ok {
		t.Fatal("config path row missing after scroll")
	}
	if after.Y != before.Y {
		t.Errorf("About page scrolled on 960x700 Windows window: y %.1f -> %.1f", before.Y, after.Y)
	}
	noUntracked(t, tt)
}
