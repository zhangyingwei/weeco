package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectDuplicatesReportsCopiesAndExtraBinaries(t *testing.T) {
	f := newFixture(t)
	f.install(t, "1.0.0")
	f.link(t, AgentCodex)

	extraDir := tempDir(t)
	extra := filepath.Join(extraDir, BinaryName())
	if err := os.WriteFile(extra, []byte("old weeco\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	nonExecDir := tempDir(t)
	if err := os.WriteFile(filepath.Join(nonExecDir, BinaryName()), []byte("data\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The canonical binary's own directory and the shim must not be reported.
	t.Setenv("PATH", extraDir+string(os.PathListSeparator)+nonExecDir+string(os.PathListSeparator)+f.binDir+string(os.PathListSeparator)+filepath.Dir(CanonicalBinary()))

	legacyClaude := AgentSkillDir(AgentClaude)
	writeFile(t, filepath.Join(legacyClaude, "SKILL.md"), "old copy\n")
	legacyOMP := filepath.Join(f.home, ".agent", "skills", "weeco")
	writeFile(t, filepath.Join(legacyOMP, "SKILL.md"), "older copy\n")

	duplicates, err := DetectDuplicates()
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]Duplicate{}
	for _, duplicate := range duplicates {
		byPath[duplicate.Path] = duplicate
	}
	if len(byPath) != 3 {
		t.Fatalf("duplicates = %+v", duplicates)
	}
	if duplicate := byPath[extra]; duplicate.Kind != "path_binary" {
		t.Fatalf("extra binary = %+v", duplicate)
	}
	if duplicate := byPath[legacyClaude]; duplicate.Kind != "agent_skill" || duplicate.Agent != AgentClaude {
		t.Fatalf("claude copy = %+v", duplicate)
	}
	if duplicate := byPath[legacyOMP]; duplicate.Kind != "agent_skill" || duplicate.Agent != AgentOMP {
		t.Fatalf("legacy OMP copy = %+v", duplicate)
	}
	if _, err := os.Stat(extra); err != nil {
		t.Fatal("duplicate detection deleted a file")
	}
	assertContent(t, filepath.Join(legacyClaude, "SKILL.md"), "old copy\n")
}
