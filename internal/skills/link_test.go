package skills

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinkAndUnlinkAllAgents(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	for _, agent := range AgentIDs() {
		status := f.link(t, agent)
		if status.State != StateLinked || !status.Managed {
			t.Fatalf("%s status = %+v", agent, status)
		}
		if status.Path != AgentSkillDir(agent) || !sameDir(status.Target, CanonicalSkillDir()) {
			t.Fatalf("%s paths = %+v", agent, status)
		}
		info, err := os.Lstat(status.Path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s path is not a link: %v", agent, info.Mode())
		}
		assertContent(t, filepath.Join(status.Path, "SKILL.md"), "# weeco skill 1.0.0\n")
	}
	for _, agent := range AgentIDs() {
		status, err := Unlink(agent)
		if err != nil {
			t.Fatalf("unlink %s: %v", agent, err)
		}
		if status.State != StateUnlinked || status.Managed {
			t.Fatalf("%s unlink status = %+v", agent, status)
		}
		assertMissing(t, AgentSkillDir(agent))
	}
}

func TestLinkRequiresCanonicalSource(t *testing.T) {
	newFixture(t)
	status, err := Link(AgentClaude)
	if !errors.Is(err, ErrSourceMissing) {
		t.Fatalf("expected source missing, got %v", err)
	}
	if status.State != StateSourceMissing {
		t.Fatalf("status = %+v", status)
	}
}

func TestBrokenLinkCanBeRepairedAndRemoved(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	link := f.link(t, AgentClaude)
	if err := os.RemoveAll(CanonicalSkillDir()); err != nil {
		t.Fatal(err)
	}
	status, err := Detect(AgentClaude)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != StateBroken || !status.Managed {
		t.Fatalf("broken status = %+v", status)
	}
	if _, err := Link(AgentClaude); !errors.Is(err, ErrSourceMissing) {
		t.Fatalf("link after source removal = %v", err)
	}
	unlinked, err := Unlink(AgentClaude)
	if err != nil {
		t.Fatal(err)
	}
	if unlinked.State != StateSourceMissing {
		t.Fatalf("unlink status = %+v", unlinked)
	}
	assertMissing(t, link.Path)

	f.install(t, "1.0.0")
	if status := f.link(t, AgentClaude); status.State != StateLinked {
		t.Fatalf("repaired status = %+v", status)
	}
}

