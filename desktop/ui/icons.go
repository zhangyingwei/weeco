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
	iconChevronUpDown = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="m8 9 4-4 4 4"/><path d="m8 15 4 4 4-4"/></svg>`)
	iconCheckmark     = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12.5 4.5 4.5L19 7.5"/></svg>`)
	iconReorder       = icon(iconHead + `<path d="M6 8h12M6 12h12M6 16h12"/></svg>`)
	iconPlus          = icon(iconHead + `<path d="M12 5v14M5 12h14"/></svg>`)
	iconPerson        = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="4.6" r="2.6" fill="currentColor"/><path d="M2.8 14a5.2 5.2 0 0 1 10.4 0z" fill="currentColor"/></svg>`)
	iconGauge         = icon(iconHead + `<path d="M4.5 17a8.5 8.5 0 1 1 15 0"/><path d="m12 17 4.2-4.2"/><circle cx="12" cy="17" r="1.3" fill="currentColor"/></svg>`)
	iconFolder        = icon(iconHead + `<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`)
	iconCopy          = icon(iconHead + `<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M15 9V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h3"/></svg>`)
	iconPalette       = icon(iconHead + `<path d="M12 3a9 9 0 1 0 0 18h1.5a2 2 0 0 0 0-4H12a2 2 0 0 1 0-4h4a5 5 0 0 0 0-10z"/><circle cx="7.5" cy="10" r="0.8" fill="currentColor"/><circle cx="9.5" cy="6.5" r="0.8" fill="currentColor"/><circle cx="14" cy="6.5" r="0.8" fill="currentColor"/></svg>`)
	iconDots          = icon(iconHead + `<circle cx="5" cy="12" r="1" fill="currentColor"/><circle cx="12" cy="12" r="1" fill="currentColor"/><circle cx="19" cy="12" r="1" fill="currentColor"/></svg>`)
	iconTerm          = icon(iconHead + `<rect x="3" y="4" width="18" height="16" rx="2"/><path d="m7 9 3 3-3 3M13 15h4"/></svg>`)
	iconPlug          = icon(iconHead + `<path d="M8 12h8"/><path d="M9 5v3M15 5v3"/><path d="M6 8h12v3a6 6 0 0 1-12 0z"/><path d="M12 17v3"/></svg>`)
)
