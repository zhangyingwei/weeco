// Weeco is the native desktop app: the sidebar, the environment check, the
// member levels, Agent skill links and About, drawn by MyGo on the GPU with
// no web view.
package main

import (
	"log"
	"os"
	"path/filepath"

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

	// The updater plugin owns the update window and the daily background
	// check. Its menu item is built after Use, which activates the plugin.
	mygo.Use(updater.Plugin)
	mygo.App.SetMenu(appMenu())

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

	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Weeco",
			Width:           760,
			Height:          720,
			MinWidth:        700,
			MinHeight:       560,
			StateKey:        "main",
			TitleBarStyle:   mygo.TitleBarHidden,
			BackgroundColor: "light-dark(#ffffff, #1e1e1e)",
			Content:         ui.View(a.View),
		})
		// macOS takes the icon from the app bundle; Windows and Linux show
		// the window/taskbar icon set here.
		if resources, err := mygo.App.Path(mygo.PathResources); err == nil {
			if icon, err := os.ReadFile(filepath.Join(resources, "icon.png")); err == nil {
				if err := w.SetIcon(icon); err != nil {
					log.Printf("window icon: %v", err)
				}
			} else {
				log.Printf("window icon: %v", err)
			}
		}
		w.OnClose(func(e *mygo.CloseEvent) {
			if !a.ConfirmClose(func() { w.Close() }) {
				e.PreventDefault()
			}
		})
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if !a.ConfirmClose(func() { mygo.App.Quit() }) {
				e.PreventDefault()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// appMenu is the application menu: the app menu with About, the updater's
// "Check for Updates…", and Quit; then the standard Edit and Window menus.
func appMenu() *mygo.Menu { return appMenuWith(updater.MenuItem()) }

// appMenuWith builds the same menu around any check item, so tests can
// inspect the structure without activating the plugin.
func appMenuWith(check *mygo.MenuItem) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			check,
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleWindowMenu},
	})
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
