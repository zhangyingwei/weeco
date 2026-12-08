package appui

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The design language is macOS's, on every platform: light content on
// #FFFFFF, a #F5F5F7 sidebar, #007AFF accent, and their dark counterparts.
// Colors that are not theme tokens are LightDark pairs, so they follow the
// appearance without bindings.
var (
	contentBG = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1E1E1E"))
	sidebarBG = s.LightDark(s.Hex("#F5F5F7"), s.Hex("#252525"))
	insetBG   = s.LightDark(s.Hex("#F5F5F7"), s.Hex("#252525"))
	codeBG    = s.LightDark(s.Hex("#F5F5F7"), s.Hex("#2A2A2C"))
	fieldBG   = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2C2C2E"))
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

// fontFamily is SF on macOS, and Inter where the app packages it. An empty
// family asks for the system's UI font.
func fontFamily() string {
	switch runtime.GOOS {
	case "darwin", "ios":
		return ""
	case "windows", "linux":
		return "Inter"
	}
	return ""
}

func monoFamily() string {
	switch runtime.GOOS {
	case "windows":
		return "Cascadia Mono"
	case "linux":
		return "DejaVu Sans Mono"
	}
	return "SF Mono"
}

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
		out.Accent = s.Hex("#0A84FF")
		out.AccentHover = s.Hex("#3395FF")
		out.AccentPressed = s.Hex("#0066CC")
		out.AccentText = s.Hex("#FFFFFF")
		out.InactiveAccent = s.Hex("#5A5A5E")
		out.Danger = s.Hex("#FF453A")
		out.Warning = s.Hex("#FF9F0A")
		out.Success = s.Hex("#30D158")
		out.Selection = s.RGBA(10, 132, 255, 0.36)
		out.Focus = s.Hex("#0A84FF")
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
	out.Accent = s.Hex("#007AFF")
	out.AccentHover = s.Hex("#0A6FE0")
	out.AccentPressed = s.Hex("#0059C7")
	out.AccentText = s.Hex("#FFFFFF")
	out.InactiveAccent = s.Hex("#8E8E93")
	out.Danger = s.Hex("#D70015")
	out.Warning = s.Hex("#B25000")
	out.Success = s.Hex("#1F8A3B")
	out.Selection = s.RGBA(0, 122, 255, 0.24)
	out.Focus = s.Hex("#007AFF")
	out.Scrollbar = s.RGBA(0, 0, 0, 0.18)
	out.ScrollbarWidth = 8
	out.Inverse = s.Hex("#1C1C1E")
	out.InverseText = s.Hex("#FFFFFF")
	return &out
}

// Typography, in macOS HIG sizes: 13 body, 11 captions, 20 window pages.
var (
	pageTitleStyle = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	headerStyle    = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	sectionStyle   = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	bodyStyle      = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text))
	secondaryStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	captionStyle   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	monoStyle      = s.Of(s.FontSize(12), s.Font(monoFamily()), s.TextColor(s.Palette.Text))
	monoMutedStyle = s.Of(s.FontSize(11), s.Font(monoFamily()), s.TextColor(s.Palette.TextMuted))
	linkStyle      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Accent))
)

// Layout and surfaces.
var (
	appStyle      = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal))
	sidebarStyle  = s.Of(s.Width(220), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(sidebarBG), s.BorderWidth(0, 1, 0, 0), s.BorderColor(separator))
	mainStyle     = s.Of(s.Grow(1), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(contentBG), s.MinWidth(0))
	headerBar     = s.Of(s.Width(s.Fill), s.MinHeight(52), s.Padding(0, 24), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(8), s.BorderWidth(0, 0, 1, 0), s.BorderColor(separator), s.Background(contentBG))
	contentColumn = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Padding(24, 24, 32, 24))
	contentInner  = s.Of(s.Width(s.Fill), s.MaxWidth(760), s.Direction(s.Vertical), s.Gap(20))
	cardStyle     = s.Of(s.Width(s.Fill), s.Padding(16), s.Direction(s.Vertical), s.Gap(12), s.Radius(10), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(separator))
	insetStyle    = s.Of(s.Width(s.Fill), s.Padding(12), s.Direction(s.Vertical), s.Gap(8), s.Radius(9), s.Background(insetBG))
	codeStyle     = s.Of(s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Background(codeBG), s.BorderWidth(1), s.BorderColor(separator))
	rowStyle      = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(10))
	subtleRow     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(10), s.Padding(6, 8), s.Radius(6), s.Hover(s.Background(hoverRow)))
	fieldRow      = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(8))
	saveBarStyle  = s.Of(s.Width(s.Fill), s.MinHeight(56), s.Padding(0, 24), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(10), s.Background(insetBG), s.BorderWidth(1, 0, 0, 0), s.BorderColor(separator))
)

// Controls.
var (
	buttonStyle     = s.Of(s.Height(30), s.Padding(0, 14), s.Radius(7), s.FontSize(13), s.FontWeight(s.Medium))
	smallButton     = s.Of(s.Height(26), s.Padding(0, 10), s.Radius(6), s.FontSize(12))
	iconButtonStyle = s.Of(s.Width(28), s.Height(28), s.Padding(0), s.Radius(6), s.Justify(s.Center),
		s.Disabled(s.Opacity(0.35)))
	plainButton  = s.Of(s.Height(28), s.Padding(0, 8), s.Radius(6), s.FontSize(12), s.Hover(s.Background(hoverRow)))
	fieldStyle   = s.Of(s.Height(30), s.Radius(7), s.FontSize(13))
	badgeStyle   = s.Of(s.Padding(2, 8), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium))
	dotStyle     = s.Of(s.Width(8), s.Height(8), s.Radius(999), s.NoShrink(true))
	dividerStyle = s.Of(s.Width(s.Fill), s.Height(1), s.Background(separator))
	pageEnter    = s.Of(ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 160_000_000, Ease: ui.EaseOut},
		Opacity:   true, Pose: true,
	}), s.Enter(s.Opacity(0), s.X(10)))
	// levelPanelMotion swaps the editor under the level deck: the old
	// content leaves upward as the new one rises into its place.
	levelPanelMotion = s.Of(ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 180_000_000, Ease: ui.EaseOut},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 120_000_000,
	}), s.Enter(s.Opacity(0), s.Y(8)), s.Exit(s.Opacity(0), s.Y(-6)))
)
