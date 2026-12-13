package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// levelShort is the two-character form the cards, the detail header and the
// ladder use.
var levelShort = map[string]string{
	"senior": "高级",
	"mid":    "常规",
	"junior": "轻量",
	"temp":   "临时",
}

// levelScenes is the one short phrase that says what work a level takes, in
// place of a sentence of prose.
var levelScenes = map[string]string{
	"senior": "复杂 · 跨模块",
	"mid":    "日常 · 单模块",
	"junior": "机械 · 单文件",
	"temp":   "一次性 · 快速",
}

// levelRanks is how many of the four ladder marks a level lights: the
// hierarchy reads at a glance, before the name is.
var levelRanks = map[string]int{
	"senior": 4,
	"mid":    3,
	"junior": 2,
	"temp":   1,
}

// The candidate editor is one detail card under the four level cards. There
// is no drawer, no scrim and no floating inspector: the master and the
// detail sit side by side in the page.
var (
	levelCardStyle = s.Of(
		s.Width(s.Fill), s.MinHeight(122), s.Direction(s.Vertical),
		s.Padding(10, 12), s.Gap(5), s.Radius(12),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
		s.Overflow(s.Clip),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
	)
	levelCardOn = s.Of(
		levelCardStyle,
		s.BorderWidth(1.5), s.BorderColor(s.Palette.Accent),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.06)}),
	)
	levelCardBad = s.Of(levelCardOn, s.BorderColor(dangerFg))
	levelName    = s.Of(s.FontSize(14.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true))
	levelScene   = s.Of(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	modelName    = s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
	modelAgent   = s.Of(s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	microBadge   = s.Of(
		s.FontSize(9), s.FontWeight(s.Medium), s.Padding(1, 4), s.Radius(4),
		s.Background(subtle), s.TextColor(s.Palette.TextMuted), s.NoShrink(true),
	)

	detailCard = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Radius(12),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
		s.Overflow(s.Clip),
	)
	detailHeader = s.Of(
		s.Width(s.Fill), s.Height(42), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 14), s.Gap(8),
	)
	detailTitle = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true))

	candidateRowStyle = s.Of(
		s.Width(s.Fill), s.MinHeight(44), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 12), s.Gap(8),
	)
	positionCol   = s.Of(s.Width(52), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.NoShrink(true))
	positionText  = s.Of(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	agentButton   = s.Of(s.Width(92), s.Height(26), s.Padding(0, 6), s.Radius(6), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.NoShrink(true), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(hoverRow)))
	agentButtonTn = s.Of(agentButton, s.Width(96))
	agentButtonTx = s.Of(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.NoWrap(true))
	smallIconBtn  = s.Of(s.Width(18), s.Height(18), s.Padding(0), s.Radius(4), s.Justify(s.Center), s.Background(s.Transparent), s.BorderWidth(0), s.NoShrink(true), s.Hover(s.Background(hoverRow)), s.Disabled(s.Opacity(0.3)))
	actionGroup   = s.Of(s.Width(54), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(0), s.NoShrink(true))
	noticeRow     = s.Of(s.Width(s.Fill), s.Padding(0, 12, 5, 64), s.Gap(5), s.Align(s.Center))

	// The model combo's frame: the input and its trailing clear/pull-down
	// controls sit side by side so long model names clip strictly before the
	// buttons instead of painting underneath them.
	fieldBox = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Height(28), s.Radius(6), s.Padding(0, 2, 0, 0),
		s.Overflow(s.Clip),
		s.Background(fieldBG),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	modelField = s.Of(
		s.Height(26), s.Grow(1), s.MinWidth(0), s.Padding(0, 4, 0, 8),
		s.Overflow(s.Clip),
		s.Background(s.Transparent), s.BorderWidth(0), s.Radius(5),
		s.TextAlign(s.Start), s.FontSize(12), s.TextColor(s.Palette.Text),
	)
	fieldIconButton = s.Of(
		s.Width(20), s.Height(20), s.Padding(0), s.Radius(4), s.Justify(s.Center),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(hoverRow)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	comboPanel = s.Of(
		s.Padding(4), s.Radius(8), s.MinWidth(260), s.MaxWidth(440), s.MaxHeight(360),
		s.Overflow(s.Scroll),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.16)}),
	)
	comboItem = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 8),
		s.MinHeight(24), s.Radius(5), s.TextColor(s.Palette.Text),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
	)
	segmentOn    = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#3A3A3C"))
	segmentTrack = s.LightDark(s.Hex("#E9E9EB"), s.Hex("#1B1B1D"))
	effortTrack  = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Stretch), s.Padding(2), s.Gap(1),
		s.Radius(7), s.NoShrink(true),
		s.Background(segmentTrack), s.BorderWidth(1), s.BorderColor(separator),
	)
	effortSegment = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.MinWidth(24), s.Height(20), s.Padding(0, 6), s.Radius(5), s.NoWrap(true),
		s.Hover(s.Background(hoverRow)),
		s.Checked(
			s.Background(segmentOn),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.16)}),
		),
	)
	effortText       = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true))
	effortPopupStyle = s.Of(
		s.Height(26), s.Padding(0, 8), s.Radius(6), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Gap(4), s.NoShrink(true),
		s.Background(fieldBG), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	employeeRow = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Radius(10),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
		s.Overflow(s.Clip),
	)
	employeeSummary = s.Of(
		s.Width(s.Fill), s.MinHeight(54), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 14), s.Gap(10),
		s.Hover(s.Background(hoverRow)),
	)
	employeeIdentity = s.Of(s.Direction(s.Vertical), s.Gap(2), s.Grow(1), s.MinWidth(0))
	employeeName     = s.Of(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
	employeeDesc     = s.Of(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	employeeMeta     = s.Of(s.Width(190), s.Direction(s.Vertical), s.Gap(1), s.NoShrink(true))
	employeeEditor   = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Padding(2, 14, 12, 14), s.Gap(8),
	)
	employeeLabel = s.Of(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	employeeField = s.Of(
		s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Radius(6),
		s.Background(fieldBG), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FontSize(12), s.TextColor(s.Palette.Text),
	)
	employeeDeleteButton = s.Of(
		s.Height(24), s.Padding(0, 8), s.Radius(6), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Gap(4), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FontSize(11), s.TextColor(dangerFg),
		s.Hover(s.Background(dangerBG)),
	)
	catalogButton = s.Of(
		s.Height(22), s.Padding(0, 8), s.Radius(5), s.Background(s.Transparent),
		s.BorderWidth(0), s.FontSize(11), s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(hoverRow)),
	)
	catalogRefreshButton = catalogButton
	listRowStyle         = s.Of(
		s.Width(s.Fill), s.MinHeight(46), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 14), s.Gap(10),
	)
)

