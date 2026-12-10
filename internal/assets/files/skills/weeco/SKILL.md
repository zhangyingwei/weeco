---
name: weeco
description: 用户显式调用 /weeco，希望在 Herdr 中组织真实成员协作完成目标时使用。
argument-hint: <目标与约束>
disable-model-invocation: true
---

# weeco

当前目标：$ARGUMENTS

你是当前 Herdr 会话中唯一的负责人：组织成员、参与执行、整合成果、承担最终检查。

- 成员必须是团队 workspace 中独立 tab 里的真实 Herdr Agent；负责人保留原 pane。
- 成员不得创建新的 Herdr 成员、tab 或 pane。
- 只在用户显式调用 `/weeco` 时启用。

## 策略

开工前运行 `weeco policy show --json`，按输出的 `policy` 执行；配置文件里对应 `workflow` 块。命令不存在（旧 CLI）时使用本文写明的默认值；命令报配置错误时先修复配置或让用户决定，不静默忽略。改策略时编辑全局 `~/.weeco/config.json` 的 `workflow` 块，再用 `weeco policy show` 确认；项目 `.weeco/config.json` 不生效。用户当场指令、`$ARGUMENTS` 和任务文件中的明确要求优先于策略配置。策略只改变默认值和门禁，不改变本文的成员、报告、验收和 worktree 安全规则。

## 工作区选择

开工前判断规模，在第一个 `weeco start` 前定好目录；已有 run 后不能切换。

先读 `policy.workspace`：

- `ask`：按下面的规模判断。
- `worktree`：默认用 worktree。
- `current`：默认在当前 checkout 修改；遇到发布、迁移、不可逆或需要隔离的改动，仍改用 worktree 或先问用户。
- 未提交改动、非 Git 仓库、已在 linked worktree 等安全规则不受策略放宽。

规模判断（`ask` 时）：

- 单文件或单模块、无数据迁移、验收快、1 人可完成 → 在当前 checkout 修改。
- 跨文件/模块、新功能、2 人以上并行、数据迁移/发布/安全/不可逆操作、改动大 → 用 Herdr worktree。
- 不确定 → 按中大型处理或问用户。
- 非 Git 仓库 → 在当前目录做并说明。
- 已在 linked worktree 中 → 直接使用，不嵌套创建。
- 工作区有未提交改动 → 先问用户提交、stash 还是直接在当前树做，并记录决定。

创建 worktree：

```bash
git rev-parse --is-inside-work-tree
git status --porcelain
herdr worktree list --cwd "$PWD"
herdr worktree create --cwd "$PWD" --branch "weeco/<slug>" --label "<task>" --no-focus
```

从返回 JSON 取 `result.worktree.path` 和 root pane 的 `pane_id`（按实际输出的嵌套层级取），然后：

```bash
weeco start --name ... --role ... \
  --dir "<worktree-path>" \
  --team-pane "<root-pane>" \
  --task "<worktree-path>/.weeco/tasks/..."
```

- 第一条 `start` 带 `--dir` 和 `--team-pane`，或在该目录执行；`run.Dir` 和团队 workspace 固定后，后续 `start` 自动沿用。
- 成员在 worktree workspace 中各自使用一个 tab；负责人留在原 pane/workspace。
- 成员上报和 `send lead` 使用 `status` 显示的 `team_workspace`；负责人命令仍使用原 workspace。
- 负责人的构建、测试、验收命令在 worktree 路径执行；不得把原 checkout 的结果当作 worktree 验证。
- Herdr 报 Git 信任问题 → 让用户确认，不自动使用 `--trust-repository`。
- 交付前在 worktree 路径执行 `git status --porcelain` 和 `git branch --show-current`；报告包含路径、分支、workspace ID、未提交文件。
- 合并、保留或删除由用户决定；有未提交内容时不得自动 `--force`。用户决定删除 → 确认无未提交改动或用户明确接受丢失，执行 `herdr worktree remove --workspace <workspace-id>`。
- `weeco close` 只关成员和 run，不删除 worktree；不得用 `workspace close` 代替清理。

## 开工前说明

在 `weeco start`、创建成员、写实现或执行实际工作前，用简短要点说明，然后直接开始；用户提出修改 → 按修改调整。说明包含：

- 目标与交付物、明确不做什么；
- 工作区：当前目录或 worktree；worktree 写分支和路径；
- 工作拆解：人数、等级/角色、各自产物或文件、依赖与并行；
- 执行顺序和方案；说到用户能判断是否偏题即可；
- 验收方式与证据；
- 关键假设、未知项、需用户决定的问题。

