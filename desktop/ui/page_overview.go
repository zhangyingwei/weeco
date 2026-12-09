package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// The overview is one check list, as a Mac settings page: a section header
// above an inset group, one row per check item. A check keeps its place
// whether it passes or fails; a failing check shows its problem inline,
// never as a separate finding row and never behind a disclosure.
var (
	listRowStyle = s.Of(settingsRow, s.Padding(8, 16))
	// checkRowStyle is the one row height every overview check uses: title
	// and one supporting line, centered, so passing and failing rows keep
	// the same rhythm. Longer details live in the row's tooltip.
	checkRowStyle = s.Of(settingsRow, s.Gap(10))
)

type checkKind int

const (
	checkPassing checkKind = iota
	checkProblem
	checkRecent
)

type overviewCheck struct {
	ID       string
	Kind     checkKind
	First    bool
	Title    string
	Detail   string
	Findings []app.Finding
}

func (a *App) overviewPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				settingsPageHeader(iconOverview, "概览", "检查基础环境，确认 weeco 可以开始工作。")
				a.overviewChecks()
			})
		})
	})
}

func (a *App) overviewChecks() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		settingsSectionTitle("基础环境", "")
		ui.Show(func() bool { return a.checking() }, func() {
			loadingCheckGroup(func() []loadingCheck {
				rep := a.reportValue()
				if rep.GeneratedAt.IsZero() {
					return loadingCheckList()
				}
				// A recheck keeps the same check rows the last report
				// produced, so nothing jumps while the new answer lands.
				return loadingChecksFrom(overviewCheckList(rep))
			})
		})
		ui.Show(func() bool { return !a.checking() }, func() {
			ui.Column().Style(settingsGroup).Children(func() {
				ui.For(func() []overviewCheck {
					return overviewCheckList(a.reportValue())
				}, func(check overviewCheck) string { return check.ID }, func(check overviewCheck) {
					if !check.First {
						settingsSeparator()
					}
					switch check.Kind {
					case checkProblem:
						a.problemCheckRow(check)
					case checkPassing:
						passingCheckRow(check)
					case checkRecent:
						a.recentCheckRow()
					}
				})
			})
		})
	})
}

// overviewStatus is the checklist's one status line: the page header carries
// the page's name, so the status only gives the count. It sits at the end of
// the recent-check row, next to the action that runs the checks again, so
// the result and the way to refresh it stay together. While checking, the
// status says so; otherwise it gives the count.
func (a *App) overviewStatus() {
	ui.Badge(func() string {
		if a.checking() {
			return "检查中"
		}
		if n := len(overviewFindings(a.reportValue())); n > 0 {
			return fmt.Sprintf("%d 项需要处理", n)
		}
		return "一切正常"
	}).Style(badgeStyle, s.NoShrink(true), s.Dynamic(func() s.Attr {
		if a.checking() {
			return s.Background(infoBG)
		}
		if findings := overviewFindings(a.reportValue()); len(findings) > 0 {
			return s.Background(worstTone(findings).bg)
		}
		return s.Background(successBG)
	}), s.Dynamic(func() s.Attr {
		if a.checking() {
			return s.TextColor(infoFg)
		}
		if findings := overviewFindings(a.reportValue()); len(findings) > 0 {
			return s.TextColor(worstTone(findings).fg)
		}
		return s.TextColor(successFg)
	}))
}

// checking is true while the first probe runs or a recheck is in flight:
// every check row then shows its own loading line instead of a status.
func (a *App) checking() bool {
	return a.busy.Get() || a.reportValue().GeneratedAt.IsZero()
}

// loadingCheck is one row of the checklist before the report lands. Only the
// basic environment is shown; Agent checks belong to the Agent page.
type loadingCheck struct {
	ID    string
	Title string
	First bool
}

func loadingCheckList() []loadingCheck {
	var out []loadingCheck
	for _, title := range []string{"全局配置", "Herdr 安装与本地服务"} {
		out = append(out, loadingCheck{ID: title, Title: title})
	}
	for i := range out {
		out[i].First = i == 0
	}
	return out
}

func loadingCheckGroup(checks func() []loadingCheck) {
	ui.Column().Style(settingsGroup).Children(func() {
		ui.For(checks,
			func(check loadingCheck) string { return check.ID }, func(check loadingCheck) {
				if !check.First {
					settingsSeparator()
				}
				ui.Row().Style(checkRowStyle).Children(func() {
					ui.Spinner().Label("检查中："+check.Title).
						Style(s.Width(14), s.Height(14), s.NoShrink(true))
					ui.Text(check.Title).Style(bodyStyle, s.SingleLine(true))
					ui.Spacer()
					ui.Text("检查中").Style(captionStyle, s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				})
			})
	})
}

// loadingChecksFrom reuses the last report's check rows for a recheck, with
// their titles only: the rows stay put, and each shows its own loading line.
func loadingChecksFrom(checks []overviewCheck) []loadingCheck {
	out := make([]loadingCheck, 0, len(checks))
	for _, check := range checks {
		title := check.Title
		if check.Kind == checkRecent {
			title = "最近检测"
		}
		if title == "" {
			continue
		}
		out = append(out, loadingCheck{ID: check.ID, Title: title})
	}
	for i := range out {
		out[i].First = i == 0
	}
	return out
}

// overviewLoading is the first frame's page: the check list with a loading
// line on every row, under the same header and section the loaded page
// shows. The toolbar says a check is in flight.
func (a *App) overviewLoading() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				settingsPageHeader(iconOverview, "概览", "检查基础环境，确认 weeco 可以开始工作。")
				ui.Column().Style(s.Gap(8)).Children(func() {
					settingsSectionTitle("基础环境", "")
					loadingCheckGroup(loadingCheckList)
				})
			})
		})
	})
}

