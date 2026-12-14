package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBuiltinDefaults(t *testing.T) {
	cfg := Builtin()
	for _, level := range LevelNames {
		got := cfg.Levels[level]
		if len(got) != 1 || got[0].Agent != "claude" || got[0].Model != "" || got[0].Effort != "none" {
			t.Fatalf("level %s default = %+v", level, got)
		}
	}
	want := Employee{
		Builtin:     BuiltinArtist,
		Name:        "画师",
		Description: "插画、海报、图标等视觉素材",
		Agent:       "codex",
		Model:       "",
		Effort:      "none",
	}
	if len(cfg.Employees) != 1 || cfg.Employees[0] != want {
		t.Fatalf("employees default = %+v, want %+v", cfg.Employees, want)
	}
	for _, role := range []string{"artist", "画师", " 画师 "} {
		if employee, ok := cfg.EmployeeForRole(role); !ok || employee != want {
			t.Fatalf("EmployeeForRole(%q) = %+v, %v", role, employee, ok)
		}
	}
	if _, ok := cfg.EmployeeForRole("missing"); ok {
		t.Fatal("unknown role matched an employee")
	}
}

func TestLoadMissingFilesUsesDefaults(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadFiles(filepath.Join(dir, "global.json"), filepath.Join(dir, "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Sources) != 0 {
		t.Fatalf("sources = %v", cfg.Sources)
	}
	if got := cfg.Levels["mid"]; len(got) != 1 || got[0].Model != "" {
		t.Fatalf("mid default = %+v", got)
	}
	if len(cfg.Employees) != 1 || cfg.Employees[0].Builtin != BuiltinArtist {
		t.Fatalf("employees default = %+v", cfg.Employees)
	}
}

func TestProjectConfigIsIgnored(t *testing.T) {
	dir := t.TempDir()
	global := filepath.Join(dir, "global.json")
	project := filepath.Join(dir, "project.json")
	writeConfig(t, global, `{"levels":{"senior":[{"model":"g-senior"}],"mid":[{"model":"g-mid"}]}}`)
	writeConfig(t, project, `{"levels":{"mid":[{"agent":"codex","model":"p-mid","effort":"none"}]}}`)

	cfg, err := LoadFiles(global, project)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Levels["senior"]; len(got) != 1 || got[0].Model != "g-senior" {
		t.Fatalf("senior = %+v", got)
	}
	if got := cfg.Levels["mid"]; len(got) != 1 || got[0].Model != "g-mid" || got[0].Agent != "claude" {
		t.Fatalf("mid must come from global only, got %+v", got)
	}
	if len(cfg.Sources) != 1 || cfg.Sources[0] != global {
		t.Fatalf("sources = %v", cfg.Sources)
	}
	if len(cfg.IgnoredProjectConfig) != 1 || cfg.IgnoredProjectConfig[0] != project {
		t.Fatalf("ignored = %v", cfg.IgnoredProjectConfig)
	}
	if !strings.Contains(cfg.Describe(), "ignored:") {
		t.Fatalf("describe missing ignored warning: %s", cfg.Describe())
	}
}

func TestBrokenProjectConfigDoesNotBlockLoad(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, ".weeco", "config.json")
	writeConfig(t, project, `{not json`)

	cfg, err := LoadFiles(filepath.Join(dir, "missing.json"), project)
	if err != nil {
		t.Fatalf("ignored project config made Load fail: %v", err)
	}
	if len(cfg.IgnoredProjectConfig) != 1 {
		t.Fatalf("ignored = %v", cfg.IgnoredProjectConfig)
	}
	if got := cfg.Levels["mid"]; len(got) != 1 || got[0].Model != "" {
		t.Fatalf("mid should stay built-in, got %+v", got)
	}
}

func TestEffortDefaultsPerLevel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{"senior":[{"model":"x"}],"mid":[{"model":"x"}],"junior":[{"model":"x"}],"temp":[{"model":"x"}]}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"senior": "high", "mid": "medium", "junior": "low", "temp": "low"}
	for level, effort := range want {
		if got := cfg.Levels[level][0].Effort; got != effort {
			t.Fatalf("%s effort = %q, want %q", level, got, effort)
		}
	}
}