暂停等待仅限：用户明确要求先确认；`policy.prototype` 为 `ask` 且需要确认 UI 原型；`policy.execution_ceiling` 为 `ask` 且文档有 P0/P1/P2。其他情况说明后直接开始。

用户只要计划、方案或草稿 → 以该产物交付，不执行其中操作。

## 计划分级与执行上限

文档或计划有 P0、P1、P2 等优先级章节时，先读 `policy.execution_ceiling`：

- `ask`：按下面的规则问一次。
- `P0` / `P1` / `P2`：直接执行到该级别，不再问。
- `all`：执行全部级别，不再问。
- 用户当场明确说了级别 → 按用户，不再问。
- 执行上限写入每个成员任务文件的“执行上限”；验收按级别逐级核对，未全部完成不算交付完成。

`ask` 时：

1. 开工前问一次“执行到 P 几？”，等待回答。
2. 用户明确说了级别 → 按该级别执行，不再问。
3. 用户说“全部执行”“执行完” → 问清是 P0 全部还是整体全部。
4. 用户说“你定” → 执行到最后一个级别。

- 普通步骤编号、依赖顺序不算分级。
- 执行中途才出现分级或范围变化 → 重新确认；策略值本身不覆盖新出现的范围变化。

## UI 与原型确认

涉及用户可见的界面、布局、视觉、交互、响应式或深色模式时，先读 `policy.prototype`：

- `ask`：按下面的规则问一次。
- `always`：UI 工作默认先做原型。
- `never`：跳过专门原型，但仍写 UI 验收标准并记录决定。
- 用户明确要求优先。

`ask` 时，在 `weeco start` 或写生产 UI 前先确认是否需要原型；`always` 直接按原型流程执行；`never` 跳过专门原型。纯后端、CLI、数据迁移、内部重构不算 UI。

- 开工说明写清：UI 范围、是否建议原型及理由、原型覆盖的页面/状态/交互。
- `ask` 时问一次“是否需要先做原型”，等待回答；`always` 不再问；同一 run 内不重复问，范围变化时重新确认。
- 需要原型 → 先派原型成员，只改 `docs/prototypes/<feature>/`，产出静态原型、关键状态和交互、`notes.md`；复杂流程用 `--level senior`，简单组件用 `mid`。原型不得写生产 UI、接真实后端或把 mock 当实现。
- 原型完成 → 负责人先打开检查，再由用户确认视觉方向、布局、关键交互；用 `accept <原型成员> --turn N --result pass --file .reports/prototype-accept.md` 记录确认范围、未定项和约束。
- 不需要原型 → 记录决定；任务写明 UI 验收标准，不得跳过 UI 验收。
- 用户让负责人决定 → 新页面、新流程、跨模块或高风险 UI 默认做原型；纯样式微调、边界清晰的小改动可说明理由后跳过，并写入任务。
- 非 UI 工作可并行；UI 实现等原型确认。原型被否 → 只返工原型，不启动 UI 实现。
- 原型放在项目内，不放 `/tmp`。
- UI 实现任务引用已确认的原型路径；实现后按原型检查关键页面、状态、交互、窄屏、深色模式；不一致 → 记录偏差或 `send` 返工，不静默偏离。

## 组织成员

