package main

import (
	"testing"

	"github.com/egoist/mygo"

	appui "weeco/desktop/ui"
)

// fakeWindow records the native chrome the shell sets.
type fakeWindow struct {
	title  string
	edited bool
}

func (w *fakeWindow) SetTitle(title string)         { w.title = title }
func (w *fakeWindow) SetDocumentEdited(edited bool) { w.edited = edited }

type menuCalls struct {
	pages    []string
	rechecks int
}

// testMenu builds the menu the app runs around a recording item.
func testMenu() (*mygo.Menu, *mygo.MenuItem, *menuCalls) {
	calls := &menuCalls{}
	check := &mygo.MenuItem{Label: "检查更新…"}
	menu := appMenuWith(check, menuCallbacks{
		ShowPage: func(page string) { calls.pages = append(calls.pages, page) },
		Recheck:  func() { calls.rechecks++ },
	})
	return menu, check, calls
}

func TestAppMenuStructure(t *testing.T) {
	menu, check, _ := testMenu()
	items := menu.Items()
	if len(items) != 5 {
		t.Fatalf("items = %d, want App, File, Edit, View, Window", len(items))
	}

	app := items[0]
	if app.Role != mygo.RoleAppMenu {
		t.Errorf("app menu role = %q", app.Role)
	}
	sub := app.Submenu
	if len(sub) != 8 {
		t.Fatalf("app submenu = %d items, want about, check, separator, hide, hide others, unhide, separator, quit", len(sub))
	}
	if sub[0].Label != "关于 Weeco" || sub[0].Role != "" {
		t.Errorf("about item = %q role %q, want a plain item on the About page", sub[0].Label, sub[0].Role)
	}
	if sub[1] != check {
		t.Errorf("updater item is not the plugin's item")
	}
	if sub[2].Type != mygo.MenuItemSeparator || sub[6].Type != mygo.MenuItemSeparator {
		t.Errorf("separators = %q, %q", sub[2].Type, sub[6].Type)
	}
	wantRoles := []mygo.MenuRole{mygo.RoleHide, mygo.RoleHideOthers, mygo.RoleUnhide}
	wantLabels := []string{"隐藏 Weeco", "隐藏其他", "全部显示"}
	for i, role := range wantRoles {
		if sub[3+i].Role != role || sub[3+i].Label != wantLabels[i] {
			t.Errorf("item %d = %q role %q, want %q role %q", 3+i, sub[3+i].Label, sub[3+i].Role, wantLabels[i], role)
		}
	}
	if sub[7].Role != mygo.RoleQuit || sub[7].Label != "退出 Weeco" {
		t.Errorf("quit = %q role %q", sub[7].Label, sub[7].Role)
	}

	file := items[1]
	if file.Label != "文件" {
		t.Errorf("file menu = %q", file.Label)
	}
	if len(file.Submenu) != 1 || file.Submenu[0].Role != mygo.RoleClose {
		t.Fatalf("file submenu = %+v", file.Submenu)
	}
	if file.Submenu[0].Label != "关闭窗口" || file.Submenu[0].Accelerator != "CmdOrCtrl+W" {
		t.Errorf("close window = %q %q", file.Submenu[0].Label, file.Submenu[0].Accelerator)
	}

	edit := items[2]
	if edit.Label != "编辑" {
		t.Errorf("edit menu = %q", edit.Label)
	}
	wantEdit := []struct {
		role  mygo.MenuRole
		label string
		accel string
	}{
		{mygo.RoleUndo, "撤销", "CmdOrCtrl+Z"},
		{mygo.RoleRedo, "重做", "Shift+CmdOrCtrl+Z"},
		{"", "", ""},
		{mygo.RoleCut, "剪切", "CmdOrCtrl+X"},
		{mygo.RoleCopy, "拷贝", "CmdOrCtrl+C"},
		{mygo.RolePaste, "粘贴", "CmdOrCtrl+V"},
		{"", "", ""},
		{mygo.RoleSelectAll, "全选", "CmdOrCtrl+A"},
	}
	if len(edit.Submenu) != len(wantEdit) {
		t.Fatalf("edit submenu = %d items, want %d", len(edit.Submenu), len(wantEdit))
	}
	for i, want := range wantEdit {
		it := edit.Submenu[i]
		if want.role == "" {
			if it.Type != mygo.MenuItemSeparator {
				t.Errorf("edit item %d = %q, want a separator", i, it.Type)
			}
			continue
		}
		if it.Role != want.role || it.Label != want.label || it.Accelerator != want.accel {
			t.Errorf("edit item %d = %q role %q accel %q, want %q role %q accel %q",
				i, it.Label, it.Role, it.Accelerator, want.label, want.role, want.accel)
		}
		// The role performs the command; a Click here would run it twice.
		if it.Click != nil {
			t.Errorf("edit item %q has a Click beside its role", it.Label)
		}
	}

	view := items[3]
	if view.Label != "显示" {
		t.Errorf("view menu = %q", view.Label)
	}
	if len(view.Submenu) != len(viewPages)+2 {
		t.Fatalf("view submenu = %d items", len(view.Submenu))
	}
	for i, p := range viewPages {
		it := view.Submenu[i]
		if it.ID != p.id || it.Label != p.label || it.Accelerator != p.accelerator {
			t.Errorf("view item %d = %q id %q accel %q, want %q id %q accel %q",
				i, it.Label, it.ID, it.Accelerator, p.label, p.id, p.accelerator)
		}
		if it.Type != mygo.MenuItemRadio {
			t.Errorf("view item %q type = %q, want radio", it.Label, it.Type)
		}
	}
	if view.Submenu[4].Type != mygo.MenuItemSeparator {
		t.Errorf("view separator = %q", view.Submenu[4].Type)
	}
	recheck := view.Submenu[5]
	if recheck.ID != idViewRecheck || recheck.Label != "重新检测" || recheck.Accelerator != "CmdOrCtrl+R" {
		t.Errorf("recheck item = %q id %q accel %q", recheck.Label, recheck.ID, recheck.Accelerator)
	}

	win := items[4]
	if win.Role != mygo.RoleWindowMenu || win.Label != "窗口" {
		t.Errorf("window menu = %q role %q", win.Label, win.Role)
	}
	if len(win.Submenu) == 0 {
		t.Errorf("window menu has no standard items")
	}
}