// overviewCheckList walks the basic environment checks in one fixed order:
// config first, then Herdr. The App installs and owns the weeco CLI and
// skill source, so they are not routine rows; an install or skill-source
// finding still appears in its fixed slot when the App's own components are
// broken. Agent CLIs, skill links, Herdr integrations and the Herdr session
// belong to the Agent integration feature and are not repeated here. A
// finding with no check slot goes to one final "其他检查" row rather than
// disappearing.
func overviewCheckList(rep app.Report) []overviewCheck {
	findings := overviewFindings(rep)
	used := make([]bool, len(findings))
	passes := map[string]normalItem{}
	for _, item := range normalItems(rep) {
		passes[item.ID] = item
	}
	var out []overviewCheck

	take := func(match func(app.Finding) bool) []app.Finding {
		var matched []app.Finding
		for i := range findings {
			if used[i] || !match(findings[i]) {
				continue
			}
			used[i] = true
			matched = append(matched, findings[i])
		}
		return matched
	}
	addSlot := func(id, title string, match func(app.Finding) bool) {
		if matched := take(match); len(matched) > 0 {
			out = append(out, overviewCheck{
				ID: "check-" + id, Kind: checkProblem, Title: title, Findings: matched,
			})
			return
		}
		if item, ok := passes[id]; ok {
			out = append(out, overviewCheck{
				ID: id, Kind: checkPassing, Title: item.Title, Detail: item.Detail,
			})
		}
	}

	addSlot("install", "weeco 安装", func(f app.Finding) bool {
		return strings.HasPrefix(f.ID, "install.")
	})
	addSlot("config", "全局配置", func(f app.Finding) bool {
		return strings.HasPrefix(f.ID, "config.")
	})
	addSlot("herdr", "Herdr 安装与本地服务", func(f app.Finding) bool {
		return strings.HasPrefix(f.ID, "herdr.")
	})
	addSlot("skills", "唯一技能源", func(f app.Finding) bool {
		return strings.HasPrefix(f.ID, "skills.")
	})

	var leftovers []app.Finding
	for i := range findings {
		if !used[i] {
			leftovers = append(leftovers, findings[i])
		}
	}
	if len(leftovers) > 0 {
		out = append(out, overviewCheck{
			ID: "check-other", Kind: checkProblem, Title: "其他检查", Findings: leftovers,
		})
	}

	out = append(out, overviewCheck{ID: "recent", Kind: checkRecent})
	for i := range out {
		out[i].First = i == 0
	}
	return out
}

// problemCheckRow is one check that fails: the check's own name stays the
// row title. It uses the same two-line row as a passing check, so every row
// is the same height; fix actions sit as text buttons at the trailing edge.
// The full summary, detail and copyable command are in the row's tooltip.
func (a *App) problemCheckRow(check overviewCheck) {
	t := worstTone(check.Findings)
	summary := ""
	if len(check.Findings) == 1 {
		summary = check.Findings[0].Summary
	} else {
		var parts []string
		for _, f := range check.Findings {
			if s := strings.TrimSpace(f.Summary); s != "" {
				parts = append(parts, s)
			}
		}
		summary = strings.Join(parts, "；")
	}
	subtitle := t.label
	if summary != "" {
		subtitle += " · " + summary
	}
	links := findingActions(check.Findings, a.navigate, a.recheck)
	ui.Row().Style(checkRowStyle).Children(func() {
		ui.Icon(t.icon).Style(s.Width(16), s.Height(16), s.TextColor(t.fg), s.NoShrink(true))
		content := ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(check.Title).Style(bodyStyle, s.FontWeight(s.Medium), s.SingleLine(true))
			ui.Text(subtitle).Style(captionStyle, s.SingleLine(true))
		})
		if tip := findingTooltip(check.Findings); tip != "" {
			content.Tooltip(tip)
		}
		if len(links) > 0 {
			ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				for _, link := range links {
					button := textButton(link.label, t.fg, t.bg, link.run)
					if link.hint != "" {
						button.Tooltip(link.hint)
					}
				}
			})
		}
	})
}

