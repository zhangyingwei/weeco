package appui

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/appfont"
)

// The design language is macOS's, on every platform: light content on
// #FFFFFF, a #F5F5F7 sidebar, a black-and-white accent, and their dark
// counterparts. The App's own logo is black and white too; failure, warning,
// success and info keep their semantic color. Colors that are not theme
// tokens are LightDark pairs, so they follow the appearance without bindings.
var (
	contentBG = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1E1E1E"))
	sidebarBG = s.LightDark(s.Hex("#F5F5F7"), s.Hex("#252525"))
	insetBG   = s.LightDark(s.Hex("#F5F5F7"), s.Hex("#252525"))
	separator = s.LightDark(s.Hex("#00000012"), s.Hex("#FFFFFF14"))
	hoverRow  = s.LightDark(s.Hex("#00000008"), s.Hex("#FFFFFF0F"))
	subtle    = s.LightDark(s.Hex("#00000005"), s.Hex("#FFFFFF08"))

	successFg = s.LightDark(s.Hex("#1D7A3D"), s.Hex("#4ADE80"))
	successBG = s.LightDark(s.Hex("#E8F6EC"), s.Hex("#16351F"))
	warningFg = s.LightDark(s.Hex("#8A5A00"), s.Hex("#F5C451"))
	warningBG = s.LightDark(s.Hex("#FDF3DC"), s.Hex("#3A2C10"))
	dangerFg  = s.LightDark(s.Hex("#B3261E"), s.Hex("#FF6B6B"))
	dangerBG  = s.LightDark(s.Hex("#FDECEA"), s.Hex("#3A1715"))
	infoFg    = s.LightDark(s.Hex("#0B5FA5"), s.Hex("#64B5FF"))
	infoBG    = s.LightDark(s.Hex("#E8F2FC"), s.Hex("#12283D"))
	mutedFg   = s.LightDark(s.Hex("#6E6E73"), s.Hex("#A1A1A6"))
	mutedBG   = s.LightDark(s.Hex("#EFEFF2"), s.Hex("#333336"))
)

// fontFamily is the bundled UI face on every platform. The App never asks
// the OS for a text face: an installed copy must look the same on any
// machine and across OS updates.
func fontFamily() string { return fontFamilyFor(runtime.GOOS) }

// fontFamilyFor picks the UI face list. DirectWrite's custom CJK fallback for
// a comma list did not resolve the registered Noto Sans SC on Windows, so
// there Noto is primary; macOS and Linux keep Inter primary and reach Noto
// through the family cascade.
func fontFamilyFor(goos string) string {
	if goos == "windows" {
		return appfont.CJKFamily + ", " + appfont.LatinFamily
	}
	return appfont.SansFamily
}

func monoFamily() string { return appfont.MonoFamily }