var agentOptions = []string{"Claude", "Codex", "Pi", "OMP"}

func (a *App) membersPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).
		TrackScroll(a.scrollFor(PageMembers)).Children(func() {
		ui.Column().Style(contentColumnStyle()).Children(func() {
			ui.Column().Style(contentInner, s.Gap(16)).Children(func() {
				a.configNotices()
				a.levelGrid()
				a.levelEditor()
				a.employeeSection()
			})
		})
	})
}

// configNotices shows the two configuration states that need a warning: a
// global file that could not be read, and a failed automatic write with a
// retry. Both stay on the page until they are fixed; neither is a toast.
func (a *App) configNotices() {
	ui.Show(func() bool { return a.cfgErr.Get() != "" }, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(8),
			s.Align(s.Center), s.Background(dangerBG),
		).Children(func() {
			ui.Icon(iconWarning).Style(s.Width(13), s.Height(13), s.TextColor(dangerFg))
			ui.Text(func() string { return a.cfgErr.Get() }).
				Style(captionStyle, s.TextColor(dangerFg), s.Grow(1), s.LineHeight(1.45)).
				Tooltip(detailTooltip(a.cfgErr, a.cfgErrDetail))
		})
	})
	ui.Show(func() bool { return a.saveErr.Get() != "" }, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(8),
			s.Align(s.Center), s.Background(dangerBG),
		).Children(func() {
			ui.Icon(iconError).Style(s.Width(13), s.Height(13), s.TextColor(dangerFg), s.NoShrink(true))
			ui.Text(func() string { return a.saveErr.Get() }).
				Style(captionStyle, s.TextColor(dangerFg), s.Grow(1), s.LineHeight(1.45)).
				Tooltip(detailTooltip(a.saveErr, a.saveErrDetail))
			ui.Button("重试").Style(compactButton).OnClick(a.retrySave)
		})
	})
}

// levelGrid is the master: four cards, one row on a desktop window and a
// 2×2 grid on a narrow one. Clicking a card only selects the level.
func (a *App) levelGrid() {
	size := ui.Current().Size()
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("等级梯队").Style(quickStartTitle)
			ui.Text("4 级 · 按序降级").Style(quickStartHint)
			ui.Spacer()
			ui.Show(func() bool { return a.levelProblemTotal() > 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("⚠ %d 处待修正", a.levelProblemTotal())
				}).Style(s.FontSize(10.5), s.TextColor(dangerFg), s.NoShrink(true))
			})
		})
		ui.DynamicOn(func() bool {
			return size.Get().Width >= 860
		}, func(wide bool) {
			if wide {
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
					for _, level := range a.levels {
						a.levelCardView(level)
					}
				})
				return
			}
			for start := 0; start < len(a.levels); start += 2 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
					for i := start; i < start+2 && i < len(a.levels); i++ {
						a.levelCardView(a.levels[i])
					}
				})
			}
		})
	})
}

// levelCardKey is what one level card shows. The card is rebuilt from this
// comparable value, so its build reads no signal: selection, validation and
// the primary candidate all change it.
type levelCardKey struct {
	on       bool
	problems int
	count    int
	agent    string
	model    string
	effort   string
}

func (a *App) levelCardKeyNow(level *levelState) levelCardKey {
	rows := level.rows.Get()
	k := levelCardKey{
		on:       a.levelTab.Get() == levelTabIndex(level.name),
		problems: a.levelProblemCount(level.name),
		count:    len(rows),
	}
	if len(rows) > 0 {
		k.agent = rows[0].agent.Get()
		k.model = modelLabel(rows[0].model.Get())
		k.effort = effortLabel(currentEffortReactive(rows[0]))
	}
	return k
}

