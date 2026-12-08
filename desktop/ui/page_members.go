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
var effortOptions = []string{"高", "中", "低", "无"}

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
				a.configHeader()
				ui.Column().Style(s.Gap(10)).Children(func() {
					sectionTitle("等级候选", "每个等级按顺序尝试候选；第一个失败时自动切换到下一个。")
					for _, level := range a.levels {
						a.levelCard(level)
					}
				})
				a.artistCard()
			})
		})
	})
}

func (a *App) configHeader() {
	ui.Column().Style(cardStyle).Children(func() {
		row(func() {
			ui.Box().Style(
				s.Width(32), s.Height(32), s.Radius(8), s.Background(insetBG),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconFolder).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			})
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text("全局配置").Style(sectionStyle)
				ui.Text(func() string { return a.cfgPath.Get() }).Style(monoMutedStyle, s.SingleLine(true))
			})
			badge("全局生效", tone{fg: infoFg, bg: infoBG})
		})
		ui.Show(func() bool { return a.reportValue().Config.IgnoredProjectConfig != "" }, func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				statusDot(tone{fg: warningFg})
				ui.Text(func() string {
					return "项目配置 " + a.reportValue().Config.IgnoredProjectConfig + " 已忽略；v1 只读取全局配置。"
				}).Style(captionStyle, s.Grow(1), s.LineHeight(1.4))
			})
		})
		ui.Show(func() bool { return a.cfgErr.Get() != "" }, func() {
			ui.Text(func() string { return a.cfgErr.Get() }).
				Style(captionStyle, s.TextColor(dangerFg))
		})
	})
}

func (a *App) levelCard(level *levelState) {
	meta := levelTitles[level.name]
	ui.Column().Style(cardStyle, s.Padding(0), s.Gap(0)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(10),
			s.Padding(14, 16), s.Radius(10), s.Hover(s.Background(hoverRow)),
		).OnClick(func() { level.open.Set(!level.open.Peek()) }).Children(func() {
			ui.Icon(iconChevron).Style(
				s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted),
				s.Dynamic(func() s.Attr {
					if level.open.Get() {
						return s.Rotate(90)
					}
					return s.Attr{}
				}),
			)
			ui.Column().Style(s.Gap(2)).Children(func() {
				row(func() {
					ui.Text(meta.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold))
					ui.Text(meta.Sub).Style(captionStyle)
					if level.name == app.DefaultLevel {
						ui.Badge("默认").Style(badgeStyle, s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
					}
				})
				ui.Text(app.LevelDescriptions[level.name]).Style(captionStyle)
			})
			ui.Spacer()
			ui.Show(func() bool { return app.LevelProblems(a.problems(), level.name) > 0 }, func() {
				ui.Badge(func() string {
					return fmt.Sprintf("%d 处问题", app.LevelProblems(a.problems(), level.name))
				}).Style(badgeStyle, s.Background(dangerBG), s.TextColor(dangerFg))
			})
			ui.Text(func() string {
				return fmt.Sprintf("%d 个候选", len(level.rows.Get()))
			}).Style(captionStyle)
		})
		ui.Show(level.open, func() {
			ui.Column().Style(s.Padding(0, 16, 14, 16), s.Gap(8)).Children(func() {
				ui.For(level.rows, func(c *candidateState) int { return c.id }, func(c *candidateState) {
					a.candidateRow(level, c)
				})
				add := ui.Button("").Label("添加候选").
					Style(s.Width(s.Fill), s.Height(32), s.Radius(7), s.FontSize(12),
						s.Background(s.Transparent), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(separator),
						s.Hover(s.Background(hoverRow))).
					OnClick(func() { a.addCandidate(level) })
				add.Children(func() {
					ui.Icon(iconPlus).Style(s.Width(13), s.Height(13))
					ui.Text("添加候选").Style(s.NoWrap(true))
				})
			})
		})
	})
}

func (a *App) candidateRow(level *levelState, c *candidateState) {
	ui.Column().Style(
		insetStyle, s.Gap(6), s.Background(insetBG),
	).OnDrop(func(src dragCandidate, _ ui.Point) {
		if src.Level == level.name {
			a.moveBefore(level, src.ID, c.id)
		}
	}).Children(func() {
		ui.Row().Style(fieldRow).Children(func() {
			grip := ui.Box().Style(
				s.Width(16), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorGrab), s.Radius(4), s.Hover(s.Background(hoverRow)),
			).Tooltip("拖动排序").Drag(dragCandidate{Level: level.name, ID: c.id})
			grip.Children(func() {
				ui.Icon(iconGrip).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
			})
			ui.Text(func() string {
				if a.indexOf(level, c.id) == 0 {
					return "优先"
				}
				return "备用"
			}).Style(captionStyle, s.Width(30))

			ui.Select(c.agent, agentOptions).Label("Agent").Style(fieldStyle, s.Width(112))
			ui.Combobox(c.model, func() []string { return modelOptions(c.agent.Get()) }).
				Placeholder("CLI 默认模型").
				Label("模型").
				Style(fieldStyle, s.Grow(1), s.MinWidth(130))
			ui.Select(c.effort, effortOptions).Label("思考强度").Style(fieldStyle, s.Width(76))

			up := iconButton("上移", iconUp, func() { a.moveCandidate(level, c.id, -1) }).
				Label(func() string { return fmt.Sprintf("上移候选 %d", a.indexOf(level, c.id)+1) }).
				Disabled(func() bool { return a.indexOf(level, c.id) == 0 })
			up.Style(s.Width(26), s.Height(26))
			down := iconButton("下移", iconDown, func() { a.moveCandidate(level, c.id, 1) }).
				Label(func() string { return fmt.Sprintf("下移候选 %d", a.indexOf(level, c.id)+1) }).
				Disabled(func() bool { return a.indexOf(level, c.id) == len(level.rows.Get())-1 })
			down.Style(s.Width(26), s.Height(26))
			remove := iconButton("删除候选", iconTrash, func() { a.removeCandidate(level, c.id) }).
				Label(func() string { return fmt.Sprintf("删除候选 %d", a.indexOf(level, c.id)+1) }).
				Disabled(func() bool { return len(level.rows.Get()) <= 1 })
			remove.Style(s.Width(26), s.Height(26))
		})
		ui.Show(func() bool { return a.problemFor(level.name, c.id) != "" }, func() {
			ui.Row().Style(s.Gap(6), s.Padding(0, 0, 0, 22)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(12), s.Height(12), s.TextColor(dangerFg))
				ui.Text(func() string { return a.problemFor(level.name, c.id) }).
					Style(captionStyle, s.TextColor(dangerFg), s.Grow(1))
			})
		})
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
