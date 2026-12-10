package appui

import (
	"strings"
	"testing"
	"time"

	"weeco/desktop/internal/app"
)

func overviewCheckTitle(t *testing.T, checks []overviewCheck, title string) overviewCheck {
	t.Helper()
	for _, check := range checks {
		if check.Title == title {
			return check
		}
	}
	t.Fatalf("check %q missing: %+v", title, checks)
	return overviewCheck{}
}

func TestOverviewShowsMissingHerdrAsInstallFailure(t *testing.T) {
	finding := app.Finding{
		ID:       "herdr.not_installed",
		Title:    "未安装 Herdr",
		Severity: app.SeverityBlocker,
		Summary:  "GUI PATH 与登录 shell 均未找到 herdr。",
	}
	checks := overviewCheckList(app.Report{Findings: []app.Finding{finding}})

	check := overviewCheckTitle(t, checks, "Herdr 安装与本地服务")
	if check.Kind != checkProblem {
		t.Fatalf("missing Herdr is kind %v, want a problem", check.Kind)
	}
	if len(check.Findings) != 1 || check.Findings[0].Title != "未安装 Herdr" {
		t.Fatalf("missing Herdr findings = %+v", check.Findings)
	}
}

func TestOverviewStillShowsBrokenAppComponents(t *testing.T) {
	checks := overviewCheckList(app.Report{Findings: []app.Finding{
		{ID: "install.failed", Severity: app.SeverityBlocker, Title: "无法安装内置的 weeco CLI 与技能源"},
		{ID: "skills.source_missing", Severity: app.SeverityWarning, Title: "唯一技能源缺失"},
	}})

	install := overviewCheckTitle(t, checks, "weeco 安装")
	if install.Kind != checkProblem || len(install.Findings) != 1 {
		t.Fatalf("install failure = %+v", install)
	}
	skills := overviewCheckTitle(t, checks, "唯一技能源")
	if skills.Kind != checkProblem || len(skills.Findings) != 1 {
		t.Fatalf("skill source failure = %+v", skills)
	}
}

func TestOverviewFindingsExcludeFeatureProblems(t *testing.T) {
	rep := app.Report{Findings: []app.Finding{
		{ID: "config.invalid", Severity: app.SeverityWarning, Summary: "配置损坏"},
		{ID: "agent.claude.old", Severity: app.SeverityWarning, Summary: "CLI 过旧"},
		{ID: "skill.codex.conflict", Severity: app.SeverityWarning, Summary: "技能链接冲突"},
		{ID: "herdr.integration.codex", Severity: app.SeverityWarning, Summary: "integration 过期"},
		{ID: "herdr.session.none", Severity: app.SeverityInfo, Summary: "没有会话"},
		{ID: "herdr.snapshot.invalid", Severity: app.SeverityWarning, Summary: "快照无法解析"},
	}}

	got := overviewFindings(rep)
	if len(got) != 1 {
		t.Fatalf("overview findings = %+v, want the config problem only", got)
	}
	if got[0].ID != "config.invalid" {
		t.Fatalf("overview findings = %+v", got)
	}
}

func TestReadinessStripHoldsStatusAndRecheck(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	status, ok := tt.Find("环境就绪")
	if !ok {
		t.Fatalf("readiness status missing; texts %q", tt.Texts())
	}
	if got := strings.Join(tt.Texts(), "\n"); !strings.Contains(got, "Herdr v") {
		t.Errorf("readiness chip missing; texts %q", tt.Texts())
	}
	r, ok := tt.Find("重新检测")
	if !ok {
		t.Fatalf("重新检测 missing; texts %q", tt.Texts())
	}
	center := r.Y + r.H/2
	if center < status.Y-2 || center > status.Y+status.H+2 {
		t.Errorf("重新检测 is not on the readiness strip: center y=%.1f, strip y=%.1f..%.1f",
			center, status.Y, status.Y+status.H)
	}
	noUntracked(t, tt)
}

func TestOverviewShowsInstalledHerdr(t *testing.T) {
	checks := overviewCheckList(app.Report{
		Herdr: app.HerdrReport{
			Installed: true, Version: "0.12.4",
			ServerRunning: true, Compatible: true, Protocol: 3,
		},
	})

	check := overviewCheckTitle(t, checks, "Herdr 安装与本地服务")
	if check.Kind != checkPassing {
		t.Fatalf("installed Herdr is kind %v, want a passing check", check.Kind)
	}
	if !strings.Contains(check.Detail, "v0.12.4") || !strings.Contains(check.Detail, "服务已运行") {
		t.Fatalf("installed Herdr detail = %q", check.Detail)
	}
}

// TestOverviewProblemDisclosureAnimatesHeight verifies that expanding a failing
// check smoothly animates layout height so the sibling recent-check row glides
// through intermediate positions instead of snapping in one frame.
func TestOverviewProblemDisclosureAnimatesHeight(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	rep := a.report.Peek()
	rep.Herdr.Installed = false
	rep.Herdr.ServerRunning = false
	rep.Findings = append(rep.Findings, app.Finding{
		ID:       "herdr.not_installed",
		Title:    "Herdr 未安装",
		Severity: app.SeverityBlocker,
		Summary:  "GUI PATH 与登录 shell 均未找到 herdr。",
		Detail:   "安装后重启终端；正在运行的团队不会自动恢复。",
		Actions: []app.Action{
			{Kind: app.ActionCopy, Label: "复制命令", Value: "curl -fsSL https://herdr.dev/install.sh | sh"},
		},
	})
	a.setReport(rep)
	tt.Frame()

	before, ok := tt.Find("快速上手")
	if !ok {
		t.Fatal("quick-start header missing")
	}
	if err := tt.Click("1 项需要处理，收起诊断"); err != nil {
		t.Fatalf("click collapse: %v", err)
	}
	tt.Advance(40 * time.Millisecond)
	mid, ok := tt.Find("快速上手")
	if !ok {
		t.Fatal("quick-start header missing mid-collapse")
	}
	tt.Advance(240 * time.Millisecond)
	after, ok := tt.Find("快速上手")
	if !ok {
		t.Fatal("quick-start header missing after collapse")
	}
	if after.Y >= before.Y-20 {
		t.Fatalf("diagnostics did not collapse: before=%.1f after=%.1f", before.Y, after.Y)
	}
	if !(mid.Y < before.Y && mid.Y > after.Y) {
		t.Fatalf("diagnostics height snapped instead of animating: before=%.1f mid=%.1f after=%.1f",
			before.Y, mid.Y, after.Y)
	}
	noUntracked(t, tt)
}