func (a *App) levelCardView(level *levelState) {
	ui.DynamicOn(func() levelCardKey { return a.levelCardKeyNow(level) }, func(k levelCardKey) {
		style := levelCardStyle
		switch {
		case k.on && k.problems > 0:
			style = levelCardBad
		case k.on:
			style = levelCardOn
		case k.problems > 0:
			style = s.Of(levelCardStyle, s.BorderColor(dangerFg.Alpha(0.55)))
		}
		card := ui.Column().Style(style, s.Grow(1), s.MinWidth(0))
		card.Label(fmt.Sprintf("%s，%d 个候选", levelShort[level.name], k.count))
		card.OnClick(func() { a.levelTab.Set(levelTabIndex(level.name)) })
		tip := levelScenes[level.name]
		if k.count > 0 && k.model != "" {
			tip += "\n" + k.agent + " · " + k.model
		}
		card.Tooltip(tip)
		card.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Text(levelShort[level.name]).Style(levelName)
				ladder(levelRanks[level.name], 10)
				if level.name == app.DefaultLevel {
					ui.Text("默认").Style(microBadge, s.Background(infoBG), s.TextColor(infoFg))
				}
				ui.Spacer()
				if k.count > 1 {
					ui.Text(fmt.Sprintf("+%d", k.count-1)).Style(microBadge)
				}
				if k.problems > 0 {
					ui.Text(fmt.Sprintf("● %d", k.problems)).Style(
						microBadge, s.Background(dangerBG), s.TextColor(dangerFg),
					)
				}
			})
			ui.Text(levelScenes[level.name]).Style(levelScene)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7), s.MinWidth(0)).Children(func() {
				if k.count == 0 {
					ui.Text("无候选").Style(modelName, s.TextColor(s.Palette.TextMuted))
					return
				}
				agentMark(k.agent, 24)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(k.model).Style(modelName, s.Width(s.Fill))
					ui.Text(k.agent+" · "+k.effort).Style(modelAgent, s.Width(s.Fill))
				})
			})
		})
	})
}

// ladder draws four rising marks; lit says how many read as this level.
func ladder(lit int, height float32) {
	ui.Row().Style(s.Gap(2), s.Align(s.End), s.Height(height+2), s.NoShrink(true)).Children(func() {
		for i := range 4 {
			h := 4 + float32(i)*2
			c := separator
			if i < lit {
				c = s.Palette.Text
			}
			ui.Box().Style(s.Width(3), s.Height(h), s.Radius(1), s.NoShrink(true), s.Background(c))
		}
	})
}

func modelLabel(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "默认"
	}
	return v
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
	ui.Column().Style(levelCardMotion).Children(func() {
		ui.Column().Style(detailCard).Children(func() {
			header := ui.Row().Style(detailHeader)
			header.Label(levelShort[level.name] + "候选链")
			header.Children(func() {
				ui.Text(levelShort[level.name]).Style(detailTitle)
				ladder(levelRanks[level.name], 9)
				if level.name == app.DefaultLevel {
					ui.Text("默认").Style(microBadge, s.Background(infoBG), s.TextColor(infoFg))
				}
				ui.Text(levelScenes[level.name]).Style(levelScene, s.NoShrink(true))
				ui.Spacer()
				ui.Show(func() bool { return a.levelProblemCount(level.name) > 0 }, func() {
					ui.Text(func() string {
						return fmt.Sprintf("%d 处待修正", a.levelProblemCount(level.name))
					}).Style(s.FontSize(10.5), s.TextColor(dangerFg), s.NoShrink(true))
				})
				add := ui.Button("").Label("添加备选").Style(compactButton)
				add.OnClick(func() { a.addCandidate(level) })
				add.Children(func() {
					ui.Icon(iconPlus).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.NoShrink(true))
					ui.Text("添加备选").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent), s.NoWrap(true))
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
			ui.Column().Style(s.Width(s.Fill), s.Direction(s.Vertical)).Children(func() {
				ui.For(level.rows, func(c *candidateState) int { return c.id }, func(c *candidateState) {
					a.candidateRow(level, c)
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
				})
			})
		})
	})
}

// candidateLayout is the row's responsive shape: one key change rebuilds the
// control set for the width it has.
type candidateLayout struct {
	narrow bool
	wide   bool
}

// candidateRowKey is where this row sits and how many rows share the level.
// A reorder or a delete changes it, and the row's labels and actions follow
// without being rebuilt from a stale index.
type candidateRowKey struct {
	index int
	count int
}

