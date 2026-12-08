package appfont

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestRegisterBundledInter proves the shipped faces load and the family the
// theme asks for is available to MyGo's text.
func TestRegisterBundledInter(t *testing.T) {
	dir := filepath.Join("..", "..", "resources")
	if _, err := os.Stat(filepath.Join(dir, "fonts", "Inter-Regular.ttf")); err != nil {
		t.Skipf("bundled Inter faces are not staged here: %v", err)
	}
	if err := Register(dir); err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, f := range ui.FontFamilies() {
		if strings.EqualFold(f.Name, Family) {
			if !f.Registered {
				t.Errorf("family %q is listed but not registered", f.Name)
			}
			return
		}
	}
	t.Fatalf("family %q is not in ui.FontFamilies", Family)
}

func TestRegisterWithoutResources(t *testing.T) {
	if err := Register(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("Register without resources returned no error")
	}
}
