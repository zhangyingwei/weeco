package appui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// The overview is the App's front page: one readiness strip that says at a
// glance whether the basic environment can work, the diagnostics it unfolds
// when it cannot, and the three-act quick start that shows how weeco is used.
// There is no page intro: every line on the page carries state or action.
var (
	readinessStyle = s.Of(
		s.Width(s.Fill), s.Height(50), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 12), s.Gap(10), s.Radius(12),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
	)
	readinessBadStyle = s.Of(readinessStyle, s.BorderColor(dangerFg.Alpha(0.38)))
	readinessDot      = s.Of(s.Width(14), s.Height(14), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	readinessDotCore  = s.Of(s.Width(7), s.Height(7), s.Radius(4), s.NoShrink(true))
	readinessTitle    = s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true), s.NoShrink(true))
	readinessSep      = s.Of(s.Width(1), s.Height(18), s.Background(separator), s.NoShrink(true))
	chipStyle         = s.Of(
		s.Height(20), s.Padding(0, 7), s.Radius(6), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Gap(4), s.Background(subtle), s.NoShrink(true),
	)
	chipTextStyle = s.Of(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	canvasStyle   = s.Of(
		s.Width(s.Fill), s.Radius(16), s.Background(canvasPaper),
		s.BorderWidth(1), s.BorderColor(cardBorder), s.Overflow(s.Clip),
	)
	quickStartTitle = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	quickStartHint  = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	actTitle        = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true))
	actHint         = s.Of(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	actStepStyle    = s.Of(s.FontSize(9), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	// pillButton is the light capsule under an act: an outline, not a filled
	// primary button, because the act is a hint rather than the page's work.
	pillButton = s.Of(
		s.Height(26), s.Padding(0, 12), s.Radius(999), s.Direction(s.Horizontal),
		s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(4), s.FontSize(10.5), s.FontWeight(s.Medium),
		s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	diagCardStyle = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Gap(10), s.Padding(12),
		s.Radius(12), s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
	)
	diagTitleStyle = s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	evidenceBlock  = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Gap(2), s.Padding(6, 9),
		s.Radius(6), s.Background(fieldBG), s.BorderWidth(1), s.BorderColor(separator),
	)
	commandBar = s.Of(
		s.Width(s.Fill), s.MinHeight(30), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Gap(8), s.Padding(4, 10), s.Radius(6), s.Background(terminalBG),
	)
)

type checkKind int

const (
	checkPassing checkKind = iota
	checkProblem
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
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).
		TrackScroll(a.scrollFor(PageOverview)).Children(func() {
		ui.Column().Style(contentColumnStyle()).Children(func() {
			ui.Column().Style(contentInner).Children(func() {
				a.readinessBlock()
				a.quickStart()
			})
		})
	})
}

// readinessKey is the comparable state the strip is rebuilt for. Report
// carries slices, so the strip's DynamicOn reads this key instead.
type readinessKey struct {
	busy      bool
	err       string
	generated int64
	path      string
	findings  int
	herdr     bool
	version   string
	server    bool
	protocol  int
	installed int
	enabled   int
	agents    int
}

func (a *App) readinessKeyNow() readinessKey {
	rep := a.reportValue()
	installed, enabled := 0, 0
	for _, st := range a.agents {
		ar := st.report.Get()
		if ar.Installed {
			installed++
		}
		if agentReady(ar) {
			enabled++
		}
	}
	return readinessKey{
		busy:      a.busy.Get(),
		err:       a.detectErr.Get(),
		generated: rep.GeneratedAt.UnixNano(),
		path:      rep.Config.Path,
		findings:  len(overviewFindings(rep)),
		herdr:     rep.Herdr.Installed,
		version:   rep.Herdr.Version,
		server:    rep.Herdr.ServerRunning,
		protocol:  rep.Herdr.Protocol,
		installed: installed,
		enabled:   enabled,
		agents:    len(a.agents),
	}
}

// readinessNeedsAttention is whether the strip has diagnostics to unfold: a
// failed probe or a finding. A first frame that is still loading is not a
// failure, and a missing Herdr already is one of those findings.
func readinessNeedsAttention(k readinessKey) bool {
	return k.err != "" || k.findings > 0
}

