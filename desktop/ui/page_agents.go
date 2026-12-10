package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

const (
	agentFilterAll       = "all"
	agentFilterInstalled = "installed"
	agentFilterEnabled   = "enabled"
	agentFilterMissing   = "missing"
)

var (
	agentsToolbar = s.Of(s.Width(s.Fill), s.Height(34), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10))
	// filterPill is one state filter: a flat label that gains the raised
	// white pill only when chosen, so the row reads as one control.
	filterPill = s.Of(
		s.Height(26), s.Padding(0, 8), s.Radius(6), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(s.Transparent),
		s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(hoverRow)),
	)
	filterPillOn = s.Of(
		filterPill,
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		s.BorderColor(cardBorder),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.10)}),
	)
	filterText = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.NoWrap(true))
	// groupCard is one dense group of rows. It is a single rounded surface
	// with hairlines inside, not a card per Agent.
	groupCard = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Radius(12),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
		s.Overflow(s.Clip),
	)
	agentRowStyle = s.Of(
		s.Width(s.Fill), s.Height(46), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 12), s.Gap(10),
	)
	missingRowStyle = s.Of(
		s.Width(s.Fill), s.Height(40), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 12), s.Gap(8),
	)
	agentNameCol = s.Of(
		s.Width(184), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true),
	)
	agentNameStyle   = s.Of(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true))
	agentVersionText = s.Of(s.FontSize(9), s.Font(monoFamily()), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	skillPathText    = s.Of(s.FontSize(10.5), s.Font(monoFamily()), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	statusCol        = s.Of(s.Width(112), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.NoShrink(true))
	statusText       = s.Of(s.FontSize(10.5), s.NoWrap(true))
	groupLabelStyle  = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	groupCountStyle  = s.Of(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
	rowIconButton    = s.Of(
		s.Width(18), s.Height(18), s.Padding(0), s.Radius(4), s.Justify(s.Center),
		s.Background(s.Transparent), s.BorderWidth(0), s.NoShrink(true),
		s.Hover(s.Background(hoverRow)),
	)
)

func (a *App) agentsPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).
		TrackScroll(a.scrollFor(PageAgents)).Children(func() {
		ui.Column().Style(contentColumnStyle()).Children(func() {
			ui.Column().Style(contentInner, s.Gap(16)).Children(func() {
				ui.Show(func() bool { return a.detectErr.Get() != "" }, func() {
					a.detectionErrorRow()
				})
				a.agentsToolbarView()
				ui.Show(func() bool { return a.checking() }, func() {
					a.agentsLoadingRows()
				})
				ui.Show(func() bool { return !a.checking() }, func() {
					ui.Show(func() bool { return !a.reportValue().GeneratedAt.IsZero() }, func() {
						a.agentsList()
					})
				})
			})
		})
	})
}

// agentCounts is what the filters say: how many Agents are installed, ready,
// and missing from this machine.
type agentCounts struct {
	installed, enabled, missing, total int
}

// agentCountsPeek is agentCounts without subscribing, for a list built in a
// branch; the list's own key carries every change that matters.
func (a *App) agentCountsPeek() agentCounts {
	var c agentCounts
	for _, st := range a.agents {
		ar := st.report.Peek()
		c.total++
		if !ar.Installed {
			c.missing++
			continue
		}
		c.installed++
		if agentReady(ar) {
			c.enabled++
		}
	}
	return c
}

func (a *App) agentCounts() agentCounts {
	var c agentCounts
	for _, st := range a.agents {
		ar := st.report.Get()
		c.total++
		if !ar.Installed {
			c.missing++
			continue
		}
		c.installed++
		if agentReady(ar) {
			c.enabled++
		}
	}
	return c
}

