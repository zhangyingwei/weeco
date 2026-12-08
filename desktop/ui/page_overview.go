package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

func (a *App) overviewPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				a.overviewSummary()
				a.overviewFindings()
				a.overviewNormal()
			})
		})
	})
}

func (a *App) overviewSummary() {
	ui.Column().Style(cardStyle, s.Gap(14)).Children(func() {
		row(func() {
			ui.Text("环境检查").Style(sectionStyle)
			ui.Spacer()
			ui.Badge(func() string {
				if n := len(openFindings(a.reportValue())); n > 0 {
					return fmt.Sprintf("%d 项需要处理", n)
				}
				return "一切正常"
			}).Style(badgeStyle, s.Dynamic(func() s.Attr {
				if len(openFindings(a.reportValue())) > 0 {
					return s.Background(warningBG)
				}
				return s.Background(successBG)
			}), s.Dynamic(func() s.Attr {
				if len(openFindings(a.reportValue())) > 0 {
					return s.TextColor(warningFg)
				}
				return s.TextColor(successFg)
			}))
		})
		ui.Text(func() string {
			if len(openFindings(a.reportValue())) > 0 {
				return "先处理命中的检查项，再开始协作。"
			}
			return "Herdr、Agent 与技能链接都已就绪。"
		}).Style(secondaryStyle, s.LineHeight(1.45))
		ui.Box().Style(dividerStyle)
		ui.Row().Style(s.Width(s.Fill), s.Gap(28)).Children(func() {
			stat := func(label string, value func() string) {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text(label).Style(captionStyle)
					ui.Text(value).Style(s.FontSize(13), s.FontWeight(s.Medium))
				})
			}
			stat("Herdr", func() string {
				rep := a.reportValue()
				if !rep.Herdr.Installed {
					return "未安装"
				}
				return "v" + rep.Herdr.Version
			})
			stat("Agent", func() string {
				installed := 0
				for _, ag := range a.reportValue().Agents {
					if ag.Installed {
						installed++
					}
				}
				return fmt.Sprintf("%d / %d 已安装", installed, len(a.reportValue().Agents))
			})
			stat("技能链接", func() string {
				linked := 0
				for _, ag := range a.reportValue().Agents {
					if ag.Skill.State.Applied() {
						linked++
					}
				}
				return fmt.Sprintf("%d / %d 已链接", linked, len(a.reportValue().Agents))
			})
		})
		ui.Text(func() string {
			return "最近检测 · " + formatTime(a.reportValue().GeneratedAt)
		}).Style(captionStyle)
	})
}

func (a *App) overviewFindings() {
	ui.Column().Style(s.Gap(10)).Children(func() {
		row(func() {
			ui.Text("需要处理").Style(sectionStyle)
			ui.Text(func() string {
				n := len(openFindings(a.reportValue()))
				if n == 0 {
					return ""
				}
				return fmt.Sprintf("%d 项", n)
			}).Style(captionStyle)
			ui.Spacer()
		})
		ui.For(func() []app.Finding {
			return openFindings(a.reportValue())
		}, func(f app.Finding) string { return f.ID }, func(f app.Finding) {
			findingCard(f, a.navigate, a.recheck)
		})
		ui.Show(func() bool { return len(openFindings(a.reportValue())) == 0 }, func() {
			ui.Column().Style(cardStyle, s.Padding(0)).Children(func() {
				emptyState("一切正常",
					"Herdr、Agent、技能链接与全局配置都通过了检查。可以先配置成员，或直接在 Herdr 中开始协作。",
					"配置成员", func() { a.navigate(PageMembers) })
			})
		})
	})
}

type normalItem struct {
	ID     string
	Title  string
	Detail string
}

func normalItems(rep app.Report) []normalItem {
	var out []normalItem
	if rep.Herdr.Installed && rep.Herdr.ServerRunning && rep.Herdr.Compatible {
		out = append(out, normalItem{
			ID: "herdr", Title: "Herdr 与本地服务",
			Detail: fmt.Sprintf("v%s · 协议 %d · 服务已运行", rep.Herdr.Version, rep.Herdr.Protocol),
		})
	}
	if rep.Versions.Skills != "" {
		out = append(out, normalItem{
			ID: "skills", Title: "唯一技能源",
			Detail: "v" + rep.Versions.Skills + " · ~/.weeco/skills/weeco",
		})
	}
	for _, ag := range rep.Agents {
		if !ag.Installed {
			continue
		}
		if ag.Skill.State.Applied() {
			out = append(out, normalItem{
				ID: "skill-" + ag.ID, Title: ag.Name + " 的技能链接",
				Detail: skillTone(ag.Skill.State).label + " · " + app.DisplayPath(ag.Skill.Path),
			})
		}
		if ag.HerdrIntegration.State == "current" {
			out = append(out, normalItem{
				ID: "integration-" + ag.ID, Title: ag.Name + " 的 Herdr integration",
				Detail: "current · " + app.DisplayPath(ag.HerdrIntegration.Path),
			})
		}
	}
	if rep.Herdr.SessionAvailable {
		out = append(out, normalItem{ID: "session", Title: "Herdr 会话", Detail: "可以启动成员"})
	}
	return out
}

func (a *App) overviewNormal() {
	ui.Show(func() bool { return len(normalItems(a.reportValue())) > 0 }, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Collapsible("正常项", a.normal, func() {
				ui.Column().Style(insetStyle, s.Gap(0)).Children(func() {
					ui.For(func() []normalItem {
						return normalItems(a.reportValue())
					}, func(item normalItem) string { return item.ID }, func(item normalItem) {
						ui.Row().Style(
							s.Width(s.Fill), s.Align(s.Center), s.Direction(s.Horizontal),
							s.Gap(10), s.Padding(7, 4),
						).Children(func() {
							ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(successFg))
							ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
								ui.Text(item.Title).Style(bodyStyle)
								ui.Text(item.Detail).Style(captionStyle, s.SingleLine(true))
							})
							ui.Text("通过").Style(captionStyle, s.TextColor(successFg))
						})
					})
				})
			}).Label("正常项")
		})
	})
}