// readinessBroken is whether the strip shows its blocked look.
func readinessBroken(k readinessKey) bool {
	return readinessNeedsAttention(k) || (k.generated != 0 && !k.herdr)
}

// readinessBlock is the strip and, when something needs work, the
// diagnostics card under it. The card lives in a persistent container whose
// height glides between 0 and its content, so the quick start below moves
// with it instead of jumping.
func (a *App) readinessBlock() {
	ui.DynamicOn(func() readinessKey { return a.readinessKeyNow() }, func(k readinessKey) {
		broken := readinessBroken(k)
		attention := readinessNeedsAttention(k)
		ui.Column().Style(s.Gap(10)).Children(func() {
			a.readinessStrip(k, broken, attention)
			ui.Show(func() bool { return attention }, func() {
				ui.Column().Style(detailWrap).Children(func() {
					ui.Show(func() bool { return a.diagnosticsOpen.Get() }, func() {
						ui.Column().Style(detailEnter).Children(func() {
							a.diagnosticsCard(k)
						})
					})
				})
			})
		})
	})
}

func (a *App) readinessStrip(k readinessKey, broken, attention bool) {
	fg := successFg
	title := "环境就绪"
	switch {
	case k.err != "":
		fg, title = dangerFg, "检测失败"
	case k.generated == 0:
		fg, title = mutedFg, "正在检测"
	case k.findings > 0:
		fg, title = dangerFg, fmt.Sprintf("%d 项需要处理", k.findings)
	case !k.herdr:
		fg, title = dangerFg, "Herdr 未就绪"
	}

	if attention {
		row := ui.Row().Style(readinessBadStyle)
		row.OnClick(func() { a.toggleDiagnostics() })
		row.ContextMenu(func(m *ui.Menu) {
			label := "展开诊断"
			if a.diagnosticsOpen.Peek() {
				label = "收起诊断"
			}
			m.Item(label).OnClick(func() { a.toggleDiagnostics() })
			m.Separator()
			problems := overviewFindings(a.reportPeek())
			if len(problems) > 0 {
				m.Item("复制错误详情").OnClick(func() {
					a.copyToClipboard("diag-detail", findingDetail(problems))
				})
				if cmd, _ := firstFixCommand("diag", problems); cmd != "" {
					m.Item("复制修复命令").OnClick(func() {
						a.copyToClipboard("diag-fix", cmd)
					})
				}
			}
			m.Separator()
			m.Item("重新检测").OnClick(a.recheck)
		})
		row.Label(func() string {
			if a.diagnosticsOpen.Get() {
				return title + "，收起诊断"
			}
			return title + "，展开诊断"
		})
		row.Children(func() { a.readinessStripContent(k, broken, fg, title) })
		return
	}
	row := ui.Row().Style(readinessStyle)
	row.Children(func() { a.readinessStripContent(k, broken, fg, title) })
}

