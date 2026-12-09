package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func writeExecutable(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestFindWindowsExecutablePrefersWindowsShim covers npm's layout: `codex`
// is a POSIX script and `codex.cmd` the Windows shim in the same directory.
// exec cannot start the script, so the .cmd entry must win.
func TestFindWindowsExecutablePrefersWindowsShim(t *testing.T) {
	dir := t.TempDir()
	writeExecutable(t, dir, "codex")
	want := writeExecutable(t, dir, "codex.cmd")

	got := findWindowsExecutable("codex", dir, `.COM;.EXE;.BAT;.CMD`)
	if got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

func TestFindWindowsExecutablePrefersExeOverCmd(t *testing.T) {
	dir := t.TempDir()
	writeExecutable(t, dir, "codex.cmd")
	want := writeExecutable(t, dir, "codex.exe")

	if got := findWindowsExecutable("codex", dir, ""); got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

// A bare POSIX shim in an earlier PATH directory must not shadow a runnable
// Windows entry later on PATH.
func TestFindWindowsExecutableSkipsBareShimAcrossPath(t *testing.T) {
	first := t.TempDir()
	writeExecutable(t, first, "codex")
	second := t.TempDir()
	want := writeExecutable(t, second, "codex.cmd")

	got := findWindowsExecutable("codex", first+";"+second, "")
	if got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

func TestFindWindowsExecutablePATHOrderWins(t *testing.T) {
	first := t.TempDir()
	want := writeExecutable(t, first, "codex.cmd")
	second := t.TempDir()
	writeExecutable(t, second, "codex.exe")

	if got := findWindowsExecutable("codex", first+";"+second, ""); got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

func TestFindWindowsExecutableHonoursPATHEXT(t *testing.T) {
	dir := t.TempDir()
	want := writeExecutable(t, dir, "codex.tool")

	if got := findWindowsExecutable("codex", dir, ".tool"); got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

func TestFindWindowsExecutableHandlesQuotedPATH(t *testing.T) {
	dir := t.TempDir()
	want := writeExecutable(t, dir, "codex.exe")

	if got := findWindowsExecutable("codex", `"`+dir+`"`, ""); got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

func TestFindWindowsExecutableExplicitPath(t *testing.T) {
	dir := t.TempDir()
	want := writeExecutable(t, dir, "codex.cmd")

	if got := findWindowsExecutable(want, "", ""); got != want {
		t.Fatalf("explicit findWindowsExecutable = %q, want %q", got, want)
	}
	if got := findWindowsExecutable(filepath.Join(dir, "missing.cmd"), "", ""); got != "" {
		t.Fatalf("missing explicit path = %q, want empty", got)
	}
}

func TestFindWindowsExecutableBareLastResort(t *testing.T) {
	dir := t.TempDir()
	want := writeExecutable(t, dir, "codex")

	if got := findWindowsExecutable("codex", dir, ""); got != want {
		t.Fatalf("findWindowsExecutable = %q, want %q", got, want)
	}
}

func TestFindWindowsExecutableMissing(t *testing.T) {
	if got := findWindowsExecutable("codex", t.TempDir(), ""); got != "" {
		t.Fatalf("findWindowsExecutable = %q, want empty", got)
	}
	if got := findWindowsExecutable("", t.TempDir(), ""); got != "" {
		t.Fatalf("empty bin = %q, want empty", got)
	}
}