func TestAcceptsEveryCLIEffortLevel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{"mid":[
		{"agent":"claude","model":"a","effort":"xhigh"},
		{"agent":"codex","model":"b","effort":"ultra"},
		{"agent":"pi","model":"c","effort":"minimal"},
		{"agent":"omp","model":"d","effort":"auto"}
	]}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatalf("a CLI effort level was rejected: %v", err)
	}
	want := map[string]string{"a": "xhigh", "b": "ultra", "c": "minimal", "d": "auto"}
	for _, candidate := range cfg.Levels["mid"] {
		if got := candidate.Effort; got != want[candidate.Model] {
			t.Errorf("%s effort = %q, want %q", candidate.Model, got, want[candidate.Model])
		}
	}
}

func TestRejectsUnknownAndInvalidFields(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"unknown top", `{"levels":{},"extra":1}`, `unknown field "extra"`},
		{"unknown level", `{"levels":{"huge":[{"model":"x"}]}}`, `unknown level "huge"`},
		{"unknown candidate", `{"levels":{"mid":[{"model":"x","strength":"high"}]}}`, `unknown field "strength"`},
		{"bad agent", `{"levels":{"mid":[{"agent":"gemini","model":"x"}]}}`, "agent must be claude, codex, pi or omp"},
		{"bad effort", `{"levels":{"mid":[{"model":"x","effort":"HIGH!"}]}}`, "effort must be a lowercase CLI level"},
		{"empty level", `{"levels":{"mid":[]}}`, "has no candidates"},
		{"empty file", `   `, "config file is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			writeConfig(t, path, tc.body)
			_, err := LoadFiles(path, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestAcceptsAgentDefaultModel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{"mid":[{"agent":"omp","effort":"high"}]}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatalf("empty model rejected: %v", err)
	}
	got := cfg.Levels["mid"][0]
	if got.Agent != "omp" || got.Model != "" || got.Effort != "high" {
		t.Fatalf("mid = %+v, want omp with the CLI default model", got)
	}
	if !strings.Contains(cfg.Describe(), "<CLI default>") {
		t.Fatalf("config check hides the CLI default model: %s", cfg.Describe())
	}
}

func TestAcceptsOMPAgent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{"mid":[{"agent":"omp","model":"glm-5","effort":"high"}]}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatalf("omp candidate rejected: %v", err)
	}
	got := cfg.Levels["mid"][0]
	if got.Agent != "omp" || got.Model != "glm-5" || got.Effort != "high" {
		t.Fatalf("mid = %+v, want omp/glm-5/high", got)
	}
}

func TestResolveFilters(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{"mid":[
		{"model":"a"},
		{"agent":"codex","model":"b","effort":"none"},
		{"agent":"pi","model":"c","effort":"none"}
	]}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := cfg.Resolve("mid", "", ""); err != nil || len(got) != 3 {
		t.Fatalf("all = %+v, %v", got, err)
	}
	if got, err := cfg.Resolve("mid", "codex", ""); err != nil || len(got) != 1 || got[0].Model != "b" {
		t.Fatalf("agent filter = %+v, %v", got, err)
	}
	if got, err := cfg.Resolve("mid", "", "c"); err != nil || len(got) != 1 || got[0].Agent != "pi" {
		t.Fatalf("model filter = %+v, %v", got, err)
	}
	if _, err := cfg.Resolve("mid", "", "missing"); err == nil || !strings.Contains(err.Error(), "available:") {
		t.Fatalf("missing model error = %v", err)
	}
	if _, err := cfg.Resolve("huge", "", ""); err == nil {
		t.Fatal("unknown level accepted")
	}
}