func (a *App) candidateRow(level *levelState, c *candidateState) {
	size := ui.Current().Size()
	wrap := ui.Column().Style(s.Width(s.Fill), s.Direction(s.Vertical), s.Dynamic(func() s.Attr {
		if a.dragSource.Get() == c.id {
			return s.Opacity(0.45)
		}
		return s.Opacity(1)
	}))
	wrap.Label(func() string {
		return fmt.Sprintf("候选组 %d", a.indexOf(level, c.id)+1)
	})
	wrap.ContextMenu(func(m *ui.Menu) {
		a.candidateMenu(m, level, c)
	})
	wrap.OnDragMove(func(src dragCandidate, at ui.Point) {
		if src.Level != level.name || src.ID == c.id {
			return
		}
		r := wrap.Bounds()
		a.dropMark.Set(dropMark{
			Level: level.name, ID: c.id,
			After: at.Y > r.Y+r.H/2, Set: true,
		})
	})
	wrap.OnDragOver(func(src dragCandidate, over bool) {
		if over || src.Level != level.name {
			return
		}
		if m := a.dropMark.Peek(); m.Set && m.Level == level.name && m.ID == c.id {
			a.dropMark.Set(dropMark{})
		}
	})
	wrap.OnDrop(func(src dragCandidate, at ui.Point) {
		if src.Level != level.name {
			return
		}
		r := wrap.Bounds()
		a.moveRelative(level, src.ID, c.id, at.Y > r.Y+r.H/2)
		a.clearDrag()
	})
	wrap.Children(func() {
		ui.Show(func() bool { return a.dropSide(level, c, false) }, func() { insertLine(true) })
		ui.DynamicOn(func() candidateRowKey {
			return candidateRowKey{index: a.indexOf(level, c.id), count: len(level.rows.Get())}
		}, func(k candidateRowKey) {
			ui.DynamicOn(func() candidateLayout {
				w := size.Get().Width
				return candidateLayout{narrow: w < 860, wide: w >= 1100}
			}, func(layout candidateLayout) {
				row := ui.Row().Style(candidateRowStyle)
				row.ContextMenu(func(m *ui.Menu) { a.candidateMenu(m, level, c) })
				row.Children(func() {
					ui.Row().Style(positionCol).Children(func() {
						if k.count > 1 {
							handle := ui.Box().Style(
								s.Width(18), s.Height(18), s.Align(s.Center), s.Justify(s.Center),
								s.Radius(4), s.Cursor(s.CursorGrab),
								s.Hover(s.Background(hoverRow)),
							).Drag(dragCandidate{Level: level.name, ID: c.id})
							handle.Label(fmt.Sprintf("拖动候选 %d", k.index+1))
							handle.OnDragging(func(on bool) {
								if !on {
									a.clearDrag()
									return
								}
								a.dragSource.Set(c.id)
								a.dropMark.Set(dropMark{})
							})
							handle.Children(func() {
								ui.Icon(iconReorder).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
							})
						}
						ui.Text(candidatePosition(k.index)).Style(positionText)
					})
					a.agentPopup(c, layout.narrow)
					a.modelCombo(c, layout.narrow, layout.wide, false, "模型", func(m *ui.Menu) { a.candidateMenu(m, level, c) })
					a.effortControl(c, layout.narrow)
					if !layout.narrow {
						a.candidateActions(level, c, k.index, k.count)
					}
				})
			})
			ui.DynamicOn(func() string { return a.problemFor(level.name, c.id) }, func(problem string) {
				if problem == "" {
					return
				}
				ui.Row().Style(noticeRow).Children(func() {
					ui.Icon(iconWarning).Style(s.Width(11), s.Height(11), s.TextColor(dangerFg), s.NoShrink(true))
					ui.Text(problem).Style(s.FontSize(10.5), s.TextColor(dangerFg), s.Grow(1))
				})
			})
			ui.Show(func() bool { return a.agentAvailabilityNotice(c, false) != "" }, func() {
				a.agentAvailabilityRow(c, false)
			})
			ui.Show(func() bool { return a.catalogNotice(c) != "" }, func() {
				a.catalogNoticeRow(c)
			})
		})
		ui.Show(func() bool { return a.dropSide(level, c, true) }, func() { insertLine(false) })
	})
}

// candidateMenu is the row's secondary-click actions: move, remove. It is
// built when the menu opens, so it reads the row's place then.
func (a *App) candidateMenu(m *ui.Menu, level *levelState, c *candidateState) {
	index := a.indexOfPeek(level, c.id)
	count := len(level.rows.Peek())
	m.Item("上移").Disabled(index == 0).OnClick(func() { a.moveCandidate(level, c.id, -1) })
	m.Item("下移").Disabled(index == count-1).OnClick(func() { a.moveCandidate(level, c.id, 1) })
	m.Separator()
	m.Item("删除").Danger().Disabled(count <= 1).OnClick(func() { a.removeCandidate(level, c.id) })
}

func candidatePosition(index int) string {
	if index == 0 {
		return "主选 1"
	}
	return fmt.Sprintf("备选 %d", index+1)
}

func insertLine(top bool) {
	style := s.Of(
		s.Position(s.Absolute), s.Left(12), s.Right(12), s.Height(2), s.Radius(1),
		s.Background(s.Palette.Accent), s.ZIndex(2),
	)
	if top {
		style = s.Of(style, s.Top(0))
	} else {
		style = s.Of(style, s.Bottom(0))
	}
	ui.Box().Style(style)
}

func (a *App) candidateActions(level *levelState, c *candidateState, index, count int) {
	ui.Row().Style(actionGroup).Children(func() {
		up := ui.Button("").Label(fmt.Sprintf("候选 %d 上移", index+1)).Style(smallIconBtn)
		up.Disabled(index == 0)
		up.OnClick(func() { a.moveCandidate(level, c.id, -1) })
		up.Children(func() {
			ui.Icon(iconArrowUp).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Text))
		})
		down := ui.Button("").Label(fmt.Sprintf("候选 %d 下移", index+1)).Style(smallIconBtn)
		down.Disabled(index == count-1)
		down.OnClick(func() { a.moveCandidate(level, c.id, 1) })
		down.Children(func() {
			ui.Icon(iconArrowDown).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Text))
		})
		del := ui.Button("").Label(fmt.Sprintf("候选 %d 删除", index+1)).Style(smallIconBtn)
		del.Disabled(count <= 1)
		del.OnClick(func() { a.removeCandidate(level, c.id) })
		del.Children(func() {
			ui.Icon(iconTrash).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Text))
		})
	})
}

