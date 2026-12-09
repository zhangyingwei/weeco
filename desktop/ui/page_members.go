package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// levelNames is the human name of each level; levelShort is the two-character
// form the picker and the level row use, where space is tight.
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

// levelDescriptions is the standard of each level, from the team model:
// what kind of task it fits. It sits under the segments, so the names alone
// are not the only signal of what a level means.
var levelDescriptions = map[string]string{
	"senior": "高级：需求不全、跨模块、根因不明、方案设计或高风险任务。",
	"mid":    "常规：需求明确、改动局限在一个模块或接口。",
	"junior": "轻量：机械、单文件、规则明确。",
	"temp":   "临时：一次性信息或动作，没有可复用交付物。",
}

const defaultLevelNote = "未指定等级时使用常规。"

// The candidate editor is a grouped list, as Settings is: a small section
// header with an action menu, then one inset group of 52pt rows.
var (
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
	// pop-up button, so the model's choices look like every other menu. The
	// width leaves room for full "model · provider" labels, which run far
	// longer than CLI aliases.
	comboPanel = s.Of(
		s.Padding(4), s.Radius(8), s.MinWidth(200), s.MaxWidth(440), s.MaxHeight(360),
		s.Overflow(s.Scroll),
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
		settingsRow, s.Background(s.Transparent), s.BorderWidth(0),
		s.Justify(s.Start),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	// catalogRefreshButton is the small retry link beside a catalog error,
	// in the toolbar or under a candidate group.
	catalogRefreshButton = s.Of(
		s.Height(22), s.Padding(0, 8), s.Radius(5), s.Background(s.Transparent),
		s.BorderWidth(0), s.FontSize(11), s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(hoverRow)),
	)
)

var agentOptions = []string{"Claude", "Codex", "Pi", "OMP"}

// segmentOn is the raised pill of a chosen segment: white in light mode,
// a lighter gray in dark mode, as a Mac segmented control's. segmentTrack
// is the recessed groove the segments sit in, darker than the row so the
// chosen pill reads at a glance.
var segmentOn = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#3A3A3C"))
var segmentTrack = s.LightDark(s.Hex("#E9E9EB"), s.Hex("#1B1B1D"))

var (
	// effortTrack and effortSegment are the compact segmented control of a
	// row: four short labels, all visible, sized to sit beside the label.
	effortTrack = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Stretch), s.Padding(2), s.Gap(2),
		s.Radius(7), s.NoShrink(true),
		s.Background(segmentTrack), s.BorderWidth(1), s.BorderColor(separator),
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

func (a *App) membersPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				settingsPageHeader(iconMembers, "成员配置", "为每个等级配置候选 Agent、模型和思考强度。")
				a.configNotices()
				ui.Column().Style(s.Gap(10)).Children(func() {
					settingsSectionTitle("等级成员", "候选 1 为主选；启动失败后自动尝试下一个候选。")
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.Column().Style(settingsGroup).Children(func() {
							a.levelPicker()
						})
						ui.Text(func() string { return a.levelDescription(a.levelTabName()) }).
							Style(
								s.FontSize(13), s.TextColor(s.Palette.TextMuted),
								s.LineHeight(1.5), s.Width(s.Fill),
							)
					})
				})
				a.levelEditor()
				a.artistSection()
			})
		})
	})
}

// configNotices shows the one configuration state that needs a warning: a
// global file that could not be read. It is hidden in the normal case, so
// the page starts with the header and the level picker.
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

// levelPicker is the one setting that chooses the level being edited: the
// level's own summary on the left and a four-way segmented control on the
// right, as System Settings chooses between a few values. Switching keeps
// the editor below at the same place; only its content cross-fades.
func (a *App) levelPicker() {
	ui.Row().Style(settingsRow).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text("等级").Style(rowLabel)
			ui.Text(func() string { return a.levelSummary(a.levelTabName()) }).
				Style(captionStyle, s.SingleLine(true)).TooltipTruncated()
		})
		parts := ui.SegmentedBase(a.levelTab)
		parts.Group.Label("切换等级").Style(effortTrack)
		parts.Group.Children(func() {
			for _, name := range app.LevelNames {
				level := a.level(name)
				seg := parts.Segment()
				seg.Style(effortSegment, s.Dynamic(func() s.Attr {
					if a.levelProblemCount(name) > 0 {
						return s.Width(56)
					}
					return s.Width(44)
				}))
				seg.Label(func() string {
					text := fmt.Sprintf("%s，%d 个候选", levelShort[name], len(level.rows.Get()))
					if n := a.levelProblemCount(name); n > 0 {
						text += fmt.Sprintf("，%d 个问题", n)
					}
					return text
				})
				seg.Children(func() {
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Center),
						s.Justify(s.Center), s.Gap(4),
					).Children(func() {
						ui.Text(levelShort[name]).Style(effortText)
						ui.Show(func() bool { return a.levelProblemCount(name) > 0 }, func() {
							ui.Box().Style(
								s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
								s.Background(dangerFg),
							).Label(func() string {
								return fmt.Sprintf("%s有%d个问题", levelShort[name], a.levelProblemCount(name))
							})
						})
					})
				})
			}
		})
	})
}