// readinessStripContent is the strip's one row: the state dot and title,
// the state chips, then the time and the recheck control.
func (a *App) readinessStripContent(k readinessKey, broken bool, fg s.Color, title string) {
	ui.Box().Style(readinessDot, s.Background(fg.Alpha(0.16))).Children(func() {
		ui.Box().Style(readinessDotCore, s.Background(fg))
	})
	ui.Text(title).Style(readinessTitle, s.Dynamic(func() s.Attr {
		if broken {
			return s.TextColor(fg)
		}
		return s.TextColor(s.Palette.Text)
	}))
	ui.Box().Style(readinessSep)
	a.configChip(k)
	a.herdrChip(k)
	a.agentsChip(k)
	ui.Spacer()
	ui.Text(func() string {
		if k.generated == 0 {
			return ""
		}
		return formatClock(k.generated)
	}).Style(s.FontSize(10), s.Font(monoFamily()), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	refresh := ui.Button("").Label("重新检测").Style(iconButton)
	refresh.OnClick(a.recheck)
	refresh.Tooltip("重新检测 ⌘R")
	refresh.Children(func() {
		ui.Show(func() bool { return a.busy.Get() }, func() {
			ui.Spinner().Label("正在检测").Style(s.Width(13), s.Height(13))
		})
		ui.Show(func() bool { return !a.busy.Get() }, func() {
			ui.Icon(iconRefresh).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// configChip is the global configuration's own chip. Its context menu is
// the same as a desktop path row's: reveal, copy, recheck.
func (a *App) configChip(k readinessKey) {
	chip := ui.Row().Style(chipStyle)
	chip.Tooltip(func() string {
		if k.path == "" {
			return "全局配置尚未检测"
		}
		return k.path + " · 已加载"
	})
	chip.ContextMenu(func(m *ui.Menu) {
		m.Item(revealLabel()).OnClick(func() { a.revealPath(a.cfgPath.Peek()) })
		m.Item("复制路径").OnClick(func() { a.copyToClipboard("readiness-config", a.cfgPath.Peek()) })
		m.Separator()
		m.Item("重新检测").OnClick(a.recheck)
	})
	chip.Children(func() {
		ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(successFg), s.NoShrink(true))
		ui.Text("全局配置").Style(chipTextStyle)
	})
}

func (a *App) herdrChip(k readinessKey) {
	ok := k.herdr
	label := "Herdr 未就绪"
	if ok {
		label = "Herdr " + versionTag(k.version)
	}
	chip := ui.Row().Style(chipStyle)
	chip.Tooltip(func() string {
		if !ok {
			return "未找到 Herdr；安装后重新检测"
		}
		state := "协议 " + fmt.Sprint(k.protocol)
		if k.server {
			state += " · 本地服务已运行"
		} else {
			state += " · 本地服务未运行"
		}
		return state
	})
	chip.Children(func() {
		if ok {
			ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(successFg), s.NoShrink(true))
		} else {
			ui.Icon(iconWarning).Style(s.Width(10), s.Height(10), s.TextColor(dangerFg), s.NoShrink(true))
		}
		ui.Text(label).Style(chipTextStyle, s.Dynamic(func() s.Attr {
			if ok {
				return s.TextColor(s.Palette.TextMuted)
			}
			return s.TextColor(dangerFg)
		}))
	})
}

func (a *App) agentsChip(k readinessKey) {
	chip := ui.Row().Style(chipStyle)
	chip.Tooltip(fmt.Sprintf("已安装 %d / %d 个 Agent；开关在集成页", k.installed, k.agents))
	chip.Children(func() {
		ui.Text(fmt.Sprintf("%d / %d Agent 已启用", k.enabled, k.agents)).Style(chipTextStyle)
	})
}

func versionTag(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "—"
	}
	if strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

func formatClock(nanos int64) string {
	if nanos == 0 {
		return ""
	}
	return time.Unix(0, nanos).Local().Format("15:04")
}

// diagnosticsCard unfolds under a blocked strip: what failed, the evidence
// the probe saw, and the command that fixes it. It never replaces the last
// data; it is the same report, read out.
func (a *App) diagnosticsCard(k readinessKey) {
	checks := overviewCheckList(a.reportPeek())
	var problems []app.Finding
	card := ui.Column().Style(diagCardStyle)
	card.Children(func() {
		if k.err != "" {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconError).Style(s.Width(14), s.Height(14), s.TextColor(dangerFg), s.NoShrink(true))
				ui.Text("检测未完成").Style(diagTitleStyle, s.TextColor(dangerFg))
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(func() string { return "检测失败：" + a.detectErr.Peek() }).Style(
					captionStyle, s.TextColor(dangerFg), s.LineHeight(1.45), s.Grow(1),
				).Tooltip(detailTooltip(a.detectErr, a.detectErrDetail))
				ui.Button("").Label("重试").Style(compactButton).OnClick(a.recheck).Children(func() {
					ui.Text("重试").Style(s.FontSize(12), s.NoWrap(true))
				})
			})
		}
		for _, check := range checks {
			if check.Kind != checkProblem {
				continue
			}
			problems = append(problems, check.Findings...)
			check := check
			ui.Column().Style(s.Gap(5)).Children(func() {
				t := worstTone(check.Findings)
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(t.icon).Style(s.Width(14), s.Height(14), s.TextColor(t.fg), s.NoShrink(true))
					ui.Text(check.Title).Style(diagTitleStyle)
					ui.Text(t.label).Style(
						s.FontSize(9.5), s.FontWeight(s.Medium), s.TextColor(t.fg),
						s.Background(t.bg), s.Padding(1, 5), s.Radius(4), s.NoShrink(true),
					)
				})
				for _, f := range check.Findings {
					f := f
					ui.Column().Style(s.Gap(4)).Children(func() {
						if text := strings.TrimSpace(f.Summary); text != "" {
							ui.Text(text).Style(bodyStyle, s.LineHeight(1.45))
						}
						if text := strings.TrimSpace(f.Detail); text != "" {
							ui.Text(text).Style(captionStyle, s.LineHeight(1.5))
						}
						if len(f.Evidence) > 0 {
							ui.Column().Style(evidenceBlock).Children(func() {
								for _, ev := range f.Evidence {
									ev := strings.TrimSpace(ev)
									if ev == "" {
										continue
									}
									ui.Text(ev).Style(
										s.FontSize(10.5), s.Font(monoFamily()),
										s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45),
									).Selectable()
								}
							})
						}
						for _, action := range f.Actions {
							if action.Kind != app.ActionCopy || strings.TrimSpace(action.Value) == "" {
								continue
							}
							value := action.Value
							key := "diag-" + f.ID + "-" + value
							ui.Row().Style(commandBar).Children(func() {
								ui.Text(value).Style(
									s.FontSize(11), s.Font(monoFamily()), s.TextColor(terminalInk),
									s.Grow(1), s.MinWidth(0), s.SingleLine(true),
								).Selectable().TooltipTruncated()
								ui.Show(func() bool { return a.copied.Get() == key }, func() {
									ui.Text("已复制").Style(
										s.FontSize(9.5), s.TextColor(successFg), s.NoShrink(true),
									)
								})
								cp := ui.Button("").Label("复制修复命令").Style(
									s.Width(22), s.Height(22), s.Padding(0), s.Radius(5),
									s.Background(s.Transparent), s.BorderWidth(0), s.Justify(s.Center), s.NoShrink(true),
									s.Hover(s.Background(s.RGBA(255, 255, 255, 0.10))),
								).OnClick(func() { a.copyToClipboard(key, value) })
								cp.Children(func() {
									ui.Icon(iconCopy).Style(s.Width(12), s.Height(12), s.TextColor(terminalMuted))
								})
							})
						}
					})
				}
			})
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Spacer()
			ui.Button("").Label("重新检测").Style(compactButton).OnClick(a.recheck).Children(func() {
				ui.Text("重新检测").Style(s.FontSize(12), s.NoWrap(true))
			})
		})
	})
	card.ContextMenu(func(m *ui.Menu) {
		label := "展开诊断"
		if a.diagnosticsOpen.Peek() {
			label = "收起诊断"
		}
		m.Item(label).OnClick(func() { a.toggleDiagnostics() })
		m.Separator()
		if len(problems) > 0 {
			m.Item("复制错误详情").OnClick(func() {
				a.copyToClipboard("diag-detail", findingDetail(problems))
			})
			if cmd, _ := firstFixCommand("diag", problems); cmd != "" {
				m.Item("复制修复命令").OnClick(func() {
					a.copyToClipboard("diag-fix", cmd)
				})
			}
		}
		m.Separator()
		m.Item("重新检测").OnClick(a.recheck)
	})
}