func TestAppMenuAboutOpensAboutPage(t *testing.T) {
	menu, _, calls := testMenu()
	about := menu.Items()[0].Submenu[0]
	about.Click(about, nil)
	if len(calls.pages) != 1 || calls.pages[0] != appui.PageAbout {
		t.Errorf("about click opened %v, want the About page", calls.pages)
	}
}

func TestViewMenuShortcutsSwitchPages(t *testing.T) {
	menu, _, calls := testMenu()
	for _, p := range viewPages {
		it := menu.ItemByID(p.id)
		if it == nil {
			t.Fatalf("no view item %q", p.id)
		}
		it.Click(it, nil)
	}
	if len(calls.pages) != len(viewPages) {
		t.Fatalf("page clicks = %v", calls.pages)
	}
	for i, p := range viewPages {
		if calls.pages[i] != p.page {
			t.Errorf("click %d opened %q, want %q", i, calls.pages[i], p.page)
		}
	}
	recheck := menu.ItemByID(idViewRecheck)
	recheck.Click(recheck, nil)
	if calls.rechecks != 1 {
		t.Errorf("recheck clicks = %d, want 1", calls.rechecks)
	}
}

func TestMenuChecksCurrentPage(t *testing.T) {
	menu, _, _ := testMenu()
	for _, current := range []string{appui.PageOverview, appui.PageMembers, appui.PageAgents, appui.PageAbout, appui.PageOverview} {
		syncMenuState(menu, appui.WindowState{Page: current})
		for _, p := range viewPages {
			if got := menu.ItemByID(p.id).IsChecked(); got != (p.page == current) {
				t.Errorf("with page %q, %q checked = %v", current, p.label, got)
			}
		}
	}
}

func TestApplyWindowState(t *testing.T) {
	menu, _, _ := testMenu()
	w := &fakeWindow{}
	applyWindowState(w, menu, appui.WindowState{Page: appui.PageMembers, Title: "成员", HasPendingErrors: true})
	if w.title != "Weeco — 成员" {
		t.Errorf("title = %q", w.title)
	}
	if !w.edited {
		t.Errorf("pending validation errors did not mark the window edited")
	}
	if !menu.ItemByID(idViewMembers).IsChecked() || menu.ItemByID(idViewOverview).IsChecked() {
		t.Errorf("menu did not follow the page")
	}

	applyWindowState(w, menu, appui.WindowState{Page: appui.PageAbout, Title: "关于"})
	if w.title != "Weeco — 关于" || w.edited {
		t.Errorf("after fixing errors: title %q edited %v", w.title, w.edited)
	}
	if !menu.ItemByID(idViewAbout).IsChecked() {
		t.Errorf("menu did not follow the About page")
	}

	// Before the window opens, the menu still follows the state.
	applyWindowState(nil, menu, appui.WindowState{Page: appui.PageOverview})
	if !menu.ItemByID(idViewOverview).IsChecked() {
		t.Errorf("menu did not follow the page without a window")
	}
}

func TestWindowTitleFor(t *testing.T) {
	for _, tt := range []struct{ title, want string }{
		{"", "Weeco"},
		{"概览", "Weeco — 概览"},
		{"成员", "Weeco — 成员"},
		{"集成", "Weeco — 集成"},
		{"关于", "Weeco — 关于"},
	} {
		if got := windowTitleFor(tt.title); got != tt.want {
			t.Errorf("windowTitleFor(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}