func (a *App) agentsToolbarView() {
	size := ui.Current().Size()
	ui.Row().Style(agentsToolbar).Children(func() {
		ui.Row().Style(
			s.Gap(2), s.Align(s.Center), s.Padding(3), s.Radius(8),
			s.Background(insetBG), s.NoShrink(true),
		).Children(func() {
			for _, f := range []struct {
				id    string
				label string
				count func(agentCounts) int
			}{
				{agentFilterAll, "全部", func(c agentCounts) int { return c.total }},
				{agentFilterInstalled, "已安装", func(c agentCounts) int { return c.installed }},
				{agentFilterEnabled, "已启用", func(c agentCounts) int { return c.enabled }},
				{agentFilterMissing, "未安装", func(c agentCounts) int { return c.missing }},
			} {
				f := f
				text := func() string {
					return fmt.Sprintf("%s %d", f.label, f.count(a.agentCounts()))
				}
				b := ui.Button("").Style(s.Dynamic(func() s.Attr {
					if a.agentFilter.Get() == f.id {
						return filterPillOn
					}
					return filterPill
				}))
				b.Label(text)
				b.OnClick(func() { a.agentFilter.Set(f.id) })
				b.Children(func() {
					ui.Text(text).Style(filterText, s.Dynamic(func() s.Attr {
						if a.agentFilter.Get() == f.id {
							return s.TextColor(s.Palette.Text)
						}
						return s.TextColor(s.Palette.TextMuted)
					}))
				})
			}
		})
		ui.Spacer()

		input := ui.SearchField(a.agentSearch)
		input.Placeholder("筛选 Agent").Label("筛选 Agent")
		input.Style(
			s.Height(26), s.Radius(6), s.FontSize(11),
			s.Background(fieldBG), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Width(func() s.Length {
				if size.Get().Width < 820 {
					return 150
				}
				return 190
			}),
		)
		a.focusSearch = func() { input.Focus() }

		ui.Text(func() string {
			return formatClock(a.reportValue().GeneratedAt.UnixNano())
		}).Style(s.FontSize(10), s.Font(monoFamily()), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		refresh := ui.Button("").Label("重新检测").Style(iconButton).OnClick(a.recheck)
		refresh.Tooltip("重新检测 ⌘R")
		refresh.Children(func() {
			ui.Show(func() bool { return a.busy.Get() }, func() {
				ui.Spinner().Label("正在检测").Style(s.Width(13), s.Height(13))
			})
			ui.Show(func() bool { return !a.busy.Get() }, func() {
				ui.Icon(iconRefresh).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

// matchesSearch is the live filter: name or ID, case-insensitive.
func matchesSearch(ar app.AgentReport, query string) bool {
	if query == "" {
		return true
	}
	q := strings.ToLower(strings.TrimSpace(query))
	return strings.Contains(strings.ToLower(ar.Name), q) ||
		strings.Contains(strings.ToLower(ar.ID), q)
}

func (a *App) visibleInstalled() []*agentState {
	filter := a.agentFilter.Peek()
	query := a.agentSearch.Peek()
	var out []*agentState
	for _, st := range a.agents {
		ar := st.report.Peek()
		if !ar.Installed || !matchesSearch(ar, query) {
			continue
		}
		switch filter {
		case agentFilterEnabled:
			if !agentReady(ar) {
				continue
			}
		case agentFilterMissing:
			continue
		}
		out = append(out, st)
	}
	return out
}

func (a *App) visibleMissing() []*agentState {
	filter := a.agentFilter.Peek()
	query := a.agentSearch.Peek()
	if filter == agentFilterInstalled || filter == agentFilterEnabled {
		return nil
	}
	var out []*agentState
	for _, st := range a.agents {
		ar := st.report.Peek()
		if ar.Installed || !matchesSearch(ar, query) {
			continue
		}
		out = append(out, st)
	}
	return out
}

// agentsListKey is the comparable state the list is rebuilt for. The
// report holds slices, so this key names only what the rows show.
type agentsListKey struct {
	filter string
	search string
	open   bool
	key    string
}

func (a *App) agentsListKeyNow() agentsListKey {
	var b strings.Builder
	for _, st := range a.agents {
		ar := st.report.Get()
		problem, _ := agentProblem(ar)
		fmt.Fprintf(&b, "%s|%v|%s|%s|%s|%s|%s|%v|%s|%s\n",
			ar.ID, ar.Installed, ar.Name, ar.Version,
			ar.Skill.State, ar.Skill.Path, ar.HerdrIntegration.State,
			st.busy.Get(), st.err.Get(), problem)
	}
	return agentsListKey{
		filter: a.agentFilter.Get(),
		search: a.agentSearch.Get(),
		open:   a.missingOpen.Get(),
		key:    b.String(),
	}
}

func (a *App) agentsList() {
	ui.DynamicOn(func() agentsListKey { return a.agentsListKeyNow() }, func(_ agentsListKey) {
		installed := a.visibleInstalled()
		missing := a.visibleMissing()
		if len(installed) == 0 && len(missing) == 0 {
			a.agentsEmptyState()
			return
		}
		counts := a.agentCountsPeek()
		ui.Column().Style(s.Gap(16)).Children(func() {
			if len(installed) > 0 {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(fmt.Sprintf("已安装 %d", counts.installed)).Style(groupLabelStyle)
					})
					ui.Column().Style(groupCard).Children(func() {
						for i, st := range installed {
							if i > 0 {
								agentSeparator()
							}
							st := st
							a.agentRow(st)
						}
					})
				})
			}
			if len(missing) > 0 {
				a.missingGroup(counts)
			}
		})
	})
}

func agentSeparator() {
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, 12)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(separator))
	})
}

