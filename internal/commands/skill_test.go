package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"weeco/internal/skills"
)

type skillTestSource struct {
	version string
}

func (s skillTestSource) Version() string { return s.version }

func (s skillTestSource) Binary() ([]byte, error) {
	return []byte("weeco cli test " + s.version + "\n"), nil
}

func (s skillTestSource) SkillFiles() ([]skills.SkillFile, error) {
	return []skills.SkillFile{
		{Name: "SKILL.md", Data: []byte("# weeco skill " + s.version + "\n")},
		{Name: "member-prompt.md", Data: []byte("member prompt " + s.version + "\n")},
	}, nil
}

func skillTestHome(t *testing.T) string {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("WEECO_HOME", filepath.Join(home, ".weeco"))
	t.Setenv("WEECO_BIN_DIR", filepath.Join(home, ".local", "bin"))
	t.Setenv("PATH", filepath.Join(home, ".local", "bin"))
	return home
}

func installSkillTestSource(t *testing.T) {
	t.Helper()
	if _, err := skills.Install(skillTestSource{version: "1.0.0"}, skills.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
}

func runSkillCommand(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	stdout, err := os.CreateTemp(t.TempDir(), "skill-stdout-")
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := os.CreateTemp(t.TempDir(), "skill-stderr-")
	if err != nil {
		t.Fatal(err)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdout, stderr
	code := cmdSkill(args)
	os.Stdout, os.Stderr = oldOut, oldErr
	stdout.Close()
	stderr.Close()
	outData, err := os.ReadFile(stdout.Name())
	if err != nil {
		t.Fatal(err)
	}
	errData, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatal(err)
	}
	return code, string(outData), string(errData)
}

func TestSkillStatusJSONWithoutSource(t *testing.T) {
	skillTestHome(t)
	code, stdout, stderr := runSkillCommand(t, "status", "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("status = %d, stderr = %q", code, stderr)
	}
	var output skillStatusOutput
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout)
	}
	if output.SchemaVersion != 1 || len(output.Skills) != 4 {
		t.Fatalf("output = %+v", output)
	}
	if output.Canonical.SkillDir != skills.CanonicalSkillDir() || output.Canonical.Shim != skills.PathShim() {
		t.Fatalf("canonical = %+v", output.Canonical)
	}
	for _, status := range output.Skills {
		if status.State != skills.StateSourceMissing {
			t.Fatalf("%s state = %s", status.Agent, status.State)
		}
	}
}

func TestSkillLinkStatusUnlinkJSON(t *testing.T) {
	skillTestHome(t)
	installSkillTestSource(t)

	code, stdout, stderr := runSkillCommand(t, "link", "--agent", "claude", "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("link = %d, stderr = %q", code, stderr)
	}
	var linked skillActionOutput
	if err := json.Unmarshal([]byte(stdout), &linked); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout)
	}
	if linked.Skill.State != skills.StateLinked || !linked.Skill.Managed || !linked.RestartRequired || linked.Hint == "" {
		t.Fatalf("link output = %+v", linked)
	}

	code, stdout, _ = runSkillCommand(t, "status", "--agent", "claude", "--json")
	if code != 0 {
		t.Fatalf("status code = %d", code)
	}
	var status skillStatusOutput
	if err := json.Unmarshal([]byte(stdout), &status); err != nil {
		t.Fatal(err)
	}
	if len(status.Skills) != 1 || status.Skills[0].Agent != skills.AgentClaude || status.Skills[0].State != skills.StateLinked {
		t.Fatalf("status output = %+v", status)
	}

	code, stdout, _ = runSkillCommand(t, "unlink", "--agent", "claude", "--json")
	if code != 0 {
		t.Fatalf("unlink code = %d", code)
	}
	var unlinked skillActionOutput
	if err := json.Unmarshal([]byte(stdout), &unlinked); err != nil {
		t.Fatal(err)
	}
	if unlinked.Skill.State != skills.StateUnlinked || !unlinked.RestartRequired {
		t.Fatalf("unlink output = %+v", unlinked)
	}
	if _, err := os.Lstat(skills.AgentSkillDir(skills.AgentClaude)); !os.IsNotExist(err) {
		t.Fatalf("link still exists: %v", err)
	}
}