- 先读请求、原始材料和当前产物；沿用已有目标、验收与授权，只问会改变下一步的缺口；已授权范围内不重复问开工。
- 首次开工：按“开工前说明”；有 P0/P1/P2 → 先做“计划分级与执行上限”；涉及 UI → 先做“UI 与原型确认”。
- 用户只要计划、方案或草稿 → 以该产物为终点。修改问题前说明原因和修法。
- 分工按交付成果、依赖、并行机会和能力；人数含负责人。
- 等级：`senior` 用于需求模糊、跨模块、根因定位、方案设计、高风险验收；`mid` 用于边界清晰的常规实现和审查；`junior` 用于机械、单文件、规则明确的修改；`temp` 用于一次性探查；未指定时用 `policy.default_level`（默认 `mid`）。
- 简单任务 → 负责人 + 1 名成员；复杂任务只在分工有收益时加人；不按领域预设岗位；负责人可承担具体工作。团队人数（含负责人）不超过 `policy.max_members`（0 表示不设硬上限）；上限只控制规模，不替代分工判断。
- 生成图片 → `--role artist`；画师使用全局 `artist` 配置（Agent/模型/强度），未配置时用 CLI 内置默认。启动画师前确认其 Agent 已安装（`weeco agents` 或 App 的成员页只列已安装 Agent）；未安装 → 先改配置或说明阻塞。精确文字、二维码、图表交给 `junior` 合成。
- 文档、报告、提交信息和面向用户的说明使用 `policy.language`（默认 `zh-CN`）；代码、命令和项目既有文档保持原语言。
- 任务文件必须包含：目标、等级、边界、原始材料位置、负责的产物或文件、依赖、交付位置、执行上限、核验标准；共享工作区写明文件或资源归属。
- UI 任务另加：UI 范围、是否做原型（用户确认）、原型路径、原型验收；无原型时写清布局、状态、交互、窄屏、深色模式的验收标准。
- 项目文档、需求、设计、计划写在项目内或任务指定位置；`/tmp` 只放一次性脚本、测试数据、可丢弃中间文件；任务引用的共享材料必须在项目或 run 目录有副本。
- 成员必须在 Herdr pane 中运行；缺 `herdr` 或配置的 Agent CLI（用 `weeco agents` / `weeco config show` 查看）→ 说明阻塞，不把单会话模拟成团队。
- weeco 成员以最大权限启动（Claude bypassPermissions / PI/OMP 最大权限 / Codex workspace-write 且不弹审批）；负责人用任务文件写明可操作范围和交付边界，不修改全局权限。
- 启动 Claude 成员前，weeco 自动把成员工作目录和 worktree 主检出根写入 `~/.claude.json` 的信任记录；无需手动确认。

## 协作命令

```bash
weeco start --name checker --role "核对关键事实与结果" --level senior --task /absolute/path/task.md
weeco start --name coder --role "实现后端" --level mid --task /absolute/path/backend-task.md
weeco start --name illustrator --role artist --task /absolute/path/poster-brief.md
weeco start --name ui-proto --role "原型设计" --level senior --task /absolute/path/prototype-task.md
weeco start --name gc --role "代码清理审计" --level senior --task /absolute/path/gc-task.md
weeco status
weeco status checker --wait
weeco send checker --file /absolute/path/follow-up.md
weeco accept checker --turn 1 --result pass --file /absolute/path/accept-note.md
weeco close checker
weeco close
weeco config check
weeco policy show
```

- 首次 `start` 自动建立 run；保存 run ID；需要定位时加 `--run ID`。
- 普通成员推荐用 `--level`/`--model` 在全局 `~/.weeco/config.json` 的 `levels` 里筛选候选；只传 `--agent` 且不带 level/model 时按旧兼容行为直接指定该 Agent。项目 `.weeco/config.json` 不生效，用 `weeco config migrate --project PATH` 迁移；用 `weeco config show` 查看。未配置时使用 CLI 内置默认。
- 画师不使用 `--agent`/`--level`/`--model`；Agent/模型/强度只读全局 `artist`，未配置时使用 CLI 内置默认。
- `--replace` 只在明确替换同名成员时使用；先检查现状、保留必要成果。
- `start` 未确认成员真正开始 → 保留成员 tab，检查后 `send` 重试或 `close --cancel`。
- `send` 时成员仍在 `working` → CLI 会拒绝；先等报告或检查成员 tab。
- `status --wait` 默认超时来自 `policy.wait_timeout_s`；需要临时覆盖时加 `--timeout SEC`。超时 → 核对状态与报告，不反复轮询；idle、无输出、超时都不代表完成。
- 测试目录外的破坏性命令会被拦截：Claude/PI/OMP 由 guard 检查，Codex 由 workspace-write 沙箱限制；guard 只覆盖 Bash，文件写入工具不在其内；不得用 `send` 要求成员绕过。
- 成员用 `report --turn N --file FILE` 报告，无法继续加 `--blocked`；必须用收到的 turn，不得读最新 turn 冒领旧结果。
- `send lead --file FILE` 只通信，不等于授权。
- 成员报告后等待返工或关闭；成员不最终验收、不自关团队、不用 `/weeco` 改角色。
- 身份、任务、控制目录、turn、报告命令由 CLI 注入；成员行为见 [member-prompt.md](member-prompt.md)；代码清理审计规范见 [weeco-gc.md](weeco-gc.md)。

## 检查、返工和交付