func newTheme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	out := *t
	out.Dark = dark
	out.Radius = 7
	out.FontSize = 13
	out.Spacing = 4
	out.FocusRingWidth = 2.5
	out.FocusRingOffset = 2
	out.Font = fontFamily()
	if dark {
		out.Background = s.Hex("#1E1E1E")
		out.Surface = s.Hex("#2C2C2E")
		out.SurfaceHover = s.Hex("#3A3A3C")
		out.SurfacePressed = s.Hex("#48484A")
		out.Border = s.Hex("#3A3A3C")
		out.BorderStrong = s.Hex("#545456")
		out.Text = s.Hex("#F2F2F7")
		out.TextMuted = s.Hex("#A1A1A6")
		out.Accent = s.Hex("#F2F2F7")
		out.AccentHover = s.Hex("#FFFFFF")
		out.AccentPressed = s.Hex("#D1D1D6")
		out.AccentText = s.Hex("#1C1C1E")
		out.InactiveAccent = s.Hex("#5A5A5E")
		out.Danger = s.Hex("#FF453A")
		out.Warning = s.Hex("#FF9F0A")
		out.Success = s.Hex("#30D158")
		out.Selection = s.RGBA(242, 242, 247, 0.22)
		out.Focus = s.Hex("#F2F2F7")
		out.Scrollbar = s.RGBA(255, 255, 255, 0.22)
		out.ScrollbarWidth = 8
		out.Inverse = s.Hex("#F2F2F7")
		out.InverseText = s.Hex("#1C1C1E")
		return &out
	}
	out.Background = s.Hex("#FFFFFF")
	out.Surface = s.Hex("#FFFFFF")
	out.SurfaceHover = s.Hex("#F2F2F7")
	out.SurfacePressed = s.Hex("#E5E5EA")
	out.Border = s.Hex("#DADAE0")
	out.BorderStrong = s.Hex("#C7C7CC")
	out.Text = s.Hex("#1C1C1E")
	out.TextMuted = s.Hex("#6E6E73")
	out.Accent = s.Hex("#1C1C1E")
	out.AccentHover = s.Hex("#2C2C2E")
	out.AccentPressed = s.Hex("#000000")
	out.AccentText = s.Hex("#FFFFFF")
	out.InactiveAccent = s.Hex("#8E8E93")
	out.Danger = s.Hex("#D70015")
	out.Warning = s.Hex("#B25000")
	out.Success = s.Hex("#1F8A3B")
	out.Selection = s.RGBA(28, 28, 30, 0.16)
	out.Focus = s.Hex("#1C1C1E")
	out.Scrollbar = s.RGBA(0, 0, 0, 0.18)
	out.ScrollbarWidth = 8
	out.Inverse = s.Hex("#1C1C1E")
	out.InverseText = s.Hex("#FFFFFF")
	return &out
}

// Typography, in macOS HIG sizes: 13 body, 11 captions, 22 page headers.
var (
	headerStyle    = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	sectionStyle   = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	bodyStyle      = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text))
	secondaryStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	captionStyle   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	monoStyle      = s.Of(s.FontSize(12), s.Font(monoFamily()), s.TextColor(s.Palette.Text))
)

// The window is a System Settings window: a fixed sidebar and a toolbar
// shared by all pages.
const (
	sidebarWidth  float32 = 200
	toolbarHeight float32 = 44
)

// Layout and surfaces.
var (
	appColumnStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical))
	appStyle       = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Direction(s.Horizontal))
	sidebarStyle   = s.Of(s.Width(sidebarWidth), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(sidebarBG), s.BorderWidth(0, 1, 0, 0), s.BorderColor(separator))
	mainStyle      = s.Of(s.Grow(1), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(contentBG), s.MinWidth(0))
	headerBar      = s.Of(s.Width(s.Fill), s.MinHeight(toolbarHeight), s.Padding(0, 24), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(8), s.Background(contentBG))
	contentColumn  = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, 24, 32, 24))
	contentInner   = s.Of(s.Width(s.Fill), s.MaxWidth(760), s.Direction(s.Vertical), s.Gap(20))
	saveBarStyle   = s.Of(s.Width(s.Fill), s.MinHeight(56), s.Padding(0, 24), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(10), s.Background(insetBG), s.BorderWidth(1, 0, 0, 0), s.BorderColor(separator))
)

// Controls.
var (
	buttonStyle = s.Of(s.Height(30), s.Padding(0, 14), s.Radius(7), s.FontSize(13), s.FontWeight(s.Medium))
	badgeStyle  = s.Of(s.Padding(2, 8), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium))
	dotStyle    = s.Of(s.Width(8), s.Height(8), s.Radius(999), s.NoShrink(true))
	pageEnter   = s.Of(ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 160_000_000, Ease: ui.EaseOut},
		Opacity:   true, Pose: true,
	}), s.Enter(s.Opacity(0), s.X(10)))
	// levelPanelMotion cross-fades the editor under the level switch in
	// place. Moving it up or down while the old content fades made the
	// whole section look like it bounced on every switch.
	levelPanelMotion = s.Of(ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 160_000_000, Ease: ui.EaseOut},
		Opacity:      true,
		ExitDuration: 100_000_000,
	}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
)
