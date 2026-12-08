package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// levelNames is the human name of each level; levelShort names them in the
// tabs, where the control already says they are members.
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
	rowLabel          = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text), s.NoShrink(true))
	rowValue          = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.MaxLines(1))
	sectionHeaderText = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Start))
	modelField        = s.Of(
		s.Height(44), s.Grow(1), s.MinWidth(120), s.Padding(0, 35, 0, 0),
		s.Background(s.Transparent), s.BorderWidth(0), s.Radius(0),
		s.TextAlign(s.End), s.FontSize(13), s.TextColor(s.Palette.Text),
	)
	addRow = s.Of(
		s.Width(s.Fill), s.Height(40), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(s.Start), s.Padding(0, 16), s.Gap(8), s.Radius(8),
		s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(hoverRow)),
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

func modelOptions(agent string) []string {
	out := []string{"默认"}
	return append(out, modelsByAgent[agent]...)
}

// segmentOn is the raised pill of a chosen segment: white in light mode,
// a lighter gray in dark mode, as a Mac segmented control's.
var segmentOn = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#3A3A3C"))

// metaFg is for the small counts inside the level tabs, where TextMuted is
// a little too low in contrast at 11px.
var metaFg = s.LightDark(s.Hex("#5F5F64"), s.Hex("#C7C7CC"))

var (
	segmentTrack = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Stretch), s.Padding(2), s.Gap(2),
		s.Radius(9), s.NoShrink(true),
		s.Background(insetBG), s.BorderWidth(1), s.BorderColor(separator),
	)
	segmentItem = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Padding(5, 9), s.Radius(7), s.NoShrink(true),
		s.Hover(s.Background(hoverRow)),
		s.Checked(
			s.Background(segmentOn),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.16)}),
		),
	)
	segmentText  = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
	segmentCount = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(metaFg))
	countPill    = s.Of(
		s.MinWidth(18), s.Height(17), s.Padding(0, 5), s.Radius(5),
		s.Background(hoverRow), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
)

func (a *App) membersPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner, s.Gap(22)).Children(func() {
				ui.Column().Style(s.Gap(14)).Children(func() {
					a.configNotices()
					ui.Column().Style(s.Gap(6)).Children(func() {
						ui.Text("等级成员").Style(sectionHeaderText)
						a.levelTabs()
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
// the page starts with the level tabs.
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

// levelTabs picks the level being edited and summarizes every level: how
// many candidates it has, and whether any of them has a problem.
func (a *App) levelTabs() {
	parts := ui.SegmentedBase(a.levelTab)
	parts.Group.Label("等级成员").Style(segmentTrack, s.Width(s.Fill), s.MaxWidth(520))
	parts.Group.Children(func() {
		for _, name := range app.LevelNames {
			a.levelTabSegment(parts.Segment(), name)
		}
	})
}

func (a *App) levelTabSegment(seg ui.Element, name string) {
	level := a.level(name)
	seg.Style(segmentItem, s.Width(0), s.Grow(1), s.MaxLines(1))
	seg.Label(func() string {
		text := fmt.Sprintf("%s，%d 个候选", levelShort[name], len(level.rows.Get()))
		if n := a.levelProblemCount(name); n > 0 {
			text += fmt.Sprintf("，%d 个问题", n)
		}
		return text
	})
	seg.Children(func() {
		ui.Text(levelShort[name]).Style(segmentText)
		ui.Box().Style(countPill).Children(func() {
			ui.Text(func() string { return fmt.Sprint(len(level.rows.Get())) }).Style(segmentCount)
		})
		ui.Show(func() bool { return a.levelProblemCount(name) > 0 }, func() {
			ui.Icon(iconWarning).Style(s.Width(11), s.Height(11), s.TextColor(dangerFg))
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
	ui.Column().Style(pageEnter, s.Gap(10)).Children(func() {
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
		ui.Text(func() string {
			return app.LevelDescriptions[level.name] + "。按顺序尝试，失败后自动切换。"
		}).Style(secondaryStyle, s.LineHeight(1.45))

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
					s.Radius(6), s.Cursor(s.CursorGrab), s.Hover(s.Background(hoverRow)),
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

				more := ui.Button("").Label(func() string {
					return fmt.Sprintf("候选 %d 操作", index()+1)
				}).Style(
					s.Width(24), s.Height(24), s.Padding(0), s.Radius(6), s.Justify(s.Center),
					s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(hoverRow)),
				)
				more.Children(func() {
					ui.Icon(iconDots).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
				})
				more.PopoverMenuButton(func(m *ui.Menu) {
					m.Item("上移").Disabled(index() == 0).OnClick(func() { a.moveCandidate(level, c.id, -1) })
					m.Item("下移").Disabled(index() == len(level.rows.Peek())-1).OnClick(func() { a.moveCandidate(level, c.id, 1) })
					m.Separator()
					m.Item("删除").Danger().OnClick(func() { a.removeCandidate(level, c.id) })
				}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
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

func (a *App) agentSettingRow(c *candidateState) {
	a.menuRow("Agent", func() string { return c.agent.Get() }, func(m *ui.Menu) {
		for _, name := range agentOptions {
			n := name
			m.Item(n).Checked(c.agent.Peek() == n).OnClick(func() { c.agent.Set(n) })
		}
	})
}

func (a *App) effortRow(c *candidateState) {
	a.menuRow("思考强度", func() string { return effortLabels[c.effort.Get()] }, func(m *ui.Menu) {
		for i, label := range effortLabels {
			idx := i
			m.Item(label).Checked(c.effort.Peek() == idx).OnClick(func() { c.effort.Set(idx) })
		}
	})
}

// modelRow is the one field that is typed rather than chosen: a plain,
// borderless text field in a form row. The suggestions are the known models
// of the chosen Agent, and a model the list does not know still works.
func (a *App) modelRow(c *candidateState) {
	ui.Row().Style(settingsRow).Children(func() {
		label := ui.Text("模型").Style(rowLabel, s.Cursor(s.CursorText))
		field := ui.Combobox(c.model, func() []string { return modelOptions(c.agent.Get()) }).
			Placeholder("默认").
			Label("模型").
			Style(modelField)
		label.OnClick(func() { field.Focus() })
	})
}

// menuRow is a Settings-style value row: a label, its value, and a chevron,
// opening a menu of choices with a check mark on the current one.
func (a *App) menuRow(label string, value func() string, build func(*ui.Menu)) {
	row := ui.Row().Style(settingsRow)
	row.Label(func() string { return label + "，" + value() })
	row.Children(func() {
		ui.Text(label).Style(rowLabel)
		ui.Spacer()
		ui.Text(value).Style(rowValue)
		ui.Icon(iconChevronRight).Style(
			s.Width(11), s.Height(11), s.NoShrink(true), s.TextColor(s.Palette.TextMuted),
		)
	})
	row.PopoverMenuButton(build, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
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
					s.Width(32), s.Height(32), s.Radius(8), s.Background(insetBG),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(iconPalette).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
				})
				ui.Text("画师").Style(s.FontSize(15), s.FontWeight(s.Semibold))
			})
			settingsSeparator()
			a.agentSettingRow(a.artist)
			settingsSeparator()
			a.modelRow(a.artist)
			settingsSeparator()
			a.effortRow(a.artist)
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
// tab summary and the panel's problem badge.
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
