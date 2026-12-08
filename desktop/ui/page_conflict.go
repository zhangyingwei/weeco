package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"weeco/desktop/internal/app"
)

// conflictDialog asks before a conflicting directory is backed up and
// replaced. Escape and the backdrop cancel, as Dialog's keyboard rules say.
func diffStateLabel(state app.SkillDiffState) string {
	switch state {
	case app.DiffSame:
		return "相同"
	case app.DiffDifferent:
		return "不同"
	case app.DiffOnlyLocal:
		return "仅现有"
	case app.DiffOnlySource:
		return "仅源"
	}
	return string(state)
}

func diffStateColor(state app.SkillDiffState) s.Color {
	switch state {
	case app.DiffDifferent:
		return warningFg
	case app.DiffOnlyLocal:
		return infoFg
	case app.DiffOnlySource:
		return infoFg
	}
	return mutedFg
}

func (a *App) conflictDialog() {
	ui.DialogFor(a.conflict, func(id string, panel ui.Element) {
		panel.Label("解决技能链接冲突")
		panel.Style(s.Width(460), s.Padding(20), s.Gap(12))
		st := a.agentByID(id)
		name := app.AgentLabel(id)
		if st == nil {
			ui.Text("找不到这个 Agent").Style(bodyStyle)
			ui.Button("关闭").Style(buttonStyle).OnClick(func() { a.conflict.Set("") })
			return
		}

		row(func() {
			ui.Box().Style(
				s.Width(32), s.Height(32), s.Radius(8), s.Background(warningBG),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconWarning).Style(s.Width(16), s.Height(16), s.TextColor(warningFg))
			})
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if st.report.Get().Skill.State == app.SkillCopy {
						return name + " 的 weeco 技能是副本"
					}
					return name + " 的技能链接冲突"
				}).Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text(func() string {
					if st.report.Get().Skill.State == app.SkillCopy {
						return "这是副本，不是链接；替换前会备份。"
					}
					return "替换前会先备份原内容。"
				}).Style(captionStyle)
			})
		})

		ui.Column().Style(insetStyle).Children(func() {
			ui.Text(func() string { return app.DisplayPath(st.report.Get().Skill.Path) }).Style(monoStyle, s.SingleLine(true))
			ui.Text(func() string {
				skill := st.report.Get().Skill
				if skill.State == app.SkillCopy {
					return "真实目录副本与唯一技能源内容相同，但不会随技能升级；替换为链接前会先备份。"
				}
				if skill.Detail == "" {
					return "该路径已存在，但不是指向唯一技能源的链接。"
				}
				return skill.Detail
			}).Style(captionStyle, s.LineHeight(1.4))
			ui.Text(func() string {
				if target := st.report.Get().Skill.Target; target != "" {
					return "当前指向：" + app.DisplayPath(target)
				}
				return ""
			}).Style(captionStyle, s.SingleLine(true))
		})

		ui.Show(a.conflictBad, func() {
			ui.Column().Style(codeStyle, s.Gap(4)).Children(func() {
				ui.Text("文件比较（现有 ↔ 唯一技能源）").Style(captionStyle, s.FontWeight(s.Semibold))
				ui.Show(func() bool { return a.conflictDiffErr.Get() != "" }, func() {
					ui.Text(func() string { return "无法读取差异：" + a.conflictDiffErr.Get() }).
						Style(captionStyle, s.TextColor(dangerFg), s.LineHeight(1.4))
				})
				ui.For(func() []app.SkillDiffEntry {
					return a.conflictDiff.Get().Entries
				}, func(entry app.SkillDiffEntry) string { return entry.Name }, func(entry app.SkillDiffEntry) {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(entry.Name).Style(monoMutedStyle, s.Grow(1), s.SingleLine(true))
						ui.Text(diffStateLabel(entry.State)).Style(captionStyle, s.TextColor(diffStateColor(entry.State)))
					})
				})
				ui.Show(func() bool {
					return a.conflictDiffErr.Get() == "" && len(a.conflictDiff.Get().Entries) == 0
				}, func() {
					ui.Text("没有可比较的文件。").Style(captionStyle)
				})
				ui.Text(func() string {
					root := st.report.Get().Skill.BackupRoot
					if root == "" {
						root = "~/.weeco/backups"
					}
					return fmt.Sprintf("备份位置 %s/%s-<时间戳>", root, id)
				}).Style(captionStyle)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("取消").Style(buttonStyle).OnClick(func() { a.conflict.Set("") })
			ui.Button(func() string {
				if a.conflictBad.Get() {
					return "收起差异"
				}
				return "查看差异"
			}).Style(buttonStyle).OnClick(func() {
				if a.conflictBad.Peek() {
					a.conflictBad.Set(false)
					return
				}
				a.showDiff(id)
			})
			ui.PrimaryButton("备份并替换").Style(buttonStyle).OnClick(func() { a.replaceConflict(id) })
		})
	})
}