func TestLegacyGlobalFieldsAreAccepted(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{
		"worktree_root": null,
		"agent_kind": "claude",
		"ready_timeout_ms": 60000,
		"wait_timeout_s": 1800,
		"team_lead_permission_mode": "bypassPermissions"
	}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Legacy) != 2 {
		t.Fatalf("legacy fields = %v", cfg.Legacy)
	}
	if got := cfg.Levels["mid"]; len(got) != 1 || got[0].Model != "" {
		t.Fatalf("mid default = %+v", got)
	}
	wf := cfg.WorkflowPolicy()
	if wf.ReadyTimeoutMS != 60000 || wf.WaitTimeoutS != 1800 {
		t.Fatalf("legacy timeouts were not mapped into workflow: %+v", wf)
	}
	if !strings.Contains(cfg.Describe(), "legacy: ignored fields") {
		t.Fatalf("describe missing legacy warning: %s", cfg.Describe())
	}
}

func TestWorkflowDefaultsAndPartialOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{
		"workflow": {
			"execution_ceiling": "p1",
			"prototype": "never",
			"stop_before": ["数据库迁移", "  生产发布  "]
		}
	}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	wf := cfg.WorkflowPolicy()
	if wf.ExecutionCeiling != "P1" || wf.Prototype != "never" || wf.Workspace != "ask" ||
		wf.IndependentCheck != "risky" || wf.CodeGC != "major" || wf.DocEvolve != "auto" || wf.DefaultLevel != "mid" ||
		wf.Language != "zh-CN" || wf.WaitTimeoutS != 120 || wf.ReadyTimeoutMS != 60000 {
		t.Fatalf("workflow = %+v", wf)
	}
	if strings.Join(wf.StopBefore, ",") != "数据库迁移,生产发布" {
		t.Fatalf("stop_before = %q", wf.StopBefore)
	}
}

