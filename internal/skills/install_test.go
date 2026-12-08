package skills

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"weeco/internal/sysutil"
)

func TestInstallFreshRelease(t *testing.T) {
	f := newFixture(t)
	report := f.install(t, "1.0.0")
	if !report.BinaryUpdated || !report.SkillsUpdated || !report.Changed {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.Backup != "" || report.PreviousVersion != "" {
		t.Fatalf("fresh install reported a previous version: %+v", report)
	}
	assertContent(t, CanonicalBinary(), "weeco test binary 1.0.0\n")
	info, err := os.Stat(CanonicalBinary())
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("binary is not executable: %v", info.Mode())
	}
	assertContent(t, filepath.Join(CanonicalSkillDir(), "SKILL.md"), "# weeco skill 1.0.0\n")
	assertContent(t, filepath.Join(CanonicalSkillDir(), "member-prompt.md"), "member prompt 1.0.0\n")
	assertMissing(t, filepath.Join(f.weecoHome, "backups"))

	manifest := readManifest(t)
	if manifest.Version != "1.0.0" || manifest.Binary != CanonicalBinary() || manifest.SkillDir != CanonicalSkillDir() {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	if manifest.BinarySHA256 == "" || len(manifest.Skills) != 2 || manifest.InstalledAt == "" {
		t.Fatalf("manifest lacks hashes or time: %+v", manifest)
	}
	shimInfo, err := os.Lstat(PathShim())
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if shimInfo.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("shim is not a symlink: %v", shimInfo.Mode())
		}
		if target := linkTarget(PathShim()); !sameDir(target, CanonicalBinary()) {
			t.Fatalf("shim target = %s", target)
		}
	}
}

func TestInstallSecondRunIsUnchanged(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	report := f.install(t, "1.0.0")
	if report.Changed || report.BinaryUpdated || report.SkillsUpdated || report.Backup != "" {
		t.Fatalf("second install changed content: %+v", report)
	}
}

func TestInstallUpgradeBacksUpPreviousContent(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	report := f.install(t, "2.0.0")
	if !report.Changed || report.PreviousVersion != "1.0.0" || report.Backup == "" {
		t.Fatalf("upgrade report: %+v", report)
	}
	assertContent(t, CanonicalBinary(), "weeco test binary 2.0.0\n")
	assertContent(t, filepath.Join(CanonicalSkillDir(), "SKILL.md"), "# weeco skill 2.0.0\n")
	assertContent(t, filepath.Join(report.Backup, "bin", BinaryName()), "weeco test binary 1.0.0\n")
	assertContent(t, filepath.Join(report.Backup, "skills", "weeco", "SKILL.md"), "# weeco skill 1.0.0\n")
	manifest := readManifest(t)
	if manifest.Version != "2.0.0" || manifest.PreviousVersion != "1.0.0" || manifest.Backup != report.Backup {
		t.Fatalf("manifest does not record the upgrade: %+v", manifest)
	}
	if manifest.Skills["SKILL.md"] == "" || manifest.Skills["member-prompt.md"] == "" {
		t.Fatalf("manifest hashes: %+v", manifest.Skills)
	}
}

func TestInstallRefusesUnownedSkillDirectory(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	custom := filepath.Join(CanonicalSkillDir(), "notes.md")
	writeFile(t, custom, "user notes\n")
	_, err := Install(testSource("2.0.0"), InstallOptions{})
	if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "unknown files") || !strings.Contains(err.Error(), "notes.md") {
		t.Fatalf("expected unknown-file conflict, got %v", err)
	}
	assertContent(t, CanonicalBinary(), "weeco test binary 1.0.0\n")
	assertContent(t, custom, "user notes\n")

	report, err := Install(testSource("2.0.0"), InstallOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	assertContent(t, CanonicalBinary(), "weeco test binary 2.0.0\n")
	assertMissing(t, custom)
	assertContent(t, filepath.Join(report.Backup, "skills", "weeco", "notes.md"), "user notes\n")
}

func TestInstallRefusesUnsafeSkillNames(t *testing.T) {
	newFixture(t)
	cases := []fakeSource{
		{version: "1", binary: []byte("bin"), files: []SkillFile{{Name: "../evil", Data: []byte("x")}, {Name: "SKILL.md", Data: []byte("x")}}},
		{version: "1", binary: []byte("bin"), files: []SkillFile{{Name: "/abs", Data: []byte("x")}, {Name: "SKILL.md", Data: []byte("x")}}},
		{version: "1", binary: []byte("bin"), files: []SkillFile{{Name: "member-prompt.md", Data: []byte("x")}}},
		{version: "1", binary: []byte("bin"), files: []SkillFile{{Name: "SKILL.md", Data: []byte("a")}, {Name: "SKILL.md", Data: []byte("b")}}},
		{version: "1", binary: nil, files: []SkillFile{{Name: "SKILL.md", Data: []byte("x")}}},
		{version: "", binary: []byte("bin"), files: []SkillFile{{Name: "SKILL.md", Data: []byte("x")}}},
	}
	for _, src := range cases {
		if _, err := Install(src, InstallOptions{}); err == nil {
			t.Fatalf("unsafe source accepted: %+v", src)
		}
	}
	assertMissing(t, CanonicalBinary())
	assertMissing(t, CanonicalSkillDir())
}

