package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

var (
	aboutPanel = s.Of(
		s.Width(s.Fill), s.MaxWidth(620), s.Direction(s.Vertical), s.Radius(12),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
		s.Overflow(s.Clip),
	)
	aboutVersionCell = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(3), s.Grow(1), s.MinWidth(0))
	aboutVersionName = s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	aboutVersionVal  = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true))
	aboutPathRow     = s.Of(
		s.Width(s.Fill), s.Height(34), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 14), s.Gap(6),
	)
	aboutPathLabel = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoShrink(true))
	aboutPathValue = s.Of(s.FontSize(10.5), s.Font(monoFamily()), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.TextAlign(s.End))
)

func (a *App) aboutPage() {
	size := ui.Current().Size()
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).
		TrackScroll(a.scrollFor(PageAbout)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				if size.Get().Width < 820 {
					return s.Padding(20, 20, 24, 20)
				}
				return s.Padding(36, 28, 32, 28)
			}),
		).Children(func() {
			ui.Column().Style(contentInner, s.Gap(16), s.Align(s.Center)).Children(func() {
				a.aboutHeader()
				ui.Column().Style(aboutPanel).Children(func() {
					a.aboutVersions()
					settingsSeparator()
					a.aboutPathRowView("配置文件", "config", func() string { return a.cfgPath.Get() })
					settingsSeparator()
					a.aboutPathRowView("技能源", "skills", func() string { return a.svc.Info.Paths.SkillDir })
					settingsSeparator()
					a.aboutPathRowView("可执行文件", "cli", func() string { return a.svc.Info.Paths.CLIBinary })
					settingsSeparator()
					a.aboutActions()
				})
			})
		})
	})
}

// aboutHeader is the centered About identity: the black-and-white app tile,
// the name and the version, with no supporting sentence.
func (a *App) aboutHeader() {
	ui.Column().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(8, 24, 2, 24), s.Gap(6),
	).Children(func() {
		ui.Box().Style(
			s.Width(52), s.Height(52), s.Radius(12), s.NoShrink(true),
			s.Background(s.Palette.Text), s.Align(s.Center), s.Justify(s.Center),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.16)}),
		).Children(func() {
			ui.Icon(brandMark).Style(s.Width(36), s.Height(36), s.TextColor(s.Palette.Background))
		})
		ui.Text("Weeco").Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		ui.Text("v"+a.version()).Style(
			s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted),
			s.Background(subtle), s.Padding(2, 8), s.Radius(999),
		)
	})
}

// aboutVersions is the three equal component versions, the only thing the
// card says above the paths.
func (a *App) version() string {
	if v := a.svc.Info.Versions.App; v != "" {
		return v
	}
	return "1.0.0"
}

func (a *App) aboutVersions() {
	ui.Row().Style(s.Width(s.Fill), s.Padding(13, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
		aboutVersion("weeco CLI", func() string { return a.svc.Info.Versions.CLI })
		aboutVersion("技能源", func() string { return a.svc.Info.Versions.Skills })
		aboutVersion("Herdr", func() string { return a.reportValue().Herdr.Version })
	})
}

func aboutVersion(label string, value func() string) {
	ui.Column().Style(aboutVersionCell).Children(func() {
		ui.Text(label).Style(aboutVersionName)
		ui.Text(func() string { return versionTag(value()) }).Style(aboutVersionVal)
	})
}

// aboutPathRowView is one path: a label, the monospace path aligned to the
// right edge, and the two light actions in place. The row's context menu
// carries the same two actions.
func (a *App) aboutPathRowView(label, key string, path func() string) {
	row := ui.Row().Style(aboutPathRow)
	row.ContextMenu(func(m *ui.Menu) {
		m.Item("复制路径").OnClick(func() { a.copyToClipboard("about-"+key, path()) })
		m.Item(revealLabel()).OnClick(func() { a.revealPath(path()) })
	})
	row.Children(func() {
		ui.Text(label).Style(aboutPathLabel)
		ui.Text(func() string { return app.DisplayPath(path()) }).Style(
			aboutPathValue, s.Grow(1), s.MinWidth(0), s.TextAlign(s.End),
		).Selectable().TooltipTruncated()
		a.copyIconButton("about-"+key, path, "复制"+label+"路径")
		a.revealIconButton(path, revealLabel()+" "+label)
	})
}

// aboutActions is the card's last row: the update state on the left, the
// two actions on the right. The solid one copies the diagnostics.
func (a *App) aboutActions() {
	ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(50), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(6, 14), s.Gap(8),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text("软件更新").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			ui.Show(func() bool { return a.updateStatus() != "" }, func() {
				ui.Text(func() string { return a.updateStatus() }).Style(
					s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
				).TooltipTruncated()
			})
		})
		check := ui.Button("").Label("检查更新").Style(compactButton, s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		check.Disabled(a.updateBusy)
		check.OnClick(a.checkUpdate)
		check.Children(func() {
			ui.Text(func() string {
				if a.updateBusy.Get() {
					return "检查中…"
				}
				return "检查更新"
			}).Style(s.FontSize(11), s.NoWrap(true))
		})
		copyDiag := ui.Button("").Label("复制诊断信息").Style(
			s.Height(26), s.Padding(0, 11), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium),
			s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
			s.Hover(s.Background(s.Palette.AccentHover)),
			s.Pressed(s.Background(s.Palette.AccentPressed)),
		)
		copyDiag.OnClick(a.copyDiagnostics)
		copyDiag.Children(func() {
			ui.Show(func() bool { return a.copied.Get() == "diagnostics" }, func() {
				ui.Text("已复制").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.AccentText), s.NoWrap(true))
			})
			ui.Show(func() bool { return a.copied.Get() != "diagnostics" }, func() {
				ui.Text("复制诊断信息").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.AccentText), s.NoWrap(true))
			})
		})
	})
}

// updateStatus is the line under Software Update: an error, what the
// updater plugin's window will show, or the built-in updater's last result.
func (a *App) updateStatus() string {
	if err := a.updateErr.Get(); err != "" {
		return err
	}
	if a.svc.CheckUpdates != nil {
		// The plugin owns the check and its window; this line says what the
		// button does instead of leaving the row blank.
		return "点击「检查更新」打开更新窗口。"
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
