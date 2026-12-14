# weeco 快速开始

本页介绍当前接口：在 v0.11.0 的扁平命令上增加成员等级、自定义员工（含内置画师）、验收记录、报告摘要和 `prune` 未知 flag 校验。下方示例描述操作方法，实际验证范围与限制见页末。

## 安装

只安装桌面 App（macOS、Windows、Linux）：从 Releases 下载最新的 `desktop-v*` 安装包（`.dmg` / `weeco-setup-<version>-amd64.exe` / `-arm64.exe` / `.deb` / `.rpm` / `.tar.gz`）。

App 首次启动会把内置的 weeco CLI 和技能源安装到 `~/.weeco`，并管理 Agent 技能链接；不需要配置 PATH、shell profile 或任何 CLI 入口。需要修复时运行 `~/.weeco/bin/weeco install`（内部命令）。

运行团队需要另外准备 `herdr` 和至少一个已安装并登录的 Agent CLI（`claude`/`codex`/`pi`/`omp`）；App 只检测这些外部依赖，不自动安装或登录。下方的 `weeco` 命令由 App 安装的 CLI 执行；工作流通过绝对路径调用，不要求它在 PATH 中。

运行时进入 Herdr 的 pane，在要工作的目录中使用 Claude。无需项目初始化，不需要写项目 CLAUDE.md 或变更全局权限；由 weeco 启动的成员默认获得最大授权：Claude 使用 bypassPermissions，PI/OMP 以最大工具权限运行并加载 guard 扩展，Codex 使用不弹审批的 workspace-write 沙箱（开启 network_access 以访问 Herdr socket）。启动 Claude 成员前，weeco 会把成员工作目录（含 worktree 的主检出根）写入 `~/.claude.json` 的 `projects[].hasTrustDialogAccepted`，不再弹目录信任提示。当前 pane 是唯一负责人；成员在团队 workspace 中各自使用一个 tab。团队结束后 weeco 关闭自己创建的 workspace，使用 worktree 时只关闭成员 tab 并保留 worktree workspace。

升级时，安装器在内容变化时把旧二进制、技能源和 PATH shim 重命名到 `~/.weeco/backups/` 后再写入新内容；缺失的已知技能文件会原地补齐；未知用户文件会报告冲突，需 `--force` 才备份并替换。安装不再写 Agent 技能目录或旧 slash 命令；不会回滚历史信任设置。归档位置和处理结果以安装输出为准。

## 配置等级与自定义员工

不配置也能用，默认全部等级使用 Claude 的 CLI 默认模型。需要指定模型时：

```bash
weeco config init
weeco config check
```

`config init` 写入唯一的全局配置 `~/.weeco/config.json`。项目级 `.weeco/config.json` 不再读取；`config init --project` 会明确报错。若旧项目里有配置，用 `weeco config migrate --project <项目目录>` 复制到全局，再按需删除旧文件。文件里除 `levels` / `employees` 外，还可以有 `workflow` 块；用 `weeco policy show` 查看解析后的生效策略。

```json
{
  "levels": {
    "senior": [
      { "model": "<模型名>", "effort": "high" },
      { "agent": "codex", "model": "<另一个模型名>" }
    ],
    "mid":    [ { "model": "<模型名>", "effort": "medium" } ],
    "junior": [ { "model": "<模型名>", "effort": "low" } ],
    "temp":   [ { "agent": "pi", "model": "<模型名>" } ]
  }
}
```

- `agent` 省略时默认 `claude`，只能是 `claude`、`codex`、`pi`、`omp`；
- `model` 可省略；省略或空字符串表示使用该 agent 的 CLI 默认模型。例如让 OMP 使用自己的默认模型：`{ "agent": "omp", "effort": "high" }`；显式给 OMP 指定模型时通常要带 provider 前缀，如 `anthropic/claude-sonnet-4-5`；
- `effort` 省略时按等级取默认：资深 high、中级 medium、初级和临时 low；写 `none` 表示不传强度参数；
- 候选按顺序失败转移，只在一轮工作开始前尝试下一个；
- 未知字段会直接报错，不会静默忽略。

