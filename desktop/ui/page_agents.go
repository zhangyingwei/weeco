package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

func (a *App) agentsPage() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				settingsPageHeader(iconAgents, "Agent 集成", "打开开关即可为 Agent 启用 weeco 技能与 Herdr integration。")
				// The last check's time and counts sit above the lists they
				// describe, so the recheck stays in place while a recheck
				// runs and stays visible without scrolling at small heights.
				ui.Show(func() bool { return !a.reportValue().GeneratedAt.IsZero() }, func() {
					ui.Column().Style(settingsGroup).Children(func() {
						a.detectionRow("最近检测", a.agentsDetection, s.Padding(12, 16))
					})
				})
				ui.Show(func() bool { return a.checking() }, func() {
					a.agentsLoadingRows()
				})
				ui.Show(func() bool { return !a.checking() }, func() {
					a.agentsList()
				})
			})
		})
	})
}

// agentsDetection is the recent-check row's subtitle: when the probe last
// ran and how many agents it found installed and enabled. The toolbar used
// to carry the counts; they belong with the action that refreshes them.
func (a *App) agentsDetection() string {
	if a.busy.Get() {
		return "检查中…"
	}
	installed, enabled := 0, 0
	for _, st := range a.agents {
		rep := st.report.Get()
		if rep.Installed {
			installed++
		}
		if agentReady(rep) {
			enabled++
		}
	}
	return fmt.Sprintf("%s · %d / %d 已安装 · %d 已启用",
		formatTime(a.reportValue().GeneratedAt), installed, len(a.agents), enabled)
}

// agentViewKey is the comparable slice of an AgentReport the page shows.
// AgentReport itself carries slices, so a key keeps DynamicOn able to tell
// when the rows must be rebuilt.
type agentViewKey struct {
	installed        bool
	name, version    string
	skillState       app.SkillState
	integrationState string
}

func keyOfAgent(rep app.AgentReport) agentViewKey {
	return agentViewKey{
		installed:        rep.Installed,
		name:             rep.Name,
		version:          rep.Version,
		skillState:       rep.Skill.State,
		integrationState: rep.HerdrIntegration.State,
	}
}

func (a *App) agentsList() {
	var installed, missing []*agentState
	for _, st := range a.agents {
		// Installed is reclassified on every recheck, when agentsList is
		// rebuilt; the group below tracks the rest of the report live.
		if st.report.Peek().Installed {
			installed = append(installed, st)
		} else {
			missing = append(missing, st)
		}
	}
	ui.Column().Style(s.Gap(20)).Children(func() {
		if len(installed) > 0 {
			ui.Column().Style(s.Gap(8)).Children(func() {
				settingsSectionTitle("已安装", "")
				ui.Column().Style(settingsGroup).Children(func() {
					for i, st := range installed {
						if i > 0 {
							settingsSeparator()
						}
						agent := st
						ui.DynamicOn(func() agentViewKey { return keyOfAgent(agent.report.Get()) },
							func(agentViewKey) { a.agentSwitchRow(agent, agent.report.Peek()) })
					}
				})
			})
		}
		if len(missing) > 0 {
			ui.Column().Style(s.Gap(8)).Children(func() {
				settingsSectionTitle("未安装", "")
				ui.Column().Style(settingsGroup).Children(func() {
					for i, st := range missing {
						if i > 0 {
							settingsSeparator()
						}
						a.uninstalledAgentRow(st)
					}
				})
			})
		}
	})
}

