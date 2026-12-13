# Weeco 更新记录

## 1.1.2

### 成员验收与收尾流程

- `accept --result pass` 记录验收结论后立即自动关闭成员；`pass` 为该成员终态，之后禁止 `send`、`report` 或复用，避免验收通过后遗留未关闭成员。
- `accept --result fail` 保持成员打开，继续通过 `send` 发起返工轮。
- 新增 `weeco finish` 命令，用于关闭残留的已验收成员并重试 workspace 清理；存在 running/pending/fail 成员时拒绝执行。
- 统一由 `finalizeRun` 收尾团队 run：仅当全部成员关闭且 weeco 自建 workspace 清理完成后才标记 run 结束，区分 `outcome`（`completed` / `canceled`）；清理失败时保留 `cleanup_error` 与打开状态供重试。
- `status` 新增 `outcome`、`pending_close` 与 `cleanup_error` 字段；存在已验收未关闭（accepted-open）成员时，`start` 会拒绝在当前 run 中启动新成员。
- 同步更新负责人 Skill 与文档。

### 验证

- 真实 Herdr 环境用贪吃蛇 HTML 项目验证了 `start → report → 独立核对 → accept fail → send 返工 → accept pass 自动关闭 → run completed → workspace 自动关闭` 主路径；`finish` 重试与 `close --cancel` 路径由自动化测试覆盖。

## 1.1.1

### 文案修正

- 成员页“指定员工”统一改为“自定义员工”，副标题注明包含内置画师。
- 同步更新 README、团队模型、快速开始、架构文档与负责人 Skill 的术语；`employees`、`--role` 和成员生命周期行为不变。

## 1.1.0

### 自定义员工

- 全局配置新增 `employees`，可定义内置画师之外的自定义员工；每名员工只配置 `name`、`description`、`agent`、`model`、`effort`，没有 key、内部 ID、Profile 或工作类型。
- 内置画师是唯一 `builtin: "artist"` 的条目，不能删除、名字可改；`--role artist` / `--role 画师` 继续兼容。
- `start --role <员工名>` 按名字启动自定义员工，单候选、不切换等级候选；员工模式拒绝 `--agent`、`--level`、`--model`。
- 旧顶层 `artist` 只读迁移为内置画师；`employees` 与旧 `artist` 并存时 `employees` 优先并提示；保存只写 `employees`，保留已有 `workflow`。

### 桌面 App

- 成员页新增「自定义员工」列表：内置画师置顶，其后为用户新增的自定义员工，支持新增、编辑、删除与 ⌘Z 撤销；内置画师固定置顶且不可删除。
- 员工编辑字段只有名称、使用场景、Agent、模型、思考强度；不新增强制流程、GC、检查、权限或工作类型开关。
- 保留即时保存、无效配置不落盘、窄屏/深色布局与 Agent 可用性提示。

### 流程门禁

- 删除画师身份带来的执行上限、独立检查、GC 豁免；自定义员工与等级员工使用同一套 `start → 任务 → report → accept → close` 生命周期。
- 文档与负责人 Skill 明确：用户点名某名自定义员工时，该员工优先；负责人认为不需要或员工不可用时先二次确认；员工不可用不得静默换成等级员工。
- 门禁改为按实际改动、影响和风险判断；`code_gc` 只在存在实际代码改动时触发，再按大节点阈值与 `policy.code_gc` 执行。

### 兼容与验证

- 旧 `artist` 配置继续可读；现有 `~/.weeco/config.json` 不需要手工迁移。
- 根模块通过 `go test ./...`、`go test -race ./...`、`go vet ./...`；桌面模块通过 `go test ./...`、`go vet ./...`、`gofmt`。
- 真实 Herdr 环境验证了自定义员工的启动、配置可见、报告、验收与关闭；另用小型 Go 修复任务验证了成员实现、隐藏验收、独立核对与返工闭环。真实项目仍建议按任务风险做负责人或独立复核。
