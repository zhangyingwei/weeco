// Command screenshots renders the App's pages and key states to PNG files,
// without a window, for design review and acceptance.
//
//	go run ./cmd/screenshots
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
	"weeco/desktop/internal/appfont"
	appui "weeco/desktop/ui"
)

type shot struct {
	name   string
	page   string
	dark   bool
	width  int
	height int
	setup  func(*ui.Tester)
}

// waitReport frames until the async mock detection and the model catalogs
// land, so a menu screenshot never catches an empty list.
func waitReport(a *appui.App, tt *ui.Tester) {
	deadline := time.Now().Add(3 * time.Second)
	for a.ReportTime().IsZero() || !a.ModelsLoaded() {
		if time.Now().After(deadline) {
			log.Fatal("detection did not land")
		}
		tt.Frame()
		time.Sleep(2 * time.Millisecond)
	}
}

func main() {
	out := flag.String("out", "screenshots/mock", "directory for the PNGs")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := appfont.Register("resources"); err != nil {
		log.Fatalf("bundled fonts: %v", err)
	}
	mock := app.NewMock()
	shots := []shot{
		{"overview-light", appui.PageOverview, false, 1024, 720, nil},
		{"overview-dark", appui.PageOverview, true, 1024, 720, nil},
		{"members-light", appui.PageMembers, false, 1024, 720, nil},
		{"members-dark", appui.PageMembers, true, 1024, 720, nil},
		{"members-narrow", appui.PageMembers, false, 820, 560, nil},
		{"members-wide", appui.PageMembers, false, 1440, 900, nil},
		{"members-senior", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("高级"); err != nil {
				log.Fatal(err)
			}
		}},
		{"members-problems", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("添加候选"); err != nil {
				log.Fatal(err)
			}
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 220)
			if err := tt.Click("添加候选"); err != nil {
				log.Fatal(err)
			}
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, -2000)
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"members-problem-row", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("添加候选"); err != nil {
				log.Fatal(err)
			}
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 220)
			if err := tt.Click("添加候选"); err != nil {
				log.Fatal(err)
			}
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 380)
		}},
		{"members-dragging", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("高级"); err != nil {
				log.Fatal(err)
			}
			src, ok := tt.Find("拖动候选 1")
			if !ok {
				log.Fatal("drag handle missing")
			}
			dst, ok := tt.Find("候选组 2")
			if !ok {
				log.Fatal("second candidate group missing")
			}
			tt.PressButton(src.Center(), 0, 1)
			tt.MoveTo(ui.Point{X: dst.X + dst.W/2, Y: dst.Y + dst.H*0.7})
		}},
		{"members-menu", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("Agent，Claude"); err != nil {
				log.Fatal(err)
			}
		}},
		{"members-model", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("模型"); err != nil {
				log.Fatal(err)
			}
			tt.Key(0, ui.KeyDown)
		}},
		{"members-actions", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("高级"); err != nil {
				log.Fatal(err)
			}
			if err := tt.Click("候选 1 操作"); err != nil {
				log.Fatal(err)
			}
		}},
		{"agents-light", appui.PageAgents, false, 1024, 720, nil},
		{"agents-dark", appui.PageAgents, true, 1024, 720, nil},
		{"agents-narrow", appui.PageAgents, false, 820, 560, nil},
		{"about-light", appui.PageAbout, false, 1024, 720, nil},
		{"about-dark", appui.PageAbout, true, 1024, 720, nil},
		{"overview-narrow", appui.PageOverview, false, 820, 560, nil},
		{"members-dirty", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("思考强度，中"); err != nil {
				log.Fatal(err)
			}
			if err := tt.Click("思考强度，高"); err != nil {
				log.Fatal(err)
			}
		}},
		{"members-artist", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 220)
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		}},
		{"agents-enabled", appui.PageAgents, false, 1024, 720, func(tt *ui.Tester) {
			if err := tt.Click("为 Codex 启用 weeco 技能与 Herdr integration"); err != nil {
				log.Fatal(err)
			}
		}},
		// Windows and most Linux desktops put minimize, maximize and close
		// at the top right; the 138x32 room is what MyGo reports there.
		{"members-windows", appui.PageMembers, false, 1024, 720, func(tt *ui.Tester) {
			tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138, Bottom: 32})
		}},
		{"members-windows-dark", appui.PageMembers, true, 1024, 720, func(tt *ui.Tester) {
			tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138, Bottom: 32})
		}},
	}
	for _, s := range shots {
		a := appui.New(mock.Services())
		a.SetPage(s.page)
		tt := ui.NewTesterWith(a.View, float32(s.width), float32(s.height), ui.TesterOptions{Dark: s.dark})
		tt.SetScale(2)
		waitReport(a, tt)
		tt.Advance(300 * time.Millisecond)
		if s.setup != nil {
			s.setup(tt)
			// Long enough for the deck's spring and the editor's enter and
			// exit to come to rest.
			tt.Advance(600 * time.Millisecond)
		}
		path := filepath.Join(*out, s.name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Println(path)
		tt.Close()
	}
}