func TestInstallRepairsMissingSkillFileInPlace(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	skill := filepath.Join(CanonicalSkillDir(), "SKILL.md")
	if err := os.Remove(skill); err != nil {
		t.Fatal(err)
	}
	// Same payload, new manifest version: the missing file is repaired in
	// place and the metadata is refreshed without a backup.
	src := testSource("1.0.0")
	src.version = "1.1.0"
	report, err := Install(src, InstallOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !report.SkillsUpdated || report.BinaryUpdated || report.Backup != "" {
		t.Fatalf("repair report = %+v", report)
	}
	assertContent(t, skill, "# weeco skill 1.0.0\n")
	assertContent(t, filepath.Join(CanonicalSkillDir(), "member-prompt.md"), "member prompt 1.0.0\n")
	assertMissing(t, BackupRoot())
	manifest := readManifest(t)
	if manifest.Version != "1.1.0" || manifest.PreviousVersion != "1.0.0" {
		t.Fatalf("manifest = %+v", manifest)
	}
	for name, want := range manifest.Skills {
		data, err := os.ReadFile(filepath.Join(CanonicalSkillDir(), filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if sysutil.SHA256Bytes(data) != want {
			t.Fatalf("hash mismatch for %s", name)
		}
	}
	if status, err := Detect(AgentClaude); err != nil || status.State != StateUnlinked {
		t.Fatalf("source after repair = %+v, %v", status, err)
	}
}

func TestInstallDryRunWritesNothing(t *testing.T) {
	newFixture(t)
	report, err := Install(testSource("1.0.0"), InstallOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if !report.DryRun || !report.Changed || !report.BinaryUpdated || !report.SkillsUpdated {
		t.Fatalf("dry-run report: %+v", report)
	}
	assertMissing(t, CanonicalBinary())
	assertMissing(t, CanonicalSkillDir())
	assertMissing(t, InstallManifestPath())
	assertMissing(t, PathShim())
}

func TestInstallRejectsMalformedManifest(t *testing.T) {
	newFixture(t)
	writeFile(t, InstallManifestPath(), "{not json\n")
	if _, err := Install(testSource("1.0.0"), InstallOptions{}); err == nil {
		t.Fatal("malformed manifest was accepted")
	}
	assertContent(t, InstallManifestPath(), "{not json\n")
	assertMissing(t, CanonicalBinary())
}

func TestInstallRejectsSymlinkedManifest(t *testing.T) {
	newFixture(t)
	outside := filepath.Join(tempDir(t), "install.json")
	writeFile(t, outside, "{}\n")
	if err := os.MkdirAll(filepath.Dir(InstallManifestPath()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, InstallManifestPath()); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(testSource("1.0.0"), InstallOptions{Force: true}); err == nil {
		t.Fatal("symlinked manifest was accepted")
	}
	assertContent(t, outside, "{}\n")
}

func TestInstallRollsBackBinaryWhenSkillMoveFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not block writes the same way on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	f := newFixture(t)
	f.install(t, "1.0.0")
	skillsParent := filepath.Join(f.weecoHome, "skills")
	if err := os.Chmod(skillsParent, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(skillsParent, 0o755)
	if _, err := Install(testSource("2.0.0"), InstallOptions{}); err == nil {
		t.Fatal("install succeeded despite unwritable skills parent")
	}
	if err := os.Chmod(skillsParent, 0o755); err != nil {
		t.Fatal(err)
	}
	assertContent(t, CanonicalBinary(), "weeco test binary 1.0.0\n")
	assertContent(t, filepath.Join(CanonicalSkillDir(), "SKILL.md"), "# weeco skill 1.0.0\n")
	manifest := readManifest(t)
	if manifest.Version != "1.0.0" {
		t.Fatalf("manifest not rolled back: %+v", manifest)
	}
}

func TestInstallRefusesSymlinkedCanonicalTree(t *testing.T) {
	f := newFixture(t)
	outside := tempDir(t)
	if err := os.MkdirAll(f.weecoHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(f.weecoHome, "skills")); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(testSource("1.0.0"), InstallOptions{Force: true}); err == nil {
		t.Fatal("install wrote through a symlinked canonical tree")
	}
	assertMissing(t, filepath.Join(outside, "weeco", "SKILL.md"))
}

func TestInstallMigratesLegacyShimCopy(t *testing.T) {
	f := newFixture(t)
	writeFile(t, PathShim(), "old local install\n")
	report := f.install(t, "1.0.0")
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Lstat(PathShim())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("legacy shim was not replaced by a symlink: %v", info.Mode())
	}
	assertContent(t, filepath.Join(report.Backup, "shim", BinaryName()), "old local install\n")
}
