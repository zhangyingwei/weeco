package appui

import "github.com/egoist/mygo/ui"

// Icons are 24×24 stroke SVGs. ui.Icon paints them in the surrounding text
// color, whatever colors they declare.
func icon(svg string) *ui.SVG { return ui.MustParseSVG([]byte(svg)) }

const iconHead = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">`

var (
	iconOverview = icon(iconHead + `<rect x="3" y="3" width="7" height="7" rx="2"/><rect x="14" y="3" width="7" height="7" rx="2"/><rect x="3" y="14" width="7" height="7" rx="2"/><rect x="14" y="14" width="7" height="7" rx="2"/></svg>`)
	iconMembers  = icon(iconHead + `<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/></svg>`)
	iconAgents   = icon(iconHead + `<path d="M9 3v4M15 3v4"/><path d="M6 7h12v4a6 6 0 0 1-6 6v0a6 6 0 0 1-6-6z"/><path d="M12 17v4"/></svg>`)
	iconAbout    = icon(iconHead + `<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><circle cx="12" cy="8" r="0.6" fill="currentColor"/></svg>`)

	iconRefresh       = icon(iconHead + `<path d="M20 11a8 8 0 1 0-2.3 6.3"/><path d="M20 4v7h-7"/></svg>`)
	iconCheck         = icon(iconHead + `<circle cx="12" cy="12" r="9"/><path d="m8 12 2.8 2.8L16 9.5"/></svg>`)
	iconWarning       = icon(iconHead + `<path d="M12 4 3.5 19h17z"/><path d="M12 9v4"/><circle cx="12" cy="16" r="0.6" fill="currentColor"/></svg>`)
	iconInfo          = icon(iconHead + `<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><circle cx="12" cy="8" r="0.6" fill="currentColor"/></svg>`)
	iconError         = icon(iconHead + `<circle cx="12" cy="12" r="9"/><path d="m9 9 6 6M15 9l-6 6"/></svg>`)
	iconChevronDown   = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`)
	iconChevronRight  = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m9 6 6 6-6 6"/></svg>`)
	iconChevronUpDown = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="m8 9 4-4 4 4"/><path d="m8 15 4 4 4-4"/></svg>`)
	iconCheckmark     = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12.5 4.5 4.5L19 7.5"/></svg>`)
	iconReorder       = icon(iconHead + `<path d="M6 8h12M6 12h12M6 16h12"/></svg>`)
	iconPlus          = icon(iconHead + `<path d="M12 5v14M5 12h14"/></svg>`)
	iconFolder        = icon(iconHead + `<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`)
	iconCopy          = icon(iconHead + `<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V6a2 2 0 0 1 2-2h7"/></svg>`)
	iconTrash         = icon(iconHead + `<path d="M4 7h16"/><path d="M9 7V4h6v3"/><path d="M6.5 7l.9 12a2 2 0 0 0 2 1.9h5.2a2 2 0 0 0 2-1.9l.9-12"/><path d="M10 11v5M14 11v5"/></svg>`)
	iconArrowUp       = icon(iconHead + `<path d="M12 20V5"/><path d="m6 11 6-6 6 6"/></svg>`)
	iconArrowDown     = icon(iconHead + `<path d="M12 4v15"/><path d="m6 13 6 6 6-6"/></svg>`)
	iconExternal      = icon(iconHead + `<path d="M14 4h6v6"/><path d="M20 4l-9 9"/><path d="M18 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4"/></svg>`)
	iconBrush         = icon(iconHead + `<path d="M14.5 4.5a2.1 2.1 0 0 1 3 3L10 15l-3-3z"/><path d="M7 12c-1.8.5-2.7 1.7-2.9 3.3-.1.9-.6 1.6-1.6 2 2.2.6 4.4.2 5.5-1.1.7-.9.9-2 .5-2.8"/><path d="m13 11 2 2"/></svg>`)
)
