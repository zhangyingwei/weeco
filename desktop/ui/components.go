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

func badge(label string, t tone) ui.Element {
	return ui.Badge(label).Style(badgeStyle, s.Background(t.bg), s.TextColor(t.fg))
}

func statusDot(t tone) ui.Element {
	return ui.Box().Style(dotStyle, s.Background(t.fg)).Label(t.label)
}

// The Settings surface: a page header card, section headings and inset
// groups. These are the only content surfaces the redesigned pages use.
var (
	settingsGroupBG = s.LightDark(s.Hex("#F2F2F2"), s.Hex("#2C2C2E"))
	settingsGroup   = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Radius(12),
		s.Background(settingsGroupBG), s.Overflow(s.Clip),
	)
	settingsRow = s.Of(
		s.Width(s.Fill), s.MinHeight(52), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Padding(0, 16), s.Gap(12),
		s.Hover(s.Background(hoverRow)),
	)
	settingsSectionTitleStyle = s.Of(
		s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
	)
)

func settingsSeparator() {
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
	})
}

// settingsPageHeader is the System Settings root header: a centered icon
// tile, the page title and one short description.
func settingsPageHeader(icon *ui.SVG, title, description string) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Padding(24, 24, 22, 24), s.Gap(6),
		s.Background(settingsGroupBG), s.Radius(12),
	).Children(func() {
		ui.Box().Style(
			s.Width(56), s.Height(56), s.Radius(12), s.NoShrink(true),
			s.Background(s.LightDark(s.Hex("#E5E5EA"), s.Hex("#3A3A3C"))),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.Text))
		})
		ui.Text(title).Style(
			s.FontSize(22), s.FontWeight(s.Bold), s.TextAlign(s.Center),
		)
		if description != "" {
			ui.Text(description).Style(
				s.FontSize(13), s.TextColor(s.Palette.TextMuted),
				s.TextAlign(s.Center), s.MaxWidth(460), s.LineHeight(1.4),
			)
		}
	})
}

func settingsSectionTitle(title, hint string) ui.Element {
	return ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(title).Style(settingsSectionTitleStyle)
		if hint != "" {
			ui.Text(hint).Style(secondaryStyle)
		}
	})
}

// copyText writes text to the clipboard and says so.
func copyText(text, message string) {
	c := ui.Current()
	c.WriteClipboard(text)
	if message != "" {
		c.Toast(message)
	}
}

// detectionRow is the one row that states the last environment check and
// runs it again: a title, a subtitle with the time and the page's summary,
// and the recheck button at the trailing edge. Pages other than the overview
// use it so the action sits with the state it refreshes instead of floating
// in the toolbar away from it.
func (a *App) detectionRow(title string, subtitle func() string, attrs ...s.Attr) ui.Element {
	row := append([]s.Attr{settingsRow}, attrs...)
	return ui.Row().Style(row...).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(bodyStyle, s.FontWeight(s.Medium))
			ui.Text(subtitle).Style(captionStyle, s.SingleLine(true)).TooltipTruncated()
		})
		a.recheckButton()
	})
}

// keyTextStyle is the face for a row value: monospace for paths, body otherwise.
func keyTextStyle(mono bool) s.Attr {
	if mono {
		return monoStyle
	}
	return bodyStyle
}
