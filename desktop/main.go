// Weeco is the native desktop app: the sidebar, the environment check, the
// member levels, Agent skill links and About, drawn by MyGo on the GPU with
// no web view.
package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
	"weeco/desktop/internal/appfont"
	appui "weeco/desktop/ui"
	"weeco/internal/skills"
)

func main() {
	// The Windows installer runs the App in this mode after copying the
	// files: it appends the default shim directory to the current user's
	// PATH without opening a window. The first run and `weeco install`
	// repeat the same idempotent step for portable installs and updates.
	if len(os.Args) > 1 && os.Args[1] == "--register-path" {
		if _, err := skills.RegisterUserPath(filepath.Dir(skills.PathShim())); err != nil {
			log.Print("register PATH: ", err)
			os.Exit(1)
		}
		return
	}

	// One process runs the app: a later launch hands its command line to
	// the running instance (OnSecondInstance) and exits without creating a
	// second window or a second background update check.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	// The updater plugin owns the update window and the daily background
	// check. Its menu item is built after Use, which activates the plugin.
	// The source reads releases.atom instead of GitHub's rate-limited REST
	// API, and the window is always Simplified Chinese.
	mygo.Updater.SetSource(defaultUpdateSource())
	mygo.Use(updater.New(updater.Options{Language: "zh-Hans"}))

	if resources, err := mygo.App.Path(mygo.PathResources); err == nil {
		if err := appfont.Register(resources); err != nil {
			log.Fatalf("bundled fonts: %v", err)
		}
	} else {
		log.Fatalf("resources: %v", err)
	}
	svc := services()
	if os.Getenv("WEEGO_MOCK") != "1" {
		svc.CheckUpdates = updater.CheckForUpdates
	}
	a := appui.New(svc)
	// A development hook for screenshots and acceptance: WEECO_PAGE picks
	// the page the window opens on. WEEGO_PAGE stays as an alias for older
	// scripts.
	page := os.Getenv("WEECO_PAGE")
	if page == "" {
		page = os.Getenv("WEEGO_PAGE")
	}
	if page != "" {
		a.SetPage(page)
	}

	sh := &shell{app: a}
	sh.menu = appMenu(menuCallbacks{ShowPage: sh.showPage, Recheck: sh.recheck})
	mygo.App.SetMenu(sh.menu)
	// Page, title, pending validation errors and undo/redo availability are
	// reflected in the native chrome from one place.
	a.SetOnStateChange(sh.applyState)

	// A second launch brings the existing window forward, or opens it again
	// if it was closed. On macOS the Dock icon does the same.
	mygo.App.OnSecondInstance(func(args []string, workingDir string) { sh.reveal() })
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if hasVisibleWindows && sh.currentWindow() != nil {
			return
		}
		// An activation can arrive while the app launches; create the
		// window once ready, as WhenReady's own call does.
		mygo.App.WhenReady(sh.reveal)
	})
	// A Mac app lives without windows: closing the last one hides the
	// window, and the Dock icon or a second launch opens it again. Elsewhere
	// the last window closing quits, as the platform expects.
	if runtime.GOOS == "darwin" {
		mygo.App.OnWindowAllClosed(func() {})
	}
	mygo.App.WhenReady(func() { sh.openMainWindow() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// shell is the desktop shell: the main window, the native menu, and the
// native chrome that follows the App's WindowState. Every method runs on
// the main thread: menu clicks, window events, App.WhenReady, and
// OnActivate and OnSecondInstance, which MyGo delivers through WhenReady.
type shell struct {
	app  *appui.App
	menu *mygo.Menu
	win  *mygo.Window
}

// windowChrome is the window state the shell synchronizes: the title and
// the document-edited dot. *mygo.Window implements it; tests use a fake.
type windowChrome interface {
	SetTitle(title string)
	SetDocumentEdited(edited bool)
}

// applyState mirrors one WindowState snapshot into the menu checks and the
// window chrome. It is the App's SetOnStateChange callback.
func (s *shell) applyState(st appui.WindowState) {
	var w windowChrome
	if s.win != nil && !s.win.IsDestroyed() {
		w = s.win
	}
	applyWindowState(w, s.menu, st)
}

// applyWindowState is applyState without the window lookup, so the title,
// document-edited flag and menu checks can be tested without a real window.
func applyWindowState(w windowChrome, menu *mygo.Menu, st appui.WindowState) {
	syncMenuState(menu, st)
	if w == nil {
		return
	}
	w.SetTitle(windowTitleFor(st.Title))
	w.SetDocumentEdited(st.HasPendingErrors)
}

// showPage switches the visible page and brings the window forward.
func (s *shell) showPage(page string) {
	s.app.SetPage(page)
	s.applyState(s.app.State())
	s.reveal()
}

// recheck runs the environment check again and brings the window forward.
func (s *shell) recheck() {
	s.app.Recheck()
	s.applyState(s.app.State())
	s.reveal()
}

// reveal shows and focuses the main window, opening it again if the user
// closed it. A minimized window is restored rather than left in the Dock.
func (s *shell) reveal() {
	w := s.openMainWindow()
	if w.IsMinimized() {
		w.Restore()
	}
	w.Show()
	w.Focus()
}

// currentWindow is the live main window, nil before it opens or after it
// closed.
func (s *shell) currentWindow() *mygo.Window {
	if s.win != nil && !s.win.IsDestroyed() {
		return s.win
	}
	return nil
}

// openMainWindow returns the live main window, creating it the first time
// and after it was closed. On macOS the app stays running without a window;
// the menu, the Dock icon and a second launch open it again.
func (s *shell) openMainWindow() *mygo.Window {
	if w := s.currentWindow(); w != nil {
		return w
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         windowTitleFor(s.app.PageTitle()),
		Width:         960,
		Height:        700,
		MinWidth:      760,
		MinHeight:     580,
		StateKey:      "main",
		TitleBarStyle: mygo.TitleBarHidden,
		// The content column paints its own light or dark background; the
		// sidebar leaves the native material visible where it can (macOS,
		// Windows 11 22H2). No Transparent: the window itself stays opaque.
		Vibrancy:        mygo.VibrancySidebar,
		BackgroundColor: "light-dark(#ffffff, #1e1e1e)",
		Content:         ui.View(s.app.View),
	})
	// macOS takes the icon from the app bundle; Windows and Linux show
	// the window/taskbar icon set here.
	if icon, err := windowIcon(); err == nil {
		if err := w.SetIcon(icon); err != nil {
			log.Printf("window icon: %v", err)
		}
	} else {
		log.Printf("window icon: %v", err)
	}
	s.win = w
	w.OnClosed(func() {
		if s.win == w {
			s.win = nil
		}
	})
	s.applyState(s.app.State())
	return w
}

// windowIcon reads the packaged window icon.
func windowIcon() ([]byte, error) {
	resources, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(resources, "icon.png"))
}

