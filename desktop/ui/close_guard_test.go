package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

func TestConfirmCloseBlocksDirtyDraft(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "添加候选")
	if !a.isDirty() {
		t.Fatal("draft not dirty after adding a candidate")
	}

	calls := 0
	if a.ConfirmClose(func() { calls++ }) {
		t.Fatal("ConfirmClose allowed a close with unsaved changes")
	}
	tt.Frame()
	if !a.closeRequest.Peek() {
		t.Fatal("close confirmation was not opened")
	}
	if !tt.HasText("放弃未保存的更改？") {
		t.Fatalf("close confirmation title missing; texts %q", tt.Texts())
	}
	if !tt.HasText("关闭后草稿会丢失，~/.weeco/config.json 保持原样。") {
		t.Fatalf("close confirmation body missing; texts %q", tt.Texts())
	}
	if calls != 0 {
		t.Fatalf("proceed ran before confirmation: %d calls", calls)
	}

	// The close button and ⌘Q can arrive together: a second request must
	// neither replace the saved proceed nor stack another dialog.
	if a.ConfirmClose(func() { calls = 100 }) {
		t.Fatal("second ConfirmClose allowed the close")
	}
	tt.Frame()
	if n := countText(tt.Texts(), "放弃更改并关闭"); n != 1 {
		t.Fatalf("close buttons = %d, want 1; texts %q", n, tt.Texts())
	}

	click(t, tt, "放弃更改并关闭")
	if calls != 1 {
		t.Fatalf("proceed calls = %d, want 1", calls)
	}
	if a.closeRequest.Peek() {
		t.Error("close confirmation still open after confirming")
	}
	if a.isDirty() {
		t.Error("draft still dirty after discarding it for the close")
	}
	noUntracked(t, tt)
}

func TestConfirmCloseAllowsCleanDraft(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	calls := 0
	if !a.ConfirmClose(func() { calls++ }) {
		t.Fatal("ConfirmClose blocked a clean draft")
	}
	if calls != 0 {
		t.Fatalf("proceed ran without a confirmation: %d calls", calls)
	}
	tt.Frame()
	if a.closeRequest.Peek() {
		t.Error("close confirmation opened for a clean draft")
	}
	if tt.HasText("关闭后草稿会丢失，~/.weeco/config.json 保持原样。") {
		t.Errorf("close confirmation text shown for a clean draft; texts %q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestConfirmCloseAllowsAfterSave(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "思考强度，中")
	click(t, tt, "思考强度，高")
	if !a.isDirty() {
		t.Fatal("draft not dirty after changing effort")
	}

	tt.Key(ui.Cmd, ui.KeyS)
	waitFor(t, tt, "the save", func() bool { return !a.isDirty() })
	if m.Saves() != 1 {
		t.Fatalf("saves = %d, want 1", m.Saves())
	}

	calls := 0
	if !a.ConfirmClose(func() { calls++ }) {
		t.Fatal("ConfirmClose blocked a saved draft")
	}
	if calls != 0 {
		t.Fatalf("proceed ran without a confirmation: %d calls", calls)
	}
	tt.Frame()
	if a.closeRequest.Peek() {
		t.Error("close confirmation opened after saving")
	}
	noUntracked(t, tt)
}

func TestSidebarShowsUnsavedBadge(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	if _, ok := tt.Find("成员配置有未保存的更改"); ok {
		t.Fatal("unsaved badge shown for a clean draft")
	}

	click(t, tt, "添加候选")
	waitFor(t, tt, "the sidebar unsaved badge", func() bool {
		_, ok := tt.Find("成员配置有未保存的更改")
		return ok
	})

	tt.Key(ui.Cmd, ui.KeyS)
	waitFor(t, tt, "the save to clear the badge", func() bool { return !a.isDirty() })
	tt.Frame()
	if _, ok := tt.Find("成员配置有未保存的更改"); ok {
		t.Error("unsaved badge still shown after saving")
	}
	noUntracked(t, tt)
}

func TestConfirmCloseLetsTheConfirmedCloseThrough(t *testing.T) {
	m := app.NewMock()
	a, tt := open(t, m)

	click(t, tt, "成员配置")
	click(t, tt, "添加候选")

	// The confirmed close runs from this callback: the close it starts
	// (a window's Close, or a quit) asks again while it runs, and must not
	// be stopped a second time.
	allowed := false
	if a.ConfirmClose(func() {
		allowed = a.ConfirmClose(func() { t.Error("second proceed stored") })
	}) {
		t.Fatal("ConfirmClose allowed a close with unsaved changes")
	}
	tt.Frame()
	click(t, tt, "放弃更改并关闭")
	if !allowed {
		t.Error("the confirmed close was blocked again while it ran")
	}
	noUntracked(t, tt)
}

// countText counts how many text elements exactly match s.
func countText(texts []string, s string) int {
	n := 0
	for _, text := range texts {
		if text == s {
			n++
		}
	}
	return n
}
