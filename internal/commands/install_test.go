package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"weeco/internal/assets"
	"weeco/internal/skills"
	"weeco/internal/sysutil"
)

type installFixture struct {
	home      string
	weecoHome string
	binDir    string
}

func installTempDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func newInstallFixture(t *testing.T) installFixture {
	t.Helper()
	home := installTempDir(t)
	fixture := installFixture{home: home, weecoHome: filepath.Join(home, ".weeco"), binDir: filepath.Join(home, ".local", "bin")}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("WEECO_HOME", fixture.weecoHome)
	t.Setenv("WEECO_BIN_DIR", fixture.binDir)
	return fixture
}

func (f installFixture) run(t *testing.T, extra ...string) (int, string) {
	t.Helper()
	output, err := os.CreateTemp(t.TempDir(), "install-output-")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = output, output
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()
	code := cmdInstall(extra)
	data, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	return code, string(data)
}

func (f installFixture) install(t *testing.T, extra ...string) string {
	t.Helper()
	code, output := f.run(t, extra...)
	if code != 0 {
		t.Fatalf("install failed: %d\n%s", code, output)
	}
	return output
}

func readInstallManifest(t *testing.T) skills.InstallManifest {
	t.Helper()
	var manifest skills.InstallManifest
	if err := sysutil.ReadJSON(skills.InstallManifestPath(), &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

func writeInstallFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertInstallContent(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("unexpected content in %s:\n%s", path, got)
	}
}

func assertInstallMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected missing path %s, got %v", path, err)
	}
}

func TestInstallCreatesSingleInstallAndShim(t *testing.T) {
	fixture := newInstallFixture(t)
	output := fixture.install(t)

	self, err := os.ReadFile(mustExecutable(t))
	if err != nil {
		t.Fatal(err)
	}
	assertInstallContent(t, skills.CanonicalBinary(), self)
	info, err := os.Stat(skills.CanonicalBinary())
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("binary mode = %v", info.Mode())
	}
	for _, file := range []struct{ name, asset string }{
		{"SKILL.md", assets.WeecoSkill},
		{"member-prompt.md", assets.MemberPrompt},
		{"weeco-docs.md", assets.WeecoDocs},
		{"weeco-gc.md", assets.WeecoGC},
	} {
		want, err := assets.Read(file.asset)
		if err != nil {
			t.Fatal(err)
		}
		assertInstallContent(t, filepath.Join(skills.CanonicalSkillDir(), file.name), want)
	}
	manifest := readInstallManifest(t)
	if manifest.Version != Version || manifest.Binary != skills.CanonicalBinary() || manifest.SkillDir != skills.CanonicalSkillDir() {
		t.Fatalf("manifest = %+v", manifest)
	}
	if len(manifest.Skills) != 4 || manifest.BinarySHA256 == "" || manifest.InstalledAt == "" {
		t.Fatalf("manifest hashes = %+v", manifest)
	}

	shim, err := os.Lstat(skills.PathShim())
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if shim.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("shim is not a symlink: %v", shim.Mode())
		}
		target, err := os.Readlink(skills.PathShim())
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Clean(target) != filepath.Clean(skills.CanonicalBinary()) {
			t.Fatalf("shim target = %s", target)
		}
	}
	// The old install copied the skill into the agent tree; the single-install
	// path must not touch it.
	assertInstallMissing(t, filepath.Join(fixture.home, ".claude", "skills", "weeco"))
	assertInstallMissing(t, filepath.Join(fixture.home, ".codex", "skills", "weeco"))
	assertInstallMissing(t, filepath.Join(fixture.weecoHome, "installed.json"))
	for _, want := range []string{skills.CanonicalBinary(), skills.CanonicalSkillDir(), skills.InstallManifestPath(), "weeco skill link"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output does not mention %s:\n%s", want, output)
		}
	}
}

func mustExecutable(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return self
}

func TestInstallSecondRunIsUpToDate(t *testing.T) {
	fixture := newInstallFixture(t)
	fixture.install(t)
	output := fixture.install(t)
	if !strings.Contains(output, "already up to date") {
		t.Fatalf("second install output:\n%s", output)
	}
}