// levelTabName is the level the picker currently shows.
func (a *App) levelTabName() string {
	index := a.levelTab.Get()
	if index < 0 || index >= len(app.LevelNames) {
		return app.DefaultLevel
	}
	return app.LevelNames[index]
}

// levelDescription is the standard of the level under the segments. The
// names alone do not say what a level is for, so the current one is spelled
// out; the default level also says it is the fallback.
func (a *App) levelDescription(name string) string {
	text := levelDescriptions[name]
	if text == "" {
		return ""
	}
	if name == app.DefaultLevel {
		return text + defaultLevelNote
	}
	return text
}

// levelSummary is the one-line state of a level under its name: how many
// candidates it has, and how many validation problems it still has. The
// level's name is already in the segment and the panel title, so it is not
// repeated here.
func (a *App) levelSummary(name string) string {
	level := a.level(name)
	if level == nil {
		return ""
	}
	text := fmt.Sprintf("%d 个候选", len(level.rows.Get()))
	if n := a.levelProblemCount(name); n > 0 {
		text += fmt.Sprintf(" · %d 个问题", n)
	}
	return text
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
	ui.Column().Style(levelPanelMotion, s.Gap(14)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(levelNames[level.name]).Style(headerStyle, s.NoShrink(true))
			if level.name == app.DefaultLevel {
				badge("默认", tone{fg: infoFg, bg: infoBG}).Tooltip("未指定等级时使用此等级")
			}
			ui.Spacer()
			ui.Show(func() bool { return a.levelProblemCount(level.name) > 0 }, func() {
				ui.Badge(func() string {
					return fmt.Sprintf("%d 处问题", a.levelProblemCount(level.name))
				}).Style(badgeStyle, s.Background(dangerBG), s.TextColor(dangerFg))
			})
		})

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
		ui.Show(func() bool { return a.agentAvailabilityNotice(c, false) != "" }, func() {
			a.agentAvailabilityRow(c, false)
		})
		ui.Show(func() bool { return a.problemFor(level.name, c.id) != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.problemFor(level.name, c.id) }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})
		ui.Show(func() bool { return a.catalogNotice(c) != "" }, func() {
			a.catalogNoticeRow(c)
		})
	})
}

func (a *App) catalogNoticeRow(c *candidateState) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(0, 16), s.Gap(6), s.Align(s.Center),
	).Children(func() {
		ui.Icon(iconWarning).Style(
			s.Width(12), s.Height(12), s.TextColor(warningFg), s.NoShrink(true),
		)
		ui.Text(func() string { return a.catalogNotice(c) }).Style(
			captionStyle, s.TextColor(s.Palette.TextMuted), s.Grow(1), s.LineHeight(1.45),
		)
		ui.Show(func() bool { return a.catalogCanRefresh(c) }, func() {
			ui.Button("重新读取").Style(catalogRefreshButton).OnClick(a.refreshModels)
		})
	})
}

// agentAvailabilityNotice explains an Agent that detection did not find on
// this machine, in the place the candidate would start it. It is a warning,
// not a validation problem: the draft can still be saved, and a stale report
// should not block an Agent that was installed since.
func (a *App) agentAvailabilityNotice(c *candidateState, artist bool) string {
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
	if artist {
		return fmt.Sprintf("未检测到 %s CLI；画师启动会失败。", name)
	}
	return fmt.Sprintf("未检测到 %s CLI；这个候选启动时会失败。", name)
}