func TestWorkflowCodeGCOverrideAndNormalize(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{" major ", "major"},
		{"ASK", "ask"},
		{"Always", "always"},
		{"never", "never"},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.json")
		writeConfig(t, path, `{"workflow":{"code_gc":"`+tc.raw+`"}}`)
		cfg, err := LoadFiles(path, "")
		if err != nil {
			t.Fatalf("%q: %v", tc.raw, err)
		}
		if got := cfg.WorkflowPolicy().CodeGC; got != tc.want {
			t.Fatalf("%q: code_gc = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestWorkflowDocEvolveOverrideAndNormalize(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{" auto ", "auto"},
		{"ASK", "ask"},
		{"Never", "never"},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.json")
		writeConfig(t, path, `{"workflow":{"doc_evolve":"`+tc.raw+`"}}`)
		cfg, err := LoadFiles(path, "")
		if err != nil {
			t.Fatalf("%q: %v", tc.raw, err)
		}
		if got := cfg.WorkflowPolicy().DocEvolve; got != tc.want {
			t.Fatalf("%q: doc_evolve = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestWorkflowRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"ceiling", `{"workflow":{"execution_ceiling":"P3"}}`, "execution_ceiling"},
		{"prototype", `{"workflow":{"prototype":"sometimes"}}`, "prototype"},
		{"workspace", `{"workflow":{"workspace":"auto"}}`, "workspace"},
		{"check", `{"workflow":{"independent_check":"no"}}`, "independent_check"},
		{"code_gc", `{"workflow":{"code_gc":"sometimes"}}`, "code_gc"},
		{"doc_evolve", `{"workflow":{"doc_evolve":"always"}}`, "doc_evolve"},
		{"level", `{"workflow":{"default_level":"huge"}}`, "default_level"},
		{"removed_max_members", `{"workflow":{"max_members":4}}`, "max_members"},
		{"wait", `{"workflow":{"wait_timeout_s":4000}}`, "wait_timeout_s"},
		{"ready", `{"workflow":{"ready_timeout_ms":700000}}`, "ready_timeout_ms"},
		{"language", `{"workflow":{"language":"zh\nCN"}}`, "language"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			writeConfig(t, path, tc.body)
			_, err := LoadFiles(path, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want mention of %s", err, tc.want)
			}
		})
	}
}

func TestSaveGlobalPreservesWorkflow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WEECO_HOME", dir)
	writeConfig(t, GlobalPath(), `{"workflow":{"prototype":"never","code_gc":"ask","doc_evolve":"ask","stop_before":["生产发布"]}}`)

	cfg := Builtin()
	cfg.Levels["mid"] = []Candidate{{Agent: "codex", Model: "gpt-6", Effort: "high"}}
	cfg.Workflow = nil // the desktop App edits levels only
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(GlobalPath())
	if err != nil {
		t.Fatal(err)
	}
	var fc fileConfig
	if err := json.Unmarshal(data, &fc); err != nil {
		t.Fatal(err)
	}
	if fc.Workflow == nil || fc.Workflow.Prototype != "never" || fc.Workflow.CodeGC != "ask" || fc.Workflow.DocEvolve != "ask" ||
		strings.Join(fc.Workflow.StopBefore, ",") != "生产发布" {
		t.Fatalf("workflow not preserved: %+v", fc.Workflow)
	}
	if got := fc.Levels["mid"]; len(got) != 1 || got[0].Model != "gpt-6" {
		t.Fatalf("levels = %+v", fc.Levels)
	}
	if fc.Employees == nil || len(*fc.Employees) != 1 || (*fc.Employees)[0].Builtin != BuiltinArtist {
		t.Fatalf("employees not written: %+v", fc.Employees)
	}
	if fc.Artist != nil {
		t.Fatalf("legacy artist written: %+v", fc.Artist)
	}
}

func TestSaveGlobalDoesNotAddWorkflowWhenAbsent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WEECO_HOME", dir)

	cfg := Builtin()
	cfg.Workflow = nil
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(GlobalPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"workflow"`) {
		t.Fatalf("save added a workflow block that was not configured:\n%s", data)
	}
}

func TestResolveUsesWorkflowDefaultLevel(t *testing.T) {
	cfg := Builtin()
	cfg.Levels["senior"] = []Candidate{{Agent: "codex", Model: "s", Effort: "high"}}
	wf := cfg.WorkflowPolicy()
	wf.DefaultLevel = "senior"
	cfg.Workflow = &wf

	got, err := cfg.Resolve("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Model != "s" {
		t.Fatalf("resolved = %+v", got)
	}
}

func TestTemplateIsValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, Template(), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Sources) != 1 {
		t.Fatalf("sources = %v", cfg.Sources)
	}
}

func useHome(t *testing.T) string {
	t.Helper()
	home := filepath.Join(t.TempDir(), ".weeco")
	t.Setenv("WEECO_HOME", home)
	return home
}

func TestSaveGlobalWritesAndKeepsBackup(t *testing.T) {
	home := useHome(t)
	path := GlobalPath()
	if path != filepath.Join(home, "config.json") {
		t.Fatalf("global path = %s", path)
	}
	writeConfig(t, path, `{"levels":{"mid":[{"model":"old-model"}]}}`)

	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Levels["mid"] = []Candidate{{Agent: "omp", Model: "new-model", Effort: "low"}}
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}

	reloaded, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Levels["mid"]; len(got) != 1 || got[0].Model != "new-model" || got[0].Agent != "omp" {
		t.Fatalf("saved mid = %+v", got)
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if !strings.Contains(string(backup), "old-model") {
		t.Fatalf("backup does not hold the previous content: %s", backup)
	}
}

func TestSaveGlobalRejectsInvalidConfig(t *testing.T) {
	useHome(t)
	cfg := Builtin()
	cfg.Levels["huge"] = []Candidate{{Model: "x"}}
	if err := SaveGlobal(cfg); err == nil || !strings.Contains(err.Error(), "unknown level") {
		t.Fatalf("invalid level error = %v", err)
	}
	cfg = Builtin()
	cfg.Levels["mid"] = []Candidate{{Agent: "gemini", Model: "x"}}
	if err := SaveGlobal(cfg); err == nil || !strings.Contains(err.Error(), "agent must be") {
		t.Fatalf("invalid agent error = %v", err)
	}
}

func TestSaveGlobalFailureKeepsOriginal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not block writes the same way on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	useHome(t)
	path := GlobalPath()
	writeConfig(t, path, `{"levels":{"mid":[{"model":"original"}]}}`)
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Levels["mid"] = []Candidate{{Model: "replacement"}}
	if err := SaveGlobal(cfg); err == nil {
		t.Fatal("save succeeded in a read-only directory")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "original") || strings.Contains(string(data), "replacement") {
		t.Fatalf("original config was damaged: %s", data)
	}
}

func TestMigrateProjectCopiesLevelsAndKeepsFile(t *testing.T) {
	home := useHome(t)
	globalPath := filepath.Join(home, "config.json")
	writeConfig(t, globalPath, `{"levels":{"senior":[{"model":"keep"}],"mid":[{"model":"global-mid"}]}}`)
	projectDir := t.TempDir()
	projectPath := ProjectPath(projectDir)
	writeConfig(t, projectPath, `{"levels":{"mid":[{"agent":"codex","model":"project-mid"}],"junior":[{"model":"project-junior"}]}}`)

	if err := MigrateProject(projectDir); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFiles(globalPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Levels["senior"]; len(got) != 1 || got[0].Model != "keep" {
		t.Fatalf("senior changed: %+v", got)
	}
	if got := cfg.Levels["mid"]; len(got) != 1 || got[0].Model != "project-mid" || got[0].Agent != "codex" {
		t.Fatalf("mid not migrated: %+v", got)
	}
	if got := cfg.Levels["junior"]; len(got) != 1 || got[0].Model != "project-junior" {
		t.Fatalf("junior not migrated: %+v", got)
	}
	if _, err := os.Stat(projectPath); err != nil {
		t.Fatalf("project config was deleted or moved: %v", err)
	}
}

func TestMigrateProjectMissingFile(t *testing.T) {
	useHome(t)
	if err := MigrateProject(t.TempDir()); err == nil || !strings.Contains(err.Error(), "no project configuration") {
		t.Fatalf("missing project error = %v", err)
	}
}

func TestLoadEmployeesConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"employees":[
		{"builtin":"artist","name":" 插图师 ","agent":"","effort":""},
		{"name":" 小明 ","description":" 排查 Go 并发 ","agent":"omp","model":" glm-5 ","effort":" high "}
	]}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Employees) != 2 {
		t.Fatalf("employees = %+v", cfg.Employees)
	}
	artist := cfg.Employees[0]
	if artist.Name != "插图师" || artist.Description != "插画、海报、图标等视觉素材" ||
		artist.Agent != "codex" || artist.Effort != "none" {
		t.Fatalf("artist defaults = %+v", artist)
	}
	custom := cfg.Employees[1]
	if custom.Name != "小明" || custom.Description != "排查 Go 并发" || custom.Agent != "omp" ||
		custom.Model != "glm-5" || custom.Effort != "high" || custom.Builtin != "" {
		t.Fatalf("custom employee = %+v", custom)
	}
	if got, ok := cfg.EmployeeForRole(" 小明 "); !ok || got.Name != "小明" {
		t.Fatalf("EmployeeForRole(小明) = %+v, %v", got, ok)
	}
	// artist and 画师 always select the built-in artist even after a rename.
	for _, role := range []string{"artist", "画师"} {
		if got, ok := cfg.EmployeeForRole(role); !ok || got.Name != "插图师" {
			t.Fatalf("EmployeeForRole(%q) = %+v, %v", role, got, ok)
		}
	}
	if got, ok := cfg.BuiltinArtist(); !ok || got.Name != "插图师" {
		t.Fatalf("BuiltinArtist = %+v, %v", got, ok)
	}
}

func TestEmployeeAgentAndEffortDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查"}
	]}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if artist := cfg.Employees[0]; artist.Agent != "codex" || artist.Effort != "none" {
		t.Fatalf("builtin artist defaults = %+v", artist)
	}
	if custom := cfg.Employees[1]; custom.Agent != "claude" || custom.Effort != "none" {
		t.Fatalf("custom employee defaults = %+v", custom)
	}
}

func TestEmployeeNameMatchIsASCIIOnlyCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"XiaoMing","description":"并发排查"}
	]}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"xiaoming", "XIAOMING", " XiaoMing "} {
		if employee, ok := cfg.EmployeeForRole(role); !ok || employee.Name != "XiaoMing" {
			t.Fatalf("EmployeeForRole(%q) = %+v, %v", role, employee, ok)
		}
	}
}

func TestLoadLegacyArtistMigratesToBuiltin(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"artist":{"agent":"claude","model":"claude-sonnet-4-5","effort":"high"}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	want := Employee{
		Builtin:     BuiltinArtist,
		Name:        "画师",
		Description: "插画、海报、图标等视觉素材",
		Agent:       "claude",
		Model:       "claude-sonnet-4-5",
		Effort:      "high",
	}
	if len(cfg.Employees) != 1 || cfg.Employees[0] != want {
		t.Fatalf("migrated employees = %+v, want %+v", cfg.Employees, want)
	}
	if len(cfg.Legacy) != 0 {
		t.Fatalf("legacy fields = %v", cfg.Legacy)
	}
}

func TestEmployeesWinOverLegacyArtist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	// The legacy artist is deliberately invalid: employees must win without
	// validating it.
	writeConfig(t, path, `{"levels":{},"artist":{"agent":"gemini","effort":"MAX!"},"employees":[
		{"builtin":"artist","name":"画师","agent":"codex","effort":"none"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatalf("legacy artist blocked an employees config: %v", err)
	}
	if len(cfg.Employees) != 2 || cfg.Employees[1].Name != "小明" {
		t.Fatalf("employees = %+v", cfg.Employees)
	}
	found := false
	for _, legacy := range cfg.Legacy {
		if legacy == "artist (ignored because employees is set)" {
			found = true
		}
	}
	if !found {
		t.Fatalf("legacy = %v, missing ignored-artist hint", cfg.Legacy)
	}
	if !strings.Contains(cfg.Describe(), "artist (ignored because employees is set)") {
		t.Fatalf("config check hides the ignored artist: %s", cfg.Describe())
	}
}

func TestEmployeeFieldsTrimWhitespace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"employees":[
		{"builtin":" artist ","name":" 画师 ","description":" ","agent":" codex ","model":" m ","effort":" high "},
		{"name":" 小明 ","description":" 并发排查 ","agent":" claude ","model":" n ","effort":" low "}
	]}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatalf("trimmed employee fields were rejected: %v", err)
	}
	artist := cfg.Employees[0]
	if artist.Builtin != BuiltinArtist || artist.Name != "画师" || artist.Agent != "codex" ||
		artist.Model != "m" || artist.Effort != "high" || artist.Description != "插画、海报、图标等视觉素材" {
		t.Fatalf("artist = %+v", artist)
	}
	custom := cfg.Employees[1]
	if custom.Name != "小明" || custom.Description != "并发排查" || custom.Agent != "claude" ||
		custom.Model != "n" || custom.Effort != "low" {
		t.Fatalf("custom = %+v", custom)
	}
}

