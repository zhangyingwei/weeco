package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

func (a *App) agentsPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner, s.Gap(22)).Children(func() {
				a.agentsSummary()
				ui.Column().Style(s.Gap(10)).Children(func() {
					sectionTitle("已安装的 Agent", "勾选「应用技能」会把唯一技能源链接到 Agent 的技能目录；不复制文件。")
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.For(a.agents, func(st *agentState) string { return st.id }, func(st *agentState) {
							ui.Show(func() bool { return st.report.Get().Installed }, func() {
								a.agentRow(st)
							})
						})
					})
				})
				ui.Show(func() bool {
					for _, st := range a.agents {
						if !st.report.Get().Installed {
							return true
						}
					}
					return false
				}, func() {
					ui.Column().Style(s.Gap(10)).Children(func() {
						ui.Collapsible("未安装的 Agent", a.uninstalled, func() {
							ui.Column().Style(s.Gap(8)).Children(func() {
								ui.For(a.agents, func(st *agentState) string { return st.id }, func(st *agentState) {
									ui.Show(func() bool { return !st.report.Get().Installed }, func() {
										a.uninstalledRow(st)
									})
								})
							})
						}).Label("未安装的 Agent")
					})
				})
				ui.Column().Style(insetStyle).Children(func() {
					row(func() {
						ui.Icon(iconInfo).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
						ui.Text("App 不安装或升级 Herdr、Agent CLI 或 integration：这些只提供命令与文档。").
							Style(captionStyle, s.Grow(1), s.LineHeight(1.4))
					})
				})
			})
		})
	})
}

func (a *App) agentsSummary() {
	ui.Column().Style(cardStyle, s.Gap(12)).Children(func() {
		row(func() {
			ui.Text("Agent 集成").Style(sectionStyle)
			ui.Spacer()
			ui.Text(func() string {
				installed, linked := 0, 0
				for _, st := range a.agents {
					rep := st.report.Get()
					if rep.Installed {
						installed++
					}
					if rep.Skill.State == app.SkillLinked {
						linked++
					}
				}
				return fmt.Sprintf("%d / %d 已安装 · %d 已链接", installed, len(a.agents), linked)
			}).Style(captionStyle)
		})
		ui.Text("weeco 只在每个 Agent 的技能目录放一个链接，所有 Agent 共用 ~/.weeco/skills/weeco。改变链接后，重新检测可确认结果。").
			Style(secondaryStyle, s.LineHeight(1.45))
	})
}

func (a *App) agentRow(st *agentState) {
	ui.Column().Style(cardStyle, s.Gap(10)).Children(func() {
		row(func() {
			ui.Box().Style(
				s.Width(34), s.Height(34), s.Radius(9), s.Background(insetBG),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconPlug).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.TextMuted))
			})
			ui.Column().Style(s.Grow(1), s.Gap(3), s.MinWidth(0)).Children(func() {
				row(func() {
					ui.Text(func() string { return st.report.Get().Name }).Style(sectionStyle)
					ui.Text(func() string { return "v" + orDash(st.report.Get().Version) }).Style(captionStyle)
				})
				row(func() {
					ui.Badge(func() string { return skillTone(st.report.Get().Skill.State).label }).
						Style(badgeStyle, s.Dynamic(func() s.Attr {
							t := skillTone(st.report.Get().Skill.State)
							return s.Of(s.Background(t.bg), s.TextColor(t.fg))
						}))
					ui.Badge(func() string { return integrationTone(st.report.Get().HerdrIntegration.State).label }).
						Style(badgeStyle, s.Dynamic(func() s.Attr {
							t := integrationTone(st.report.Get().HerdrIntegration.State)
							return s.Of(s.Background(t.bg), s.TextColor(t.fg))
						}))
				})
				ui.Text(func() string { return app.DisplayPath(st.report.Get().Skill.Path) }).Style(monoMutedStyle, s.SingleLine(true))
			})
			ui.Column().Style(s.Gap(6), s.Align(s.End)).Children(func() {
				ui.Checkbox(st.link, "应用技能").
					Label("为 " + app.AgentLabel(st.id) + " 应用 weeco 技能").
					OnChange(func() { a.toggleLink(st) })
				more := ui.Button("").Label("更多操作：" + app.AgentLabel(st.id)).Style(plainButton).OnClick(func() {})
				more.Children(func() {
					ui.Icon(iconDots).Style(s.Width(14), s.Height(14))
					ui.Text("更多").Style(s.NoWrap(true))
				})
				more.Menu(func(m *ui.Menu) {
					m.Item("重新链接").OnClick(func() { a.relink(st) })
					m.Item("在文件管理器中显示").OnClick(func() { a.revealAgent(st.id) })
					m.Item("复制链接路径").OnClick(func() {
						copyText(st.report.Peek().Skill.Path, "链接路径已复制")
					})
				})
			})
		})
		ui.Show(func() bool { return st.report.Get().Skill.State == app.SkillConflict }, func() {
			ui.Row().Style(s.Gap(8), s.Background(warningBG), s.Padding(8, 10), s.Radius(7)).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(13), s.Height(13), s.TextColor(warningFg))
				ui.Text(func() string {
					return st.report.Get().Skill.Detail
				}).Style(captionStyle, s.TextColor(warningFg), s.Grow(1), s.LineHeight(1.4))
				ui.Button("处理冲突").Style(smallButton).OnClick(func() {
					a.openConflict(st.id)
				})
			})
		})
	})
}

func (a *App) uninstalledRow(st *agentState) {
	ui.Row().Style(cardStyle, s.Gap(10)).Children(func() {
		ui.Box().Style(
			s.Width(28), s.Height(28), s.Radius(8), s.Background(insetBG),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconPlug).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(func() string { return st.report.Get().Name }).Style(sectionStyle)
			ui.Text("未检测到 CLI；安装后重新检测即可出现。").Style(captionStyle)
		})
		ui.Button("安装文档").Style(smallButton).OnClick(func() {
			ui.Current().OpenURL("https://herdr.dev/tui/docs/install/#agents")
		})
	})
}

// relink forces the link path back to the canonical source, asking first
// when something else is already there.
func (a *App) relink(st *agentState) {
	if state := st.report.Peek().Skill.State; state == app.SkillConflict || state == app.SkillForeign || state == app.SkillCopy {
		a.openConflict(st.id)
		return
	}
	status, err := a.svc.Skills.Link(st.id)
	if err != nil {
		ui.Current().Toast("重新链接失败：" + err.Error())
		return
	}
	a.setSkill(st, status)
	ui.Current().Toast("已重新链接 " + app.AgentLabel(st.id))
}
