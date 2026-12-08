package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// levelNames is the human name of each level; levelShort names them on the
// cards, where the section already says they are members.
var levelNames = map[string]string{
	"senior": "高级成员",
	"mid":    "常规成员",
	"junior": "轻量成员",
	"temp":   "临时成员",
}

var levelShort = map[string]string{
	"senior": "高级",
	"mid":    "常规",
	"junior": "轻量",
	"temp":   "临时",
}

// The candidate editor is a grouped list, as Settings is: a small section
// header with an action menu, then one inset group of 44pt rows.
var (
	groupBG       = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2C2C2E"))
	settingsGroup = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Radius(10),
		s.Background(groupBG), s.BorderWidth(1), s.BorderColor(separator),
		s.Overflow(s.Clip),
	)
	settingsRow = s.Of(
		s.Width(s.Fill), s.Height(44), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 16), s.Gap(8), s.Hover(s.Background(hoverRow)),
	)
	// controlRowStyle is a row whose control takes the pointer, not the
	// row itself: the model's combo box lights its field and arrow.
	controlRowStyle = s.Of(settingsRow, s.Hover())
	// popupButton is the trailing part of a menu row: the current value and
	// the up/down chevrons of AppKit's NSPopUpButton. The row is the hit
	// target and lights up while its menu is open.
	popupButton = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End), s.Gap(4),
		s.Height(24), s.MinWidth(56), s.Padding(0, 5), s.Radius(5),
		s.Background(s.Transparent), s.BorderWidth(0),
	)
	popupValue = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.MaxLines(1))
	// comboPanel and comboItem match the drawn menu MyGo shows for a
	// pop-up button, so the model's choices look like every other menu.
	comboPanel = s.Of(
		s.Padding(4), s.Radius(8), s.MinWidth(200), s.MaxWidth(340), s.Overflow(s.Scroll),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.16)}),
	)
	comboItem = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 8),
		s.MinHeight(24), s.Radius(5), s.TextColor(s.Palette.Text),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
	)
	// modelPullDown is the arrow inside a combo box's trailing edge. It
	// sits over the input's right padding, so the value keeps the same
	// right edge as the rows above.
	modelPullDown = s.Of(
		s.Position(s.Absolute), s.Right(10), s.Top(10), s.Width(24), s.Height(24),
		s.Padding(0), s.Radius(6), s.Justify(s.Center),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(hoverRow)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	rowLabel          = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text), s.NoShrink(true))
	sectionHeaderText = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Start))
	modelField        = s.Of(
		s.Height(28), s.Grow(1), s.MinWidth(120), s.Padding(0, 35, 0, 10),
		s.Background(s.Transparent), s.BorderWidth(0), s.Radius(6),
		s.TextAlign(s.End), s.FontSize(13), s.TextColor(s.Palette.Text),
	)
	addRow = s.Of(
		s.Width(s.Fill), s.Height(40), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(s.Start), s.Padding(0, 16), s.Gap(8), s.Radius(8),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(hoverRow)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	artistRow = s.Of(
		s.Width(s.Fill), s.Height(52), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 16), s.Gap(12),
	)
)

var agentOptions = []string{"Claude", "Codex", "Pi", "OMP"}

var modelsByAgent = map[string][]string{
	"Claude": {"claude-opus-4-5", "claude-sonnet-4-5", "claude-haiku-4-5"},
	"Codex":  {"gpt-5.2", "gpt-5.2-codex"},
	"Pi":     {"claude-sonnet-4-5", "gpt-5.2"},
	"OMP":    {"omp-default"},
}

var effortLabels = []string{"无", "低", "中", "高"}

// modelChoice is one row of the model combo box: the value written to the
// configuration, and the text the menu shows for it. The empty model is
// "默认", which the field also shows as its placeholder.
type modelChoice struct {
	value string
	label string
}

// modelMenuKey is what the combo box's options depend on: the Agent whose
// known models to list, and what was typed to filter them.
type modelMenuKey struct {
	agent  string
	filter string
}

func modelChoices(agent, filter string) []modelChoice {
	all := []modelChoice{{value: "", label: "默认"}}
	for _, model := range modelsByAgent[agent] {
		all = append(all, modelChoice{value: model, label: model})
	}
	if filter == "" {
		return all
	}
	query := strings.ToLower(filter)
	out := make([]modelChoice, 0, len(all))
	for _, choice := range all {
		if strings.Contains(strings.ToLower(choice.label), query) {
			out = append(out, choice)
		}
	}
	return out
}