// findingTooltip keeps the detail and command that the compact row cannot
// show inline. Summary is included too, so a truncated subtitle stays
// readable on hover.
func findingTooltip(findings []app.Finding) string {
	var parts []string
	seen := map[string]bool{}
	add := func(text string) {
		text = strings.TrimSpace(text)
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		parts = append(parts, text)
	}
	for _, f := range findings {
		add(f.Summary)
		add(f.Detail)
		for _, action := range f.Actions {
			if action.Kind == app.ActionCopy {
				add(action.Value)
			}
		}
	}
	return strings.Join(parts, "\n")
}

type checkAction struct {
	label string
	run   func()
	hint  string
}

// findingActions collects the fixes the findings offer, in order and without
// duplicates, so a check row shows each action once. The same actions used
// to be buttons under the row; they are text buttons at its trailing edge.
func findingActions(findings []app.Finding, onNavigate func(string), onRecheck func()) []checkAction {
	var out []checkAction
	seen := map[string]bool{}
	for _, f := range findings {
		for _, action := range f.Actions {
			key := string(action.Kind) + "\x00" + action.Value + "\x00" + action.Label
			if seen[key] {
				continue
			}
			seen[key] = true
			act := action
			label := strings.TrimSpace(act.Label)
			if label == "" {
				switch act.Kind {
				case app.ActionCopy:
					label = "复制"
				case app.ActionOpenURL:
					label = "打开"
				case app.ActionNavigate:
					label = "前往"
				case app.ActionRecheck:
					label = "重新检测"
				default:
					label = "继续"
				}
			}
			hint := ""
			if act.Kind == app.ActionCopy {
				hint = act.Value
			}
			out = append(out, checkAction{label: label, hint: hint, run: func() {
				switch act.Kind {
				case app.ActionCopy:
					copyText(act.Value, "命令已复制")
				case app.ActionOpenURL:
					ui.Current().OpenURL(act.Value)
				case app.ActionNavigate:
					onNavigate(act.Value)
				case app.ActionRecheck:
					onRecheck()
				}
			}})
		}
	}
	return out
}

func textButton(label string, fg, bg s.Color, onClick func()) ui.Element {
	b := ui.Button(label).Label(label).Style(
		s.Height(24), s.Padding(0, 6), s.Radius(5), s.FontSize(12), s.FontWeight(s.Medium),
		s.TextColor(fg), s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(bg)),
	)
	b.OnClick(onClick)
	return b
}

// passingCheckRow is one check that passed, under the same check name and
// row height a failing row uses.
func passingCheckRow(check overviewCheck) {
	ui.Row().Style(checkRowStyle).Children(func() {
		ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(successFg), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(check.Title).Style(bodyStyle, s.SingleLine(true))
			if check.Detail != "" {
				ui.Text(check.Detail).Style(captionStyle, s.SingleLine(true)).TooltipTruncated()
			}
		})
		ui.Text("通过").Style(captionStyle, s.TextColor(successFg), s.NoShrink(true))
	})
}

// recentCheckRow ends the list with when the checks last ran, the result's
// one-word status and the action that runs them again. It is not a check, so
// it carries no pass mark; the result and the recheck live here rather than
// in the toolbar, so the row says everything about the last run in one place.
func (a *App) recentCheckRow() {
	ui.Row().Style(checkRowStyle).Children(func() {
		ui.Text("最近检测").Style(bodyStyle, s.NoShrink(true))
		ui.Text(func() string {
			return formatTime(a.reportValue().GeneratedAt)
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Spacer()
		a.overviewStatus()
		a.recheckButton()
	})
}

func worstTone(findings []app.Finding) tone {
	worst := tone{label: "提示", fg: infoFg, bg: infoBG, icon: iconInfo}
	rank := -1
	for _, f := range findings {
		r := 1
		t := severityTone(f.Severity)
		switch f.Severity {
		case app.SeverityBlocker:
			r = 3
		case app.SeverityWarning:
			r = 2
		case app.SeverityInfo:
			r = 1
		case app.SeverityOK:
			continue
		default:
			// A newer detector may use a severity this build does not know.
			// It is still a problem row, so never paint it as success.
			t = tone{label: "提示", fg: infoFg, bg: infoBG, icon: iconInfo}
		}
		if r > rank {
			rank = r
			worst = t
		}
	}
	return worst
}

type normalItem struct {
	ID     string
	Title  string
	Detail string
}

func normalItems(rep app.Report) []normalItem {
	var out []normalItem
	if path := app.DisplayPath(rep.Config.Path); path != "" {
		out = append(out, normalItem{
			ID: "config", Title: "全局配置", Detail: path + " · 已加载",
		})
	}
	if rep.Herdr.Installed && rep.Herdr.ServerRunning && rep.Herdr.Compatible {
		out = append(out, normalItem{
			ID: "herdr", Title: "Herdr 安装与本地服务",
			Detail: fmt.Sprintf("已安装 v%s · 协议 %d · 服务已运行", rep.Herdr.Version, rep.Herdr.Protocol),
		})
	}
	return out
}
