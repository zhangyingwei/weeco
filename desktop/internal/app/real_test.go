package app

import (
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
	finding := findFinding(rep.Findings, "install.path")
	if finding == nil {
		t.Fatalf("missing PATH warning with an empty PATH: %+v", rep.Findings)
	}
	if finding.Severity != SeverityWarning || finding.Title != "weeco 不在 PATH 中" {
		t.Errorf("PATH finding = %+v", finding)
	}
	if !strings.Contains(finding.Summary, "/weeco") {
		t.Errorf("summary = %q", finding.Summary)
	}
	if len(finding.Actions) != 2 || finding.Actions[0].Kind != ActionCopy || finding.Actions[0].Value == "" {
		t.Errorf("PATH actions = %+v", finding.Actions)
	}
	if finding.Actions[0].Label != "复制 PATH 命令" {
		t.Errorf("PATH copy label = %q", finding.Actions[0].Label)
	}
	if len(rep.Agents) != 4 {
		t.Errorf("agents = %d", len(rep.Agents))
	}
}

func TestRealServicesPathVisible(t *testing.T) {
	root := isolateHome(t)
	t.Setenv("PATH", filepath.Join(root, "bin"))
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if hasFinding(rep.Findings, "install.path") {
		t.Errorf("PATH warning while the shim is on PATH: %+v", rep.Findings)
	}
}

func TestLookPathInPATHIgnoresCurrentDirectory(t *testing.T) {
	dir := realTemp(t)
	if err := os.WriteFile(filepath.Join(dir, skills.BinaryName()), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("PATH", "")
	if found, err := lookPathInPATH("weeco"); err == nil {
		t.Fatalf("found %q in the current directory; only PATH may count", found)
	}
}

// Windows installs the PATH shim as a hardlink. The warning must compare file
// identity, not path strings, or it never clears even with PATH set.
func TestPathWarningAcceptsHardlinkShim(t *testing.T) {
	root := isolateHome(t)
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})
	canonical := filepath.Join(root, "weeco", "bin", skills.BinaryName())
	shim := filepath.Join(root, "bin", skills.BinaryName())
	if err := os.Remove(shim); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(canonical, shim); err != nil {
		t.Skipf("hardlink unavailable: %v", err)
	}
	t.Setenv("PATH", filepath.Dir(shim))
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if hasFinding(rep.Findings, "install.path") {
		t.Errorf("PATH warning for a hardlink shim: %+v", rep.Findings)
	}
}

// A byte copy is the Windows shim of last resort when linking across volumes
// fails; it still runs the same weeco, so it must clear the warning.
func TestPathWarningAcceptsCopyShim(t *testing.T) {
	root := isolateHome(t)
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})
	canonical := filepath.Join(root, "weeco", "bin", skills.BinaryName())
	shim := filepath.Join(root, "bin", skills.BinaryName())
	data, err := os.ReadFile(canonical)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(shim); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shim, data, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(shim))
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if hasFinding(rep.Findings, "install.path") {
		t.Errorf("PATH warning for an identical copy shim: %+v", rep.Findings)
	}
}

func TestWindowsPathCopyQuotesSingleQuote(t *testing.T) {
	label, value, hint := windowsPathCopy(`C:\Users\O'Brien\AppData\Local\Weeco\bin`)
	if label != "复制 PATH 命令" {
		t.Errorf("label = %q", label)
	}
	if !strings.Contains(value, `C:\Users\O''Brien\AppData\Local\Weeco\bin`) {
		t.Errorf("single quote not escaped: %q", value)
	}
	if !strings.Contains(value, "[Environment]::SetEnvironmentVariable('Path'") {
		t.Errorf("not a user PATH command: %q", value)
	}
	if strings.ContainsAny(value, "\r\n") {
		t.Errorf("command spans lines: %q", value)
	}
	if !strings.Contains(hint, "只改当前用户的 Path") {
		t.Errorf("hint = %q", hint)
	}
}

func TestPathWarningRejectsDifferentBinary(t *testing.T) {
	root := isolateHome(t)
	svc := RealServices(RealOptions{
		ResourcesDir: fixture(t, "9.9.9"),
		AppVersion:   "1.0.0",
		Runner:       fakeRunner{},
	})
	shim := filepath.Join(root, "bin", skills.BinaryName())
	if err := os.Remove(shim); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shim, []byte("#!/bin/sh\necho another weeco\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(shim))
	rep, err := svc.Detector.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(rep.Findings, "install.path") {
		t.Errorf("no PATH warning for a different weeco on PATH: %+v", rep.Findings)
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
	if got := store.Validate(loaded); len(got) != 0 {
		t.Errorf("validate = %+v", got)
	}
	if err := store.Save(Config{Levels: map[string][]Candidate{"mid": {}}}); err == nil {
		t.Errorf("empty level saved")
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
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Workflow == nil || parsed.Workflow.Prototype != "never" ||
		parsed.Workflow.CodeGC != "always" ||
		strings.Join(parsed.Workflow.StopBefore, ",") != "生产发布" {
		t.Fatalf("workflow not preserved: %+v", parsed.Workflow)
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
	for _, status := range rep.Skills {
		if status.State == SkillSourceMissing {
			t.Errorf("%s still reports source_missing after reinstall", status.Agent)
		}
	}
	if hasFinding(rep.Findings, "install.path") == false {
		t.Errorf("expected the PATH warning in the fresh environment")
	}
}

func TestRealSkillsDiff(t *testing.T) {
	isolateHome(t)
	if _, err := ensureInstall(mustSource(t, fixture(t, "9.9.9"))); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(os.Getenv("HOME"), ".codex", "skills", "weeco")
	if err := os.MkdirAll(link, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(link, "SKILL.md"), []byte("local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(link, "local.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	diff, err := realSkills{}.Diff("codex")
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]SkillDiffState{}
	for _, entry := range diff.Entries {
		states[entry.Name] = entry.State
	}
	if states["SKILL.md"] != DiffDifferent {
		t.Errorf("SKILL.md = %s", states["SKILL.md"])
	}
	if states["member-prompt.md"] != DiffOnlySource {
		t.Errorf("member-prompt.md = %s", states["member-prompt.md"])
	}
	if states["local.txt"] != DiffOnlyLocal {
		t.Errorf("local.txt = %s", states["local.txt"])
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
	if len(linked.Backups) != 1 {
		t.Errorf("backups = %+v", linked.Backups)
	} else if _, err := os.Stat(linked.Backups[0]); err != nil {
		t.Errorf("backup path %s: %v", linked.Backups[0], err)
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