// segmentOn is the raised pill of a chosen segment: white in light mode,
// a lighter gray in dark mode, as a Mac segmented control's.
var segmentOn = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#3A3A3C"))

// levelCardGradients tint each member card at its top-left, fading into the
// page. The avatar and its letter carry the same color.
var levelCardGradients = map[string]ui.LinearGradient{
	"senior": {
		From:  s.LightDark(s.Hex("#FBEDD4"), s.Hex("#3A2D18")),
		To:    s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2C2C2E")),
		Angle: 135, Oklab: true,
	},
	"mid": {
		From:  s.LightDark(s.Hex("#E5EFFF"), s.Hex("#1C2C44")),
		To:    s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2C2C2E")),
		Angle: 135, Oklab: true,
	},
	"junior": {
		From:  s.LightDark(s.Hex("#E5F5E9"), s.Hex("#1B3021")),
		To:    s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2C2C2E")),
		Angle: 135, Oklab: true,
	},
	"temp": {
		From:  s.LightDark(s.Hex("#EFE9FA"), s.Hex("#2A2340")),
		To:    s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2C2C2E")),
		Angle: 135, Oklab: true,
	},
}

var levelCardAccents = map[string]s.Color{
	"senior": s.LightDark(s.Hex("#946200"), s.Hex("#E7B45E")),
	"mid":    s.LightDark(s.Hex("#2D64C8"), s.Hex("#7FB0FF")),
	"junior": s.LightDark(s.Hex("#2B7342"), s.Hex("#74C98C")),
	"temp":   s.LightDark(s.Hex("#6553A6"), s.Hex("#B7A8EC")),
}

var levelCardAvatars = map[string]s.Color{
	"senior": s.LightDark(s.Hex("#F8E7C5"), s.Hex("#3D2F19")),
	"mid":    s.LightDark(s.Hex("#DCE9FF"), s.Hex("#1E3050")),
	"junior": s.LightDark(s.Hex("#DDF0E2"), s.Hex("#1D3425")),
	"temp":   s.LightDark(s.Hex("#E9E2F8"), s.Hex("#2C2545")),
}

// levelCardSheen is the hairline along a card's top edge, as light catching
// a raised surface.
var levelCardSheen = s.LightDark(s.RGBA(255, 255, 255, 0.85), s.RGBA(255, 255, 255, 0.07))

// levelCardGlow is the light falling across the laminate from the card's
// top-left corner.
var levelCardGlow = ui.RadialGradient{
	Center: ui.Point{X: 0.16, Y: -0.08}, Radius: 190,
	Stops: []ui.GradientStop{
		{At: 0, Color: s.LightDark(s.RGBA(255, 255, 255, 0.52), s.RGBA(255, 255, 255, 0.10))},
		{At: 0.5, Color: s.LightDark(s.RGBA(255, 255, 255, 0.14), s.RGBA(255, 255, 255, 0.03))},
		{At: 1, Color: s.Transparent},
	},
}

// levelCardGloss is the diagonal band a bank card's laminate catches,
// running from its top-left to its bottom-right.
var levelCardGloss = ui.LinearGradient{
	Angle: 118,
	Stops: []ui.GradientStop{
		{At: 0, Color: s.Transparent},
		{At: 0.38, Color: s.Transparent},
		{At: 0.455, Color: s.LightDark(s.RGBA(255, 255, 255, 0.10), s.RGBA(255, 255, 255, 0.03))},
		{At: 0.50, Color: s.LightDark(s.RGBA(255, 255, 255, 0.34), s.RGBA(255, 255, 255, 0.09))},
		{At: 0.545, Color: s.LightDark(s.RGBA(255, 255, 255, 0.10), s.RGBA(255, 255, 255, 0.03))},
		{At: 0.64, Color: s.Transparent},
		{At: 1, Color: s.Transparent},
	},
}

// levelCardLines are the fine security-print lines across the surface:
// close enough to read as texture, light enough not to fight the copy.
var levelCardLines = ui.Stripes{
	Color: s.LightDark(s.RGBA(255, 255, 255, 0.32), s.RGBA(255, 255, 255, 0.055)),
	Width: 0.5, Gap: 4, Angle: 62,
}

