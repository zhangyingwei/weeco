package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"weeco/internal/desktop"
	"weeco/internal/skills"
)

// fakeRunner answers every probe as a missing command, so tests exercise
// detection without touching Herdr or the Agent CLIs.
type fakeRunner struct{}

func (fakeRunner) Run(ctx context.Context, name string, args []string, timeout time.Duration) (desktop.Result, error) {
	return desktop.Result{ExitCode: 127}, errors.New("exec: not found")
}

// realTemp returns a temporary directory without the /var symlink, which
// install wisely refuses to write through.
func realTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

// fixture writes the resource tree mygo build produces.
func fixture(t *testing.T, version string) string {
	t.Helper()
	root := filepath.Join(realTemp(t), "resources")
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
	write(filepath.Join("cli", "weeco", skills.BinaryName()), []byte("#!/bin/sh\necho fake weeco\n"))
	write(filepath.Join("skills", "weeco", "SKILL.md"), []byte("# weeco\n"))
	write(filepath.Join("skills", "weeco", "member-prompt.md"), []byte("be useful\n"))
	return root
}

func isolateHome(t *testing.T) string {
	t.Helper()
	root := realTemp(t)
	t.Setenv("WEECO_HOME", filepath.Join(root, "weeco"))
	t.Setenv("WEECO_BIN_DIR", filepath.Join(root, "bin"))
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("PATH", "")
	if err := os.MkdirAll(os.Getenv("HOME"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRealServicesInstallAndDetect(t *testing.T) {
	root := isolateHome(t)
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})

	binary := filepath.Join(root, "weeco", "bin", skills.BinaryName())
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("installed binary: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "weeco", "skills", "weeco", "SKILL.md")); err != nil {
		t.Fatalf("installed skill source: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "weeco", "install.json")); err != nil {
		t.Fatalf("install manifest: %v", err)
	}
	if svc.Info.Versions.CLI != "9.9.9" || svc.Info.Versions.Skills != "9.9.9" {
		t.Errorf("versions = %+v", svc.Info.Versions)
	}
	if svc.Info.Versions.App != "1.0.0" {
		t.Errorf("app version = %q", svc.Info.Versions.App)
	}

	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Versions.App != "1.0.0" || rep.Versions.CLI != "9.9.9" {
		t.Errorf("report versions = %+v", rep.Versions)
	}
	for _, f := range rep.Findings {
		if f.ID == "install.failed" {
			t.Errorf("install reported failed after a successful install: %+v", f)
		}
	}
	if rep.Herdr.Installed {
		t.Errorf("fake runner reported Herdr installed")
	}
	if hasFinding(rep.Findings, "install.path") {
		t.Errorf("a successful install must not report a PATH problem: %+v", rep.Findings)
	}
	if len(rep.Agents) != 4 {
		t.Errorf("agents = %d", len(rep.Agents))
	}
}

func hasFinding(findings []Finding, id string) bool {
	return findFinding(findings, id) != nil
}

func findFinding(findings []Finding, id string) *Finding {
	for i := range findings {
		if findings[i].ID == id {
			return &findings[i]
		}
	}
	return nil
}

func TestRealServicesInstallFailureIsBlocker(t *testing.T) {
	isolateHome(t)
	svc := RealServices(RealOptions{ResourcesDir: filepath.Join(realTemp(t), "missing"), AppVersion: "1.0.0", Runner: fakeRunner{}})
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) == 0 || rep.Findings[0].ID != "install.failed" || rep.Findings[0].Severity != SeverityBlocker {
		t.Fatalf("findings = %+v, want install blocker first", rep.Findings)
	}
	if rep.Findings[0].Summary == "" {
		t.Errorf("blocker has no reason")
	}
	if !strings.Contains(rep.Findings[0].Summary, "安装内置的 weeco CLI 与技能源失败") {
		t.Errorf("blocker summary is not a Chinese, actionable sentence: %q", rep.Findings[0].Summary)
	}
	if strings.Contains(rep.Findings[0].Summary, "bundled version.json") {
		t.Errorf("blocker summary leaks the raw error: %q", rep.Findings[0].Summary)
	}
	if !strings.Contains(rep.Findings[0].Detail, "bundled version.json") {
		t.Errorf("blocker detail lost the original error: %q", rep.Findings[0].Detail)
	}
}

func TestPathRegistrationFailureIsVisible(t *testing.T) {
	isolateHome(t)
	old := registerUserPath
	t.Cleanup(func() { registerUserPath = old })
	registerUserPath = func(string) (bool, error) {
		return false, errors.New("access is denied")
	}
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	finding := findFinding(rep.Findings, "install.path")
	if finding == nil {
		t.Fatalf("PATH registration failure is invisible: %+v", rep.Findings)
	}
	if finding.Severity != SeverityWarning || !strings.Contains(finding.Summary, "不影响 App") {
		t.Errorf("PATH finding should be visible but non-blocking: %+v", finding)
	}
	for _, unwanted := range []string{"请手动", "weeco install", "手动把"} {
		if strings.Contains(finding.Summary, unwanted) {
			t.Errorf("PATH finding asks the user to configure PATH (%q): %+v", unwanted, finding)
		}
	}
	if strings.Contains(finding.Summary, "access is denied") || !strings.Contains(finding.Detail, "access is denied") {
		t.Errorf("raw error not kept in Detail only: summary %q detail %q", finding.Summary, finding.Detail)
	}
}

func TestRealServicesSecondInstallIsUnchanged(t *testing.T) {
	isolateHome(t)
	res := fixture(t, "9.9.9")
	src, err := newResourceSource(res)
	if err != nil {
		t.Fatal(err)
	}
	first, err := ensureInstall(src)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Changed {
		t.Errorf("fresh install did not change anything")
	}
	second, err := ensureInstall(src)
	if err != nil {
		t.Fatal(err)
	}
	if second.Changed {
		t.Errorf("second install changed files: %+v", second)
	}
}

func TestRealConfigRoundTrip(t *testing.T) {
	isolateHome(t)
	store := realConfig{}
	defaults := store.Defaults()
	if len(defaults.Levels) != 4 {
		t.Fatalf("defaults have %d levels", len(defaults.Levels))
	}
	defaults.Levels["mid"] = []Candidate{{Agent: "codex", Model: "gpt-5.2", Effort: "high"}}
	defaults.Employees = append(defaults.Employees, Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "sonnet", Effort: "high",
	})
	if err := store.Save(defaults); err != nil {
		t.Fatal(err)
	}
	loaded, path, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(os.Getenv("WEECO_HOME"), "config.json") {
		t.Errorf("path = %q", path)
	}
	if got := loaded.Levels["mid"]; len(got) != 1 || got[0].Agent != "codex" || got[0].Model != "gpt-5.2" || got[0].Effort != "high" {
		t.Errorf("mid = %+v", got)
	}
	if got := loaded.Employees; len(got) != 2 || got[0].Builtin != BuiltinArtist ||
		got[1].Name != "发布负责人" || got[1].Description != "发布前的回归与回滚" {
		t.Errorf("employees = %+v", got)
	}
	if got := store.Validate(loaded); len(got) != 0 {
		t.Errorf("validate = %+v", got)
	}
	if err := store.Save(Config{Levels: map[string][]Candidate{"mid": {}}}); err == nil {
		t.Errorf("empty level saved")
	}
}

