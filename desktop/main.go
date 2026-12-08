// Weeco is the native desktop app: the sidebar, the environment check, the
// member levels, Agent skill links and About, drawn by MyGo on the GPU with
// no web view.
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
	"weeco/desktop/internal/appfont"
	appui "weeco/desktop/ui"
)

func main() {
	// The updater plugin owns the update window and the daily background
	// check. Its menu item is built after Use, which activates the plugin.
	mygo.Use(updater.Plugin)
	mygo.App.SetMenu(appMenu())

	if resources, err := mygo.App.Path(mygo.PathResources); err == nil {
		if err := appfont.Register(resources); err != nil {
			log.Printf("fonts: %v", err)
		}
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
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "Weeco",
			Width:           1024,
			Height:          720,
			MinWidth:        820,
			MinHeight:       560,
			StateKey:        "main",
			BackgroundColor: "light-dark(#ffffff, #1e1e1e)",
			Content:         ui.View(a.View),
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
