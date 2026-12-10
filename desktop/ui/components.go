package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// tone is the look of one state: a dot and text, a badge, an icon. Color is
// never the only signal; every place a tone shows also says the state in
// words.
type tone struct {
	label string
	fg    s.Color
	bg    s.Color
	icon  *ui.SVG
}

func severityTone(sev app.Severity) tone {
	switch sev {
	case app.SeverityBlocker:
		return tone{label: "阻塞", fg: dangerFg, bg: dangerBG, icon: iconError}
	case app.SeverityWarning:
		return tone{label: "警告", fg: warningFg, bg: warningBG, icon: iconWarning}
	case app.SeverityInfo:
		return tone{label: "提示", fg: infoFg, bg: infoBG, icon: iconInfo}
	}
	return tone{label: "正常", fg: successFg, bg: successBG, icon: iconCheck}
}

var settingsSeparatorStyle = s.Of(s.Width(s.Fill), s.Padding(0, 14))

func settingsSeparator() {
	ui.Row().Style(settingsSeparatorStyle).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
	})
}

// worstTone is the most severe tone among a check's findings: one red dot
// is enough to paint the whole check's header red.
func worstTone(findings []app.Finding) tone {
	worst := tone{label: "提示", fg: infoFg, bg: infoBG, icon: iconInfo}
	rank := -1
	for _, f := range findings {
		r := 1
		t := severityTone(f.Severity)
		switch f.Severity {
		case app.SeverityBlocker:
			r = 3
		case app.SeverityWarning:
			r = 2
		case app.SeverityInfo:
			r = 1
		case app.SeverityOK:
			continue
		default:
			// A newer detector may use a severity this build does not know.
			// It is still a problem row, so never paint it as success.
			t = tone{label: "提示", fg: infoFg, bg: infoBG, icon: iconInfo}
		}
		if r > rank {
			rank = r
			worst = t
		}
	}
	return worst
}

// copyIconButton is the light icon control at the end of a path row. It
// flips to a check mark in place for about a second and a half.
func (a *App) copyIconButton(key string, text func() string, tooltip string) ui.Element {
	b := ui.Button("").Label(tooltip).Style(iconButton).OnClick(func() { a.copyToClipboard(key, text()) })
	b.Children(func() {
		ui.Show(func() bool { return a.copied.Get() == key }, func() {
			ui.Icon(iconCheckmark).Style(s.Width(13), s.Height(13), s.TextColor(successFg))
		})
		ui.Show(func() bool { return a.copied.Get() != key }, func() {
			ui.Icon(iconCopy).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
		})
	})
	return b
}

// revealIconButton opens a path in the platform's file manager.
func (a *App) revealIconButton(path func() string, tooltip string) ui.Element {
	b := ui.Button("").Label(tooltip).Style(iconButton).OnClick(func() { a.revealPath(path()) })
	b.Children(func() {
		ui.Icon(iconFolder).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
	})
	return b
}

var iconButton = s.Of(
	s.Width(24), s.Height(24), s.Padding(0), s.Radius(5),
	s.Background(s.Transparent), s.BorderWidth(0),
	s.Justify(s.Center), s.NoShrink(true),
	s.Hover(s.Background(hoverRow)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
)
