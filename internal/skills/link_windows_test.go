//go:build windows

package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsJunctionAndUnlink(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	status := f.link(t, AgentClaude)
	if status.State != StateLinked || !status.Managed {
		t.Fatalf("junction status = %+v", status)
	}
	info, err := os.Lstat(status.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("junction not reported as a link: %v", info.Mode())
	}
	assertContent(t, filepath.Join(status.Path, "SKILL.md"), "# weeco skill 1.0.0\n")
	if _, err := Unlink(AgentClaude); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(CanonicalSkillDir()); err != nil {
		t.Fatalf("unlink removed the junction target: %v", err)
	}
}

func TestWindowsCopyFallbackWhenJunctionFails(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	t.Setenv("COMSPEC", filepath.Join(f.home, "missing-cmd.exe"))
	status := f.link(t, AgentClaude)
	if status.State != StateCopy || status.Managed {
		t.Fatalf("copy fallback status = %+v", status)
	}
	assertContent(t, filepath.Join(status.Path, "SKILL.md"), "# weeco skill 1.0.0\n")
	unlinked, err := Unlink(AgentClaude)
	if err != nil {
		t.Fatal(err)
	}
	if unlinked.State != StateUnlinked {
		t.Fatalf("unlink copy status = %+v", unlinked)
	}
	assertMissing(t, status.Path)
}
