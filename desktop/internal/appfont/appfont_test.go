package appfont

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestRegisterBundledFonts proves the shipped faces load and both families
// the theme asks for are available to MyGo's text.
func TestRegisterBundledFonts(t *testing.T) {
	dir := filepath.Join("..", "..", "resources")
	for _, name := range []string{"Inter-Regular.ttf", "NotoSansSC-Variable.ttf", "JetBrainsMono-Regular.ttf"} {
		if _, err := os.Stat(filepath.Join(dir, "fonts", name)); err != nil {
			t.Skipf("bundled fonts are not staged here: %v", err)
		}
	}
	if err := Register(dir); err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, want := range []string{LatinFamily, CJKFamily, "JetBrains Mono"} {
		found := false
		for _, f := range ui.FontFamilies() {
			if strings.EqualFold(f.Name, want) {
				found = true
				if !f.Registered {
					t.Errorf("family %q is listed but not registered", f.Name)
				}
				break
			}
		}
		if !found {
			t.Errorf("family %q is not in ui.FontFamilies", want)
		}
	}
}

func TestRegisterWithoutResources(t *testing.T) {
	if err := Register(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("Register without resources returned no error")
	}
}
