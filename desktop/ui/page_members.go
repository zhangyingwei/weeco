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

// segmentOn is the raised pill of a chosen segment: white in light mode,
// a lighter gray in dark mode, as a Mac segmented control's.
var segmentOn = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#3A3A3C"))

// dropBorder marks the card a dragged candidate is over, while the solid
// bar inside its edge marks which side it will land on.
var dropBorder = s.LightDark(s.RGBA(0, 122, 255, 0.4), s.RGBA(10, 132, 255, 0.5))

// metaFg is for the small counts and keys inside chips, where TextMuted is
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
	keyChipBox = s.Of(
		s.Padding(2, 6), s.Radius(4), s.Background(hoverRow),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
	keyChipText = s.Of(s.FontSize(11), s.Font(monoFamily()), s.TextColor(metaFg))
)

var agentOptions = []string{"Claude", "Codex", "Pi", "OMP"}

var modelsByAgent = map[string][]string{
	"Claude": {"claude-opus-4-5", "claude-sonnet-4-5", "claude-haiku-4-5"},
	"Codex":  {"gpt-5.2", "gpt-5.2-codex"},
	"Pi":     {"claude-sonnet-4-5", "gpt-5.2"},
	"OMP":    {"omp-default"},
}

func modelOptions(agent string) []string {
	out := []string{"CLI 默认模型"}
	return append(out, modelsByAgent[agent]...)
}

func (a *App) membersPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner, s.Gap(22)).Children(func() {
				ui.Column().Style(s.Gap(14)).Children(func() {
					a.configNotices()
					a.levelTabs()
					a.levelEditor()
				})
				a.artistCard()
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
// many candidates it has, and whether any of them has a problem. One level
// is shown at a time so its candidates get the full width.
func (a *App) levelTabs() {
	parts := ui.SegmentedBase(a.levelTab)
	parts.Group.Label("成员等级").Style(segmentTrack, s.Width(s.Fill), s.MaxWidth(520))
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
	seg.Tooltip(func() string {
		text := fmt.Sprintf("%d 个候选", len(level.rows.Get()))
		if n := a.levelProblemCount(name); n > 0 {
			text += fmt.Sprintf("，%d 个问题", n)
		}
		return levelNames[name] + "：" + text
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
			ui.Box().Style(keyChipBox).Tooltip("命令行 --level " + level.name).Children(func() {
				ui.Text(level.name).Style(keyChipText)
			})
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
			return app.LevelDescriptions[level.name] + "。按顺序尝试，第一个失败时自动切换到下一个。"
		}).Style(secondaryStyle, s.LineHeight(1.45))

		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.For(level.rows, func(c *candidateState) int { return c.id }, func(c *candidateState) {
				a.candidateCard(level, c)
			})
		})
		a.addCandidateButton(level)
	})
}

