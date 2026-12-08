package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

var levelTitles = map[string]struct{ Title, Sub string }{
	"senior": {"Senior", "高级成员"},
	"mid":    {"Mid", "常规成员"},
	"junior": {"Junior", "轻量成员"},
	"temp":   {"Temp", "临时成员"},
}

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

// configNotices keeps the two configuration states that need a warning
// without the configuration card the page used to show. Both are hidden in
// the normal case, so the page starts with the level tabs.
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
	ui.Show(func() bool { return a.reportValue().Config.IgnoredProjectConfig != "" }, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(8),
			s.Align(s.Center), s.Background(warningBG),
		).Children(func() {
			ui.Icon(iconInfo).Style(s.Width(13), s.Height(13), s.TextColor(warningFg))
			ui.Text(func() string {
				return "项目配置 " + a.reportValue().Config.IgnoredProjectConfig + " 已忽略；只读取全局配置。"
			}).Style(captionStyle, s.TextColor(warningFg), s.Grow(1), s.LineHeight(1.45))
		})
	})
}

// levelTabs picks the level being edited. One level is shown at a time so the
// candidates get the full width and the page keeps a single hierarchy.
func (a *App) levelTabs() {
	tabs := ui.Segmented(a.levelTab, "Senior", "Mid", "Junior", "Temp")
	tabs.Label("成员等级")
	tabs.FillEqually()
	tabs.Style(s.MaxWidth(460))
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
	meta := levelTitles[level.name]
	ui.Column().Style(pageEnter, s.Gap(10)).Children(func() {
		row(func() {
			ui.Text(meta.Sub).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			if level.name == app.DefaultLevel {
				badge("默认", tone{fg: infoFg, bg: infoBG})
			}
			ui.Spacer()
			ui.Text(func() string {
				return fmt.Sprintf("%d 个候选", len(level.rows.Get()))
			}).Style(captionStyle)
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
// model), the second line sets how hard it thinks and changes its priority.
// The number badge is the priority; dragging the card reorders it.
func (a *App) candidateCard(level *levelState, c *candidateState) {
	index := func() int { return a.indexOf(level, c.id) }
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(12, 14), s.Radius(10), s.Gap(9),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(separator),
	).OnDrop(func(src dragCandidate, _ ui.Point) {
		if src.Level == level.name {
			a.moveBefore(level, src.ID, c.id)
		}
	}).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			grip := ui.Box().Style(
				s.Width(14), s.Height(26), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorGrab), s.Radius(4), s.Hover(s.Background(hoverRow)),
			).Tooltip("拖动排序").Drag(dragCandidate{Level: level.name, ID: c.id})
			grip.Children(func() {
				ui.Icon(iconGrip).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
			})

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

			ui.Select(c.agent, agentOptions).Label("Agent").Style(fieldStyle, s.Width(118))
			ui.Combobox(c.model, func() []string { return modelOptions(c.agent.Get()) }).
				Placeholder("CLI 默认模型").
				Label("模型").
				Style(fieldStyle, s.Grow(1), s.MinWidth(150))

			remove := iconButton("删除候选", iconTrash, func() { a.removeCandidate(level, c.id) }).
				Label(func() string { return fmt.Sprintf("删除候选 %d", index()+1) }).
				Disabled(func() bool { return len(level.rows.Get()) <= 1 })
			remove.Style(s.Width(26), s.Height(26))
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(0, 0, 0, 44)).Children(func() {
			ui.Text("思考强度").Style(captionStyle)
			ui.Segmented(c.effort, "无", "低", "中", "高").
				Label("思考强度").
				Style(s.Width(180))
			ui.Spacer()
			ui.Show(func() bool { return index() == 0 }, func() {
				ui.Text("首选").Style(captionStyle, s.TextColor(s.Palette.Accent))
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
			ui.Row().Style(s.Gap(6), s.Padding(0, 0, 0, 44)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.problemFor(level.name, c.id) }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})
	})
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