// levelCardAvatarGlow makes the monogram a small minted coin rather than
// a flat dot.
var levelCardAvatarGlow = ui.RadialGradient{
	Center: ui.Point{X: 0.3, Y: 0.2}, Radius: 24,
	Stops: []ui.GradientStop{
		{At: 0, Color: s.LightDark(s.RGBA(255, 255, 255, 0.60), s.RGBA(255, 255, 255, 0.16))},
		{At: 1, Color: s.Transparent},
	},
}

var (
	// levelCardOverlay fills the card, for the surface's layers.
	levelCardOverlay = s.Of(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
	)
	levelCardEdge = s.LightDark(s.RGBA(0, 0, 0, 0.06), s.RGBA(0, 0, 0, 0.30))
	levelCardSeal = s.LightDark(s.RGBA(255, 255, 255, 0.80), s.RGBA(255, 255, 255, 0.16))
)

// The level deck is a hand of bank-card-shaped members: the selected card
// stands full at the front-right, the others fan out behind it with their
// name strips showing.
const (
	levelSlots    = 4
	levelCardW    = 228
	levelCardH    = 144
	levelCardStep = 88
	levelDeckW    = levelCardW + (levelSlots-1)*levelCardStep
	levelDeckH    = 182
)

// levelCardArcs is the little arch the cards wait in: its two middle
// slots sit a touch higher, and the two outer cards lean out.
var levelCardArcs = [levelSlots]struct{ y, angle float32 }{
	{10, -3}, {2, 0}, {2, 0}, {10, 3},
}

var (
	levelDeck = s.Of(
		s.Width(levelDeckW), s.Height(levelDeckH),
		s.Position(s.Relative),
	)
	levelDeckRow = s.Of(
		s.Width(s.Fill), s.Direction(s.Horizontal), s.Justify(s.Center),
	)
	// levelCardMotion carries a card to its new slot with a light spring;
	// the selected card also grows and comes forward.
	levelCardMotion = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 360_000_000, Bounce: 0.12}},
		Pose:      true, Colors: true, Shadow: true, Opacity: true,
	})
	// effortTrack and effortSegment are the compact segmented control of a
	// row: four short labels, all visible, sized to sit beside the label.
	effortTrack = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Stretch), s.Padding(2), s.Gap(2),
		s.Radius(7), s.NoShrink(true),
		s.Background(insetBG), s.BorderWidth(1), s.BorderColor(separator),
	)
	effortSegment = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Width(36), s.Height(20), s.Radius(5),
		s.Hover(s.Background(hoverRow)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Checked(
			s.Background(segmentOn),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.16)}),
		),
	)
	effortText = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
)

// levelCardStyle is one member's card: a laminate of layered light, fine
// security lines and a corner watermark, with a border that lights at the
// edges on hover and turns accent when chosen, and a shadow that lifts it
// from the page.
func levelCardStyle(name string) s.Attr {
	return s.Of(
		s.Position(s.Absolute), s.Left(0), s.Top(0),
		s.Width(levelCardW), s.Height(levelCardH),
		s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start),
		s.Padding(12), s.Gap(6), s.Radius(12), s.Overflow(s.Clip),
		s.Background(groupBG),
		ui.GradientFill(levelCardGradients[name]),
		s.BorderWidth(1), s.BorderColor(separator),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, 0.10)}),
		levelCardMotion,
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
		s.Pressed(s.BorderColor(s.Palette.Accent)),
		s.Checked(
			s.BorderColor(s.Palette.Accent),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Spread: -1, Color: s.RGBA(0, 0, 0, 0.20)}),
		),
	)
}

func levelInitial(name string) string {
	return string([]rune(levelShort[name])[0])
}

// levelCardDescription breaks the senior copy at a natural point. At the
// narrowest card width the whole sentence would split mid-word ("高风 /
// 险验收"); two balanced lines read as fields instead.
func levelCardDescription(name string) string {
	if name == "senior" {
		return "模糊、跨模块、根因\n与高风险验收"
	}
	return app.LevelDescriptions[name]
}