func (a *App) toggleDiagnostics() { a.diagnosticsOpen.Update(func(open bool) bool { return !open }) }

// quickStart is the three-act canvas: an unfolded sheet at the top of the
// page, or one quiet line when the user folded it away.
func (a *App) quickStart() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Show(func() bool { return a.quickStartOpen.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("快速上手").Style(quickStartTitle)
				ui.Text("3 步开始").Style(quickStartHint)
				ui.Spacer()
				b := ui.Button("").Label("收起").Style(linkButton)
				b.OnClick(func() { a.quickStartOpen.Set(false) })
				b.Children(func() { ui.Text("收起").Style(linkButtonText) })
			})
		})
		ui.Show(func() bool { return a.quickStartOpen.Get() }, func() { a.quickStartCanvas() })
		ui.Show(func() bool { return !a.quickStartOpen.Get() }, func() { a.quickStartCollapsed() })
	})
}

func (a *App) quickStartCanvas() {
	size := ui.Current().Size()
	ui.DynamicOn(func() quickCanvasKey {
		w := size.Get().Width
		return quickCanvasKey{
			broken: readinessNeedsAttention(a.readinessKeyNow()),
			narrow: w < 820,
			wide:   w >= 1100,
		}
	}, func(k quickCanvasKey) {
		height := float32(316)
		art := float32(170)
		switch {
		case k.broken && k.narrow:
			height, art = 235, 112
		case k.broken:
			height, art = 260, 128
		case k.wide:
			height, art = 320, 174
		}
		ui.Box().Style(canvasStyle, s.Height(height)).Draw(func(p *ui.Painter, r ui.Rect) {
			paintDotPaper(p, r)
		}).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
				s.Align(s.Center), s.Padding(0, 20),
			).Children(func() {
				a.quickAct(1, "接入 Agent", "在集成页打开开关", art, true)
				connector(art)
				a.quickAct(2, "打开项目", "在 Herdr 里打开项目目录", art, false)
				connector(art)
				a.quickAct(3, "发送 /weeco", "输入目标，自动组队", art, false)
			})
		})
	})
}

