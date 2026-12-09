package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// TestWindowsTitleBandClearsToolbar is the Windows/Linux layout: the
// native minimize, maximize and close buttons sit in the top-right
// 138x32 band. The page must reserve that band before the toolbar, so the
// toolbar's actions are never under the buttons.
func TestWindowsTitleBandClearsToolbar(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)
	tt.Resize(700, 560)
	tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138, Bottom: 32})
	a.SetPage(PageAgents)
	tt.Frame()

	band, ok := tt.Find("窗口标题栏")
	if !ok {
		t.Fatalf("title band missing with right-side window controls; texts %q", tt.Texts())
	}
	if band.H != 32 {
		t.Errorf("title band height = %.1f, want 32", band.H)
	}
	action, ok := tt.Find("重新检测")
	if !ok {
		t.Fatalf("toolbar action missing; texts %q", tt.Texts())
	}
	if action.Y < 32 {
		t.Fatalf("toolbar action under the caption buttons: y=%.1f..%.1f", action.Y, action.Y+action.H)
	}
	if action.Y+action.H > 560 {
		t.Errorf("toolbar action outside the window: y=%.1f..%.1f", action.Y, action.Y+action.H)
	}
	// The band covers the content only; the sidebar runs to the window top,
	// so its first item is not pushed down by the band or a toolbar spacer.
	if band.X < sidebarWidth {
		t.Errorf("title band covers the sidebar: x=%.1f", band.X)
	}
	nav, ok := tt.Find("成员配置")
	if !ok {
		t.Fatalf("members nav missing; texts %q", tt.Texts())
	}
	if nav.X >= sidebarWidth {
		t.Errorf("members nav is not in the sidebar: x=%.1f", nav.X)
	}
	if nav.Y >= 32+toolbarHeight {
		t.Errorf("nav starts at %.1f, pushed by a toolbar-height spacer", nav.Y)
	}
	noUntracked(t, tt)
}

// TestNoTitleBandWithoutRightControls keeps macOS as it is: the traffic
// lights live over the sidebar (Left), so there is no full-width band and
// the sidebar reserves their room itself.
func TestNoTitleBandWithoutRightControls(t *testing.T) {
	m := app.NewMock()
	_, tt := open(t, m)
	tt.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Bottom: 40})
	tt.Frame()

	if _, ok := tt.Find("窗口标题栏"); ok {
		t.Fatal("title band shown without right-side controls")
	}
	nav, ok := tt.Find("概览")
	if !ok {
		t.Fatalf("overview nav missing; texts %q", tt.Texts())
	}
	if nav.Y < 38 {
		t.Errorf("nav starts at %.1f, under the traffic lights at 38", nav.Y)
	}
	noUntracked(t, tt)
}