func (a *App) membersPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner, s.Gap(22)).Children(func() {
				ui.Column().Style(s.Gap(14)).Children(func() {
					a.configNotices()
					ui.Column().Style(s.Gap(6)).Children(func() {
						ui.Text("等级成员").Style(sectionHeaderText)
						a.levelCards()
					})
					a.levelEditor()
				})
				a.artistSection()
			})
		})
	})
}

// configNotices shows the one configuration state that needs a warning: a
// global file that could not be read. It is hidden in the normal case, so
// the page starts with the level cards.
func (a *App) configNotices() {
	ui.Show(func() bool { return a.cfgErr.Get() != "" }, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(8),
			s.Align(s.Center), s.Background(dangerBG),
		).Children(func() {
			ui.Icon(iconWarning).Style(s.Width(13), s.Height(13), s.TextColor(dangerFg))
			ui.Text(func() string {
				return a.cfgErr.Get() + "；当前显示内置默认值，修复后重新打开 App。"
			}).Style(captionStyle, s.TextColor(dangerFg), s.Grow(1), s.LineHeight(1.45))
		})
	})
}

// levelCards picks the level being edited from a hand of member cards:
// the chosen card stands full at the front, the others fan out behind it.
func (a *App) levelCards() {
	ui.Row().Style(levelDeckRow).Children(func() {
		parts := ui.SegmentedBase(a.levelTab)
		parts.Group.Label("等级成员").Style(levelDeck)
		parts.Group.Children(func() {
			for index, name := range app.LevelNames {
				a.levelCard(parts.Segment(), index, name)
			}
		})
	})
}

// levelCardPose places one card: the selected level takes the last slot
// at the front-right; the rest keep their level order in the slots behind
// it. The y and angle of each slot make a small arch, higher in the middle
// and leaning out at the two ends.
func (a *App) levelCardPose(index int) (x, y, angle, scale, opacity float32, z int) {
	selected := a.levelTab.Get()
	slot := 0
	if index == selected {
		slot = levelSlots - 1
	} else {
		for i := range app.LevelNames {
			if i == selected {
				continue
			}
			if i == index {
				break
			}
			slot++
		}
	}
	arc := levelCardArcs[slot]
	x = float32(slot) * levelCardStep
	y, angle = arc.y, arc.angle
	scale = 0.985
	opacity = 0.94
	z = slot + 1
	if index == selected {
		// It keeps its place at the right end of the arch and comes
		// forward: larger, fully opaque, and above the rest.
		scale = 1.03
		opacity = 1
		z = 10
	}
	return
}

