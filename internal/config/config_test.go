package config

import (
	"encoding/json"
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
		wf.IndependentCheck != "risky" || wf.CodeGC != "major" || wf.DefaultLevel != "mid" || wf.MaxMembers != 0 ||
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
		{"level", `{"workflow":{"default_level":"huge"}}`, "default_level"},
		{"members", `{"workflow":{"max_members":65}}`, "max_members"},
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
	writeConfig(t, GlobalPath(), `{"workflow":{"prototype":"never","code_gc":"ask","stop_before":["生产发布"]}}`)

	cfg := Builtin()
	cfg.Levels["mid"] = []Candidate{{Agent: "codex", Model: "gpt-6", Effort: "high"}}
	cfg.Workflow = nil // the desktop App edits levels and artist only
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
	if fc.Workflow == nil || fc.Workflow.Prototype != "never" || fc.Workflow.CodeGC != "ask" ||
		strings.Join(fc.Workflow.StopBefore, ",") != "生产发布" {
		t.Fatalf("workflow not preserved: %+v", fc.Workflow)
	}
	if got := fc.Levels["mid"]; len(got) != 1 || got[0].Model != "gpt-6" {
		t.Fatalf("levels = %+v", fc.Levels)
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

func TestArtistBuiltinAndDescribe(t *testing.T) {
	cfg := Builtin()
	want := Candidate{Agent: "codex", Model: "", Effort: "none"}
	if cfg.Artist != want {
		t.Fatalf("builtin artist = %+v, want %+v", cfg.Artist, want)
	}
	if !strings.Contains(cfg.Describe(), "artist:") {
		t.Fatalf("config check hides the artist: %s", cfg.Describe())
	}
}

func TestLoadArtistConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{},"artist":{"agent":"claude","model":"claude-sonnet-4-5","effort":"high"}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	want := Candidate{Agent: "claude", Model: "claude-sonnet-4-5", Effort: "high"}
	if cfg.Artist != want {
		t.Fatalf("artist = %+v, want %+v", cfg.Artist, want)
	}
}

func TestArtistDefaultsWhenTheFileOmitsIt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig(t, path, `{"levels":{"mid":[{"model":"m"}]}}`)
	cfg, err := LoadFiles(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Artist != (Candidate{Agent: "codex", Model: "", Effort: "none"}) {
		t.Fatalf("artist default = %+v", cfg.Artist)
	}
}

func TestArtistRejectsUnknownAgentAndEffort(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"agent", `{"levels":{},"artist":{"agent":"gemini"}}`, "artist.agent must be"},
		{"effort", `{"levels":{},"artist":{"effort":"MAX!"}}`, "artist.effort must be"},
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

func TestSaveGlobalWritesArtist(t *testing.T) {
	home := useHome(t)
	cfg := Builtin()
	cfg.Artist = Candidate{Agent: "pi", Model: "glm-5", Effort: "low"}
	if err := SaveGlobal(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(home, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"artist"`) || !strings.Contains(string(data), `"glm-5"`) {
		t.Fatalf("artist not written: %s", data)
	}
	reloaded, err := LoadFiles(filepath.Join(home, "config.json"), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Artist; got.Agent != "pi" || got.Model != "glm-5" || got.Effort != "low" {
		t.Fatalf("reloaded artist = %+v", got)
	}
}