func TestEmployeeFieldsTrimThenValidate(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			"unknown builtin",
			`{"employees":[{"builtin":" painter ","name":"画师","agent":" codex "}]}`,
			"builtin must be empty or",
		},
		{
			"unknown agent",
			`{"employees":[
				{"builtin":"artist","name":"画师"},
				{"name":"小明","description":"d","agent":" gemini "}
			]}`,
			"agent must be claude, codex, pi or omp",
		},
		{
			"unknown effort",
			`{"employees":[
				{"builtin":"artist","name":"画师"},
				{"name":"小明","description":"d","effort":" HIGH! "}
			]}`,
			"effort must be a lowercase CLI level",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			writeConfig(t, path, tc.body)
			if _, err := LoadFiles(path, ""); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestEmployeesIgnoreMalformedLegacyArtist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"artist":"not-an-object","employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatalf("malformed legacy artist blocked an employees config: %v", err)
	}
	if len(cfg.Employees) != 2 || cfg.Employees[1].Name != "小明" {
		t.Fatalf("employees = %+v", cfg.Employees)
	}
}

func TestLegacyArtistShapeIsValidatedWhenAlone(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"artist":"not-an-object"}`)
	if _, err := LoadFiles(path, ""); err == nil || !strings.Contains(err.Error(), "artist") {
		t.Fatalf("malformed sole artist error = %v", err)
	}
}

func TestEmployeeValidation(t *testing.T) {
	longName := strings.Repeat("a", 41)
	longDescription := strings.Repeat("d", 501)
	cases := []struct {
		name string
		body string
		want string
	}{
		{"missing builtin", fmt.Sprintf(`{"employees":[{"name":"小明","description":"d"}]}`), `exactly one builtin "artist"`},
		{"duplicate builtin", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"builtin":"artist","name":"画师二"}
		]}`), `exactly one builtin "artist" entry (found 2)`},
		{"unknown builtin", fmt.Sprintf(`{"employees":[{"builtin":"painter","name":"画师"}]}`), "builtin must be empty or"},
		{"duplicate name", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"Drawing","description":"d"},
			{"name":"drawing","description":"d"}
		]}`), "duplicates"},
		{"reserved custom lead", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"Lead","description":"d"}
		]}`), "reserved"},
		{"reserved custom artist", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"ARTIST","description":"d"}
		]}`), "reserved"},
		{"reserved custom 画师", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"画师","description":"d"}
		]}`), "reserved"},
		{"reserved builtin lead", fmt.Sprintf(`{"employees":[{"builtin":"artist","name":"lead"}]}`), "reserved"},
		{"reserved builtin level", fmt.Sprintf(`{"employees":[{"builtin":"artist","name":"Mid"}]}`), "reserved"},
		{"empty name", fmt.Sprintf(`{"employees":[{"builtin":"artist","name":"   "}]}`), "name is required"},
		{"long name", fmt.Sprintf(`{"employees":[{"builtin":"artist","name":%q}]}`, longName), "at most 40"},
		{"control character", `{"employees":[{"builtin":"artist","name":"a\nb"}]}`, "control characters"},
		{"custom description required", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"小明"}
		]}`), "description is required"},
		{"long description", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"小明","description":%q}
		]}`, longDescription), "at most 500"},
		{"bad agent", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"小明","description":"d","agent":"gemini"}
		]}`), "agent must be claude, codex, pi or omp"},
		{"bad effort", fmt.Sprintf(`{"employees":[
			{"builtin":"artist","name":"画师"},
			{"name":"小明","description":"d","effort":"HIGH!"}
		]}`), "effort must be a lowercase CLI level"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			writeConfig(t, path, tc.body)
			_, err := LoadFiles(path, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestDescribeListsEmployees(t *testing.T) {
	cfg := Builtin()
	cfg.Employees = append(cfg.Employees, Employee{
		Name: "小明", Description: "需要排查 Go 并发问题时使用", Agent: "claude", Model: "claude-sonnet-5-5", Effort: "high",
	})
	description := cfg.Describe()
	for _, want := range []string{
		"employees:",
		"画师 [builtin: artist] agent=codex model=<CLI default> effort=none — 插画、海报、图标等视觉素材",
		"小明 agent=claude model=claude-sonnet-5-5 effort=high — 需要排查 Go 并发问题时使用",
	} {
		if !strings.Contains(description, want) {
			t.Errorf("describe missing %q:\n%s", want, description)
		}
	}
	if strings.Contains(description, "\nartist:") {
		t.Fatalf("describe still prints the legacy artist line:\n%s", description)
	}
}

func TestSaveGlobalWritesEmployeesOnly(t *testing.T) {
	home := useHome(t)
	cfg := Builtin()
	cfg.Employees = append(cfg.Employees, Employee{
		Name: "小明", Description: "并发排查", Agent: "claude", Model: "m", Effort: "high",
	})
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(home, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"artist":`) {
		t.Fatalf("legacy artist key written:\n%s", data)
	}
	var fc fileConfig
	if err := json.Unmarshal(data, &fc); err != nil {
		t.Fatal(err)
	}
	if fc.Artist != nil {
		t.Fatalf("legacy artist written: %+v", fc.Artist)
	}
	if fc.Employees == nil || len(*fc.Employees) != 2 || (*fc.Employees)[1].Name != "小明" {
		t.Fatalf("employees not written: %+v", fc.Employees)
	}
	reloaded, err := LoadFiles(filepath.Join(home, "config.json"), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Employees) != 2 || reloaded.Employees[1].Model != "m" {
		t.Fatalf("reloaded employees = %+v", reloaded.Employees)
	}
}

func TestExplicitEmptyEmployeesIsInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"employees":[]}`)
	if _, err := LoadFiles(path, ""); err == nil || !strings.Contains(err.Error(), `exactly one builtin "artist"`) {
		t.Fatalf("explicit empty employees error = %v", err)
	}
}

func TestNullEmployeesFallsBackToDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"employees":null}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Employees) != 1 || cfg.Employees[0].Builtin != BuiltinArtist {
		t.Fatalf("employees = %+v", cfg.Employees)
	}
}

func TestSaveGlobalRejectsExplicitEmptyEmployees(t *testing.T) {
	home := useHome(t)
	path := filepath.Join(home, "config.json")
	body := `{"levels":{},"employees":[]}`
	writeConfig(t, path, body)
	cfg := Builtin()
	cfg.Employees = nil // an App that edits levels only
	err := SaveGlobal(cfg)
	if err == nil || !strings.Contains(err.Error(), `exactly one builtin "artist"`) {
		t.Fatalf("SaveGlobal error = %v, want the missing builtin error", err)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != body {
		t.Fatalf("invalid config was rewritten:\n%s", data)
	}
}

func TestSaveGlobalMigratesLegacyArtistWhenEmployeesOmitted(t *testing.T) {
	home := useHome(t)
	path := filepath.Join(home, "config.json")
	writeConfig(t, path, `{"levels":{},"artist":{"agent":"pi","model":"glm-5","effort":"low"}}`)
	cfg := Builtin()
	cfg.Employees = nil // an App that edits levels only
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"artist":`) {
		t.Fatalf("legacy artist key written:\n%s", data)
	}
	reloaded, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	artist, ok := reloaded.BuiltinArtist()
	if !ok {
		t.Fatalf("no builtin artist: %+v", reloaded.Employees)
	}
	if artist.Agent != "pi" || artist.Model != "glm-5" || artist.Effort != "low" {
		t.Fatalf("legacy artist not migrated: %+v", artist)
	}
}

func TestSaveGlobalPreservesEmployeesWhenCallerOmitsThem(t *testing.T) {
	useHome(t)
	writeConfig(t, GlobalPath(), `{"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	cfg := Builtin()
	cfg.Employees = nil // an App that edits levels only
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}
	reloaded, err := LoadFiles(GlobalPath(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Employees) != 2 || reloaded.Employees[1].Name != "小明" {
		t.Fatalf("employees lost: %+v", reloaded.Employees)
	}
}

func TestTemplateAndExampleAreValid(t *testing.T) {
	for name, body := range map[string][]byte{"template": Template(), "example": []byte(Example)} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			if err := os.WriteFile(path, body, 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadFiles(path, "")
			if err != nil {
				t.Fatal(err)
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(body, &raw); err != nil {
				t.Fatalf("not valid JSON: %v", err)
			}
			if _, ok := raw["artist"]; ok {
				t.Fatalf("writes the legacy artist key:\n%s", body)
			}
			if _, ok := raw["employees"]; !ok {
				t.Fatalf("missing employees:\n%s", body)
			}
			if _, ok := cfg.BuiltinArtist(); !ok {
				t.Fatalf("no builtin artist: %+v", cfg.Employees)
			}
		})
	}
}