// candidateCard is one candidate. The first line names the attempt (agent and
// model), the second sets how hard it thinks and changes its priority. The
// number badge is the priority; dragging the handle reorders the card.
func (a *App) candidateCard(level *levelState, c *candidateState) {
	index := func() int { return a.indexOf(level, c.id) }
	card := ui.Column().Style(
		s.Width(s.Fill), s.Padding(12, 14), s.Radius(10), s.Gap(9),
		s.Background(s.Palette.Background),
		s.Dynamic(func() s.Attr { return a.candidateCardLook(level, c) }),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			a.candidateHandle(level, c, index)
			ui.Select(c.agent, agentOptions).Label("Agent").Style(fieldStyle, s.Width(118))
			modelField(c)

			remove := iconButton("删除候选", iconTrash, func() { a.removeCandidate(level, c.id) }).
				Label(func() string { return fmt.Sprintf("删除候选 %d", index()+1) }).
				Disabled(func() bool { return len(level.rows.Get()) <= 1 })
			remove.Style(s.Width(26), s.Height(26))
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(0, 0, 0, 50)).Children(func() {
			ui.Text("思考强度").Style(captionStyle)
			effort := ui.SegmentedBase(c.effort)
			effort.Group.Label("思考强度").Style(segmentTrack, s.Width(180)).Children(func() {
				for _, label := range []string{"无", "低", "中", "高"} {
					seg := effort.Segment().Style(segmentItem, s.Width(0), s.Grow(1), s.MaxLines(1)).
						Children(func() { ui.Text(label).Style(segmentText) })
					seg.Label(label)
				}
			})
			ui.Spacer()
			ui.Show(func() bool { return index() == 0 }, func() {
				badge("首选", tone{fg: infoFg, bg: infoBG})
			})
			up := iconButton("上移", iconUp, func() { a.moveCandidate(level, c.id, -1) }).
				Label(func() string { return fmt.Sprintf("上移候选 %d", index()+1) }).
				Disabled(func() bool { return index() == 0 })
			up.Style(s.Width(24), s.Height(24))
			down := iconButton("下移", iconDown, func() { a.moveCandidate(level, c.id, 1) }).
				Label(func() string { return fmt.Sprintf("下移候选 %d", index()+1) }).
				Disabled(func() bool { return index() == len(level.rows.Get())-1 })
			down.Style(s.Width(24), s.Height(24))
		})

		ui.Show(func() bool { return a.problemFor(level.name, c.id) != "" }, func() {
			ui.Row().Style(s.Gap(6), s.Padding(0, 0, 0, 50)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.problemFor(level.name, c.id) }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})

		ui.Show(func() bool { return a.dropSide(level, c, false) }, func() {
			dropBar(true)
		})
		ui.Show(func() bool { return a.dropSide(level, c, true) }, func() {
			dropBar(false)
		})
	})

	// The card is also a drop target for the handle it holds. The point is
	// in window coordinates; the half of the card it is in picks the side
	// the candidate lands on.
	card.Label(func() string { return fmt.Sprintf("候选卡片 %d", index()+1) })
	card.OnDragMove(func(src dragCandidate, at ui.Point) {
		if src.Level != level.name || src.ID == c.id {
			return
		}
		r := card.Bounds()
		a.dropMark.Set(dropMark{
			Level: level.name, ID: c.id,
			After: at.Y > r.Y+r.H/2, Set: true,
		})
	})
	card.OnDragOver(func(src dragCandidate, over bool) {
		if over || src.Level != level.name {
			return
		}
		if m := a.dropMark.Peek(); m.Set && m.Level == level.name && m.ID == c.id {
			a.dropMark.Set(dropMark{})
		}
	})
	card.OnDrop(func(src dragCandidate, at ui.Point) {
		if src.Level != level.name {
			return
		}
		r := card.Bounds()
		a.moveRelative(level, src.ID, c.id, at.Y > r.Y+r.H/2)
		a.clearDrag()
	})
}

// candidateHandle is the grip and priority number together: one drag
// target large enough to grab, and the row's place in the fallback order.
func (a *App) candidateHandle(level *levelState, c *candidateState, index func() int) {
	handle := ui.Box().Style(
		s.Width(42), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
		s.Direction(s.Horizontal), s.Gap(6), s.Radius(6),
		s.Cursor(s.CursorGrab), s.Hover(s.Background(hoverRow)),
	).Tooltip("拖动排序").Drag(dragCandidate{Level: level.name, ID: c.id})
	handle.Label(func() string { return fmt.Sprintf("拖动候选 %d", index()+1) })
	handle.OnDragging(func(on bool) {
		if !on {
			a.clearDrag()
			return
		}
		a.dragSource.Set(c.id)
		a.dropMark.Set(dropMark{})
	})
	handle.Children(func() {
		ui.Icon(iconGrip).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
		priority := ui.Box().Style(
			s.Width(22), s.Height(22), s.Radius(999),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				if index() == 0 {
					return s.Background(s.Palette.Accent)
				}
				return s.Background(insetBG)
			}),
		).Label(func() string {
			return fmt.Sprintf("候选 %d", index()+1)
		})
		priority.Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%d", index()+1) }).Style(
				s.FontSize(11), s.FontWeight(s.Semibold),
				s.Dynamic(func() s.Attr {
					if index() == 0 {
						return s.TextColor(s.Palette.AccentText)
					}
					return s.TextColor(s.Palette.TextMuted)
				}),
			)
		})
	})
}