func (a *App) agentsEmptyState() {
	ui.Column().Style(
		s.Width(s.Fill), s.MinHeight(180), s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
	).Children(func() {
		ui.Text("没有匹配的 Agent").Style(bodyStyle, s.TextColor(s.Palette.TextMuted))
		b := ui.Button("").Label("清除筛选").Style(compactButton)
		b.OnClick(func() {
			a.agentFilter.Set(agentFilterAll)
			a.agentSearch.Set("")
		})
		b.Children(func() { ui.Text("清除筛选").Style(s.FontSize(12), s.NoWrap(true)) })
	})
}

// agentRow is one installed Agent: name and version, the skill path, the
// state, and the spring switch. The row is the whole interaction; the same
// actions are in its context menu.
func (a *App) agentRow(st *agentState) {
	ar := st.report.Peek()
	path := ar.Skill.Path
	if path == "" {
		path = app.SkillLinkPath(ar.ID)
	}
	row := ui.Row().Style(agentRowStyle)
	row.ContextMenu(func(m *ui.Menu) {
		on := agentReady(st.report.Peek())
		label := "启用"
		if on {
			label = "停用"
		}
		m.Item(label).OnClick(func() { a.requestAgent(st, !on) })
		m.Separator()
		m.Item(revealLabel() + "技能目录").OnClick(func() {
			if a.svc.Skills != nil {
				_ = a.svc.Skills.Reveal(st.id)
			}
		})
		m.Item("复制技能路径").OnClick(func() {
			a.copyToClipboard("skill-"+st.id, st.report.Peek().Skill.Path)
		})
		m.Separator()
		m.Item("重新检测").OnClick(a.recheck)
	})
	row.Children(func() {
		ui.Row().Style(agentNameCol).Children(func() {
			agentMark(ar.Name, 22)
			ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
				ui.Text(ar.Name).Style(agentNameStyle)
				ui.Text("v" + orDash(ar.Version)).Style(agentVersionText)
			})
		})
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Text(func() string { return app.DisplayPath(path) }).Style(skillPathText, s.Grow(1), s.MinWidth(0)).TooltipTruncated()
			cp := ui.Button("").Label("复制技能路径").Style(rowIconButton)
			cp.OnClick(func() { a.copyToClipboard("skill-"+st.id, path) })
			cp.Children(func() {
				ui.Icon(iconCopy).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted))
			})
			rv := ui.Button("").Label(revealLabel() + "技能目录").Style(rowIconButton)
			rv.OnClick(func() {
				if a.svc.Skills != nil {
					_ = a.svc.Skills.Reveal(st.id)
				}
			})
			rv.Children(func() {
				ui.Icon(iconFolder).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Row().Style(statusCol).Children(func() {
			ui.Show(func() bool { return st.busy.Get() }, func() {
				ui.Spinner().Style(s.Width(10), s.Height(10), s.NoShrink(true))
				ui.Text("切换中…").Style(statusText, s.TextColor(s.Palette.TextMuted))
			})
			ui.Show(func() bool { return !st.busy.Get() }, func() {
				on := agentReady(ar)
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(4), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if on {
						return s.Background(successFg)
					}
					return s.Background(s.Transparent)
				}), s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted)).Label(func() string {
					if on {
						return "已就绪"
					}
					return "未启用"
				})
				ui.Text(func() string {
					if on {
						return "已就绪"
					}
					return "未启用"
				}).Style(statusText, s.Dynamic(func() s.Attr {
					if on {
						return s.TextColor(successFg)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
		})
		pos := switchKnobPosition(st.enabled)
		ui.Box().Style(s.Width(36), s.Height(20), s.NoShrink(true)).Children(func() {
			switchControl(st.enabled, pos,
				"为 "+agentDisplayName(st)+" 启用 weeco 技能与 Herdr integration").
				Disabled(func() bool { return st.busy.Get() }).
				OnChange(func() { a.toggleAgent(st) })
			ui.Show(func() bool { return st.busy.Get() }, func() {
				ui.Spinner().Label("正在为 " + agentDisplayName(st) + " 切换").
					Style(s.Dynamic(func() s.Attr {
						left := float32(4) + clampUnit(pos.Get())*16
						return s.Of(
							s.Position(s.Absolute), s.Left(left), s.Top(4),
							s.Width(12), s.Height(12), s.NoShrink(true),
							s.TextColor(s.Hex("#8E8E93")),
						)
					}))
			})
		})
	})
	ui.Show(func() bool { return st.err.Get() != "" }, func() {
		row := ui.Row().Style(s.Width(s.Fill), s.Padding(0, 12, 6, 12))
		row.ContextMenu(func(m *ui.Menu) {
			if detail := st.errDetail.Peek(); detail != "" {
				m.Item("复制原始错误").OnClick(func() {
					a.copyToClipboard("agent-error-"+st.id, detail)
				})
			}
		})
		row.Children(func() {
			// The row shows the Chinese summary; the original error stays in
			// the tooltip and the context menu rather than in the user's face.
			ui.Text(func() string { return st.err.Get() }).Style(
				s.FontSize(10.5), s.TextColor(dangerFg), s.Grow(1), s.SingleLine(true),
			).Tooltip(detailTooltip(st.err, st.errDetail))
		})
	})
	if problem, color := agentProblem(ar); problem != "" {
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 12, 6, 12), s.Gap(5), s.Align(s.Center)).Children(func() {
			ui.Icon(iconWarning).Style(s.Width(10), s.Height(10), s.TextColor(color), s.NoShrink(true))
			ui.Text(problem).Style(
				s.FontSize(10.5), s.TextColor(color), s.Grow(1), s.SingleLine(true),
			).TooltipTruncated()
		})
	}
}