type quickCanvasKey struct {
	broken bool
	narrow bool
	wide   bool
}

func (a *App) quickAct(index int, title, hint string, artHeight float32, primary bool) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
		art := ui.Box().Style(s.Width(s.Fill), s.Height(artHeight), s.NoShrink(true))
		art.Label(fmt.Sprintf("%s 插图", title))
		art.Draw(func(p *ui.Painter, r ui.Rect) {
			switch index {
			case 1:
				paintAgentAct(p, r)
			case 2:
				paintTerminalAct(p, r)
			default:
				paintWeecoAct(p, r)
			}
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(fmt.Sprintf("%02d", index)).Style(actStepStyle)
			ui.Text(title).Style(actTitle)
		})
		ui.Text(hint).Style(actHint).Tooltip(hint)
		switch index {
		case 1:
			b := ui.Button("").Label("前往集成").Style(pillButton)
			b.OnClick(func() { a.navigate(PageAgents) })
			b.Children(func() {
				ui.Text("前往集成").Style(s.FontSize(10.5), s.TextColor(s.Palette.Text), s.NoWrap(true))
				ui.Text("›").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})
		case 2:
			// The middle act has no button; this keeps its text on the same
			// baseline as the two acts that do.
			ui.Box().Style(s.Height(24), s.Width(1))
		case 3:
			key := "quickstart-weeco"
			b := ui.Button("").Label("复制 /weeco").Style(pillButton)
			b.OnClick(func() { a.copyToClipboard(key, "/weeco ") })
			b.Children(func() {
				ui.Show(func() bool { return a.copied.Get() == key }, func() {
					ui.Text("✓ 已复制").Style(s.FontSize(10.5), s.TextColor(successFg), s.NoWrap(true))
				})
				ui.Show(func() bool { return a.copied.Get() != key }, func() {
					ui.Text("复制 /weeco").Style(s.FontSize(10.5), s.TextColor(s.Palette.Text), s.NoWrap(true))
				})
			})
		}
	})
}

func (a *App) quickStartCollapsed() {
	row := ui.Row().Style(
		s.Width(s.Fill), s.Height(42), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Padding(0, 14), s.Gap(8), s.Radius(12),
		s.Background(cardBG), s.BorderWidth(1), s.BorderColor(cardBorder),
	).Children(func() {
		ui.Text("快速上手 · 3 步开始使用 weeco").Style(bodyStyle, s.FontWeight(s.Medium))
		ui.Spacer()
		b := ui.Button("").Label("展开").Style(linkButton)
		b.OnClick(func() { a.quickStartOpen.Set(true) })
		b.Children(func() { ui.Text("展开").Style(linkButtonText) })
	})
	row.Label("快速上手，已收起")
}

var (
	linkButton     = s.Of(s.Height(22), s.Padding(0, 6), s.Radius(5), s.Background(s.Transparent), s.BorderWidth(0), s.NoShrink(true), s.Hover(s.Background(hoverRow)))
	linkButtonText = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
)

// connector is the quiet dashed arrow between two acts.
func connector(artHeight float32) {
	ui.Box().Style(s.Width(30), s.Height(artHeight), s.NoShrink(true)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + r.H*0.46
			start := r.X + 4
			end := r.X + r.W - 8
			c := p.Theme().Resolve(s.Palette.BorderStrong)
			for x := start; x < end-6; x += 6 {
				w := min(end-6-x, 3.5)
				p.Fill(ui.Rect{X: x, Y: y - 0.5, W: w, H: 1}, c, 0.5)
			}
			var head ui.Path
			head.MoveTo(end-6, y-3.2).LineTo(end, y).LineTo(end-6, y+3.2)
			p.StrokePath(&head, 1.2, c)
		})
}

