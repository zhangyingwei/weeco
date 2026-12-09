package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

func (a *App) aboutPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				settingsPageHeader(brandMark, "Weeco", "版本 "+a.version()+" · 配置与诊断中心")
				aboutGroup("组件", func() {
					aboutValueRow("CLI", func() string { return a.svc.Info.Versions.CLI }, true)
					settingsSeparator()
					aboutValueRow("技能源", func() string { return a.svc.Info.Versions.Skills }, true)
				})
				aboutGroup("路径", func() {
					aboutValueRow("CLI", func() string { return app.DisplayPath(a.svc.Info.Paths.CLIBinary) }, true)
					settingsSeparator()
					aboutValueRow("技能源", func() string { return app.DisplayPath(a.svc.Info.Paths.SkillDir) }, true)
					settingsSeparator()
					aboutValueRow("配置", func() string { return app.DisplayPath(a.cfgPath.Get()) }, true)
				})
				a.aboutActions()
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

// aboutGroup is one section of the About page: a small title over one inset
// group of 52pt rows, as System Settings lays out read-only values.
func aboutGroup(title string, rows func()) ui.Element {
	return ui.Column().Style(s.Gap(8)).Children(func() {
		settingsSectionTitle(title, "")
		ui.Column().Style(settingsGroup).Children(rows)
	})
}

// aboutValueRow is a read-only label and value. Long paths wrap inside the
// row instead of pushing the value out of the group.
func aboutValueRow(label string, value func() string, mono bool) ui.Element {
	return ui.Row().Style(settingsRow).Children(func() {
		ui.Text(label).Style(bodyStyle, s.TextColor(s.Palette.TextMuted), s.Width(96), s.NoShrink(true))
		ui.Text(value).Style(keyTextStyle(mono), s.Grow(1), s.MinWidth(0)).Selectable()
	})
}

// aboutActions is the page's action group: the environment check, Software
// Update and the diagnostics export. Each row states its last result and
// carries the control that runs it again, so no action floats in the
// toolbar away from the page it belongs to.
func (a *App) aboutActions() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		settingsSectionTitle("操作", "")
		ui.Column().Style(settingsGroup).Children(func() {
			a.detectionRow("环境检测", a.aboutDetection)
			settingsSeparator()
			a.aboutUpdateRow()
			settingsSeparator()
			aboutActionRow("诊断信息", func() string {
				return "环境、版本与路径，不含配置内容。"
			}, func() {
				ui.Button("复制诊断信息").Style(buttonStyle).OnClick(a.copyDiagnostics)
			})
		})
		a.aboutUpdateNotes()
	})
}

// aboutDetection is the environment-check row's subtitle: when the probe
// last ran and the basic environment's one-word result, the same summary
// the overview shows. Agent and integration findings belong to the Agents
// page and are not counted here.
func (a *App) aboutDetection() string {
	if a.checking() {
		return "检查中…"
	}
	summary := "一切正常"
	if n := len(overviewFindings(a.reportValue())); n > 0 {
		summary = fmt.Sprintf("%d 项需要处理", n)
	}
	return formatTime(a.reportValue().GeneratedAt) + " · " + summary
}

// aboutUpdateRow is Software Update: the row's subtitle is the result of the
// last check, and its trailing button runs the same check the updater plugin
// or the built-in updater provides.
func (a *App) aboutUpdateRow() {
	aboutActionRow("软件更新", a.updateStatus, func() {
		b := ui.Button("").Label("检查更新").Style(buttonStyle).Disabled(a.updateBusy).OnClick(a.checkUpdate)
		b.Children(func() {
			ui.Text(func() string {
				if a.updateBusy.Get() {
					return "检查中…"
				}
				return "检查更新"
			}).Style(s.NoWrap(true))
		})
	})
}

func aboutActionRow(title string, subtitle func() string, control func()) ui.Element {
	return ui.Row().Style(settingsRow).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(bodyStyle, s.FontWeight(s.Medium))
			ui.Show(func() bool { return subtitle() != "" }, func() {
				ui.Text(subtitle).Style(captionStyle, s.SingleLine(true)).TooltipTruncated()
			})
		})
		control()
	})
}

// updateStatus is the line under Software Update: an error, the updater
// plugin's own silence, or the built-in updater's last result.
func (a *App) updateStatus() string {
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
}

// aboutUpdateNotes keeps the updater's release notes and the explanation of
// an unconfigured update source, as plain text under the action group.
func (a *App) aboutUpdateNotes() {
	ui.Show(func() bool {
		return a.svc.CheckUpdates == nil && !a.update.Get().Configured && a.update.Get().Notes != ""
	}, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("未配置更新源").Style(sectionStyle)
			ui.Text(func() string { return a.update.Get().Notes }).Style(secondaryStyle, s.LineHeight(1.45))
		})
	})
	ui.Show(func() bool { return a.update.Get().Available && a.update.Get().Notes != "" }, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text(func() string { return "新版本 " + a.update.Get().Latest }).Style(sectionStyle)
			ui.Text(func() string { return a.update.Get().Notes }).Style(secondaryStyle, s.LineHeight(1.45))
			ui.Text(fmt.Sprintf("当前 v%s", a.version())).Style(captionStyle)
		})
	})
}