func TestRealConfigLoadsLegacyArtistAsEmployee(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(os.Getenv("WEECO_HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"levels":{"mid":[{"agent":"claude","model":"sonnet","effort":"medium"}]},"artist":{"agent":"pi","model":"pi-model","effort":"low"}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	store := realConfig{}
	cfg, _, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Employees) != 1 {
		t.Fatalf("employees = %+v", cfg.Employees)
	}
	artist := cfg.Employees[0]
	if artist.Builtin != BuiltinArtist || artist.Name != "画师" ||
		artist.Description != "插画、海报、图标等视觉素材" ||
		artist.Agent != "pi" || artist.Model != "pi-model" || artist.Effort != "low" {
		t.Errorf("legacy artist = %+v", artist)
	}

	// Saving the migrated configuration writes employees and drops artist.
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Artist    json.RawMessage `json:"artist"`
		Employees []struct {
			Builtin string `json:"builtin"`
			Name    string `json:"name"`
			Agent   string `json:"agent"`
		} `json:"employees"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(bytes.TrimSpace(parsed.Artist)) != 0 {
		t.Errorf("legacy artist still written: %s", parsed.Artist)
	}
	if len(parsed.Employees) != 1 || parsed.Employees[0].Builtin != BuiltinArtist ||
		parsed.Employees[0].Name != "画师" || parsed.Employees[0].Agent != "pi" {
		t.Errorf("employees JSON = %+v", parsed.Employees)
	}
}

func TestRealConfigRejectsInvalidEmployeesWithoutWriting(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(os.Getenv("WEECO_HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	before := []byte(`{"levels":{"mid":[{"agent":"claude","model":"","effort":"medium"}]},"employees":[{"builtin":"artist","name":"画师","description":"插画、海报、图标等视觉素材","agent":"codex","model":"","effort":"none"}]}`)
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}

	store := realConfig{}
	cfg, _, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Employees = append(cfg.Employees, Employee{Name: "", Description: "", Agent: "claude", Effort: "none"})
	if err := store.Save(cfg); err == nil {
		t.Fatal("invalid employee list was saved")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("invalid save changed the file:\n%s", after)
	}
}

func TestRealConfigSavePreservesWorkflow(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(os.Getenv("WEECO_HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"workflow":{"prototype":"never","code_gc":"always","stop_before":["生产发布"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	store := realConfig{}
	cfg := store.Defaults()
	cfg.Levels["mid"] = []Candidate{{Agent: "codex", Model: "gpt-6", Effort: "high"}}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Workflow *struct {
			Prototype  string   `json:"prototype"`
			CodeGC     string   `json:"code_gc"`
			StopBefore []string `json:"stop_before"`
		} `json:"workflow"`
		Employees []struct {
			Builtin string `json:"builtin"`
			Name    string `json:"name"`
		} `json:"employees"`
		Artist json.RawMessage `json:"artist"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Workflow == nil || parsed.Workflow.Prototype != "never" ||
		parsed.Workflow.CodeGC != "always" ||
		strings.Join(parsed.Workflow.StopBefore, ",") != "生产发布" {
		t.Fatalf("workflow not preserved: %+v", parsed.Workflow)
	}
	if len(parsed.Employees) != 1 || parsed.Employees[0].Builtin != BuiltinArtist || parsed.Employees[0].Name != "画师" {
		t.Errorf("employees not written: %+v", parsed.Employees)
	}
	if len(bytes.TrimSpace(parsed.Artist)) != 0 {
		t.Errorf("legacy artist written: %s", parsed.Artist)
	}
}

func TestRealConfigEmployeeEditPreservesWorkflow(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(os.Getenv("WEECO_HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	before := []byte(`{"workflow":{"prototype":"never","code_gc":"always","stop_before":["生产发布"]},"levels":{"mid":[{"agent":"claude","model":"sonnet","effort":"medium"}]},"employees":[{"builtin":"artist","name":"画师","description":"插画、海报、图标等视觉素材","agent":"codex","model":"","effort":"none"}]}`)
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}

	store := realConfig{}
	cfg, _, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Employees[0].Description = "插画、海报、图标与品牌视觉"
	cfg.Employees = append(cfg.Employees, Employee{
		Name: "发布负责人", Description: "发布前的回归与回滚", Agent: "claude", Model: "sonnet", Effort: "high",
	})
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Workflow *struct {
			Prototype  string   `json:"prototype"`
			CodeGC     string   `json:"code_gc"`
			StopBefore []string `json:"stop_before"`
		} `json:"workflow"`
		Employees []struct {
			Builtin     string `json:"builtin"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"employees"`
		Artist json.RawMessage `json:"artist"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Workflow == nil || parsed.Workflow.Prototype != "never" ||
		parsed.Workflow.CodeGC != "always" ||
		strings.Join(parsed.Workflow.StopBefore, ",") != "生产发布" {
		t.Fatalf("workflow not preserved after an employee edit: %+v", parsed.Workflow)
	}
	if len(parsed.Employees) != 2 {
		t.Fatalf("employees not written: %+v", parsed.Employees)
	}
	if parsed.Employees[0].Builtin != BuiltinArtist ||
		parsed.Employees[0].Description != "插画、海报、图标与品牌视觉" ||
		parsed.Employees[1].Name != "发布负责人" {
		t.Errorf("employee edits not written: %+v", parsed.Employees)
	}
	if len(bytes.TrimSpace(parsed.Artist)) != 0 {
		t.Errorf("legacy artist written: %s", parsed.Artist)
	}
}

func TestRealDetectReinstallsMissingSource(t *testing.T) {
	isolateHome(t)
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})
	source := skills.CanonicalSkillDir()
	if err := os.RemoveAll(source); err != nil {
		t.Fatal(err)
	}
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(source, "SKILL.md")); err != nil {
		t.Fatalf("recheck did not reinstall the skill source: %v", err)
	}
	for _, agent := range rep.Agents {
		if agent.Skill.State == SkillSourceMissing {
			t.Errorf("%s still reports source_missing after reinstall", agent.ID)
		}
	}
	if hasFinding(rep.Findings, "install.path") {
		t.Errorf("a reinstalled source must not bring back a PATH problem: %+v", rep.Findings)
	}
}

func TestRealSkillsConflictBackupAndUnlink(t *testing.T) {
	isolateHome(t)
	res := fixture(t, "9.9.9")
	if _, err := ensureInstall(mustSource(t, res)); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(os.Getenv("HOME"), ".codex", "skills", "weeco")
	if err := os.MkdirAll(link, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(link, "custom.txt"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	skillsMgr := realSkills{}
	status, err := skillsMgr.Detect("codex")
	if err != nil || status.State != SkillConflict {
		t.Fatalf("detect = %+v, %v", status, err)
	}
	if _, err := skillsMgr.Link("codex"); err == nil {
		t.Errorf("Link replaced a conflicting directory without backup")
	}
	linked, err := skillsMgr.ReplaceConflict("codex")
	if err != nil {
		t.Fatal(err)
	}
	if linked.State != SkillLinked {
		t.Errorf("replace state = %s", linked.State)
	}
	backup := ""
	err = filepath.Walk(skills.BackupRoot(), func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Name() == "custom.txt" {
			backup = path
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if backup == "" {
		t.Fatalf("no backup of the conflicting file under %s", skills.BackupRoot())
	}
	if data, err := os.ReadFile(backup); err != nil || string(data) != "mine" {
		t.Errorf("backup %s = %q, %v", backup, data, err)
	}
	if _, err := skillsMgr.Unlink("codex"); err != nil {
		t.Fatal(err)
	}
	if status, _ := skillsMgr.Detect("codex"); status.State != SkillUnlinked {
		t.Errorf("after unlink = %s", status.State)
	}
}

func TestEnrichIntegrationFindings(t *testing.T) {
	rep := Report{
		Herdr: HerdrReport{Integrations: map[string]IntegrationStatus{
			"codex": {State: "outdated", Version: "0.8.2"},
			"pi":    {State: "not_installed"},
		}},
		Agents: []AgentReport{{ID: "codex", Name: "Codex"}, {ID: "pi", Name: "Pi"}},
		Findings: []Finding{
			{ID: "herdr.integration.codex", Title: "Herdr integration Codex：codex", Summary: "codex 无法向 Herdr 上报 Agent 状态。"},
			{ID: "herdr.integration.pi", Title: "Herdr integration Pi：pi", Summary: "pi 无法向 Herdr 上报 Agent 状态。"},
		},
	}
	enrichFindings(&rep)
	if got := rep.Findings[0].Title; got != "Codex 的 Herdr integration 需要更新" {
		t.Errorf("title = %q", got)
	}
	if strings.Contains(rep.Findings[0].Summary, "codex") || strings.Contains(rep.Findings[0].Title, "：codex") {
		t.Errorf("internal id still shown: %+v", rep.Findings[0])
	}
	if got := rep.Findings[1].Title; got != "Pi 的 Herdr integration 未安装" {
		t.Errorf("title = %q", got)
	}
}

func TestEnrichSkillFindings(t *testing.T) {
	rep := Report{
		Agents: []AgentReport{{
			ID: "codex", Name: "Codex",
			Skill: SkillStatus{Agent: "codex", State: SkillUnlinked, Path: "/tmp/codex-skills"},
		}},
		Findings: []Finding{{ID: "skill.codex.unlinked", Severity: SeverityInfo}},
	}
	enrichFindings(&rep)
	f := rep.Findings[0]
	if f.Title != "Codex 的 weeco 技能尚未链接" {
		t.Errorf("title = %q", f.Title)
	}
	if f.Summary == "" || strings.Contains(f.Summary, "skill") {
		t.Errorf("summary = %q", f.Summary)
	}
	if len(f.Actions) != 2 || f.Actions[0].Kind != ActionNavigate || f.Actions[0].Value != "agents" {
		t.Errorf("actions = %+v", f.Actions)
	}
}

func mustSource(t *testing.T, res string) *resourceSource {
	t.Helper()
	src, err := newResourceSource(res)
	if err != nil {
		t.Fatal(err)
	}
	return src
}