func TestInstallBinDirOverridesShimOnly(t *testing.T) {
	fixture := newInstallFixture(t)
	custom := filepath.Join(fixture.home, "custom-bin")
	output := fixture.install(t, "--bin-dir", custom)
	if strings.Contains(output, "  path:") {
		t.Fatalf("--bin-dir registered a custom PATH entry:\n%s", output)
	}
	shim, err := os.Lstat(filepath.Join(custom, skills.BinaryName()))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && shim.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("custom shim is not a symlink: %v", shim.Mode())
	}
	assertInstallMissing(t, skills.PathShim())
	assertInstallContent(t, skills.CanonicalBinary(), mustRead(t, mustExecutable(t)))
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestInstallDryRunChangesNothing(t *testing.T) {
	fixture := newInstallFixture(t)
	code, output := fixture.run(t, "--dry-run")
	if code != 0 {
		t.Fatalf("dry-run failed: %d\n%s", code, output)
	}
	if !strings.Contains(output, "(dry-run)") || !strings.Contains(output, "no files changed") {
		t.Fatalf("dry-run output:\n%s", output)
	}
	for _, path := range []string{skills.CanonicalBinary(), skills.CanonicalSkillDir(), skills.InstallManifestPath(), skills.PathShim(), skills.BackupRoot()} {
		assertInstallMissing(t, path)
	}
}

func TestInstallNoPathFlagIsAccepted(t *testing.T) {
	fixture := newInstallFixture(t)
	output := fixture.install(t, "--no-path")
	if strings.Contains(output, "  path:") {
		t.Fatalf("--no-path still reported a PATH update:\n%s", output)
	}
}

func TestInstallRefusesUnownedSkillFileAndForceBacksItUp(t *testing.T) {
	fixture := newInstallFixture(t)
	fixture.install(t)
	custom := filepath.Join(skills.CanonicalSkillDir(), "notes.md")
	writeInstallFile(t, custom, "user notes\n")
	code, output := fixture.run(t)
	if code == 0 || !strings.Contains(output, "unknown files") || !strings.Contains(output, "notes.md") {
		t.Fatalf("unowned file was not reported clearly: %d\n%s", code, output)
	}
	assertInstallContent(t, custom, []byte("user notes\n"))

	output = fixture.install(t, "--force")
	assertInstallMissing(t, custom)
	if !strings.Contains(output, "backup:") {
		t.Fatalf("forced install did not report a backup:\n%s", output)
	}
	matches, err := filepath.Glob(filepath.Join(skills.BackupRoot(), "*", "skills", "weeco", "notes.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("backup = %v, %v", matches, err)
	}
	assertInstallContent(t, matches[0], []byte("user notes\n"))
}

func TestInstallRepairsMissingSkillFileWithoutBackup(t *testing.T) {
	fixture := newInstallFixture(t)
	fixture.install(t)
	skill := filepath.Join(skills.CanonicalSkillDir(), "SKILL.md")
	if err := os.Remove(skill); err != nil {
		t.Fatal(err)
	}
	code, output := fixture.run(t)
	if code != 0 {
		t.Fatalf("repair install failed: %d\n%s", code, output)
	}
	want, err := assets.Read(assets.WeecoSkill)
	if err != nil {
		t.Fatal(err)
	}
	assertInstallContent(t, skill, want)
	if strings.Contains(output, "backup:") {
		t.Fatalf("repair created a backup:\n%s", output)
	}
	assertInstallMissing(t, skills.BackupRoot())
}

func TestInstallRejectsUnknownFlagsAndPositionals(t *testing.T) {
	fixture := newInstallFixture(t)
	if code, output := fixture.run(t, "--skill-dir", "x"); code == 0 || !strings.Contains(output, "unknown install flag") {
		t.Fatalf("legacy skill-dir flag accepted: %d\n%s", code, output)
	}
	if code, output := fixture.run(t, "extra"); code == 0 || !strings.Contains(output, "positional") {
		t.Fatalf("positional argument accepted: %d\n%s", code, output)
	}
	code, output := fixture.run(t, "--help")
	if code != 0 || !strings.Contains(output, "~/.weeco/skills/weeco") || !strings.Contains(output, "weeco skill link") {
		t.Fatalf("help = %d\n%s", code, output)
	}
}

func TestInstallMigratesLegacyShimCopy(t *testing.T) {
	fixture := newInstallFixture(t)
	legacy := filepath.Join(fixture.binDir, skills.BinaryName())
	writeInstallFile(t, legacy, "old downloaded binary\n")
	fixture.install(t)
	if runtime.GOOS != "windows" {
		info, err := os.Lstat(legacy)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("legacy shim was not replaced by a symlink: %v", info.Mode())
		}
	}
	matches, err := filepath.Glob(filepath.Join(skills.BackupRoot(), "*", "shim", skills.BinaryName()))
	if err != nil || len(matches) != 1 {
		t.Fatalf("backup = %v, %v", matches, err)
	}
	assertInstallContent(t, matches[0], []byte("old downloaded binary\n"))
}
