package appui

import (
	"strings"
	"testing"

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

func TestRecentCheckRowHoldsStatusAndRecheck(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)

	recent, ok := tt.Find("最近检测")
	if !ok {
		t.Fatalf("recent-check row missing; texts %q", tt.Texts())
	}
	// The status and the way to run the checks again belong to the
	// recent-check row, not to the toolbar.
	for _, label := range []string{"一切正常", "重新检测"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%q missing; texts %q", label, tt.Texts())
		}
		if center := r.Y + r.H/2; center < recent.Y || center > recent.Y+recent.H {
			t.Errorf("%q is not on the recent-check row: center y=%.1f, row y=%.1f..%.1f",
				label, center, recent.Y, recent.Y+recent.H)
		}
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