自定义员工写在顶层 `employees` 数组，按名字启动；默认团队仍只用上面四个等级：

```json
{
  "employees": [
    {
      "builtin": "artist",
      "name": "画师",
      "description": "插画、海报、图标等视觉素材",
      "agent": "codex",
      "model": "",
      "effort": "none"
    },
    {
      "name": "小明",
      "description": "需要排查 Go 并发问题时使用",
      "agent": "claude",
      "model": "<模型名>",
      "effort": "high"
    }
  ]
}
```

- 员工字段只有 `name`、`description`（什么场景需要他）、`agent`、`model`、`effort`；`<模型名>` 是占位符，不是有效值，`model` 留空表示使用该 Agent 的 CLI 默认模型。
- 内置画师是唯一 `builtin: "artist"` 的条目，不能删除，名字可以修改；`--role artist` / `--role 画师` 仍兼容。
- 用户新增的自定义员工不写 `builtin`（内置画师是唯一例外），`description` 必填；`name` 全局唯一，自定义员工不能占用 `lead`、`all`、`senior`、`mid`、`junior`、`temp`、`artist`、`画师` 等保留名。内置画师可以继续使用或改为 `画师`，但不能使用 `artist`、`lead`、`all` 或等级名。
- 旧顶层 `artist` 只做读取兼容：只有 `artist` 时读取为内置画师，`employees` 与 `artist` 同时存在时 `employees` 优先并提示；保存只写 `employees`。
- 用户点名某名自定义员工时负责人必须优先使用；员工不可用（配置里找不到、Agent 未安装、配置非法）时必须阻塞让用户修复，不能静默换成等级员工。完整规则见[团队工作模型](weeco-team-model.md#4-派发)。

`workflow` 块可选，缺省行为与旧版本一致；只写想改的字段，其余取默认值：

```json
{
  "workflow": {
    "execution_ceiling": "P1",
    "prototype": "never",
    "workspace": "worktree",
    "independent_check": "always",
    "code_gc": "major",
    "doc_evolve": "auto",
    "default_level": "senior",
    "language": "zh-CN",
    "stop_before": ["生产发布", "数据库迁移"]
  }
}
```

`execution_ceiling` 为 `ask`（默认）时按旧规则询问；`P0`/`P1`/`P2`/`all` 直接执行到该级别。`prototype` 为 `ask`（默认）/`always`/`never`；`workspace` 为 `ask`（默认）/`worktree`/`current`；`independent_check` 为 `risky`（默认）/`always`/`never`；`code_gc` 控制代码清理审计（`weeco-gc`），为 `major`（默认，大节点由负责人自治完成诊断与安全区重构）/`always`（每次代码任务自治清理）/`ask`（大节点跑只读诊断后交用户勾选）/`never`。`doc_evolve` 控制项目文档维护与错题进化（`weeco-docs`），为 `auto`（默认，新项目自动建骨架、收尾按真实纠偏更新错题本并在跨 3 次 Run 达 `Seen 3×` 时自治晋升入硬规范并披露；老项目首次启用仍先问一次）/`ask`（每次进化先提议再改）/`never`（完全关闭）。`code_gc` 是否触发看实际代码改动和阈值，不看成员类型或任务标签；无代码改动时在交付报告记录“无代码改动，未触发 GC”。团队成员不设硬人数上限，按分工收益决定。

## 用目标启动协作

在负责人会话输入：

```text
/weeco 用我提供的三段材料写一份200字以内的活动通知，缺失信息留空，不发布
```

负责人使用已有目标和授权，按成果与依赖分配工作。这个简单任务可以由负责人写稿，1 名真实成员逐条核对材料、字数和空缺；人数共 2 人。任务复杂时按实际工作增加成员，不按固定领域岗位凑人数。

动手前，负责人会先用简短要点说明：我理解的目标与交付物、不做什么、准备怎么分工、执行顺序、验收方式和关键假设。说明后直接开始，不等待确认；如果发现理解偏差，可以直接打断并提出修改。只有明确要求“先确认”、`policy.prototype=ask` 且涉及 UI 原型确认、`policy.execution_ceiling=ask` 且计划有分级需要确认执行上限、或老项目首次启用 `weeco-docs`（`policy.doc_evolve != never`）需要确认一次时，负责人才会暂停等待。

等级成员各定一个等级，默认取 `policy.default_level`；定级标准与员工规则见[团队工作模型](weeco-team-model.md#2-等级)。自定义员工按名字启动，不需要等级。需要专业能力时按名字引入 `employees` 中的自定义员工；需要生成图片时派内置画师（默认 Codex，可在 `employees` 中调整）。用户点名某名自定义员工时，该员工优先；不可用时阻塞让用户修复，不能静默替换。

只有缺失信息会改变行动时才询问。用户已允许事实缺项留空，就按该边界成稿；用户只要计划或方案，就以方案交付为止，不实施其中的真实操作。

## 按规模选择工作区

小型任务（单文件或单模块、无迁移、验收快）直接在当前 checkout 修改。中大型任务（跨模块、新功能、多人并行、数据迁移/发布/安全/不可逆操作）用 Herdr worktree 隔离：

```bash
PROJECT=/absolute/path/to/project
herdr worktree create --cwd "$PROJECT" --branch "weeco/<slug>" --label "<task>" --no-focus

# 从返回 JSON 取 result.worktree.path 和 root pane 的 pane_id，然后：
weeco start --name coder --role "实现功能" --level mid \
  --dir "<worktree-path>" \
  --team-pane "<root-pane>" \
  --task "/tmp/weeco-<slug>/coder.md"
```

`--dir` 只在创建 run 时生效；已有 run 时传入不同目录会报错。`--team-pane` 指定 worktree 的 root pane，成员会在该 worktree workspace 中各自打开一个 tab；负责人仍留在原来的 pane/workspace。`status` 会显示实际目录、团队 workspace 和每个成员的 tab。worktree 必须在第一个 `weeco start` 前创建，之后不能切换。

worktree 从 HEAD 创建，不会带上未提交改动；工作区不干净时先确认提交、stash，还是直接在当前树做。已经在 linked worktree 中就直接使用，不再嵌套。

### 结束时清理 worktree

交付前在 worktree 路径检查实际状态：

```bash
cd "<worktree-path>"
git status --porcelain
git branch --show-current
```

最终报告写清 worktree 路径、分支、Herdr workspace ID 和未提交文件列表，然后询问用户保留还是删除：

- **保留**：不执行 remove；用户可能还要合并、检查或继续开发。
- **删除**：确认没有未提交改动，或用户明确接受丢失后执行：
  ```bash
  herdr worktree remove --workspace <workspace-id>
  ```
  有未提交内容时不得自动使用 `--force`；只有用户明确接受丢失未提交改动时才允许。
- `weeco close` 只关闭成员 tab 和 run，不删除 worktree。
- 清理已完成 run 的本地记录用 `weeco prune`，先看用 `weeco prune --dry-run`；只删除 `closed` 的 run，未关闭的保留，不影响 pane 和 worktree。
- 不要用 `workspace close` 代替清理：关闭 workspace 后 checkout 仍然存在，但 Herdr 不再把它当作打开的 worktree。

## 计划分级先确认执行上限

文档或计划里有 P0、P1、P2 等优先级章节时，`workflow.execution_ceiling` 决定默认行为：`ask`（默认）由负责人开工前问一次“执行到 P 几”；`P0`/`P1`/`P2`/`all` 直接执行到该级别。用户明确说级别就按用户；“全部执行/执行完”有歧义仍要问清，“你定”默认做到最后一级。确认结果写入成员任务文件，确认的级别没有全部完成不算交付完成；普通步骤编号和依赖顺序不算分级。完整规则见[团队工作模型](weeco-team-model.md#计划分级与执行上限)。

## UI 项目先确认原型

涉及用户可见界面、布局、视觉、交互、响应式或深色模式时，`workflow.prototype` 决定默认行为：`ask`（默认）先问用户是否需要原型，`always` 直接做，`never` 跳过专门原型但仍写 UI 验收标准；纯后端、CLI、数据迁移和内部重构不需要。完整规则见[团队工作模型](weeco-team-model.md#ui-原型)。

需要原型时，先启动原型成员：

```bash
weeco start --name ui-proto --role "原型设计" --level senior --task "/tmp/weeco-<slug>/prototype-task.md"
```

原型任务只写 `docs/prototypes/<feature>/`，产出可打开的静态原型、关键状态和交互、`notes.md`；不写生产 UI，不接真实后端。复杂流程用 `--level senior`，简单组件可用 `mid`。负责人检查后，由用户确认视觉方向、布局和关键交互，再用 `weeco accept <成员> --turn N --result pass --file <note>` 记录；UI 实现任务引用原型路径。后端等非 UI 工作可以并行，UI 实现等待原型确认。

用户说不需要原型时，把决定写进任务；任务仍要写清布局、状态、交互、窄屏和深色模式等 UI 验收标准。

## 负责人启动成员

通常由 `/weeco` 中的负责人代为调用命令。需要了解底层操作时，先写一份任务文件。过程文件（任务、报告、验收备注）统一放 `/tmp/weeco-<slug>/`，任务文件例如 `/tmp/weeco-<slug>/notice-check-task.md`；下文的 `/absolute/path/to/project` 指项目根目录：

```text
目标：核对负责人交付的活动通知。
原始材料与通知位置：填写本次工作使用的真实路径。
范围：只核对，不改正文，不发布。
交付：逐项列出事实与原文对应、字数结果、应保留的缺项及具体问题。
验收：每条结论给出材料位置；不能确认的内容明确标注。
依赖：通知草稿由负责人提供。当前 turn 以 CLI 注入值为准。
```

示例中的路径说明须替换为实际材料位置，再执行：

```bash
weeco start --name checker --role "核对材料与成稿" --level senior --task "/tmp/weeco-<slug>/notice-check-task.md"
weeco start --name coder --role "实现后端" --level mid --task "/tmp/weeco-<slug>/backend-task.md"
weeco start --name xiaoming --role 小明 --task "/tmp/weeco-<slug>/employee-task.md"
weeco start --name illustrator --role artist --task "/tmp/weeco-<slug>/poster-brief.md"
weeco status
weeco status checker --wait
```

`status --wait` 默认超时来自 `workflow.wait_timeout_s`；需要临时覆盖时加 `--timeout SEC`。

任务文件、报告、验收备注、GC 日志和探针放 `/tmp/weeco-<slug>/`；项目文档、代码、设计、原型和需要长期保留的共享材料放项目内。CLI 只自动快照 `--task` 指向的任务文件、`report` 报告和 `accept` 备注到 `~/.weeco/runs/<id>/`，其他过程文件不会被快照，需要留存时写进报告或自己保存。`weeco start` 只复制单个任务文件进 run 目录，任务里引用的共享材料必须在项目内或 run 目录有副本。

首名成员自动建立 run，记下输出中的 run ID。等级默认取 `workflow.default_level`（未配置时 `mid`）；`--model` 在等级候选里精确选择，用 `weeco config show` 查看可用候选。成员来自当前等级配置的候选；候选可以指定 `agent` 为 `claude`、`codex`、`pi` 或 `omp`。

`--role` 命中 `employees` 中的员工名字时按自定义员工启动，只有一个候选，并拒绝 `--agent`、`--level`、`--model`；`--role artist` / `画师` 始终指向内置画师；都未命中才按等级成员解析。员工改名只影响之后的 `start`，已有成员保留启动时的 `Role` 快照。成员是独立 tab 中的真实 Herdr Agent，不能用 Agent/Task 工具代替。共享文件需明确写入归属。需要替换同名成员时，先检查当前状态并保存必要成果，再使用 `start` 的 `--replace`。

测试目录之外的破坏性命令会被拦截：Claude/PI/OMP 由 weeco guard 检查，Codex 由 workspace-write 沙箱限制写入。Codex 成员会开启 `sandbox_workspace_write.network_access`，否则它无法通过 Herdr socket 上报；同时允许写 `~/.weeco/runs` 以便加锁和提交报告，其它位置仍不可写。Claude/PI/OMP 的 guard 是护栏，脚本混淆仍可能绕过，且只覆盖 Bash 命令，文件写入工具不受其检查；不要把栅栏当成绝对沙箱。

`start` 发送任务后会等待成员进入 `working`；如果未确认，会保留成员 tab 并报错，先检查成员 tab，再用 `send` 重试或 `close --cancel` 结束，不会把成员当作启动失败直接清理。

`status [ALIAS] --json` 输出结构化状态。每次 `status --wait` 只进行一次等待：等新报告到达或到达超时时间后返回，不会持续替负责人跟进后续轮次。超时只表示这次没等到，必须核对状态后重新执行 `status --wait`，直到本轮所有预期报告/阻塞到齐；不要以“等待成员主动汇报”结束。超时退出码保持 `0`，机器可读信号是 JSON 的 `reason: timeout`（文本输出的 `reason:` 行），没有额外的失败退出码或 flag。正常 `report` 不会通知负责人 pane，只有 `send lead` 会。返回后读取实际报告和状态，idle、超时或没有输出都不能当作完成。

## 成员提交指定轮次

CLI 为成员注入身份、原始任务、控制目录、当前 turn 及报告命令。`report` 必须显式提供 `--turn N`，不能省略或自动使用最新轮次。成员将实际结果与依据写入报告文件，报告开头先写 2–3 句结论摘要，再展开细节；`status` 会先回显这段摘要，再给完整报告路径。使用收到的明确轮次，例如当前收到的是第 1 轮：

```bash
weeco report --turn 1 --file "/tmp/weeco-<slug>/notice-check-report.md"
```

成员会话在各自权限模型下运行：Claude/PI/OMP 有最大权限，Codex 使用 workspace-write 沙箱；测试目录之外的破坏性命令会被拦截。负责人必须在任务文件中写明可操作范围，不能依赖权限系统兜底。

不能读取最新 turn 替旧结果报数。新一轮任务需要本轮的工作与核验依据，不能复用旧报告冒充完成。

无法继续时，报告说明阻塞、证据、需要的决定和可继续部分：

```bash
weeco report --turn 1 --file "/tmp/weeco-<slug>/notice-check-blocked.md" --blocked
```

需要向负责人通信可用：

```bash
weeco send lead --file "/tmp/weeco-<slug>/notice-question.md"
```

`send lead` 只传递消息，不代表问题已经获批。成员不创建新的 Herdr 成员、不自行验收或关闭团队，报告后等待负责人返工或关闭。

## 返工与实际验收

负责人读实际通知和原始材料，不能只读成员的完成声明。`status` 先给报告开头摘要，负责人据此判断是否需要打开全文；需要返工定位、核验细节或摘要不足以判断时再读完整报告，最终仍以实际产物和原始来源为准。发现问题时，将现象、期望、依据与修复边界写入补充文件，再执行：

```bash
weeco send checker --file "/tmp/weeco-<slug>/notice-follow-up.md"
weeco status checker --wait
```

向成员 `send` 会开启新 turn，CLI 在消息中给出轮次。补充文件说明承接哪轮与要解决的问题，成员随后使用新轮次报告。`send` 发送后会等待成员真正进入工作状态；如果成员 tab 停在确认提示或模态向导上，命令会返回未确认错误，先检查并处理该 tab，再重试。投递未被确认时 `send` 返回未确认错误并保留新 turn（不会退回旧完成），`status` 显示该成员 `delivery: pending`；重试前先检查成员 pane，不要把 pending 当作已送达。

验收按交付物类型选择证据，方案完整不能证明生产迁移已执行，模拟检查也不能冒称真实用户反馈；核验方式与独立检查要求见[团队工作模型](weeco-team-model.md#6-验收)。独立检查必须从原始目标和来源重新核验，并尝试找反例。

收尾前的门禁按实际改动、影响和风险判断，不看成员身份或任务类型：用 `git diff --name-only <base>...HEAD` 加 `git status --porcelain` 分类，排除 `docs/**`、`*.md`、原型、资产与生成物；没有代码改动就记录“无代码改动，未触发 GC”，有代码改动才按阈值和 `policy.code_gc` 进入 `weeco-gc`。交付报告逐项写明门禁是否触发及证据。

检查完成后必须给出验收结论：

```bash
weeco accept checker --turn 1 --result pass --file "/tmp/weeco-<slug>/notice-accept.md"
```

备注里写核验了哪些产物、实际执行的命令或观察、未验证项和剩余问题。`pass` 绑定当前 turn 和报告 revision，并立即关闭成员；之后成员不能 `send`、不能提交新报告，也不能复用。最后一个成员关闭后，run 输出 `outcome=completed` 并清理 weeco 创建的 workspace。

不通过时记录失败结论，再用 `send` 打回：

```bash
weeco accept checker --turn 1 --result fail --file "/tmp/weeco-<slug>/notice-rework.md"
weeco send checker --file "/tmp/weeco-<slug>/notice-rework.md"
```

`fail` 和 `pending`、`stale` 不能正常关闭；`pass` 会自动关闭。取消使用 `weeco close --cancel --reason "原因"`，结果标记为 `outcome=canceled`，不能冒充完成。

## 交付与关闭

交付边界内检查完成且验收为 `pass` 后，负责人确认 `status` 的 `outcome=completed`，再说明成果位置、实际核验、未验证项和剩余问题。如果本轮使用了 worktree，在最后一次 `accept pass` 前报告状态并确认保留或删除；`accept pass`/`close` 本身不删除 worktree。

`accept pass` 是正常收尾路径，通常不需要再执行 `close`。如果成员已验收但关闭失败，或 owned workspace 清理失败，用 `finish` 重试：

```bash
weeco finish
```

`finish` 只关闭已验收成员并重试 workspace 清理；存在 running、pending 或 fail 成员时拒绝，不替负责人决定放弃。

run 完成时输出 `run completed; next start creates a new run` 和保留的 run 目录；取消结束时输出 `run closed (canceled)`。下一次 `start` 新建 run，不会复用已结束的 run。要留在同一 run 内继续派活，先 `start` 新成员，再对最后一个旧成员执行 `accept pass`；accepted-open 状态下 `start` 会被拒绝。

仍待用户决定或需要返工时，先保留相关成员。取消用明确原因记录：

```bash
weeco close checker --cancel --reason "用户取消本次核对"
```

关闭动作不是成果通过的证明。所有协作命令支持 `--run ID`；需要显式定位时，将 `RUN_ID` 替换为 `start` 返回的实际值：

```bash
weeco status --run RUN_ID
```

运行记录位于 `~/.weeco/runs/<id>/run.json`，任务和报告另存快照。不手改记录；任务产物放在约定的交付位置。

## 遇到阻塞

- 无法启动真实成员：先确认当前会话位于 Herdr pane，`herdr` 与要使用的 Agent CLI 可用，并检查启动命令的实际错误；如果报 `blocked during startup`，weeco 已预置工作目录信任，检查成员 tab 里是否还有其他提示或模态框；不要用单会话角色模拟替代。
- 成员没有报告：查看指定成员与 turn，核对成员 tab 和任务进展，不能靠 idle 推定完成。
- `send` 被拒绝：如果提示成员仍在 `working`，先等当前报告或检查成员 tab，不能把旧 turn 的完成当成新 turn 已送达。
- 报告轮次不符：成员按自己收到的明确 turn 报告；过期结果不能改成最新轮次补报。
- 需要用户决定：负责人只暂停依赖该决定的工作，保留相关成员，其余已授权工作可以继续。

v0.13.3 的静态检查、构建与打包校验结果以根 README「开发与验证」和仓库 CI 记录为准，本页不重复声明。v0.13.3 已在真实 Herdr 环境用原生 HTML 无限画布画板新项目（4 轮）与存量老项目（1 轮）验证 `weeco-docs` 的新项目建骨架、`/clear` 跨会话错题传承、纯内部重构零文档扰动、`Seen 3×` 自治晋升剪枝以及老项目首次询问不毁原文档。v0.13.2 已在真实 Herdr 环境用贪吃蛇 HTML 项目验证 `start → report → 独立核对 → accept fail → send 返工 → accept pass 自动关闭 → run completed → workspace 自动关闭` 主路径；`finish` 重试与 `close --cancel` 路径目前由自动化测试（fake Herdr）覆盖。自定义员工的启动、配置可见、报告、验收与关闭链路已在 v0.13.0 真实 Herdr 环境用 OMP 冒烟；另用小型 Go 修复任务验证了实现、隐藏验收、独立核对与返工闭环。等级、候选失败转移、画师、`send` 投递确认、`status --wait` 超时、多成员并发关闭和运行锁并发仍主要只在 fake Herdr 测试桩上验证。画师默认使用 Codex 后能否稳定产出图片，需要单独做真实冒烟。v0.11.0 的真实 Herdr 验证仍可作为基础参考：用 Python + Vue 记事本项目验证了 Claude 成员的主要协作流程：负责人写需求与任务、两名成员并行实现、backend/checker 正常提交报告、负责人独立测试与 HTTP 集成、独立 checker 发现后端 id 越界缺陷、`send` 返工修复。前端成员当时因 `npm` 构建被审批拒绝而提交 blocked，构建由负责人完成并以 cancel 关闭，不是全部成员正常提交。以上为文档自述：日期、机器、命令与原始输出未留存，仓库内无法复核。

真实测试暴露并修复了两个审批相关问题：成员上报曾被 auto 分类器判为缺少授权；成员 pane 停在模态提示时 herdr 仍报告 prompt 成功。现在 Claude 成员以 `bypassPermissions` 启动并挂 PreToolUse guard，Codex 使用 `workspace-write` 沙箱，PI 使用 `tool_call` guard；`send` 会等待成员真正进入 `working`。Claude/PI/OMP 的 guard 是护栏，脚本混淆或解释器内删除仍可能绕过；Codex 的沙箱限制写入范围。测试时必须写清成员可操作范围；小样本也不代表所有任务质量已获证明。

另外做了针对三种 agent 的定向真实验证：Claude 进程在 `bypassPermissions` 和生成的 settings 下，PreToolUse guard 拦截了工作目录外删除并放行目录内删除；PI 与 Codex 都能作为真实 Herdr 成员启动并通过 `weeco report` 上报，PI 的 `tool_call` guard 拦截目录外删除，Codex 的 workspace-write 沙箱拒绝工作区外写入。这验证的是启动、栅栏与上报链路，不是完整多人协作 e2e。以上同为文档自述：日期、机器、命令与原始输出未留存，仓库内无法复核。
