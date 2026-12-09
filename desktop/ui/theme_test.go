package appui

import (
	"strings"
	"testing"

	"weeco/desktop/internal/appfont"
)

func TestFontFamilyKeepsBundledCJKPrimaryOnWindows(t *testing.T) {
	win := fontFamilyFor("windows")
	if !strings.HasPrefix(win, appfont.CJKFamily) {
		t.Errorf("windows family = %q, want Noto Sans SC first", win)
	}
	if !strings.Contains(win, appfont.LatinFamily) {
		t.Errorf("windows family = %q, want Inter as the fallback", win)
	}
	mac := fontFamilyFor("darwin")
	if !strings.HasPrefix(mac, appfont.LatinFamily) {
		t.Errorf("darwin family = %q, want Inter first", mac)
	}
	if !strings.Contains(mac, appfont.CJKFamily) {
		t.Errorf("darwin family = %q, want Noto Sans SC in the cascade", mac)
	}
}
