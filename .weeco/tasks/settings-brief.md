# Weeco 系统设置式 UI 重做：共享设计基线

## 目标

把 Weeco 桌面 App 的窗口外壳和四个页面改成 macOS「系统设置」式的原生设置面板。用户已确认：整体重做，不再在现有自定义卡片视觉上修补。

参考界面：macOS 系统设置打开时的根页面（侧栏 + 内容区 + 居中页头 + 分组圆角行）。

## 不做什么

- 不改检测、技能链接、Herdr integration、配置保存、模型目录等业务逻辑。
- 不新增装饰性搜索框或其他没有功能的控件。
- 不修改内置字体方案；不修改黑白 Logo。
- 不保留银行卡等级卡、渐变、水印、纹理、品牌大卡、装饰性徽标。

## 共享视觉基线

- 窗口默认 760×720，最小 700×560；侧栏宽 200。
- 侧栏：没有品牌头、没有底部版本块；只有页面导航，顶部留 12–20pt 内边距。选中态沿用系统式灰色圆角。
- 内容区：顶部只有一条 44pt 操作行（右侧放“重新检测”等页面操作），不再重复页面标题。
- 每个页面开头使用共享 `settingsPageHeader(icon, title, description)`：居中 56pt 图标块、22pt 标题、13pt 灰色说明。
- 页面内容由 `settingsSectionTitle` + `settingsGroup` + `settingsRow` 组成：
  - 组背景浅色 `#F2F2F2`，深色 `#2C2C2E`，圆角 12，无描边。
  - 行高 52，左右 16 内边距，行间分隔线左右内缩 16。
  - 行尾使用开关、pop-up、combo、segmented 等标准控件；不要自定义大按钮。
- 保留黑色主色（用户之前明确要求），保留语义色红/琥珀/绿/蓝。
- 页面内容最大宽度 680；窄窗口下内容自适应。

## 共享组件（负责人已落在 components.go）

- `settingsPageHeader(icon *ui.SVG, title, description string)`
- `settingsSectionTitle(title, hint string)`
- `settingsGroup`（style）
- `settingsRow`（style）
- `settingsSeparator()`
- 现有 `sectionTitle`/`keyValue`/`badge` 等可继续用。

## 文件边界

- 负责人：`desktop/ui/theme.go`、`components.go`、`app.go`、`desktop/main.go`、截图与最终测试更新。
- 成员 A（settings-members）：`desktop/ui/page_members.go`、`desktop/ui/member_choices.go`。
- 成员 B（settings-pages）：`desktop/ui/page_overview.go`、`page_agents.go`、`page_about.go`。
- 任何成员不得编辑上述其他成员/负责人的文件；缺组件或需要跨文件改动时先报告。
- `app_test.go` 由负责人统一更新；成员不要改测试文件，报告失败的测试名和原因。

## 验收

- 四个页面在浅色、深色、窄窗口下都符合上述布局，不再出现银行卡、渐变、纹理、品牌大卡或装饰性徽标。
- 页面功能不回退：概览检查与操作、成员编辑/保存、Agent 开关、关于信息与更新入口都可用。
- 负责人最终运行 `go test ./...`、`go vet ./...`、`make desktop-build` 并更新截图。

## 最终实现偏差（负责人确认）

- 页面内容最大宽度最终为 760（不是 680），四页统一；由负责人调整 `theme.go` 的 `contentInner`。
- 侧栏选中态使用黑色主色（浅色近黑 / 深色近白）的系统式圆角，不采用纯灰选中态；这是用户此前明确要求的黑色主色。
- 窗口使用隐藏标题栏，侧栏与内容延伸到窗口顶部；红绿灯浮在侧栏上，侧栏顶部留占位并作为拖动区。