// modelField is the model combobox with the chevron a drop-down has. The
// chevron takes no input, so a click on it still opens the field's
// suggestions; typing a model the list does not know still works.
func modelField(c *candidateState) ui.Element {
	box := ui.Box().Style(s.Grow(1), s.MinWidth(150), s.Direction(s.Horizontal))
	box.Children(func() {
		ui.Combobox(c.model, func() []string { return modelOptions(c.agent.Get()) }).
			Placeholder("CLI 默认模型").
			Label("模型").
			Style(fieldStyle, s.Width(s.Fill), s.Padding(6, 30, 6, 10))
		ui.Icon(iconChevronDown).Style(
			s.Width(10), s.Height(10),
			s.Position(s.Absolute), s.Right(11), s.Top(10),
			s.TextColor(s.Palette.TextMuted),
		).IgnoreInput(true)
	})
	return box
}

func (a *App) candidateCardLook(level *levelState, c *candidateState) s.Attr {
	if m := a.dropMark.Get(); m.Set && m.Level == level.name && m.ID == c.id {
		return s.Of(s.BorderWidth(1), s.BorderColor(dropBorder))
	}
	if a.dragSource.Get() == c.id {
		return s.Of(s.Opacity(0.4), s.BorderWidth(1), s.BorderColor(separator))
	}
	return s.Of(s.BorderWidth(1), s.BorderColor(separator))
}

// dropSide reports whether the dragged candidate would land on this card,
// on the side after says.
func (a *App) dropSide(level *levelState, c *candidateState, after bool) bool {
	m := a.dropMark.Get()
	return m.Set && m.Level == level.name && m.ID == c.id && m.After == after
}

// dropBar is the solid line inside the edge a dragged candidate lands on.
func dropBar(top bool) {
	style := s.Of(
		s.Position(s.Absolute), s.Left(12), s.Right(12), s.Height(2), s.Radius(1),
		s.Background(s.Palette.Accent),
	)
	if top {
		style = s.Of(style, s.Top(-1))
	} else {
		style = s.Of(style, s.Bottom(-1))
	}
	ui.Box().Style(style)
}

func (a *App) addCandidateButton(level *levelState) {
	add := ui.Button("").Label("添加候选").
		Style(s.Width(s.Fill), s.Height(34), s.Radius(8), s.FontSize(12),
			s.Background(s.Transparent), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(separator),
			s.Hover(s.Background(hoverRow))).
		OnClick(func() { a.addCandidate(level) })
	add.Children(func() {
		ui.Icon(iconPlus).Style(s.Width(13), s.Height(13))
		ui.Text("添加候选").Style(s.NoWrap(true))
	})
}

func (a *App) artistCard() {
	ui.Column().Style(s.Gap(10)).Children(func() {
		sectionTitle("内置员工", "固定使用 Codex 与 CLI 默认模型，不随等级变化。")
		ui.Column().Style(cardStyle).Children(func() {
			row(func() {
				ui.Box().Style(
					s.Width(34), s.Height(34), s.Radius(9), s.Background(insetBG),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(iconPalette).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.TextMuted))
				})
				ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
					row(func() {
						ui.Text("画师").Style(sectionStyle)
						badge("内置", tone{fg: mutedFg, bg: mutedBG})
					})
					ui.Text("Codex · CLI 默认模型 · 强度 无").Style(secondaryStyle)
				})
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(iconLock).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
					ui.Text("只读").Style(captionStyle)
				})
			})
			ui.Text("需要生成图片时运行 weeco start --role artist；画师不接受 --level、--model 或非 codex 的 --agent。").
				Style(captionStyle, s.LineHeight(1.45))
		})
	})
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
