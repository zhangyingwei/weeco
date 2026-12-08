package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"weeco/internal/skills"
)

func neutralRunner() Runner {
	return fakeRunner(func(name string, args []string) (Result, error) {
		if name == "herdr" {
			return Result{}, errors.New("command not found: herdr")
		}
		return Result{ExitCode: 1}, nil
	})
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDetectConfigReadsGlobalOnly(t *testing.T) {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, ".weeco", "config.json"), `{"levels":{"mid":[{"model":"global-mid"}]}}`)
	// The desktop report must not even look at a project config.
	projectDir := t.TempDir()
	writeFile(t, filepath.Join(projectDir, ".weeco", "config.json"), `{"levels":{"mid":[{"model":"project-mid"}]}}`)
	t.Chdir(projectDir)

	report, err := Detect(context.Background(),
		WithRunner(neutralRunner()),
		WithShell("/bin/sh"),
		WithHome(home),
		WithSkills(func() ([]skills.Status, error) { return nil, nil }))
	if err != nil {
		t.Fatal(err)
	}
	if !report.Config.Valid || !report.Config.Exists {
		t.Fatalf("config report = %+v", report.Config)
	}
	if got := report.Config.Levels["mid"]; len(got) != 1 || got[0].Model != "global-mid" {
		t.Fatalf("levels = %+v", got)
	}
	if len(report.Config.IgnoredProjectConfig) != 0 {
		t.Fatalf("ignored = %v, want empty for the global-only entry", report.Config.IgnoredProjectConfig)
	}
	if findingByID(report.Findings, "config.project_ignored") != nil {
		t.Fatalf("desktop report should not carry project findings: %+v", report.Findings)
	}
}

func TestDetectCorruptGlobalConfigIsBlocker(t *testing.T) {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, ".weeco", "config.json"), `{"levels":`)

	report, err := Detect(context.Background(),
		WithRunner(neutralRunner()),
		WithShell("/bin/sh"),
		WithHome(home),
		WithSkills(func() ([]skills.Status, error) { return nil, nil }))
	if err != nil {
		t.Fatal(err)
	}
	if report.Config.Valid || report.Config.Error == "" {
		t.Fatalf("corrupt config reported valid: %+v", report.Config)
	}
	finding := findingByID(report.Findings, "config.invalid")
	if finding == nil || finding.Severity != SeverityBlocker {
		t.Fatalf("missing config blocker: %+v", report.Findings)
	}
}

func TestDetectSkillsFailureIsWarning(t *testing.T) {
	report, err := Detect(context.Background(),
		WithRunner(neutralRunner()),
		WithShell("/bin/sh"),
		WithHome(t.TempDir()),
		WithSkills(func() ([]skills.Status, error) {
			return nil, errors.New("skill source missing")
		}))
	if err != nil {
		t.Fatal(err)
	}
	finding := findingByID(report.Findings, "skills.detect_failed")
	if finding == nil || finding.Severity != SeverityWarning {
		t.Fatalf("missing skills warning: %+v", report.Findings)
	}
	for _, agent := range report.Agents {
		if agent.Skill.State != "unknown" {
			t.Fatalf("%s skill state = %q after failure", agent.ID, agent.Skill.State)
		}
	}
}

func TestDetectJSONShape(t *testing.T) {
	fixed := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	report, err := Detect(context.Background(),
		WithRunner(neutralRunner()),
		WithShell("/bin/sh"),
		WithHome(t.TempDir()),
		WithWeecoVersion("0.12.2"),
		WithSkills(func() ([]skills.Status, error) { return nil, nil }))
	if err != nil {
		t.Fatal(err)
	}
	report.GeneratedAt = fixed
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"schema_version", "generated_at", "herdr", "agents", "skills", "config", "findings", "versions"} {
		if _, ok := payload[key]; !ok {
			t.Fatalf("JSON missing %q: %s", key, data)
		}
	}
	if payload["schema_version"].(float64) != SchemaVersion {
		t.Fatalf("schema_version = %v", payload["schema_version"])
	}
	if len(report.Agents) != 4 {
		t.Fatalf("agents = %d", len(report.Agents))
	}
}