// agentSwitchRow is one Agent and one switch. Turning it on links the skill
// and installs the Herdr integration if it is not current; turning it off
// only unlinks the skill. The switch is the state; no separate status line
// repeats it.
func (a *App) agentSwitchRow(st *agentState, rep app.AgentReport) {
	problem, color := agentProblem(rep)
	// One spring drives the knob and the busy spinner that takes its
	// place, so the spinner rides the knob instead of jumping to its end.
	pos := switchKnobPosition(st.enabled)
	ui.Row().Style(listRowStyle, s.Padding(12, 16)).Children(func() {
		leadingBadge(func() ui.ImageSource { return agentBadge(rep.Name) })
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(rep.Name).Style(bodyStyle, s.FontWeight(s.Medium))
				ui.Text("v" + orDash(rep.Version)).Style(captionStyle)
			})
			if problem != "" {
				ui.Text(problem).Style(captionStyle, s.TextColor(color), s.SingleLine(true)).TooltipTruncated()
			}
			ui.Show(func() bool { return st.err.Get() != "" }, func() {
				ui.Text(func() string { return st.err.Get() }).
					Style(captionStyle, s.TextColor(dangerFg), s.SingleLine(true)).
					TooltipTruncated()
			})
		})
		ui.Box().Style(s.Width(36), s.Height(20), s.NoShrink(true)).Children(func() {
			// Keep the switch in place while the async link/install runs. A
			// switch that vanishes reads as a layout jump and hides its
			// state; the conventional loading look disables it and puts the
			// progress indicator in the thumb.
			switchControl(st.enabled, pos,
				"为 "+app.AgentLabel(st.id)+" 启用 weeco 技能与 Herdr integration").
				Disabled(func() bool { return st.busy.Get() }).
				OnChange(func() { a.toggleAgent(st) })
			ui.Show(func() bool { return st.busy.Get() }, func() {
				ui.Spinner().Label("正在为 " + app.AgentLabel(st.id) + " 切换").
					Style(s.Dynamic(func() s.Attr {
						// A 12 DIP spinner centered in the 16 DIP thumb at
						// 2 DIPs from the track's start, riding the same
						// spring as the knob instead of jumping to its end.
						left := float32(4) + clampUnit(pos.Get())*16
						return s.Of(
							s.Position(s.Absolute), s.Left(left), s.Top(4),
							s.Width(12), s.Height(12), s.NoShrink(true),
							// The thumb is white in both themes; a neutral gray
							// keeps the spokes visible.
							s.TextColor(s.Hex("#8E8E93")),
						)
					}))
			})
		})
	})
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

func (a *App) uninstalledAgentRow(st *agentState) {
	ui.Row().Style(listRowStyle, s.Padding(12, 16)).Children(func() {
		leadingBadge(func() ui.ImageSource { return agentBadge(app.AgentLabel(st.id)) })
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(app.AgentLabel(st.id)).Style(bodyStyle, s.FontWeight(s.Medium))
			ui.Text("未检测到 CLI；安装后重新检测即可出现。").Style(captionStyle)
		})
		textButton("安装文档", s.Palette.Accent, hoverRow, func() {
			ui.Current().OpenURL("https://herdr.dev/tui/docs/install/#agents")
		})
	})
}

// agentsLoading is the first frame's page and the recheck state: one row per
// supported Agent, each with its own loading line, under the page header.
func (a *App) agentsLoading() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(contentColumn).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				settingsPageHeader(iconAgents, "Agent 集成", "打开开关即可为 Agent 启用 weeco 技能与 Herdr integration。")
				a.agentsLoadingRows()
			})
		})
	})
}

func (a *App) agentsLoadingRows() {
	ui.Column().Style(settingsGroup).Children(func() {
		for i, st := range a.agents {
			if i > 0 {
				settingsSeparator()
			}
			ui.Row().Style(listRowStyle).Children(func() {
				leadingBadge(func() ui.ImageSource { return agentBadge(app.AgentLabel(st.id)) })
				ui.Text(app.AgentLabel(st.id)).Style(bodyStyle)
				ui.Spacer()
				ui.Spinner().Label("检查中："+app.AgentLabel(st.id)).
					Style(s.Width(14), s.Height(14), s.NoShrink(true))
				ui.Text("检查中").Style(captionStyle, s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			})
		}
	})
}
