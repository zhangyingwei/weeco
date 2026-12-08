package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestAppMenuStructure(t *testing.T) {
	check := &mygo.MenuItem{Label: "检查更新…"}
	menu := appMenuWith(check)
	items := menu.Items()
	if len(items) != 3 {
		t.Fatalf("items = %d, want App, Edit, Window", len(items))
	}
	app := items[0]
	if app.Role != mygo.RoleAppMenu {
		t.Errorf("app menu role = %q", app.Role)
	}
	sub := app.Submenu
	if len(sub) != 4 {
		t.Fatalf("app submenu = %d items", len(sub))
	}
	if sub[0].Role != mygo.RoleAbout {
		t.Errorf("first item role = %q, want about", sub[0].Role)
	}
	if sub[1] != check {
		t.Errorf("updater item is not the plugin's item")
	}
	if sub[2].Type != mygo.MenuItemSeparator {
		t.Errorf("third item type = %q, want separator", sub[2].Type)
	}
	if sub[3].Role != mygo.RoleQuit {
		t.Errorf("last item role = %q, want quit", sub[3].Role)
	}
	if items[1].Role != mygo.RoleEditMenu || items[2].Role != mygo.RoleWindowMenu {
		t.Errorf("standard menus = %q, %q", items[1].Role, items[2].Role)
	}
}
