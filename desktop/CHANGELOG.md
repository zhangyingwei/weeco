# Weeco 更新记录

## 1.1.3

### 项目文档维护与错题进化（`weeco-docs`）

- 新增内嵌技能规范 `weeco-docs.md`，随 `/weeco` 开发生命周期自动维护目标项目文档与错题本：
  - 明确五类文档职责与容量边界：`AGENTS.md`（通用路由表 ≤ 120 行）、`CLAUDE.md`（薄入口，老项目不复写原内容且不重复抄写）、`docs/subsystems/*.md`（只写现状、引路径与符号不写行号、自洽不引用临时任务书，单份建议 ≤ 250 行）、`LESSONS.md`（动态错题本 ≤ 200 行，无真实纠偏严禁硬写）、`docs/code-standards.md`（项目硬规范）。
  - 确立共享文档唯一写者规则：全局共享文档统一由负责人串行维护，工程成员只同步授权范围内的子系统现状文档，纯内部重构不改文档。
  - 新项目按需渐进建骨架、不建空壳文件；老项目首次接入时即使处于自治策略也先询问用户一次，沿用既有文档并只补写本次真实改动的子系统。
  - 收尾进化在 `weeco-gc` 之后、最终交付之前执行：依据真实返工、独立检查反例、`weeco-gc` 新引入 P0 或用户当场纠偏提炼错题并累计 `Seen N×`；跨 3 次不同 Run 达到 `Seen 3×` 时，`auto` 模式下由负责人直接晋升入 `docs/code-standards.md`、从 `LESSONS.md` 剪枝并在交付报告显式披露，`ask` 模式下交用户拍板。
- 全局配置 `workflow` 新增 `doc_evolve` 字段（默认 `auto`，可选 `ask` / `never`），`weeco policy show` 输出生效策略；安装与桌面资源打包同步纳入 `weeco-docs.md`。
- 同步更新负责人 Skill、成员规范与仓库文档。

### 验证

- 真实 Herdr 环境用原生 HTML 无限画布画板新项目（4 轮迭代）与存量老项目（1 轮）实测验证了新项目最小骨架创建、`/clear` 跨会话错题传承与并发单写者、纯内部重构零文档扰动、`Seen 3×` 自治晋升剪枝与披露，以及老项目首次询问不毁原文档。
- 根模块 `go vet ./...`、桌面模块 `go vet ./...` / `mygo vet .` 与 `desktoppack check/verify` 通过。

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