func (a *App) levelCard(seg ui.Element, index int, name string) {
	level := a.level(name)
	seg.Style(levelCardStyle(name), s.Dynamic(func() s.Attr {
		x, y, angle, scale, opacity, z := a.levelCardPose(index)
		return s.Of(
			s.X(x), s.Y(y), s.Rotate(angle), s.Scale(scale),
			s.Opacity(opacity), s.ZIndex(z),
		)
	}))
	seg.Label(func() string {
		text := fmt.Sprintf("%s，%d 个候选", levelShort[name], len(level.rows.Get()))
		if n := a.levelProblemCount(name); n > 0 {
			text += fmt.Sprintf("，%d 个问题", n)
		}
		return text
	})
	seg.Children(func() {
		// The laminate: a light falling from the top-left, fine security
		// lines, and a diagonal gloss band across it.
		ui.Box().Style(s.Of(levelCardOverlay, ui.GradientFill(levelCardGlow)))
		ui.Box().Style(s.Of(levelCardOverlay, ui.GradientFill(levelCardLines)))
		ui.Box().Style(s.Of(levelCardOverlay, ui.GradientFill(levelCardGloss)))
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(12), s.Right(12), s.Top(0), s.Height(1),
			s.Background(levelCardSheen),
		)
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(12), s.Right(12), s.Bottom(0), s.Height(1),
			s.Background(levelCardEdge),
		)
		// A ghosted level mark, as a watermark in the card's corner.
		ui.Text(levelInitial(name)).Style(
			s.Position(s.Absolute), s.Right(-4), s.Bottom(-16),
			s.FontSize(46), s.FontWeight(s.Bold), s.NoWrap(true),
			s.TextColor(levelCardAccents[name]), s.Opacity(0.045),
		)
		ui.Show(func() bool { return a.levelTab.Get() == index }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Right(10), s.Top(10), s.Width(16), s.Height(16),
				s.Radius(8), s.Background(s.Palette.Accent),
				s.BorderWidth(1), s.BorderColor(levelCardSeal),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.18)}),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconCheckmark).Style(
					s.Width(9), s.Height(9), s.TextColor(s.Palette.AccentText),
				)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Box().Style(
				s.Width(28), s.Height(28), s.Radius(14),
				s.Background(levelCardAvatars[name]),
				ui.GradientFill(levelCardAvatarGlow),
				s.BorderWidth(1),
				s.BorderColor(s.LightDark(s.RGBA(255, 255, 255, 0.65), s.RGBA(255, 255, 255, 0.12))),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.10)}),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Text(levelInitial(name)).Style(
					s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(levelCardAccents[name]),
				)
			})
			ui.Text(levelShort[name]).Style(
				s.FontSize(15), s.FontWeight(s.Semibold), s.NoWrap(true), s.MaxLines(1),
			)
		})

		ui.Text(levelCardDescription(name)).Style(
			s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted),
			s.LineHeight(1.25), s.MaxLines(2),
		)

		ui.Spacer()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Icon(iconPerson).Style(
					s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted),
				)
				ui.Text(func() string { return fmt.Sprintf("%d 个候选", len(level.rows.Get())) }).
					Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			ui.Spacer()
			ui.Show(func() bool { return a.levelProblemCount(name) > 0 }, func() {
				ui.Row().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
					ui.Icon(iconWarning).Style(s.Width(10), s.Height(10), s.TextColor(dangerFg))
					ui.Text(func() string { return fmt.Sprint(a.levelProblemCount(name)) }).
						Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(dangerFg))
				})
			})
		})
	})
}

func (a *App) levelEditor() {
	ui.DynamicOn(a.levelTab.Get, func(index int) {
		if index < 0 || index >= len(a.levels) {
			return
		}
		a.levelPanel(a.levels[index])
	})
}

func (a *App) levelPanel(level *levelState) {
	ui.Column().Style(levelPanelMotion, s.Gap(10)).Children(func() {
		row(func() {
			ui.Text(levelNames[level.name]).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			if level.name == app.DefaultLevel {
				badge("默认", tone{fg: infoFg, bg: infoBG})
			}
			ui.Spacer()
			ui.Show(func() bool { return a.levelProblemCount(level.name) > 0 }, func() {
				ui.Badge(func() string {
					return fmt.Sprintf("%d 处问题", a.levelProblemCount(level.name))
				}).Style(badgeStyle, s.Background(dangerBG), s.TextColor(dangerFg))
			})
		})
		ui.Text("按顺序尝试，失败后自动切换。").Style(secondaryStyle, s.LineHeight(1.45))

		ui.Column().Style(s.Gap(20)).Children(func() {
			ui.For(level.rows, func(c *candidateState) int { return c.id }, func(c *candidateState) {
				a.candidateSection(level, c)
			})
		})
		a.addCandidateRow(level)
	})
}

func (a *App) candidateSection(level *levelState, c *candidateState) {
	ui.Column().Style(
		s.Gap(6),
		s.Dynamic(func() s.Attr {
			if a.dragSource.Get() == c.id {
				return s.Opacity(0.45)
			}
			return s.Opacity(1)
		}),
	).Children(func() {
		a.candidateHeader(level, c)
		a.candidateGroup(level, c)
		ui.Show(func() bool { return a.problemFor(level.name, c.id) != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.problemFor(level.name, c.id) }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})
	})
}