// agentPopup is the compact Agent picker: a badge, the name and the up/down
// chevrons, opening the same menu of installed Agents the row always had.
func (a *App) agentPopup(c *candidateState, narrow bool) {
	a.agentPopupLabeled(c, narrow, "Agent")
}

// agentPopupLabeled is agentPopup with a caller-specific accessible name, so
// an employee's Agent control is not confused with a candidate's.
func (a *App) agentPopupLabeled(c *candidateState, narrow bool, label string) {
	style := agentButton
	if narrow {
		style = agentButtonTn
	}
	btn := ui.Row().Style(style)
	btn.Label(func() string { return label + "，" + c.agent.Get() })
	btn.Children(func() {
		ui.DynamicOn(func() string { return c.agent.Get() }, func(name string) {
			agentMark(name, 16)
			ui.Text(name).Style(agentButtonTx)
			ui.Icon(iconChevronUpDown).Style(s.Width(9), s.Height(9), s.TextColor(s.Palette.TextMuted))
		})
	})
	btn.PopoverMenuButton(func(m *ui.Menu) {
		options := a.availableAgentOptions()
		if len(options) == 0 {
			m.Item("未检测到已安装的 Agent").Disabled(true)
			return
		}
		for _, name := range options {
			n := name
			m.Item(n).Icon(menuIconFor(agentBadge(n))).Checked(c.agent.Peek() == n).OnClick(func() {
				c.agent.Set(n)
				if !a.modelKnownFor(n, c.model.Peek()) {
					c.model.Set("")
				}
				a.syncEfforts(c, true)
				a.settleEdit()
			})
		}
	}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.Start}})
}

// modelCombo is the model ComboBox: typing is the value, Enter, blur or a
// menu choice applies and persists once, and the clear button restores the
// CLI's own default.
func (a *App) modelCombo(c *candidateState, narrow, wide, flex bool, label string, menu func(*ui.Menu)) {
	focused := ui.NewSignal(false)
	var frameStyle s.Attr
	switch {
	case flex && narrow:
		// Candidate and employee controls share one row even at 760: the model
		// takes what is left, never enough to push the effort button out.
		frameStyle = s.Of(fieldBox, s.Grow(1), s.MinWidth(130))
	case flex:
		frameStyle = s.Of(fieldBox, s.Grow(1), s.MinWidth(160))
	case narrow:
		frameStyle = s.Of(fieldBox, s.Grow(1), s.MinWidth(140))
	default:
		// Fill the remaining row width so long provider/model IDs stay legible
		// while still shrinking cleanly when a model lists 7 effort segments.
		frameStyle = s.Of(fieldBox, s.Grow(1), s.MinWidth(150))
	}
	_ = wide

	var focusInput func()
	box := ui.Box().Style(frameStyle, s.Dynamic(func() s.Attr {
		if focused.Get() {
			return s.BorderColor(s.Palette.Accent)
		}
		return s.BorderColor(s.Palette.Border)
	}))
	box.OnClick(func() {
		if focusInput != nil {
			focusInput()
		}
	})
	box.Children(func() {
		cb := ui.ComboboxBase(c.model)
		input := cb.Input
		input.Placeholder("默认").Label(label).Style(modelField)
		if menu != nil {
			// The text field would otherwise swallow a secondary click on
			// the widest cell of the row; it opens the row's own menu.
			input.ContextMenu(menu)
		}
		input.OnFocus(func(on bool) {
			focused.Set(on)
			if !on {
				cb.Close()
				a.syncEfforts(c, true)
				a.settleEdit()
			}
		})
		input.OnSubmit(func() {
			a.syncEfforts(c, true)
			a.settleEdit()
		})
		input.OnChange(a.emitState)
		focusInput = func() { input.Focus() }
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(1), s.NoShrink(true),
		).Children(func() {
			ui.Show(func() bool { return c.model.Get() != "" }, func() {
				clear := ui.Button("").Label("恢复默认模型").Style(fieldIconButton).KeepFocus().
					OnClick(func() {
						c.model.Set("")
						a.syncEfforts(c, true)
						a.settleEdit()
					})
				clear.Children(func() {
					ui.Text("×").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				})
			})
			arrow := ui.Button("").Label("选择模型").Style(fieldIconButton).KeepFocus().
				OnClick(func() {
					if cb.Open() {
						cb.Close()
						return
					}
					input.Focus()
					cb.SetOpen(true)
				})
			arrow.Children(func() {
				ui.Icon(iconChevronDown).Style(s.Width(9), s.Height(9), s.TextColor(s.Palette.TextMuted))
			})
		})
		cb.Popup(func(panel ui.Element) {
			panel.Style(comboPanel)
			ui.DynamicOn(func() modelMenuKey {
				return modelMenuKey{agent: c.agent.Get(), filter: cb.Filter(), revision: a.modelsRev.Get()}
			}, func(key modelMenuKey) {
				for _, choice := range a.modelChoices(key.agent, key.filter) {
					item := cb.Item(choice.value).Style(comboItem).Children(func() {
						ui.Box().Style(s.Width(12), s.Height(12), s.NoShrink(true)).Children(func() {
							ui.Show(func() bool { return c.model.Get() == choice.value }, func() {
								ui.Icon(iconCheckmark).Style(s.Width(11), s.Height(11))
							})
						})
						ui.Image(modelBadge(choice.value)).Style(s.Width(15), s.Height(15), s.NoShrink(true))
						ui.Text(choice.label).Style(s.FontSize(12), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
					})
					item.OnClick(func() {
						c.model.Set(choice.value)
						a.syncEfforts(c, true)
						a.settleEdit()
					})
				}
			})
		}, ui.Placement{Align: s.Start, Offset: 4})
	})
}

