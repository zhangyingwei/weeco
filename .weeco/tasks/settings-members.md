# 成员配置页改成系统设置式

## 目标

把 `desktop/ui/page_members.go` 从银行卡卡片式等级选择改成 macOS 系统设置式的设置页：页头 + 分组行 + 标准控件。功能不变：等级切换、候选增删/排序/编辑、画师配置、保存/放弃/校验都保留。

## 等级与边界

- 等级：senior
- 只允许改：
  - `desktop/ui/page_members.go`
  - `desktop/ui/member_choices.go`（仅在确有必要时）
- 不得改 `theme.go`、`components.go`、`app.go`、`main.go`、任何 `*_test.go`、截图或其他页面文件。
- 需要新共享组件时先报告，不要复制一套自己的主题。

## 原始材料

- 共享设计基线：`.weeco/tasks/settings-brief.md`
- 当前页面：`desktop/ui/page_members.go`
- 系统设置参照：侧栏 + 内容区，页头居中图标/标题/说明；内容为分组圆角行，行高 52，行尾用 pop-up/segmented/开关等标准控件。

## 交付物

1. 页面顶部使用 `settingsPageHeader(iconMembers, "成员配置", "为每个等级配置候选 Agent、模型和思考强度。")`。
2. 删除整套银行卡等级卡：
   - `levelCards`、`levelCard`、`levelCardStyle`、`levelCardGradients`、`levelCardAccents`、`levelCardAvatars`、`levelCardSheen`、`levelCardGlow`、`levelCardGloss`、`levelCardLines`、`levelCardAvatarGlow`、`levelCardOverlay`、`levelCardEdge`、`levelCardSeal`、`levelCardRow`、`levelInitial`、`levelCardDescription` 等不再使用。
3. 用一个系统设置式分组替代等级卡：
   - 分组标题「等级成员」；
   - 一行「等级」，行尾是 pop-up 菜单或 segmented control，可切换高级/常规/轻量/临时；行内可显示当前等级的候选数/问题数；
   - 切换后下方候选编辑器切换，保留 `levelPanelMotion` 或等价的原位过渡，不能上下抖动。
4. 候选编辑器改成设置式分组：
   - 每个候选一个 `settingsGroup`，行内 Agent（pop-up）、模型（combo）、思考强度（segmented）继续可用；
   - 保留拖动排序、候选操作菜单、添加、删除、上移/下移；
   - 保留候选问题提示和模型目录读取错误提示。
5. 画师（技能成员）继续用同样的设置分组；保存栏只在有未保存更改时出现。
6. 浅色/深色/窄窗口（700×560 起）下布局不重叠、不横向滚动；文字过长时截断，不撑破行。

## 依赖

- 负责人已在 `components.go` 提供 `settingsPageHeader`、`settingsGroup`、`settingsRow`、`settingsSeparator`、`settingsSectionTitle`；优先使用它们。
- 页面文件与成员 B 的页面文件不重叠，可并行。

## 执行上限

全部完成，不保留银行卡片式等级选择作为备选。

## 核验

- `gofmt -l desktop/ui` 无输出。
- `cd desktop && ~/sdk/go1.27.3/bin/go build ./...` 通过。
- `go test ./ui` 可能因负责人尚未更新旧测试而失败；记录失败测试名，不要改测试文件。
- 用 `cmd/screenshots` 或 `go run ./cmd/screenshots` 生成截图做自查，确认没有银行卡、渐变、水印、纹理；截图不要提交。
- 报告：完成的文件、删除的旧结构、交互是否保持、测试失败清单、未验证项。