// candidateHeader is the grouped list's section header: the fallback
// position, and the menu that moves or deletes it. Dragging the header
// reorders directly; the menu is the same action for a click and for the
// keyboard.
func (a *App) candidateHeader(level *levelState, c *candidateState) {
	index := func() int { return a.indexOf(level, c.id) }
	ui.Row().Style(
		s.Width(s.Fill), s.Height(28), s.Padding(0, 16), s.Gap(8),
		s.Align(s.Center), s.Justify(s.Start),
	).Children(func() {
		ui.Box().Style(
			s.Grow(1), s.Height(28), s.Direction(s.Horizontal),
			s.Align(s.Center), s.Justify(s.Start),
		).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("候选 %d", index()+1) }).
				Style(sectionHeaderText)
		})

		ui.Show(func() bool { return len(level.rows.Get()) > 1 }, func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				reorder := ui.Box().Style(
					s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(6), s.Cursor(s.CursorGrab),
					s.Hover(s.Background(hoverRow)),
					s.Pressed(s.Background(s.Palette.SurfacePressed)),
				).Drag(dragCandidate{Level: level.name, ID: c.id})
				reorder.Label(func() string { return fmt.Sprintf("拖动候选 %d", index()+1) })
				reorder.OnDragging(func(on bool) {
					if !on {
						a.clearDrag()
						return
					}
					a.dragSource.Set(c.id)
					a.dropMark.Set(dropMark{})
				})
				reorder.Children(func() {
					ui.Icon(iconReorder).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
				})

				open := ui.NewSignal(false)
				more := ui.Button("").Label(func() string {
					return fmt.Sprintf("候选 %d 操作", index()+1)
				}).Style(
					s.Width(24), s.Height(24), s.Padding(0), s.Radius(6), s.Justify(s.Center),
					s.Background(s.Transparent), s.BorderWidth(0),
					s.Hover(s.Background(hoverRow)),
					s.Pressed(s.Background(s.Palette.SurfacePressed)),
					s.Dynamic(func() s.Attr {
						if open.Get() {
							return s.Background(s.Palette.SurfacePressed)
						}
						return s.Background(s.Transparent)
					}),
				)
				more.Children(func() {
					ui.Icon(iconDots).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
				})
				more.PopoverMenuButton(func(m *ui.Menu) {
					m.Item("上移").Disabled(index() == 0).OnClick(func() { a.moveCandidate(level, c.id, -1) })
					m.Item("下移").Disabled(index() == len(level.rows.Peek())-1).OnClick(func() { a.moveCandidate(level, c.id, 1) })
					m.Separator()
					m.Item("删除").Danger().OnClick(func() { a.removeCandidate(level, c.id) })
				}, ui.PopoverMenuButtonOptions{
					Placement: ui.Placement{Align: s.End},
					Open:      open,
				})
			})
		})
	})
}

func (a *App) candidateGroup(level *levelState, c *candidateState) {
	index := func() int { return a.indexOf(level, c.id) }
	group := ui.Column().Style(settingsGroup).Children(func() {
		a.agentSettingRow(c)
		settingsSeparator()
		a.modelRow(c)
		settingsSeparator()
		a.effortRow(c)
		ui.Show(func() bool { return a.dropSide(level, c, false) }, func() { insertLine(true) })
		ui.Show(func() bool { return a.dropSide(level, c, true) }, func() { insertLine(false) })
	})
	group.Label(func() string { return fmt.Sprintf("候选卡片 %d", index()+1) })
	group.OnDragMove(func(src dragCandidate, at ui.Point) {
		if src.Level != level.name || src.ID == c.id {
			return
		}
		r := group.Bounds()
		a.dropMark.Set(dropMark{
			Level: level.name, ID: c.id,
			After: at.Y > r.Y+r.H/2, Set: true,
		})
	})
	group.OnDragOver(func(src dragCandidate, over bool) {
		if over || src.Level != level.name {
			return
		}
		if m := a.dropMark.Peek(); m.Set && m.Level == level.name && m.ID == c.id {
			a.dropMark.Set(dropMark{})
		}
	})
	group.OnDrop(func(src dragCandidate, at ui.Point) {
		if src.Level != level.name {
			return
		}
		r := group.Bounds()
		a.moveRelative(level, src.ID, c.id, at.Y > r.Y+r.H/2)
		a.clearDrag()
	})
}

// leadingBadge is the agent or model mark at the start of a configuration
// row. It follows the value, cross-fading as the choice changes.
func leadingBadge(src func() ui.ImageSource) ui.Element {
	return ui.Image(src).Style(
		s.Width(20), s.Height(20), s.NoShrink(true),
	).ContentTransition(ui.ContentTransition{})
}

func (a *App) agentSettingRow(c *candidateState) {
	a.menuRow("Agent", func() ui.ImageSource { return agentBadge(c.agent.Get()) }, func() string { return c.agent.Get() }, func(m *ui.Menu) {
		for _, name := range agentOptions {
			n := name
			m.Item(n).Icon(menuIconFor(agentBadge(n))).Checked(c.agent.Peek() == n).OnClick(func() { c.agent.Set(n) })
		}
	})
}