// agentProblem is the CLI problem that belongs to this Agent's row. Missing
// CLIs are already expressed by the uninstalled group; skill and integration
// states are expressed by the switch, so only probe/version findings are
// repeated here.
func agentProblem(rep app.AgentReport) (string, s.Color) {
	for _, f := range rep.Findings {
		if !strings.HasPrefix(f.ID, "agent.") || strings.HasSuffix(f.ID, ".missing") {
			continue
		}
		text := strings.TrimSpace(f.Summary)
		if text == "" {
			text = strings.TrimSpace(f.Title)
		}
		if text != "" {
			return text, severityTone(f.Severity).fg
		}
	}
	return "", mutedFg
}

func (a *App) missingGroup(counts agentCounts) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(fmt.Sprintf("未安装 %d", counts.missing)).Style(groupLabelStyle)
			ui.Text("本机未检测到 CLI").Style(groupCountStyle)
			ui.Spacer()
			b := ui.Button("").Style(linkButton)
			b.Label(func() string {
				if a.missingOpen.Get() {
					return "收起"
				}
				return "展开"
			})
			b.OnClick(func() { a.missingOpen.Update(func(open bool) bool { return !open }) })
			b.Children(func() {
				ui.Text(func() string {
					if a.missingOpen.Get() {
						return "收起"
					}
					return "展开"
				}).Style(linkButtonText)
			})
		})
		// The list's own key carries the fold, so the rows are built only
		// when it is open rather than under a second reactive branch.
		if a.missingOpen.Peek() {
			ui.Column().Style(groupCard).Children(func() {
				missing := a.visibleMissing()
				for i, st := range missing {
					if i > 0 {
						agentSeparator()
					}
					a.missingRow(st)
				}
			})
		}
	})
}

func agentDisplayName(st *agentState) string {
	if name := strings.TrimSpace(st.report.Peek().Name); name != "" {
		return name
	}
	return app.AgentLabel(st.id)
}

func (a *App) missingRow(st *agentState) {
	name := agentDisplayName(st)
	ui.Row().Style(missingRowStyle).Children(func() {
		ui.Box().Style(s.Opacity(0.55)).Children(func() {
			agentMark(name, 20)
		})
		ui.Text(name).Style(agentNameStyle, s.TextColor(s.Palette.TextMuted))
		ui.Text("未检测到 CLI").Style(groupCountStyle)
		ui.Spacer()
		docs := ui.Button("").Label("安装文档").Style(compactButton)
		docs.OnClick(func() { ui.Current().OpenURL("https://herdr.dev/tui/docs/install/#agents") })
		docs.Children(func() {
			ui.Text("安装文档").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			ui.Icon(iconExternal).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// agentsLoadingRows is the first frame and recheck state: one compact row
// per supported Agent, each with its own loading line.
func (a *App) agentsLoadingRows() {
	ui.Column().Style(groupCard).Children(func() {
		for i, st := range a.agents {
			if i > 0 {
				agentSeparator()
			}
			ui.Row().Style(agentRowStyle).Children(func() {
				agentMark(agentDisplayName(st), 22)
				ui.Text(app.AgentLabel(st.id)).Style(agentNameStyle)
				ui.Spacer()
				ui.Spinner().Label("检查中："+app.AgentLabel(st.id)).
					Style(s.Width(13), s.Height(13), s.NoShrink(true))
				ui.Text("检查中").Style(statusText, s.TextColor(s.Palette.TextMuted))
			})
		}
	})
}