// effortControl is the segmented control on a desktop window and a compact
// pop-up on a narrow one, where six segments would not fit beside the model.
func (a *App) effortControl(c *candidateState, narrow bool) {
	a.effortControlLabeled(c, narrow, "思考强度")
}

func (a *App) effortControlLabeled(c *candidateState, narrow bool, label string) {
	if narrow {
		a.effortPopup(c, label)
		return
	}
	a.effortSegments(c, label)
}

func (a *App) effortSegments(c *candidateState, labelPrefix string) {
	ui.DynamicOn(func() string { return strings.Join(c.efforts.Get(), "\x00") }, func(_ string) {
		choices := c.efforts.Peek()
		if len(choices) == 0 {
			choices = []string{"none"}
		}
		parts := ui.SegmentedBase(c.effort)
		parts.Group.Label(labelPrefix).Style(effortTrack)
		parts.Group.OnChange(func() {
			c.invalidEffort.Set("")
			a.settleEdit()
		})
		parts.Group.Children(func() {
			for _, value := range choices {
				text := effortLabel(value)
				seg := parts.Segment()
				seg.Style(effortSegment)
				seg.Label(labelPrefix + "，" + text)
				seg.Children(func() {
					ui.Text(text).Style(effortText)
				})
			}
		})
	})
}

// effortPopup is the narrow candidate and employee control: a small button
// that opens the same effort levels as a menu.
func (a *App) effortPopup(c *candidateState, labelPrefix string) {
	label := func() string {
		if labelPrefix != "" {
			return labelPrefix + "，" + effortLabel(currentEffortReactive(c))
		}
		return "思考强度，" + effortLabel(currentEffortReactive(c))
	}
	btn := ui.Button("").Style(effortPopupStyle)
	btn.Label(label)
	btn.Children(func() {
		ui.Text(func() string { return effortLabel(currentEffortReactive(c)) }).Style(effortText)
		ui.Icon(iconChevronUpDown).Style(s.Width(9), s.Height(9), s.TextColor(s.Palette.TextMuted))
	})
	btn.PopoverMenuButton(func(m *ui.Menu) {
		for i, value := range c.efforts.Peek() {
			i, value := i, value
			m.Item(effortLabel(value)).Checked(c.effort.Peek() == i).OnClick(func() {
				c.invalidEffort.Set("")
				c.effort.Set(i)
				a.settleEdit()
			})
		}
	}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
}

// employeeSection is the custom-employee list: the built-in artist first,
// then user-added employees in configuration order. A summary row expands
// its editor in place; there is no drawer or scrim.
func (a *App) employeeSection() {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("自定义员工").Style(quickStartTitle)
			ui.Text("含内置画师；默认不用，负责人按描述或用户点名引入").Style(quickStartHint, s.SingleLine(true))
			ui.Spacer()
			ui.Show(func() bool { return a.employeeProblemTotal() > 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d 处待修正", a.employeeProblemTotal())
				}).Style(s.FontSize(10.5), s.TextColor(dangerFg), s.NoShrink(true))
			})
			add := ui.Button("").Label("添加员工").Style(compactButton)
			add.OnClick(a.addEmployee)
			add.Children(func() {
				ui.Icon(iconPlus).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.NoShrink(true))
				ui.Text("添加员工").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent), s.NoWrap(true))
			})
		})
		ui.Show(func() bool { return app.EmployeeProblem(a.problems(), -1) != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 2), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(11), s.Height(11), s.TextColor(dangerFg), s.NoShrink(true))
				ui.Text(func() string { return app.EmployeeProblem(a.problems(), -1) }).
					Style(s.FontSize(10.5), s.TextColor(dangerFg), s.Grow(1))
			})
		})
		ui.For(a.employees, func(st *employeeState) int { return st.id }, func(st *employeeState) {
			a.employeeRowView(st)
		})
	})
}