func (a *App) effortRow(c *candidateState) {
	a.effortSegments(c, "思考强度")
}

// artistEffortRow is the same control for the artist. Its accessible name
// says so, so the two segmented controls are distinct to assistive
// technology.
func (a *App) artistEffortRow(c *candidateState) {
	a.effortSegments(c, "画师思考强度")
}

// effortSegments puts all four efforts in a row, as a compact segmented
// control: the current one is visible at a glance and changes in one click.
func (a *App) effortSegments(c *candidateState, label string) {
	ui.Row().Style(controlRowStyle).Children(func() {
		ui.Box().Style(
			s.Width(20), s.Height(20), s.Radius(5), s.Background(insetBG),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		).Children(func() {
			ui.Icon(iconGauge).Style(
				s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted),
			)
		})
		ui.Text("思考强度").Style(rowLabel)
		ui.Spacer()
		parts := ui.SegmentedBase(c.effort)
		parts.Group.Label(label).Style(effortTrack)
		parts.Group.Children(func() {
			for _, text := range effortLabels {
				seg := parts.Segment()
				seg.Style(effortSegment)
				seg.Label(label + "，" + text)
				seg.Children(func() {
					ui.Text(text).Style(effortText)
				})
			}
		})
	})
}

// modelRow is a combo box, as AppKit's is: a text field for a model the
// list does not know, and a pull-down button listing the known models of
// the chosen Agent. What is typed is the value, not only what is chosen.
func (a *App) modelRow(c *candidateState) {
	ui.Row().Style(controlRowStyle).Children(func() {
		leadingBadge(func() ui.ImageSource { return modelBadge(c.model.Get()) })
		label := ui.Text("模型").Style(rowLabel, s.Cursor(s.CursorText))

		cb := ui.ComboboxBase(c.model)
		input := cb.Input
		input.Placeholder("默认").Label("模型").Style(
			modelField,
			s.Focused(s.Background(insetBG)),
			s.Dynamic(func() s.Attr {
				if cb.Open() {
					return s.Background(insetBG)
				}
				return s.Background(s.Transparent)
			}),
		)
		label.OnClick(func() { input.Focus() })

		arrow := ui.Button("").Label("选择模型").Style(modelPullDown).OnClick(func() {
			if cb.Open() {
				cb.Close()
				return
			}
			input.Focus()
			cb.SetOpen(true)
		})
		arrow.Children(func() {
			ui.Icon(iconChevronDown).Style(
				s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted),
			)
		})

		cb.Popup(func(panel ui.Element) {
			panel.Style(comboPanel)
			ui.DynamicOn(func() modelMenuKey {
				return modelMenuKey{agent: c.agent.Get(), filter: cb.Filter()}
			}, func(key modelMenuKey) {
				for _, choice := range modelChoices(key.agent, key.filter) {
					item := cb.Item(choice.value).Style(comboItem).Children(func() {
						// The check keeps a column of its own, as a Mac
						// menu's does, so every label starts at the same x.
						ui.Box().Style(s.Width(12), s.Height(12), s.NoShrink(true)).Children(func() {
							ui.Show(func() bool { return c.model.Get() == choice.value }, func() {
								ui.Icon(iconCheckmark).Style(s.Width(12), s.Height(12))
							})
						})
						ui.Image(modelBadge(choice.value)).Style(
							s.Width(16), s.Height(16), s.NoShrink(true),
						)
						ui.Text(choice.label).Style(s.FontSize(13), s.NoWrap(true), s.MaxLines(1))
					})
					item.OnClick(func() { c.model.Set(choice.value) })
				}
			})
		}, ui.Placement{Align: s.End, Offset: 4})
	})
}

