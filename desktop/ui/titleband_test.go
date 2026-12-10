package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// TestWindowsTitleBandSpansTheWindow is the Windows/Linux layout: the
// native minimize, maximize and close buttons sit in the top-right 138x32
// band. The band runs the full window width above both columns, so the
// sidebar and the content start on the same line.
func TestWindowsTitleBandSpansTheWindow(t *testing.T) {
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
	if band.X != 0 || band.W < 699 {
		t.Errorf("title band does not span the window: x=%.1f w=%.1f", band.X, band.W)
	}

	// The toolbar and the page's action start below the band, never under
	// the caption buttons.
	title, ok := tt.Find("集成")
	if !ok {
		t.Fatalf("toolbar page title missing; texts %q", tt.Texts())
	}
	if title.Y < 32 {
		t.Errorf("page title is under the caption band: y=%.1f", title.Y)
	}
	action, ok := tt.Find("重新检测")
	if !ok {
		t.Fatalf("page action missing; texts %q", tt.Texts())
	}
	if action.Y < 32 {
		t.Fatalf("page action under the caption buttons: y=%.1f..%.1f", action.Y, action.Y+action.H)
	}
	if action.Y+action.H > 560 {
		t.Errorf("page action outside the window: y=%.1f..%.1f", action.Y, action.Y+action.H)
	}

	// The sidebar starts at the band's bottom too: no high/low step between
	// the two columns.
	nav, ok := tt.Find("成员")
	if !ok {
		t.Fatalf("members nav missing; texts %q", tt.Texts())
	}
	if nav.X >= sidebarWidth {
		t.Errorf("members nav is not in the sidebar: x=%.1f", nav.X)
	}
	if nav.Y < 32 {
		t.Errorf("nav starts at %.1f, under the title band", nav.Y)
	}
	if nav.Y > 32+toolbarHeight+20 {
		t.Errorf("nav starts at %.1f, pushed by a second toolbar-height spacer", nav.Y)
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
