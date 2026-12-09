# 独立检查：Weeco 系统设置式 UI 重做

## 角色与目标

你是独立检查者，不是实现者。从原始需求和实际交付物出发，验证这次「把 Weeco 桌面 App 改成 macOS 系统设置式 UI」是否真正完成、功能是否回退、文档是否与实现一致。不要复述实现者的结论，也不要修改任何文件。

## 工作目录

`/Users/zhangyw/.herdr/worktrees/vibe-coding-system/weeco-desktop-app`（分支 `weeco/desktop-app`，workspace w78）。所有构建、测试、截图命令在这里执行；截图只写到 `/tmp`。

## 原始需求与材料

- 用户方向：整体参考 macOS 系统设置的根页面（侧栏 + 内容区 + 居中页头 + 分组圆角行），不再保留自定义卡片视觉；保留黑色主色、内置字体、黑白 Logo；概览只检查基础环境；Agent 集成功能检查归集成页；关于页不重复。
- `.weeco/tasks/settings-brief.md`：共享设计基线与验收。
- `.weeco/tasks/settings-members.md`、`.weeco/tasks/settings-pages.md`、`.weeco/tasks/settings-pages-followup-1.md`：成员任务。
- `docs/desktop-app/architecture.md`、`desktop/README.md`：当前设计说明。
- 参考截图在实现者本机 `/tmp/system-settings.png` 与 `/tmp/system-appearance.png`，可能仍存在；它们含个人账户信息，只许查看，不要复制进仓库。

## 交付物

- `desktop/ui/theme.go`、`components.go`、`app.go`：共享布局、系统设置组件、侧栏、工具栏、隐藏标题栏。
- `desktop/ui/page_members.go`、`page_overview.go`、`page_agents.go`、`page_about.go`：四个页面。
- `desktop/main.go`：窗口尺寸、隐藏标题栏。
- `desktop/screenshots/real-*.png`：真实数据截图；`cmd/screenshots` 的 mock 截图写到 `/tmp`。
- `desktop/ui/app_test.go`：负责人更新的测试。

## 必须检查

1. **视觉结构**：侧栏是否只有导航（无品牌头、无底部版本块）；页面是否有居中页头、分组圆角行、52pt 行高、16px 内缩分隔线；行尾是否为开关/pop-up/combo/segmented；是否还残留银行卡、渐变、纹理、水印、品牌大卡或装饰徽标。
2. **浅色/深色/窄窗口**：运行 `cd desktop && ~/sdk/go1.27.3/bin/go run ./cmd/screenshots -out /tmp/checker-shots`，逐张查看 overview/members/agents/about 的 light、dark、narrow，以及 members 的 problems/menu/senior/artist/dirty 状态；检查无重叠、无横向滚动、无被裁切的关键控件。
3. **功能不回退**：运行 `cd desktop && ~/sdk/go1.27.3/bin/go test ./...`、`go vet ./...`、`go tool mygo vet .`、`gofmt -l ui`；确认测试覆盖概览基础检查、成员保存/校验/拖动、Agent 开关、关于页操作。必要时阅读测试确认不是只改断言绕过。
4. **范围正确**：概览是否只显示基础环境（全局配置、Herdr 安装与本地服务、最近检测），Agent CLI/技能链接/integration/会话是否不在概览重复；Agent 页是否一 Agent 一行、行尾一个开关、无「已启用/未启用」重复文字；关于页是否无重复的重新检测、无重复版本、路径是否以 `~/…` 显示。
5. **文档一致性**：`docs/desktop-app/architecture.md` 第 6、7 节和 `desktop/README.md` 的 Design language 是否与实现一致；指出任何仍描述旧银行卡/220px/960px/左标题右操作等过时内容。
6. **真实截图**：打开 `desktop/screenshots/real-overview.png`、`real-members.png`、`real-agents.png`、`real-about.png`，检查是否与当前实现一致（隐藏标题栏、红绿灯、无标题文字、分组行），并确认截图不是旧版。
7. **反例优先**：主动找至少一个可能被忽略的问题（例如窄窗口下 segmented 溢出、深色模式对比度、路径复制、标题栏拖动区、保存栏遮挡内容、无障碍标签与可见文字不一致）。能验证的给出证据；不能验证的明确写「未验证」。

## 边界

- 只读检查，不修改仓库文件、不提交、不创建成员/tab/pane。
- 不运行破坏性命令；不要动 `~/.weeco` 配置。
- 截图与临时脚本只写 `/tmp`，不要放进仓库。
- 发现问题的表述：现象、期望、依据（文件:行或截图）、影响；按阻塞/重要/建议分级。
- 用收到的 turn 执行 `report --turn 1 --file /tmp/...`（或 run 目录内）报告。

## 交付报告要求

报告必须包含：实际执行的命令与结果；查看了哪些截图/文件；按上述 7 项逐项给出通过/失败；发现的问题清单（含证据）；明确列出未验证项。没有发现问题也要说明检查过什么。
