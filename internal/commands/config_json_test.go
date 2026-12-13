package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"weeco/internal/config"
	"weeco/internal/store"
)

func captureOutput(t *testing.T, fn func() int) (int, string, string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = outW, errW
	code := fn()
	outW.Close()
	errW.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	outBuf := make([]byte, 0)
	errBuf := make([]byte, 0)
	buf := make([]byte, 4096)
	for {
		n, readErr := outR.Read(buf)
		outBuf = append(outBuf, buf[:n]...)
		if readErr != nil {
			break
		}
	}
	for {
		n, readErr := errR.Read(buf)
		errBuf = append(errBuf, buf[:n]...)
		if readErr != nil {
			break
		}
	}
	outR.Close()
	errR.Close()
	return code, string(outBuf), string(errBuf)
}

func TestConfigInitProjectRefused(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	dir := t.TempDir()
	t.Chdir(dir)

	code, _, stderr := captureOutput(t, func() int { return configInit([]string{"--project"}) })
	if code == 0 {
		t.Fatal("config init --project succeeded")
	}
	if !strings.Contains(stderr, "not supported") {
		t.Fatalf("stderr = %q", stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, ".weeco", "config.json")); err == nil {
		t.Fatal("config init --project wrote a project file")
	}
	if _, err := os.Stat(filepath.Join(home, "config.json")); err == nil {
		t.Fatal("config init --project wrote the global file")
	}
}

func TestConfigCheckWarnsIgnoredProject(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	write := func(path, body string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(home, "config.json"), `{"levels":{"mid":[{"model":"global-mid"}]}}`)
	dir := t.TempDir()
	write(filepath.Join(dir, ".weeco", "config.json"), `{"levels":{"mid":[{"model":"project-mid"}]}}`)
	t.Chdir(dir)

	code, stdout, stderr := captureOutput(t, func() int { return configCheck(nil) })
	if code != 0 {
		t.Fatalf("config check exit = %d, stderr = %s", code, stderr)
	}
	if !strings.Contains(stderr, "ignoring") || !strings.Contains(stderr, "config migrate") {
		t.Fatalf("missing one-time warning: %q", stderr)
	}
	if !strings.Contains(stdout, "global-mid") || strings.Contains(stdout, "project-mid") {
		t.Fatalf("project config leaked into output: %s", stdout)
	}
	if strings.Count(stderr, "warning") != 1 {
		t.Fatalf("warning printed more than once: %q", stderr)
	}
}

func TestConfigShowJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"levels":{"mid":[{"agent":"omp","model":"m"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())

	code, stdout, stderr := captureOutput(t, func() int { return configShow([]string{"--json"}) })
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr)
	}
	var payload struct {
		SchemaVersion int `json:"schema_version"`
		Config        struct {
			Valid  bool `json:"valid"`
			Levels map[string][]struct {
				Agent string `json:"agent"`
				Model string `json:"model"`
			} `json:"levels"`
			Employees []struct {
				Builtin string `json:"builtin"`
				Name    string `json:"name"`
				Agent   string `json:"agent"`
				Model   string `json:"model"`
				Effort  string `json:"effort"`
			} `json:"employees"`
			Artist struct {
				Agent string `json:"agent"`
				Model string `json:"model"`
			} `json:"artist"`
		} `json:"config"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout, err)
	}
	if payload.SchemaVersion != 1 || !payload.Config.Valid {
		t.Fatalf("payload = %s", stdout)
	}
	if got := payload.Config.Levels["mid"]; len(got) != 1 || got[0].Agent != "omp" || got[0].Model != "m" {
		t.Fatalf("mid = %+v", got)
	}
	if len(payload.Config.Employees) != 1 {
		t.Fatalf("employees = %+v", payload.Config.Employees)
	}
	artist := payload.Config.Employees[0]
	if artist.Builtin != "artist" || artist.Name != "画师" || artist.Agent != "codex" || artist.Effort != "none" {
		t.Fatalf("builtin employee = %+v", artist)
	}
	// The legacy artist field stays as a compatibility mirror.
	if payload.Config.Artist.Agent != "codex" || payload.Config.Artist.Model != "" {
		t.Fatalf("artist mirror = %+v", payload.Config.Artist)
	}
}

func TestConfigShowJSONError(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"levels":`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())

	code, stdout, _ := captureOutput(t, func() int { return configShow([]string{"--json"}) })
	if code == 0 {
		t.Fatal("corrupt config reported success")
	}
	var payload struct {
		SchemaVersion int    `json:"schema_version"`
		Error         string `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("error output is not JSON: %q", stdout)
	}
	if payload.SchemaVersion != 1 || payload.Error == "" {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestConfigMigrateJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".weeco"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".weeco", "config.json"), []byte(`{"levels":{"senior":[{"model":"migrated"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := captureOutput(t, func() int {
		return configMigrate([]string{"--project", project, "--json"})
	})
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr)
	}
	if !strings.Contains(stdout, `"schema_version": 1`) {
		t.Fatalf("stdout = %s", stdout)
	}
	cfg, err := config.LoadFiles(filepath.Join(home, "config.json"), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Levels["senior"]; len(got) != 1 || got[0].Model != "migrated" {
		t.Fatalf("senior = %+v", got)
	}
	if _, err := os.Stat(filepath.Join(project, ".weeco", "config.json")); err != nil {
		t.Fatalf("project file removed: %v", err)
	}
}

func TestStartWarnsIgnoredProjectOnce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"levels":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".weeco"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".weeco", "config.json"), []byte(`{"levels":{"mid":[{"model":"ignored"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var resolved startResolution
	code, _, stderr := captureOutput(t, func() int {
		var err error
		resolved, err = resolveStartCandidates(&store.Run{Dir: dir}, "写作", "mid", "", "")
		if err != nil {
			return 1
		}
		return 0
	})
	if code != 0 {
		t.Fatal("start candidate resolution failed")
	}
	if resolved.level != "mid" || len(resolved.candidates) != 1 || resolved.candidates[0].Model != "" {
		t.Fatalf("resolution = %+v", resolved)
	}
	if resolved.workflow.ExecutionCeiling != "ask" || resolved.workflow.DefaultLevel != "mid" {
		t.Fatalf("workflow = %+v", resolved.workflow)
	}
	if strings.Count(stderr, "warning: ignoring") != 1 {
		t.Fatalf("warning count: %q", stderr)
	}
}

// W7: `config show --json` must never scan the current directory. It keeps
// the global-only contract even when a project config exists.
func TestConfigShowJSONSkipsProjectConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"levels":{"mid":[{"model":"global-mid"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".weeco"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".weeco", "config.json"), []byte(`{"levels":{"mid":[{"model":"project-mid"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	code, stdout, stderr := captureOutput(t, func() int { return configShow([]string{"--json"}) })
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr)
	}
	var payload struct {
		SchemaVersion int `json:"schema_version"`
		Config        struct {
			IgnoredProjectConfig []string `json:"ignored_project_config"`
			Levels               map[string][]struct {
				Model string `json:"model"`
			} `json:"levels"`
		} `json:"config"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout, err)
	}
	if payload.SchemaVersion != 1 || payload.Config.IgnoredProjectConfig == nil || len(payload.Config.IgnoredProjectConfig) != 0 {
		t.Fatalf("ignored_project_config must be an empty array: %s", stdout)
	}
	if got := payload.Config.Levels["mid"]; len(got) != 1 || got[0].Model != "global-mid" {
		t.Fatalf("levels = %+v", got)
	}

	code, stdout, stderr = captureOutput(t, func() int { return configShow(nil) })
	if code != 0 {
		t.Fatalf("human exit = %d, stderr = %s", code, stderr)
	}
	if strings.Contains(stderr, "ignoring") {
		t.Fatalf("config show warned about a project config: %q", stderr)
	}
	if strings.Contains(stdout, "project-mid") || !strings.Contains(stdout, "global-mid") {
		t.Fatalf("human output = %s", stdout)
	}
}