// windowTitleFor is the native window title: the page title after the app
// name, or the app name alone when there is no title.
func windowTitleFor(title string) string {
	if title == "" {
		return "Weeco"
	}
	return "Weeco — " + title
}

const (
	idViewOverview = "view.overview"
	idViewMembers  = "view.members"
	idViewAgents   = "view.agents"
	idViewAbout    = "view.about"
	idViewRecheck  = "view.recheck"
)

// viewPages describes the Display menu's page items, in sidebar order.
var viewPages = []struct {
	id          string
	page        string
	label       string
	accelerator string
}{
	{idViewOverview, appui.PageOverview, "概览", "CmdOrCtrl+1"},
	{idViewMembers, appui.PageMembers, "成员", "CmdOrCtrl+2"},
	{idViewAgents, appui.PageAgents, "集成", "CmdOrCtrl+3"},
	{idViewAbout, appui.PageAbout, "关于", "CmdOrCtrl+4"},
}

// menuCallbacks are what the menu does beyond the roles MyGo performs
// itself. appMenuWith takes them so tests can record them.
type menuCallbacks struct {
	ShowPage func(page string)
	Recheck  func()
}

// appMenu is the application menu with the updater plugin's item in it.
func appMenu(cb menuCallbacks) *mygo.Menu {
	check := updater.MenuItem()
	// The app is Chinese throughout; the plugin's own label follows the
	// system language, so it is set here. Its click stays the plugin's.
	check.SetLabel("检查更新…")
	return appMenuWith(check, cb)
}

