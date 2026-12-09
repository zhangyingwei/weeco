# 概览、Agent 集成、关于三页改成系统设置式

## 目标

把 `desktop/ui/page_overview.go`、`page_agents.go`、`page_about.go` 改成 macOS 系统设置式的设置页：页头 + 分组行 + 标准控件。功能和检测逻辑不变。

## 等级与边界

- 等级：mid
- 只允许改：
  - `desktop/ui/page_overview.go`
  - `desktop/ui/page_agents.go`
  - `desktop/ui/page_about.go`
- 不得改 `theme.go`、`components.go`、`app.go`、`main.go`、`page_members.go`、任何 `*_test.go`、截图。
- 需要新共享组件时先报告，不要复制主题。

## 原始材料

- 共享设计基线：`.weeco/tasks/settings-brief.md`
- 当前三页实现。
- 系统设置参照：页头为居中图标/标题/说明；内容为分组圆角行，行高 52；行尾用开关、pop-up、按钮等标准控件；不要品牌大卡和装饰纹理。

## 交付物

### 概览

1. 顶部 `settingsPageHeader(iconOverview, "概览", "检查基础环境，确认 weeco 可以开始工作。")`。
2. 分组标题「基础环境」，组内保留现有检查行：全局配置、Herdr 安装与本地服务、最近检测。
3. 保留检查中 loading、问题行、行尾操作、悬停详情、状态徽标和侧栏计数。
4. 去掉页头以外重复的标题/提示；不要重新加入 Agent CLI、技能链接、Herdr integration 或 Herdr 会话检查。

### Agent 集成

1. 顶部 `settingsPageHeader(iconAgents, "Agent 集成", "打开开关即可为 Agent 启用 weeco 技能与 Herdr integration。")`。
2. 「已安装」分组：每行 Agent 徽标、名称、版本、行尾开关；CLI 探测问题时行内保留一行问题摘要。
3. 「未安装」分组：名称、说明、行尾「安装文档」文字按钮。
4. 工具栏的「已安装 / 已启用」计数和「重新检测」保留；不要恢复已删除的「已启用/未启用」状态行。
5. 保留开关、loading、失败 toast、自动替换冲突/副本/外部链接的行为。

### 关于

1. 顶部 `settingsPageHeader(brandIcon, "Weeco", "版本 " + a.version() + " · 配置与诊断中心")`。
2. 「组件」分组：CLI、技能源版本。
3. 「路径」分组：CLI、技能源、配置路径。
4. 「操作」分组或行内：检查更新、复制诊断信息；不要重复工具栏已有的重新检测。
5. 去掉品牌大卡、居中营销段、解释不存在功能的文案；保留更新状态、更新说明、错误提示和 updater plugin 行为。

## 依赖

- 负责人已在 `components.go` 提供 `settingsPageHeader`、`settingsGroup`、`settingsRow`、`settingsSeparator`、`settingsSectionTitle`。
- 与成员 A 的文件不重叠，可并行。

## 执行上限

全部完成。

## 核验

- `gofmt -l desktop/ui` 无输出。
- `cd desktop && ~/sdk/go1.27.3/bin/go build ./...` 通过。
- `go test ./ui` 可能因负责人尚未更新旧测试而失败；记录失败测试名，不要改测试文件。
- 用 `go run ./cmd/screenshots` 生成截图自查浅色/深色/窄窗口；截图不要提交。
- 报告：完成的文件、删除的旧结构、功能是否保持、测试失败清单、未验证项。
