package skills

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPathListHasAndAppend(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	sep := string(os.PathListSeparator)
	list := a + sep + b

	if !pathListHas(list, a) || !pathListHas(list, b) {
		t.Fatalf("pathListHas missed an entry in %q", list)
	}
	if pathListHas(list, filepath.Join(a, "nope")) {
		t.Fatalf("pathListHas matched a child of an entry")
	}
	if pathListHas("", a) {
		t.Fatalf("empty PATH reported a match")
	}
	if got := appendPathList(list, a); got != list {
		t.Errorf("appendPathList re-added an existing entry: %q", got)
	}
	if got := appendPathList(a, b); got != a+sep+b {
		t.Errorf("appendPathList = %q, want %q", got, a+sep+b)
	}
	if got := appendPathList("", b); got != b {
		t.Errorf("appendPathList empty = %q, want %q", got, b)
	}
	if got := appendPathList(a+sep, b); got != a+sep+b {
		t.Errorf("appendPathList trailing separator = %q, want %q", got, a+sep+b)
	}
}

func TestPathListCaseInsensitiveOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows paths are case-insensitive")
	}
	dir := `C:\Users\Me\AppData\Local\Weeco\bin`
	if !pathListHas(`c:\users\me\appdata\local\weeco\BIN`, dir) {
		t.Fatalf("pathListHas did not compare Windows paths case-insensitively")
	}
}

func TestRegisterUserPathNonWindowsIsNoop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("would edit the real user PATH")
	}
	changed, err := RegisterUserPath(t.TempDir())
	if err != nil || changed {
		t.Fatalf("RegisterUserPath = %v, %v; want false, nil", changed, err)
	}
}
