package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// tone is the look of one state: a dot and text, a badge, an icon. Color is
// never the only signal; every place a tone shows also says the state in
// words.
type tone struct {
	label string
	fg    s.Color
	bg    s.Color
	icon  *ui.SVG
}

func severityTone(sev app.Severity) tone {
	switch sev {
	case app.SeverityBlocker:
		return tone{label: "阻塞", fg: dangerFg, bg: dangerBG, icon: iconError}
	case app.SeverityWarning:
		return tone{label: "警告", fg: warningFg, bg: warningBG, icon: iconWarning}
	case app.SeverityInfo:
		return tone{label: "提示", fg: infoFg, bg: infoBG, icon: iconInfo}
	}
	return tone{label: "正常", fg: successFg, bg: successBG, icon: iconCheck}
}

func skillTone(state app.SkillState) tone {
	switch state {
	case app.SkillLinked:
		return tone{label: "已链接", fg: successFg, bg: successBG}
	case app.SkillCopy:
		return tone{label: "副本（非链接）", fg: infoFg, bg: infoBG}
	case app.SkillConflict:
		return tone{label: "冲突", fg: warningFg, bg: warningBG}
	case app.SkillBroken:
		return tone{label: "链接失效", fg: dangerFg, bg: dangerBG}
	case app.SkillForeign:
		return tone{label: "外部链接", fg: warningFg, bg: warningBG}
	case app.SkillSourceMissing:
		return tone{label: "技能源缺失", fg: dangerFg, bg: dangerBG}
	case app.SkillSourceStale:
		return tone{label: "技能源过期", fg: warningFg, bg: warningBG}
	}
	return tone{label: "未链接", fg: mutedFg, bg: mutedBG}
}

func integrationTone(state string) tone {
	switch state {
	case "current":
		return tone{label: "Herdr 已集成", fg: successFg, bg: successBG}
	case "outdated":
		return tone{label: "Herdr 需更新", fg: warningFg, bg: warningBG}
	case "not_installed":
		return tone{label: "Herdr 未集成", fg: mutedFg, bg: mutedBG}
	}
	return tone{label: "Herdr 未知", fg: mutedFg, bg: mutedBG}
}

func badge(label string, t tone) ui.Element {
	return ui.Badge(label).Style(badgeStyle, s.Background(t.bg), s.TextColor(t.fg))
}

func statusDot(t tone) ui.Element {
	return ui.Box().Style(dotStyle, s.Background(t.fg)).Label(t.label)
}

// card is a bordered content surface.
func card(fn func()) ui.Element {
	return ui.Column().Style(cardStyle).Children(fn)
}

// sectionTitle is a heading above a card.
func sectionTitle(title, hint string) ui.Element {
	return ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(title).Style(headerStyle)
		if hint != "" {
			ui.Text(hint).Style(secondaryStyle)
		}
	})
}

// row is a horizontal line of content.
func row(fn func()) ui.Element {
	return ui.Row().Style(rowStyle).Children(fn)
}

// iconButton is an icon-only control with a name and a tooltip.
func iconButton(label string, ic *ui.SVG, onClick func()) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(iconButtonStyle).OnClick(onClick)
	b.Children(func() { ui.Icon(ic).Style(s.Width(15), s.Height(15)) })
	return b
}

// actionButton is a small button with an icon and a label.
func actionButton(label string, ic *ui.SVG, onClick func()) ui.Element {
	b := ui.Button("").Label(label).Style(smallButton).OnClick(onClick)
	b.Children(func() {
		if ic != nil {
			ui.Icon(ic).Style(s.Width(13), s.Height(13))
		}
		ui.Text(label).Style(s.NoWrap(true))
	})
	return b
}

// copyText writes text to the clipboard and says so.
func copyText(text, message string) {
	c := ui.Current()
	c.WriteClipboard(text)
	if message != "" {
		c.Toast(message)
	}
}

// emptyState is one line of explanation and one primary action.
func emptyState(title, text, action string, onAction func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(40, 24), s.Gap(12),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(56), s.Height(56), s.Radius(999),
			s.Background(successBG), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconCheck).Style(s.Width(28), s.Height(28), s.TextColor(successFg))
		})
		ui.Text(title).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		ui.Text(text).Style(secondaryStyle, s.TextAlign(s.Center), s.MaxWidth(400), s.LineHeight(1.45))
		if action != "" {
			ui.PrimaryButton(action).Style(s.Margin(6, 0, 0, 0)).OnClick(onAction)
		}
		ui.Text("在 Herdr 中调用 /weeco 开始协作").Style(captionStyle, s.TextAlign(s.Center))
	})
}