func TestSkillConflictErrorIsJSON(t *testing.T) {
	home := skillTestHome(t)
	installSkillTestSource(t)
	custom := filepath.Join(home, ".claude", "skills", "weeco", "notes.md")
	if err := os.MkdirAll(filepath.Dir(custom), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(custom, []byte("user notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runSkillCommand(t, "link", "--agent", "claude", "--json")
	if code == 0 {
		t.Fatal("conflicting directory was linked")
	}
	if stderr != "" {
		t.Fatalf("stderr = %q", stderr)
	}
	var output skillErrorOutput
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout)
	}
	if output.SchemaVersion != 1 || !strings.Contains(output.Error, "conflict") || output.Skill == nil || output.Skill.State != skills.StateConflict {
		t.Fatalf("error output = %+v", output)
	}
	if data, err := os.ReadFile(custom); err != nil || string(data) != "user notes\n" {
		t.Fatalf("custom file = %q, %v", data, err)
	}

	code, stdout, _ = runSkillCommand(t, "link", "--agent", "claude", "--backup", "--json")
	if code != 0 {
		t.Fatalf("backup link code = %d: %s", code, stdout)
	}
	var linked skillActionOutput
	if err := json.Unmarshal([]byte(stdout), &linked); err != nil {
		t.Fatal(err)
	}
	if linked.Skill.State != skills.StateLinked {
		t.Fatalf("backup link output = %+v", linked)
	}
}

func TestSkillInvalidFlagsReturnJSON(t *testing.T) {
	skillTestHome(t)
	code, stdout, stderr := runSkillCommand(t, "status", "--bogus", "--json")
	if code == 0 || stderr != "" {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var output skillErrorOutput
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout)
	}
	if !strings.Contains(output.Error, "--bogus") {
		t.Fatalf("error = %+v", output)
	}

	code, stdout, _ = runSkillCommand(t, "link", "--json")
	if code == 0 {
		t.Fatal("link without --agent succeeded")
	}
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout)
	}
	if !strings.Contains(output.Error, "--agent") {
		t.Fatalf("error = %+v", output)
	}
}

func TestSkillHumanOutputAndDuplicates(t *testing.T) {
	home := skillTestHome(t)
	installSkillTestSource(t)
	legacy := filepath.Join(home, ".claude", "skills", "weeco")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "SKILL.md"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runSkillCommand(t, "status", "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("status = %d, stderr = %q", code, stderr)
	}
	var output skillStatusOutput
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatal(err)
	}
	if len(output.Duplicates) != 1 || output.Duplicates[0].Path != legacy || output.Duplicates[0].Kind != "agent_skill" {
		t.Fatalf("duplicates = %+v", output.Duplicates)
	}

	code, stdout, _ = runSkillCommand(t, "status")
	if code != 0 || !strings.Contains(stdout, "claude") || !strings.Contains(stdout, "conflict") {
		t.Fatalf("human status = %d\n%s", code, stdout)
	}

	code, stdout, _ = runSkillCommand(t, "link", "--agent", "claude", "--backup")
	if code != 0 || !strings.Contains(stdout, "linked claude") || !strings.Contains(stdout, "restart the agent") {
		t.Fatalf("human link = %d\n%s", code, stdout)
	}
}

func TestSkillInvalidAgentJSON(t *testing.T) {
	skillTestHome(t)
	code, stdout, stderr := runSkillCommand(t, "link", "--agent", "bogus", "--json")
	if code == 0 || stderr != "" {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var output skillErrorOutput
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.Error, "unknown agent") {
		t.Fatalf("error = %+v", output)
	}
}