func paintDotPaper(p *ui.Painter, r ui.Rect) {
	dot := p.Theme().Resolve(canvasDot)
	const step = 13.5
	for y := r.Y + 8; y < r.Y+r.H-4; y += step {
		for x := r.X + 8; x < r.X+r.W-4; x += step {
			p.Fill(ui.Rect{X: x, Y: y, W: 1.6, H: 1.6}, dot, 0.8)
		}
	}
}

// paintScaled draws a fixed miniature stage centered in its art box,
// scaled down when the column is narrower than the stage. Every act keeps
// its proportions at 760, 960 and 1200 instead of spilling into its
// neighbours.
func paintScaled(p *ui.Painter, r ui.Rect, w, h float32, fn func(*ui.Painter, ui.Rect)) {
	sc := min(1, (r.W-2)/w, (r.H-2)/h)
	if sc <= 0.05 {
		return
	}
	ox := r.X + (r.W-w*sc)/2
	oy := r.Y + (r.H-h*sc)/2
	p.Transform(ui.Scaling(sc, sc).Then(ui.Translation(ox, oy)), func() {
		fn(p, ui.Rect{W: w, H: h})
	})
}

func paintMascot(p *ui.Painter, r ui.Rect) {
	th := p.Theme()
	ink := th.Resolve(th.Text)
	face := th.Resolve(canvasPaper)
	p.Icon(brandMark, r, ink)
	// The mark leaves the face transparent, so the sheet shows through the
	// eye holes; the eyes are restated and the smile drawn on the same sheet,
	// which makes the mascot read as smiling at any miniature size.
	sx, sy := r.X+r.W*0.5, r.Y+r.H*0.5
	for _, dx := range []float32{-0.09, 0.09} {
		p.Fill(ui.Rect{
			X: sx + r.W*dx - r.W*0.032, Y: sy - r.H*0.05 - r.W*0.032,
			W: r.W * 0.064, H: r.W * 0.064,
		}, face, r.W*0.032)
	}
	var smile ui.Path
	smile.MoveTo(sx-r.W*0.13, sy+r.H*0.07).QuadTo(sx, sy+r.H*0.23, sx+r.W*0.13, sy+r.H*0.07)
	p.StrokePath(&smile, max(1, r.W*0.034), face)
}

func paintSwitch(p *ui.Painter, r ui.Rect, on bool) {
	th := p.Theme()
	track := th.Resolve(th.Text)
	knob := th.Resolve(canvasPaper)
	if !on {
		track = th.Resolve(th.Border)
	}
	p.Fill(r, track, r.H/2)
	d := r.H - 4
	x := r.X + 2
	if on {
		x = r.X + r.W - 2 - d
	}
	p.Shadow(ui.Rect{X: x, Y: r.Y + 2, W: d, H: d}, d/2, 0, 1, 2, 0, s.RGBA(0, 0, 0, 0.18))
	p.Fill(ui.Rect{X: x, Y: r.Y + 2, W: d, H: d}, knob, d/2)
}

func paintBadge(p *ui.Painter, name string, r ui.Rect) {
	switch name {
	case "Claude", "Codex", "Pi", "OMP":
		p.Image(agentBadge(name), r, ui.Contain)
		return
	}
	p.Fill(r, initialTileColor(name), r.W*0.25)
	initial := "?"
	if runes := []rune(strings.TrimSpace(name)); len(runes) > 0 {
		initial = strings.ToUpper(string(runes[0]))
	}
	layout := p.ShapeText(initial, s.Of(s.FontSize(r.W*0.46), s.FontWeight(s.Semibold)), 0)
	p.Text(layout, r.X+r.W*0.30, r.Y+r.H*0.22, s.RGB(255, 255, 255))
}

func paintAgentAct(p *ui.Painter, r ui.Rect) {
	paintScaled(p, r, 176, 116, paintAgentScene)
}