// appMenuWith builds the same menu around any check item, so tests can
// inspect the structure and click its items without activating the plugin.
//
// Undo and Redo keep their roles and get no Click of their own: MyGo runs
// a role and then a Click, so a Click that called App.Undo would undo a
// second time. With the roles alone, MyGo routes the command to the
// focused text field when there is one, and otherwise to the window's
// Cmd+Z shortcut, which is the App's member-configuration undo.
func appMenuWith(check *mygo.MenuItem, cb menuCallbacks) *mygo.Menu {
	view := make([]*mygo.MenuItem, 0, len(viewPages)+2)
	for _, p := range viewPages {
		page := p.page
		view = append(view, &mygo.MenuItem{
			ID:          p.id,
			Label:       p.label,
			Type:        mygo.MenuItemRadio,
			Accelerator: p.accelerator,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if cb.ShowPage != nil {
					cb.ShowPage(page)
				}
			},
		})
	}
	view = append(view, mygo.Separator(), &mygo.MenuItem{
		ID:          idViewRecheck,
		Label:       "重新检测",
		Accelerator: "CmdOrCtrl+R",
		Click: func(*mygo.MenuItem, *mygo.Window) {
			if cb.Recheck != nil {
				cb.Recheck()
			}
		},
	})
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			// The sidebar's About page, not a separate native panel.
			{Label: "关于 Weeco", Click: func(*mygo.MenuItem, *mygo.Window) {
				if cb.ShowPage != nil {
					cb.ShowPage(appui.PageAbout)
				}
			}},
			check,
			mygo.Separator(),
			{Role: mygo.RoleHide, Label: "隐藏 Weeco"},
			{Role: mygo.RoleHideOthers, Label: "隐藏其他"},
			{Role: mygo.RoleUnhide, Label: "全部显示"},
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: "退出 Weeco"},
		}},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleClose, Label: "关闭窗口"},
		}},
		{Label: "编辑", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo, Label: "撤销", Accelerator: "CmdOrCtrl+Z"},
			{Role: mygo.RoleRedo, Label: "重做", Accelerator: "Shift+CmdOrCtrl+Z"},
			mygo.Separator(),
			{Role: mygo.RoleCut, Label: "剪切", Accelerator: "CmdOrCtrl+X"},
			{Role: mygo.RoleCopy, Label: "拷贝", Accelerator: "CmdOrCtrl+C"},
			{Role: mygo.RolePaste, Label: "粘贴", Accelerator: "CmdOrCtrl+V"},
			mygo.Separator(),
			{Role: mygo.RoleSelectAll, Label: "全选", Accelerator: "CmdOrCtrl+A"},
		}},
		{Label: "显示", Submenu: view},
		{Role: mygo.RoleWindowMenu, Label: "窗口"},
	})
}

// syncMenuState checks the Display menu's item of the current page, so the
// menu agrees with the sidebar after a page switch.
func syncMenuState(menu *mygo.Menu, st appui.WindowState) {
	if menu == nil {
		return
	}
	for _, p := range viewPages {
		if it := menu.ItemByID(p.id); it != nil {
			it.SetChecked(st.Page == p.page)
		}
	}
}

// services binds the App to the real Core and Install contracts. WEEGO_MOCK=1
// is the only way to get demo data; a failing real install is reported as a
// blocker, never hidden behind the mock.
func services() app.Services {
	if os.Getenv("WEEGO_MOCK") == "1" {
		return app.NewMock().Services()
	}
	resources, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		log.Printf("resources: %v", err)
		resources = ""
	}
	return app.RealServices(app.RealOptions{
		ResourcesDir: resources,
		AppVersion:   mygo.App.Version(),
	})
}
