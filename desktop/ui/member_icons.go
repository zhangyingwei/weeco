package appui

import (
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The member editor names its Agents and models with small, colored marks.
// They are drawn here rather than taken from the vendors' logos: a mark
// that stands for the product without pretending to be its trademark.
//
// Each is a 16-point badge: a rounded square in the vendor's color with a
// white glyph. The row shows it at 20 points, menus at 16.
var (
	claudeBadge = memberBadge("#C25E3A", `<g fill="none" stroke="#FFFFFF" stroke-width="1.15" stroke-linecap="round"><path d="M8 2.7v10.6M2.7 8h10.6M3.45 5.45l9.1 5.1M5.45 3.45l5.1 9.1M5.45 12.55l5.1-9.1M3.45 10.55l9.1-5.1"/></g>`)
	codexBadge  = memberBadge("#3F3F46", `<g fill="none" stroke="#FFFFFF" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M5.2 5.6 8.4 8l-3.2 2.4"/><path d="M9.1 10.4h3"/></g>`)
	piBadge     = memberBadge("#3B5BDB", `<g fill="none" stroke="#FFFFFF" stroke-width="1.6" stroke-linecap="round"><path d="M5.4 5.6v5.8M10.6 5.6v5.8M4.2 7.2h7.6"/></g>`)
	ompBadge    = memberBadge("#1F8A5B", `<circle cx="8" cy="8" r="4.2" fill="none" stroke="#FFFFFF" stroke-width="1.7"/><circle cx="8" cy="8" r="1" fill="#FFFFFF"/>`)
	// autoBadge is the CLI's own default model: a sparkle rather than a
	// vendor, because the Agent decides which model that is.
	autoBadge = memberBadge("#6E6E73", `<path d="M7 3.2l1.1 3.1 3.1 1.1-3.1 1.1L7 11.6 5.9 8.5 2.8 7.4l3.1-1.1z" fill="#FFFFFF"/><path d="M11.8 3.4l.4 1.2 1.2.4-1.2.4-.4 1.2-.4-1.2-1.2-.4 1.2-.4z" fill="#FFFFFF"/>`)
	// customBadge is a model the list does not know: a box, for a value
	// that is still just a name.
	customBadge = memberBadge("#6E6E73", `<g fill="none" stroke="#FFFFFF" stroke-width="1.2" stroke-linejoin="round"><path d="M8 2.9 12.4 5.4v5.2L8 13.1 3.6 10.6V5.4z"/><path d="M8 2.9v5.2M12.4 5.4 8 8.1 3.6 5.4"/></g>`)
)

func memberBadge(fill, glyph string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="` + fill + `"/>` + glyph + `</svg>`))
}

// agentBadge is the mark of an Agent, as the editor names it.
func agentBadge(name string) *ui.SVG {
	switch name {
	case "Claude":
		return claudeBadge
	case "Codex":
		return codexBadge
	case "Pi":
		return piBadge
	case "OMP":
		return ompBadge
	}
	return customBadge
}

// modelBadge is the mark of the vendor a model comes from. A model the
// list does not know still gets the neutral box, so the row never loses
// its icon as the user types.
func modelBadge(model string) *ui.SVG {
	model = strings.TrimSpace(model)
	switch {
	case model == "":
		return autoBadge
	case strings.HasPrefix(model, "claude-"):
		return claudeBadge
	case strings.HasPrefix(model, "gpt-"):
		return codexBadge
	case strings.HasPrefix(model, "omp-"):
		return ompBadge
	}
	return customBadge
}

// menuIcons caches the bitmap MyGo makes of a badge for a drawn menu, as
// the docs ask: once, not each time the menu opens.
var (
	menuIconsMu sync.Mutex
	menuIcons   = map[*ui.SVG]*mygo.MenuIcon{}
)

func menuIconFor(svg *ui.SVG) *mygo.MenuIcon {
	menuIconsMu.Lock()
	defer menuIconsMu.Unlock()
	if icon := menuIcons[svg]; icon != nil {
		return icon
	}
	icon, err := mygo.NewMenuIconSVG(svg, false)
	if err != nil {
		return nil
	}
	menuIcons[svg] = icon
	return icon
}
