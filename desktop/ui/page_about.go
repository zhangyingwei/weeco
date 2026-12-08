package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) aboutPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner, s.Gap(22)).Children(func() {
				a.aboutIdentity()
				ui.Column().Style(s.Gap(10)).Children(func() {
					sectionTitle("版本", "App 同时安装并升级 CLI 与技能源。")
					card(func() {
						keyValue("App", a.version(), false)
						keyValue("CLI", a.svc.Info.Versions.CLI, true)
						keyValue("技能源", a.svc.Info.Versions.Skills, true)
					})
				})
				ui.Column().Style(s.Gap(10)).Children(func() {
					sectionTitle("路径", "CLI 与技能源各只有一份；Agent 目录只放链接。")
					card(func() {
						keyValue("CLI", a.svc.Info.Paths.CLIBinary, true)
						keyValue("技能源", a.svc.Info.Paths.SkillDir, true)
						keyValueFn("配置", a.cfgPath.Get, true)
					})
				})
				a.aboutActions()
				ui.Text("App 不提供原始 JSON 编辑器；配置文件由 CLI 与 App 共同维护。").Style(captionStyle)
			})
		})
	})
}

func (a *App) version() string {
	if v := a.svc.Info.Versions.App; v != "" {
		return v
	}
	return "1.0.0"
}

func (a *App) aboutIdentity() {
	ui.Column().Style(cardStyle, s.Gap(12)).Children(func() {
		row(func() {
			ui.Box().Style(
				s.Width(52), s.Height(52), s.Radius(13),
				s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Text("W").Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
			})
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("Weeco").Style(s.FontSize(19), s.FontWeight(s.Semibold))
				ui.Text("配置与诊断中心").Style(secondaryStyle)
			})
			ui.Spacer()
			ui.Badge("v"+a.version()).Style(badgeStyle, s.Background(insetBG), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text("一个窗口完成 Herdr 体检、等级候选与 Agent 技能链接。安装或升级 App 即安装或升级 weeco 的全部组件。").
			Style(secondaryStyle, s.LineHeight(1.45))
	})
}

func (a *App) aboutActions() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		b := ui.PrimaryButton("").Label("检查更新").Style(buttonStyle).Disabled(a.updateBusy).OnClick(a.checkUpdate)
		b.Children(func() {
			ui.Icon(iconRefresh).Style(s.Width(13), s.Height(13))
			ui.Text(func() string {
				if a.updateBusy.Get() {
					return "检查中…"
				}
				return "检查更新"
			}).Style(s.NoWrap(true))
		})
		ui.Button("复制诊断信息").Style(buttonStyle).OnClick(a.copyDiagnostics)
		ui.Button("重新检测").Style(buttonStyle).Disabled(a.busy).OnClick(a.recheck)
		ui.Spacer()
		ui.Text(func() string {
			if err := a.updateErr.Get(); err != "" {
				return err
			}
			if a.svc.CheckUpdates != nil {
				return ""
			}
			res := a.update.Get()
			if !res.Configured {
				return "未配置更新源"
			}
			if res.Available {
				return "发现新版本 " + res.Latest
			}
			if res.Latest != "" {
				return "已是最新版本 " + res.Latest
			}
			return ""
		}).Style(captionStyle)
	})
	ui.Show(func() bool {
		return a.svc.CheckUpdates == nil && !a.update.Get().Configured && a.update.Get().Notes != ""
	}, func() {
		ui.Column().Style(insetStyle, s.Gap(4)).Children(func() {
			ui.Text("未配置更新源").Style(sectionStyle)
			ui.Text(func() string { return a.update.Get().Notes }).Style(secondaryStyle, s.LineHeight(1.45))
		})
	})
	ui.Show(func() bool { return a.update.Get().Available && a.update.Get().Notes != "" }, func() {
		ui.Column().Style(insetStyle, s.Gap(4)).Children(func() {
			ui.Text(func() string { return "新版本 " + a.update.Get().Latest }).Style(sectionStyle)
			ui.Text(func() string { return a.update.Get().Notes }).Style(secondaryStyle, s.LineHeight(1.45))
			ui.Text(fmt.Sprintf("当前 v%s", a.version())).Style(captionStyle)
		})
	})
}