// commandCard is an L1 command: the user copies it and runs it themselves.
func commandCard(command, hint, docsURL string, onRecheck func()) ui.Element {
	return ui.Column().Style(codeStyle, s.Gap(8)).Children(func() {
		row(func() {
			ui.Icon(iconTerm).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			ui.Text("在终端运行").Style(captionStyle, s.Grow(1))
			actionButton("复制命令", iconCopy, func() { copyText(command, "命令已复制") })
		})
		ui.Text(command).Style(monoStyle).Selectable()
		if hint != "" {
			ui.Text(hint).Style(captionStyle)
		}
		if docsURL != "" || onRecheck != nil {
			row(func() {
				if docsURL != "" {
					ui.Button("打开文档").Style(plainButton).OnClick(func() {
						ui.Current().OpenURL(docsURL)
					})
				}
				if onRecheck != nil {
					ui.Button("重新检测").Style(plainButton).OnClick(onRecheck)
				}
			})
		}
	})
}

// findingCard shows one finding: severity, title, impact, and how to fix it.
func findingCard(f app.Finding, onNavigate func(string), onRecheck func()) ui.Element {
	t := severityTone(f.Severity)
	return ui.Column().Style(cardStyle, s.Gap(10)).Children(func() {
		row(func() {
			statusDot(t)
			ui.Text(t.label).Style(captionStyle, s.TextColor(t.fg), s.FontWeight(s.Medium))
			ui.Spacer()
			if len(f.Evidence) > 0 {
				ui.Text(fmt.Sprintf("%d 条证据", len(f.Evidence))).Style(captionStyle)
			}
		})
		ui.Text(f.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(f.Summary).Style(secondaryStyle, s.LineHeight(1.45))
		if f.Detail != "" {
			ui.Text(f.Detail).Style(captionStyle, s.LineHeight(1.4))
		}

		var command *app.Action
		var docs string
		for i := range f.Actions {
			action := f.Actions[i]
			switch action.Kind {
			case app.ActionCopy:
				command = &f.Actions[i]
			case app.ActionOpenURL:
				if docs == "" {
					docs = action.Value
				}
			}
		}
		if command != nil {
			commandCard(command.Value, command.Hint, docs, onRecheck)
		}
		var buttons []app.Action
		for _, action := range f.Actions {
			if action.Kind == app.ActionCopy || action.Kind == app.ActionOpenURL {
				continue
			}
			// The command card already offers a rerun.
			if command != nil && action.Kind == app.ActionRecheck {
				continue
			}
			buttons = append(buttons, action)
		}
		if len(buttons) > 0 {
			row(func() {
				for _, action := range buttons {
					a := action
					label := a.Label
					if label == "" {
						label = "继续"
					}
					ui.Button(label).Style(smallButton).OnClick(func() {
						switch a.Kind {
						case app.ActionNavigate:
							onNavigate(a.Value)
						case app.ActionRecheck:
							onRecheck()
						case app.ActionOpenURL:
							ui.Current().OpenURL(a.Value)
						}
					})
				}
			})
		}
	})
}

// keyValue is a label and its value, as the About page's grouped rows.
func keyValue(label, value string, mono bool) ui.Element {
	return keyRow(label, func() {
		ui.Text(value).Style(keyTextStyle(mono), s.Grow(1)).Selectable()
	})
}

// keyValueFn is keyValue with a value that follows a signal.
func keyValueFn(label string, value func() string, mono bool) ui.Element {
	return keyRow(label, func() {
		ui.Text(value).Style(keyTextStyle(mono), s.Grow(1)).Selectable()
	})
}

func keyTextStyle(mono bool) s.Attr {
	if mono {
		return monoStyle
	}
	return bodyStyle
}

func keyRow(label string, content func()) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(34), s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(separator), s.Padding(0, 0),
	).Children(func() {
		ui.Text(label).Style(bodyStyle, s.Width(96), s.TextColor(s.Palette.TextMuted))
		content()
	})
}

// divider is a low-contrast line.
func divider() ui.Element { return ui.Box().Style(dividerStyle) }
