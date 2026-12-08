package skills

import (
	"os"
	"path/filepath"
	"testing"

	"weeco/internal/sysutil"
)

type fakeSource struct {
	version string
	binary  []byte
	files   []SkillFile
}

func (f fakeSource) Version() string                  { return f.version }
func (f fakeSource) Binary() ([]byte, error)          { return f.binary, nil }
func (f fakeSource) SkillFiles() ([]SkillFile, error) { return f.files, nil }

func testSource(version string) fakeSource {
	return fakeSource{
		version: version,
		binary:  []byte("weeco test binary " + version + "\n"),
		files: []SkillFile{
			{Name: "SKILL.md", Data: []byte("# weeco skill " + version + "\n")},
			{Name: "member-prompt.md", Data: []byte("member prompt " + version + "\n")},
		},
	}
}

type fixture struct {
	home      string
	weecoHome string
	binDir    string
}

func tempDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	home := tempDir(t)
	f := fixture{home: home, weecoHome: filepath.Join(home, ".weeco"), binDir: filepath.Join(home, ".local", "bin")}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("WEECO_HOME", f.weecoHome)
	t.Setenv("WEECO_BIN_DIR", f.binDir)
	t.Setenv("PATH", f.binDir)
	return f
}

func (f fixture) install(t *testing.T, version string) InstallReport {
	t.Helper()
	report, err := Install(testSource(version), InstallOptions{})
	if err != nil {
		t.Fatalf("install %s: %v", version, err)
	}
	return report
}

func (f fixture) link(t *testing.T, agent AgentID) Status {
	t.Helper()
	status, err := Link(agent)
	if err != nil {
		t.Fatalf("link %s: %v", agent, err)
	}
	return status
}

func readManifest(t *testing.T) InstallManifest {
	t.Helper()
	var manifest InstallManifest
	if err := sysutil.ReadJSON(InstallManifestPath(), &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(data) != want {
		t.Fatalf("%s = %q, want %q", path, data, want)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be missing, got %v", path, err)
	}
}