func paintAgentScene(p *ui.Painter, box ui.Rect) {
	paintMascot(p, ui.Rect{X: box.X + 2, Y: box.Y + 30, W: 54, H: 54})
	paintSwitch(p, ui.Rect{X: box.X + 64, Y: box.Y + 46, W: 38, H: 21}, true)
	names := []string{"Claude", "Codex", "Pi", "OMP"}
	for i, name := range names {
		x := box.X + 116 + float32(i)*11
		y := box.Y + 4 + float32(i)*22
		tile := ui.Rect{X: x, Y: y, W: 24, H: 24}
		p.Shadow(ui.Rect{X: tile.X - 1, Y: tile.Y, W: tile.W + 2, H: tile.H + 2}, 6, 0, 1, 3, 0, s.RGBA(0, 0, 0, 0.10))
		paintBadge(p, name, tile)
	}
}

func paintTerminalAct(p *ui.Painter, r ui.Rect) {
	paintScaled(p, r, 186, 108, paintTerminalScene)
}

func paintTerminalScene(p *ui.Painter, box ui.Rect) {
	mono := s.Of(s.Font(monoFamily()))
	drawText := func(text string, x, y, size float32, c s.Color) {
		layout := p.ShapeText(text, s.Of(mono, s.FontSize(size)), 0)
		p.Text(layout, x, y, c)
	}
	// A soft offset shadow under the pane gives the miniature its depth.
	p.Shadow(ui.Rect{X: box.X + 3, Y: box.Y + 6, W: box.W, H: box.H}, 9, 0, 6, 14, 0, s.RGBA(0, 0, 0, 0.22))
	p.Fill(box, terminalBG, 9)
	p.Border(box, s.RGBA(255, 255, 255, 0.09), 1, 9)
	for i, c := range []s.Color{s.Hex("#FF5F57"), s.Hex("#FEBC2E"), s.Hex("#28C840")} {
		p.Fill(ui.Rect{X: box.X + 10 + float32(i)*9, Y: box.Y + 9, W: 5.5, H: 5.5}, c, 3)
	}
	drawText("~/my-app", box.X+10, box.Y+24, 7.5, terminalMuted)
	drawText("▸ herdr open .", box.X+10, box.Y+43, 8.5, terminalInk)
	drawText("claude", box.X+16, box.Y+64, 8.5, s.Hex("#9BE8B4"))
	p.Fill(ui.Rect{X: box.X + 56, Y: box.Y + 65, W: 5, H: 10}, terminalInk, 1)
	line := p.Theme().Resolve(s.RGBA(255, 255, 255, 0.10))
	p.Fill(ui.Rect{X: box.X + 10, Y: box.Y + box.H - 26, W: box.W - 20, H: 1}, line, 0)
	drawText("$ /weeco 重构登录页", box.X+10, box.Y+box.H-18, 7.5, terminalMuted)
}

func paintWeecoAct(p *ui.Painter, r ui.Rect) {
	paintScaled(p, r, 186, 118, paintWeecoScene)
}

func paintWeecoScene(p *ui.Painter, box ui.Rect) {
	th := p.Theme()
	text := th.Resolve(th.Text)
	muted := th.Resolve(th.TextMuted)
	card := th.Resolve(cardBG)
	border := th.Resolve(cardBorder)
	mono := s.Of(s.Font(monoFamily()))
	drawMono := func(v string, x, y, size float32, c s.Color) {
		layout := p.ShapeText(v, s.Of(mono, s.FontSize(size)), 0)
		p.Text(layout, x, y, c)
	}
	capsule := ui.Rect{X: box.X + 2, Y: box.Y + 2, W: 156, H: 25}
	p.Shadow(ui.Rect{X: capsule.X, Y: capsule.Y + 1, W: capsule.W, H: capsule.H}, 7, 0, 1, 4, 0, s.RGBA(0, 0, 0, 0.10))
	p.Fill(capsule, card, 7)
	p.Border(capsule, border, 1, 7)
	drawMono("› /weeco 重构登录页", capsule.X+10, capsule.Y+7, 8, text)

	// The dashed flow from the command down to the team tabs.
	y0 := capsule.Y + capsule.H + 5
	for y := y0; y < y0+17; y += 5 {
		p.Fill(ui.Rect{X: box.X + 78, Y: y, W: 1, H: 3}, border, 0)
	}
	var arrow ui.Path
	arrow.MoveTo(box.X+75, y0+14).LineTo(box.X+78.5, y0+18).LineTo(box.X+82, y0+14)
	p.StrokePath(&arrow, 1, border)

	tabs := []struct {
		name string
		mark string
	}{
		{"高级", "•"}, {"常规", "•"}, {"检查", "•"},
	}
	for i, tab := range tabs {
		tabRect := ui.Rect{X: box.X + 12 + float32(i)*42, Y: box.Y + 66, W: 38, H: 20}
		p.Fill(tabRect, card, 5)
		p.Border(tabRect, border, 1, 5)
		layout := p.ShapeText(tab.name+" "+tab.mark, s.Of(s.FontSize(7.5)), 0)
		p.Text(layout, tabRect.X+7, tabRect.Y+6, muted)
	}
	paintMascot(p, ui.Rect{X: box.X + 148, Y: box.Y + 60, W: 34, H: 34})
}