func (a *App) employeeRowView(st *employeeState) {
	ui.Column().Style(employeeRow).Children(func() {
		summary := ui.Row().Style(employeeSummary)
		summary.Label(func() string { return "编辑员工，" + employeeDisplayName(st) })
		summary.OnClick(func() { a.toggleEmployee(st) })
		summary.Children(func() {
			employeeAvatar(st, 30)
			ui.Column().Style(employeeIdentity).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.MinWidth(0)).Children(func() {
					ui.Text(func() string { return employeeDisplayName(st) }).
						Style(employeeName, s.Shrink(1), s.MinWidth(0))
					ui.Show(func() bool { return st.builtin.Get() != "" }, func() {
						ui.Text("内置").Style(microBadge, s.Background(infoBG), s.TextColor(infoFg))
					})
					ui.Spacer()
				})
				ui.Text(func() string { return employeeDescription(st) }).Style(employeeDesc, s.Width(s.Fill))
			})
			ui.Column().Style(employeeMeta).Children(func() {
				ui.DynamicOn(func() string { return st.cand.agent.Get() }, func(agent string) {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.MinWidth(0)).Children(func() {
						agentMark(agent, 14)
						ui.Text(agent).Style(agentButtonTx, s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						ui.Text(func() string { return effortLabel(currentEffortReactive(st.cand)) }).
							Style(microBadge)
					})
				})
				ui.Text(func() string { return modelLabel(st.cand.model.Get()) }).
					Style(employeeDesc, s.Width(s.Fill))
			})
			ui.Show(func() bool { return a.employeeProblemCount(st) > 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("● %d", a.employeeProblemCount(st))
				}).Style(microBadge, s.Background(dangerBG), s.TextColor(dangerFg))
			})
		})
		ui.Show(func() bool { return st.open.Get() }, func() {
			a.employeeEditorView(st)
		})
	})
}

// employeeDisplayName and employeeDescription read with Get: every caller is
// a summary or accessible-label binding, so an edit must update the row at
// once instead of waiting for an unrelated signal to repaint it.
func employeeDisplayName(st *employeeState) string {
	name := strings.TrimSpace(st.name.Get())
	if name == "" {
		return "未命名"
	}
	return name
}

func employeeDescription(st *employeeState) string {
	description := strings.TrimSpace(st.description.Get())
	if description == "" {
		return "未填写使用场景"
	}
	return description
}

func employeeAvatar(st *employeeState, size float32) {
	ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(7), s.Background(insetBG),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	).Children(func() {
		isArtist := st.builtin.Peek() == app.BuiltinArtist
		if isArtist {
			ui.Icon(iconBrush).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(func() string {
			runes := []rune(strings.TrimSpace(st.name.Get()))
			if len(runes) == 0 {
				return "?"
			}
			return strings.ToUpper(string(runes[0]))
		}).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	})
}

type employeeLayout struct {
	narrow bool
	wide   bool
}

func (a *App) employeeEditorView(st *employeeState) {
	ui.Column().Style(employeeEditor).Children(func() {
		a.employeeTextField(st, "名称", "员工名称", "name", st.name)
		a.employeeTextField(st, "使用场景", "什么时候需要这名员工", "description", st.description)
		size := ui.Current().Size()
		ui.DynamicOn(func() employeeLayout {
			w := size.Get().Width
			return employeeLayout{narrow: w < 860, wide: w >= 1100}
		}, func(layout employeeLayout) {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				a.agentPopupLabeled(st.cand, layout.narrow, "员工 Agent")
				a.modelCombo(st.cand, layout.narrow, layout.wide, true, "员工模型", nil)
				a.effortControlLabeled(st.cand, layout.narrow, "员工思考强度")
			})
		})
		ui.Show(func() bool { return a.employeeControlProblem(st) != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(11), s.Height(11), s.TextColor(dangerFg), s.NoShrink(true))
				ui.Text(func() string { return a.employeeControlProblem(st) }).
					Style(s.FontSize(10.5), s.TextColor(dangerFg), s.Grow(1))
			})
		})
		ui.Show(func() bool { return a.agentAvailabilityNotice(st.cand, true) != "" }, func() {
			a.agentAvailabilityRow(st.cand, true)
		})
		ui.Show(func() bool { return a.catalogNotice(st.cand) != "" }, func() {
			a.catalogNoticeRowIn(st.cand, true)
		})
		ui.Show(func() bool { return st.builtin.Get() == "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				del := ui.Button("").Label(func() string { return "删除员工 " + employeeDisplayName(st) }).
					Style(employeeDeleteButton)
				del.Tooltip("删除员工，可用 ⌘Z 撤销")
				del.OnClick(func() { a.removeEmployee(st) })
				del.Children(func() {
					ui.Icon(iconTrash).Style(s.Width(11), s.Height(11), s.TextColor(dangerFg), s.NoShrink(true))
					ui.Text("删除").Style(s.FontSize(11), s.TextColor(dangerFg), s.NoWrap(true))
				})
			})
		})
	})
}

func (a *App) employeeTextField(st *employeeState, label, placeholder, field string, value *ui.Signal[string]) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.Text(label).Style(employeeLabel)
		input := ui.TextInputBase(value)
		input.Placeholder(placeholder).Label(label)
		input.Style(employeeField)
		input.OnChange(a.emitState)
		input.OnSubmit(func() { a.commitEmployeeText(st) })
		input.OnFocus(func(on bool) {
			if !on {
				a.commitEmployeeText(st)
			}
		})
		ui.Show(func() bool { return a.employeeFieldProblem(st, field) != "" }, func() {
			ui.Text(func() string { return a.employeeFieldProblem(st, field) }).
				Style(s.FontSize(10.5), s.TextColor(dangerFg))
		})
	})
}