func TestConflictingDirectoryNeedsBackup(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	path := AgentSkillDir(AgentClaude)
	custom := filepath.Join(path, "notes.md")
	writeFile(t, custom, "user notes\n")

	status, err := Detect(AgentClaude)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != StateConflict || status.Managed {
		t.Fatalf("status = %+v", status)
	}
	if _, err := Link(AgentClaude); !errors.Is(err, ErrConflict) {
		t.Fatalf("link without backup = %v", err)
	}
	if _, err := Unlink(AgentClaude); !errors.Is(err, ErrConflict) {
		t.Fatalf("unlink of real directory = %v", err)
	}
	assertContent(t, custom, "user notes\n")

	linked, err := LinkWithOptions(AgentClaude, LinkOptions{Backup: true})
	if err != nil {
		t.Fatal(err)
	}
	if linked.State != StateLinked || !linked.Managed || !strings.Contains(linked.Detail, "backed up to") {
		t.Fatalf("linked status = %+v", linked)
	}
	matches, err := filepath.Glob(filepath.Join(BackupRoot(), "*", "weeco", "notes.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("backup = %v, %v", matches, err)
	}
	assertContent(t, matches[0], "user notes\n")
	assertContent(t, filepath.Join(AgentSkillDir(AgentClaude), "SKILL.md"), "# weeco skill 1.0.0\n")
}

func TestForeignLinkNeedsBackup(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	outside := tempDir(t)
	writeFile(t, filepath.Join(outside, "keep.md"), "keep\n")
	path := AgentSkillDir(AgentCodex)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}

	status, err := Detect(AgentCodex)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != StateForeign || status.Managed || !sameDir(status.Target, outside) {
		t.Fatalf("status = %+v", status)
	}
	if _, err := Link(AgentCodex); !errors.Is(err, ErrConflict) {
		t.Fatalf("link without backup = %v", err)
	}
	if _, err := Unlink(AgentCodex); !errors.Is(err, ErrConflict) {
		t.Fatalf("unlink of foreign link = %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "keep.md")); err != nil {
		t.Fatal("foreign target was touched")
	}

	if _, err := LinkWithOptions(AgentCodex, LinkOptions{Backup: true}); err != nil {
		t.Fatal(err)
	}
	assertContent(t, filepath.Join(outside, "keep.md"), "keep\n")
	matches, err := filepath.Glob(filepath.Join(BackupRoot(), "*", "weeco"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("backup = %v, %v", matches, err)
	}
	info, err := os.Lstat(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("foreign link was not preserved as a link: %v", info.Mode())
	}
}

func TestMaterializedCopyDetectionAndRemoval(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	path := AgentSkillDir(AgentPi)
	copyTreeForTest(t, CanonicalSkillDir(), path)

	status, err := Detect(AgentPi)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != StateCopy || status.Managed {
		t.Fatalf("copy status = %+v", status)
	}
	if _, err := Link(AgentPi); !errors.Is(err, ErrConflict) {
		t.Fatalf("link over copy without backup = %v", err)
	}
	if _, err := Unlink(AgentPi); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, path)

	copyTreeForTest(t, CanonicalSkillDir(), path)
	writeFile(t, filepath.Join(path, "notes.md"), "user notes\n")
	if status, err := Detect(AgentPi); err != nil || status.State != StateConflict {
		t.Fatalf("copy with extra file = %+v, %v", status, err)
	}
	if _, err := Unlink(AgentPi); !errors.Is(err, ErrConflict) {
		t.Fatalf("unlink of modified copy = %v", err)
	}
	assertContent(t, filepath.Join(path, "notes.md"), "user notes\n")

	copyTreeForTest(t, CanonicalSkillDir(), path)
	if _, err := LinkWithOptions(AgentPi, LinkOptions{Backup: true}); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(BackupRoot(), "*", "weeco", "notes.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("backup = %v, %v", matches, err)
	}
}

func TestSourceStaleStatesAndRefresh(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	f.link(t, AgentClaude)
	skill := filepath.Join(CanonicalSkillDir(), "SKILL.md")
	if err := os.WriteFile(skill, []byte("# edited locally\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	status, err := Detect(AgentClaude)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != StateSourceStale || !status.Managed {
		t.Fatalf("linked stale status = %+v", status)
	}
	unlinked, err := Detect(AgentCodex)
	if err != nil {
		t.Fatal(err)
	}
	if unlinked.State != StateSourceStale || unlinked.Managed {
		t.Fatalf("unlinked stale status = %+v", unlinked)
	}
	if linked, err := Link(AgentClaude); err != nil || linked.State != StateSourceStale {
		t.Fatalf("relink stale = %+v, %v", linked, err)
	}
	if removed, err := Unlink(AgentClaude); err != nil || removed.State != StateSourceStale || removed.Managed {
		t.Fatalf("unlink stale = %+v, %v", removed, err)
	}

	if _, err := Install(testSource("1.0.0"), InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	assertContent(t, skill, "# weeco skill 1.0.0\n")
	if status, err := Detect(AgentClaude); err != nil || status.State != StateUnlinked {
		t.Fatalf("refreshed status = %+v, %v", status, err)
	}

	if err := os.Remove(InstallManifestPath()); err != nil {
		t.Fatal(err)
	}
	if status, err := Detect(AgentClaude); err != nil || status.State != StateSourceStale {
		t.Fatalf("missing metadata status = %+v, %v", status, err)
	}
}

func copyTreeForTest(t *testing.T, src, dst string) {
	t.Helper()
	tree, err := readSkillTree(src)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range tree {
		writeFile(t, filepath.Join(dst, filepath.FromSlash(name)), string(data))
	}
}