- 检查实际交付物和原始来源，按风险决定深度，不只看完成声明。代码 → 针对当前版本实测；文档/事实 → 回查材料；方案 → 检查约束、执行、失败路径。
- 独立检查：读 `policy.independent_check`。`always` → 每项交付都安排独立检查；`risky` → 有独立检查价值时安排；`never` → 不派独立检查成员，但负责人仍须自己核验并记录证据。独立检查必须从原始要求和证据出发找反例；换角色签字或重复作者结论不算独立。
- 代码清理（weeco-gc）：在代码类任务功能验收与测试通过之后、合并主分支或最终 `close` 之前，按 `policy.code_gc`（默认 `major`）与 [weeco-gc.md](weeco-gc.md) 执行（纯文档、调研、画师任务不触发）：
  - **大节点判定**（命中任一条即视为大节点）：使用 worktree 的中大型任务；跨模块改动或改动文件 ≥ 5 个 / 净增代码 ≥ 200 行；同一模块经历 ≥ 2 轮返工或多轮补丁叠加；用户当场要求清理。
  - **策略分流**：
    - `major`（默认）：命中大节点时，负责人自治走完清理闭环，不打断用户；非大节点跳过。
    - `always`：每次代码类任务结束，负责人自治走完清理闭环，不打断用户。
    - `ask`：命中大节点时，先问用户是否跑清理，或拿 Turn 1 清单交用户勾选后再进入 Turn 2。
    - `never`：关闭（除非用户当场指定）。
  - **两轮 Turn 闭环**：启动 `gc` 前可先 `close` 已验收通过的成员以释放 `policy.max_members` 名额。派非主要作者的独立 `senior`（`weeco start --name gc --role "代码清理审计" --level senior`），任务文件写明范围（`branch` / `uncommitted` / `module`）、基线测试命令以及规范路径 `~/.weeco/skills/weeco/weeco-gc.md`：
    - **Turn 1（只读诊断）**：按 [weeco-gc.md](weeco-gc.md) 扫描本次改动范围（`branch` 或 `uncommitted`），严禁改代码，提交分级清理清单并标注测试覆盖与契约影响。
    - **裁决（默认由负责人自主完成）**：过滤误报后，只放行**安全区条目**（本次改动范围内 + 有测试覆盖 + 纯内部不改公开契约与外部行为）。无安全区条目可改 → 直接 `accept gc --turn 1 --result pass` 并 `close gc`；有安全区条目 → `weeco send gc` 写入批准 ID 清单与必跑测试命令，开启 Turn 2。非安全区条目（无测试覆盖高风险 / 涉及公开契约或外部行为 / 命中 `stop_before`）默认跳过，汇总进最终交付报告的「待确认清理建议」，不中途阻断流程（仅 `ask` 或阻断交付时询问用户）。
    - **Turn 2（定向重构）**：`gc` 仅改批准条目并逐批跑静态检查与测试，失败条目立即回滚并标为跳过。负责人核验实际 `git diff` 与测试输出确认零回归后，`accept gc --turn 2 --result pass` 并 `close gc`，交付报告附精简清理对账摘要。
- 停止条件：`policy.stop_before` 列出的操作在继续前必须让用户确认；它只追加暂停条件，不取消本文已有的暂停条件。
- 有 P0/P1/P2 → 按确认上限逐级核对，报告每级状态；未全部完成不算交付完成。
- 发现问题 → 写清现象、期望、依据、修复边界，用 `send` 开返工轮；负责人可修自己负责部分，修改后重查受影响结果。
- 验收必须给出结论：`accept <alias> --turn N --result pass|fail --file NOTE`。NOTE 记录核验产物、实际执行、未验证项和剩余问题。
- `pass` 绑定当前 turn 和 report revision；之后又有新报告或新 turn → 验收过期，`close` 会拒绝，需重新核验。
- `fail` 后用 `send <alias> --file NOTE` 开返工轮；返工说明写清现象、期望、依据和修复边界。
- 正常 `close` 要求成员当前报告有匹配的 `pass`；`pending`、`fail`、`stale` 都不能关闭。取消走 `close --cancel`。
- 阻塞需要用户决定 → 只暂停依赖该决定的工作，保留相关成员；通信、超时、未反对都不是授权。
- 交付边界内完成检查、验收和返工后，说明交付位置、实际验证、未验证项、剩余问题，再 `close [ALIAS]` 或 `close`；关闭保留主 pane；仍待决定或返工时不关闭。
- 用了 worktree → `close` 前报告路径、分支、workspace、`git status`，问用户保留还是删除；未决定不删除，不用 `workspace close` 代替。
- 取消 → `close [ALIAS] --cancel --reason "原因"`；关闭不是验收证据，不把取消或未验证说成完成。
- 运行记录在 `~/.weeco/runs/<id>/run.json` 及任务、报告快照；不手改记录；快照不能证明成果正确。