// agentAvailabilityNotice explains an Agent that detection did not find on
// this machine, in the place the candidate would start it. It is a warning,
// not a validation problem: the configuration can still be saved.
func (a *App) agentAvailabilityNotice(c *candidateState, employee bool) string {
	if c == nil {
		return ""
	}
	rep := a.report.Get()
	if rep.GeneratedAt.IsZero() {
		return ""
	}
	agent := c.agent.Get()
	id := app.AgentID(agent)
	if _, ok := rep.Agent(id); !ok {
		return ""
	}
	st := a.agentByID(id)
	if st == nil {
		return ""
	}
	ar := st.report.Get()
	if ar.Installed {
		return ""
	}
	name := ar.Name
	if name == "" {
		name = app.AgentLabel(id)
	}
	if employee {
		return fmt.Sprintf("未检测到 %s CLI；这名员工启动时会失败。", name)
	}
	return fmt.Sprintf("未检测到 %s CLI；这个候选启动时会失败。", name)
}

func (a *App) agentAvailabilityRow(c *candidateState, employee bool) {
	left := float32(64)
	if employee {
		left = 0
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(0, 12, 5, left), s.Gap(6), s.Align(s.Center),
	).Children(func() {
		ui.Icon(iconWarning).Style(s.Width(11), s.Height(11), s.TextColor(warningFg), s.NoShrink(true))
		ui.Text(func() string { return a.agentAvailabilityNotice(c, employee) }).Style(
			s.FontSize(10.5), s.TextColor(warningFg), s.Grow(1), s.LineHeight(1.45),
		)
	})
}

func (a *App) catalogNoticeRow(c *candidateState) {
	a.catalogNoticeRowIn(c, false)
}

func (a *App) catalogNoticeRowIn(c *candidateState, employee bool) {
	left := float32(64)
	if employee {
		left = 0
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(0, 12, 5, left), s.Gap(6), s.Align(s.Center),
	).Children(func() {
		ui.Icon(iconWarning).Style(
			s.Width(11), s.Height(11), s.TextColor(warningFg), s.NoShrink(true),
		)
		ui.Text(func() string { return a.catalogNotice(c) }).Style(
			s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.LineHeight(1.45),
		)
		ui.Show(func() bool { return a.catalogCanRefresh(c) }, func() {
			ui.Button("重新读取").Style(catalogButton).OnClick(a.refreshModels)
		})
	})
}

// availableAgentOptions is the Agent menu: only Agents detection found on
// this machine. Before the first report lands, availability is unknown, so
// the full list stays; once a report is applied, an empty result means none
// are installed. The current value may still be an Agent that is no longer
// installed: it stays visible with the availability warning.
func (a *App) availableAgentOptions() []string {
	rep := a.report.Peek()
	if rep.GeneratedAt.IsZero() {
		return append([]string(nil), agentOptions...)
	}
	out := make([]string, 0, len(agentOptions))
	for _, name := range agentOptions {
		if ar, ok := rep.Agent(app.AgentID(name)); ok && ar.Installed {
			out = append(out, name)
		}
	}
	return out
}

// dropSide reports whether the dragged candidate would land on this row,
// on the side after says.
func (a *App) dropSide(level *levelState, c *candidateState, after bool) bool {
	m := a.dropMark.Get()
	return m.Set && m.Level == level.name && m.ID == c.id && m.After == after
}

// levelProblemTotal counts the problems in the four level sections, so the
// employee list's own errors do not mark the level ladder.
func (a *App) levelProblemTotal() int {
	problems := a.problems()
	n := 0
	for _, level := range app.LevelNames {
		n += app.LevelProblems(problems, level)
	}
	return n
}

// employeeProblemTotal counts every custom-employee problem, including a
// missing or duplicated built-in artist.
func (a *App) employeeProblemTotal() int {
	n := 0
	for _, problem := range a.problems() {
		if problem.Level == app.EmployeeScope {
			n++
		}
	}
	return n
}

// employeeIndex finds one row's position in the current list. Reading the
// list subscribes the binding that shows its problems.
func (a *App) employeeIndex(st *employeeState) int {
	for i, row := range a.employees.Get() {
		if row == st {
			return i
		}
	}
	return -1
}

func (a *App) employeeProblemCount(st *employeeState) int {
	index := a.employeeIndex(st)
	n := 0
	for _, problem := range a.problems() {
		if problem.Level == app.EmployeeScope && problem.Candidate == index {
			n++
		}
	}
	return n
}

func (a *App) employeeFieldProblem(st *employeeState, field string) string {
	return app.EmployeeFieldProblem(a.problems(), a.employeeIndex(st), field)
}

// employeeControlProblem is the inline message for the Agent, model and
// effort controls, the same place a candidate row shows its problem.
func (a *App) employeeControlProblem(st *employeeState) string {
	index := a.employeeIndex(st)
	for _, problem := range a.problems() {
		if problem.Level != app.EmployeeScope || problem.Candidate != index {
			continue
		}
		switch problem.Field {
		case "agent", "effort", "builtin":
			return problem.Message
		}
	}
	return ""
}

func (a *App) level(name string) *levelState {
	for _, l := range a.levels {
		if l.name == name {
			return l
		}
	}
	return nil
}

// levelTabName is the level the detail card shows.
func (a *App) levelTabName() string {
	index := a.levelTab.Get()
	if index < 0 || index >= len(app.LevelNames) {
		return app.DefaultLevel
	}
	return app.LevelNames[index]
}

// indexOfPeek is indexOf without subscribing, for a row being built.
func (a *App) indexOfPeek(level *levelState, id int) int {
	for i, row := range level.rows.Peek() {
		if row.id == id {
			return i
		}
	}
	return -1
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
// card's red border, red count and the detail header.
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