// agentAvailabilityRow is the warning line under a candidate or the artist,
// at the same size and inset as the validation and catalog notices.
func (a *App) agentAvailabilityRow(c *candidateState, artist bool) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(0, 16), s.Gap(6), s.Align(s.Center),
	).Children(func() {
		ui.Icon(iconWarning).Style(
			s.Width(12), s.Height(12), s.TextColor(warningFg), s.NoShrink(true),
		)
		ui.Text(func() string { return a.agentAvailabilityNotice(c, artist) }).Style(
			captionStyle, s.TextColor(warningFg), s.Grow(1), s.LineHeight(1.45),
		)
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
	group.Label(func() string { return fmt.Sprintf("候选组 %d", index()+1) })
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

func (a *App) agentSettingRow(c *candidateState) {
	a.menuRow("Agent", func() ui.ImageSource { return agentBadge(c.agent.Get()) }, func() string { return c.agent.Get() }, func(m *ui.Menu) {
		options := a.availableAgentOptions()
		if len(options) == 0 {
			m.Item("未检测到已安装的 Agent").Disabled(true)
			return
		}
		for _, name := range options {
			n := name
			m.Item(n).Icon(menuIconFor(agentBadge(n))).Checked(c.agent.Peek() == n).OnClick(func() {
				c.agent.Set(n)
				// A model from the previous Agent is not a model of the new
				// one. Clear it once the new catalog can say so; while the
				// catalog is loading, keep the value and let the notice
				// explain it later.
				if !a.modelKnownFor(n, c.model.Peek()) {
					c.model.Set("")
				}
				a.syncEfforts(c)
			})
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

// effortSegments shows the levels the selected model actually lists, as a
// compact segmented control: the current one is visible at a glance and
// changes in one click. The control is rebuilt when the model or catalog
// changes, because SegmentedBase fixes its indices when it is made.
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
		ui.DynamicOn(func() string {
			return strings.Join(c.efforts.Get(), "\x00")
		}, func(_ string) {
			choices := c.efforts.Peek()
			if len(choices) == 0 {
				choices = []string{"none"}
			}
			parts := ui.SegmentedBase(c.effort)
			parts.Group.Label(label).Style(effortTrack)
			parts.Group.Children(func() {
				for _, value := range choices {
					text := effortLabel(value)
					seg := parts.Segment()
					seg.Style(effortSegment)
					seg.Label(label + "，" + text)
					seg.Children(func() {
						ui.Text(text).Style(effortText)
					})
				}
			})
		})
	})
}

// modelRow is a combo box, as AppKit's is: a text field for a model the
// list does not know, and a pull-down button listing the models the chosen
// Agent's own CLI reported. What is typed is the value, not only what is
// chosen.
func (a *App) modelRow(c *candidateState) {
	ui.Watch(func() string { return c.model.Get() }, func(_, _ string) {
		a.syncEfforts(c)
	})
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
				return modelMenuKey{agent: c.agent.Get(), filter: cb.Filter(), revision: a.modelsRev.Get()}
			}, func(key modelMenuKey) {
				for _, choice := range a.modelChoices(key.agent, key.filter) {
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
	ui.Column().Style(settingsGroup).Children(func() {
		add := ui.Button("").Label("添加候选").Style(addRow).OnClick(func() { a.addCandidate(level) })
		add.Children(func() {
			ui.Icon(iconPlus).Style(
				s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent), s.NoShrink(true),
			)
			ui.Text("添加候选").Style(
				s.FontSize(13), s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Accent), s.NoWrap(true),
			)
		})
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
	ui.Column().Style(s.Gap(10)).Children(func() {
		settingsSectionTitle("技能成员", "画师默认使用 Codex，可换成其他 Agent；单候选，没有备选。")
		ui.Column().Style(settingsGroup).Children(func() {
			ui.Row().Style(settingsRow).Children(func() {
				ui.Box().Style(
					s.Width(28), s.Height(28), s.Radius(7), s.Background(insetBG),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Children(func() {
					ui.Icon(iconPalette).Style(
						s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted),
					)
				})
				ui.Text("画师").Style(rowLabel)
			})
			settingsSeparator()
			a.agentSettingRow(a.artist)
			settingsSeparator()
			a.modelRow(a.artist)
			settingsSeparator()
			a.artistEffortRow(a.artist)
		})
		ui.Show(func() bool { return a.agentAvailabilityNotice(a.artist, true) != "" }, func() {
			a.agentAvailabilityRow(a.artist, true)
		})
		ui.Show(func() bool { return a.artistProblem() != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.artistProblem() }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})
		ui.Show(func() bool { return a.catalogNotice(a.artist) != "" }, func() {
			a.catalogNoticeRow(a.artist)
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
// picker's summary and the panel's problem badge.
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