// detectionErrorRow is the persistent error line of a failed probe, on the
// pages that own the basic environment.
func (a *App) detectionErrorRow() {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(8),
		s.Align(s.Center), s.Background(dangerBG),
	).Children(func() {
		ui.Icon(iconWarning).Style(s.Width(14), s.Height(14), s.TextColor(dangerFg), s.NoShrink(true))
		ui.Text(func() string { return "检测失败：" + a.detectErr.Get() }).Style(
			captionStyle, s.TextColor(dangerFg), s.Grow(1), s.MinWidth(0),
			s.SingleLine(true),
		).Tooltip(detailTooltip(a.detectErr, a.detectErrDetail))
		ui.Button("重试").Style(compactButton).OnClick(a.recheck)
	})
}

// checking is true while a probe runs: the integration page then shows its
// own loading rows. A failed probe ends the waiting, so the page shows its
// error state with a retry instead of a skeleton that never resolves.
func (a *App) checking() bool {
	if a.detectErr.Get() != "" {
		return false
	}
	return a.busy.Get() || a.reportValue().GeneratedAt.IsZero()
}

// detailWrap is the persistent disclosure container whose height glides
// smoothly between collapsed (0) and expanded as the diagnostics card mounts
// or unmounts. MyGo snaps Height immediately under Reduce Motion.
var detailWrap = s.Of(
	s.Width(s.Fill),
	s.Overflow(s.Clip),
	ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 160_000_000, Ease: ui.EaseOut},
		Height:    true,
	}),
)

// detailEnter fades the mounted detail contents in and out inside detailWrap.
var detailEnter = s.Of(
	ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 160_000_000, Ease: ui.EaseOut},
		Opacity:      true,
		ExitDuration: 100_000_000,
	}),
	s.Enter(s.Opacity(0)),
	s.Exit(s.Opacity(0)),
)

// overviewCheckList walks the basic environment checks in one fixed order:
// config first, then Herdr. The App installs and owns the weeco CLI and
// skill source, so they are not routine rows; an install or skill-source
// finding still appears in its fixed slot when the App's own components are
// broken. Agent CLIs, skill links, Herdr integrations and the Herdr session
// belong to the Agent integration feature and are not repeated here. A
// finding with no check slot goes to one final "其他检查" block.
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

	for i := range out {
		out[i].First = i == 0
	}
	return out
}

// findingDetail is the clipboard text for "复制错误详情": every finding's
// title, summary, detail and evidence, without fix commands.
func findingDetail(findings []app.Finding) string {
	var b strings.Builder
	for i, f := range findings {
		if i > 0 {
			b.WriteString("\n\n")
		}
		fmt.Fprintf(&b, "%s\n", f.Title)
		if f.Summary != "" {
			b.WriteString(f.Summary + "\n")
		}
		if f.Detail != "" {
			b.WriteString(f.Detail + "\n")
		}
		for _, ev := range f.Evidence {
			b.WriteString(ev + "\n")
		}
	}
	return strings.TrimSpace(b.String())
}

// firstFixCommand is the first copyable fix command a finding offers, paired
// with the inline copy button key so a context-menu copy lights the same ✓.
func firstFixCommand(checkID string, findings []app.Finding) (string, string) {
	for i, f := range findings {
		for j, action := range f.Actions {
			if action.Kind == app.ActionCopy && strings.TrimSpace(action.Value) != "" {
				return action.Value, fmt.Sprintf("fix-%s-%d-%d", checkID, i, j)
			}
		}
	}
	return "", ""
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