// menuRow is a Settings-style value row: a label, then a pop-up button
// showing the current value and the up/down chevrons. Tapping the row opens
// a menu of choices with a check mark on the current one; the row stays lit
// while the menu is open.
func (a *App) menuRow(label string, leading func() ui.ImageSource, value func() string, build func(*ui.Menu)) {
	open := ui.NewSignal(false)
	row := ui.Row().Style(settingsRow, s.Dynamic(func() s.Attr {
		if open.Get() {
			return s.Background(s.Palette.SurfacePressed)
		}
		return s.Background(s.Transparent)
	}))
	row.Label(func() string { return label + "，" + value() })
	row.Children(func() {
		leadingBadge(leading)
		ui.Text(label).Style(rowLabel)
		ui.Spacer()
		popup := ui.Row().Style(popupButton)
		popup.Children(func() {
			ui.Text(value).Style(popupValue)
			ui.Icon(iconChevronUpDown).Style(
				s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted),
			)
		})
	})
	row.PopoverMenuButton(build, ui.PopoverMenuButtonOptions{
		Placement: ui.Placement{Align: s.End},
		Open:      open,
	})
}

func settingsSeparator() {
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, 0, 0, 16)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
	})
}

// insertLine is the two-point line inside the group's edge that says where a
// dragged candidate will land.
func insertLine(top bool) {
	style := s.Of(
		s.Position(s.Absolute), s.Left(16), s.Right(16), s.Height(2), s.Radius(1),
		s.Background(s.Palette.Accent),
	)
	if top {
		style = s.Of(style, s.Top(0))
	} else {
		style = s.Of(style, s.Bottom(0))
	}
	ui.Box().Style(style)
}

func (a *App) addCandidateRow(level *levelState) {
	add := ui.Button("").Label("添加候选").Style(addRow).OnClick(func() { a.addCandidate(level) })
	add.Children(func() {
		ui.Icon(iconPlus).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
		ui.Text("添加").Style(
			s.FontSize(13), s.FontWeight(s.Medium),
			s.TextColor(s.Palette.Accent), s.NoWrap(true),
		)
	})
}

// dropSide reports whether the dragged candidate would land on this group,
// on the side after says.
func (a *App) dropSide(level *levelState, c *candidateState, after bool) bool {
	m := a.dropMark.Get()
	return m.Set && m.Level == level.name && m.ID == c.id && m.After == after
}

// artistSection is the one skill member. Its classification is the kind of
// work it takes, not a level, but it is configured like any other member:
// Agent, model and effort all live in the global file.
func (a *App) artistSection() {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("技能成员").Style(sectionHeaderText)
		ui.Column().Style(settingsGroup).Children(func() {
			ui.Row().Style(artistRow).Children(func() {
				ui.Box().Style(
					s.Width(32), s.Height(32), s.Radius(8), s.Background(s.Hex("#6D5BD0")),
					s.BorderWidth(1), s.BorderColor(s.LightDark(s.RGBA(255, 255, 255, 0.50), s.RGBA(255, 255, 255, 0.10))),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.12)}),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(iconPalette).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.AccentText))
				})
				ui.Text("画师").Style(s.FontSize(15), s.FontWeight(s.Semibold))
			})
			settingsSeparator()
			a.agentSettingRow(a.artist)
			settingsSeparator()
			a.modelRow(a.artist)
			settingsSeparator()
			a.artistEffortRow(a.artist)
		})
		ui.Show(func() bool { return a.artistProblem() != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.artistProblem() }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})
	})
}

// artistProblem is the first validation problem of the artist configuration.
func (a *App) artistProblem() string {
	return app.ArtistProblem(a.problems())
}

func (a *App) level(name string) *levelState {
	for _, l := range a.levels {
		if l.name == name {
			return l
		}
	}
	return nil
}

func (a *App) indexOf(level *levelState, id int) int {
	for i, row := range level.rows.Get() {
		if row.id == id {
			return i
		}
	}
	return -1
}

// levelProblemCount is how many validation problems the level has, for the
// card summary and the panel's problem badge.
func (a *App) levelProblemCount(name string) int {
	n := 0
	for _, problem := range a.problems() {
		if problem.Level == name {
			n++
		}
	}
	return n
}

// problemFor is the first problem of one candidate row, for its inline
// message.
func (a *App) problemFor(levelName string, id int) string {
	level := a.level(levelName)
	if level == nil {
		return ""
	}
	index := a.indexOf(level, id)
	if index < 0 {
		return ""
	}
	for _, problem := range a.problems() {
		if problem.Level == levelName && problem.Candidate == index {
			return problem.Message
		}
	}
	return ""
}
