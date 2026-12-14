# weeco 团队工作模型

本文描述 weeco 组织团队、拆分任务、派发、开发和验收的操作规则。

**实现状态**：当前源码已包含 `--level`、等级模型候选、`employees` 自定义员工（内置画师是其中一项）、`config init/check` 和 `accept`；此前版本只有等级员工和单候选画师。自动回归与真实 Herdr 冒烟的覆盖范围以仓库测试和负责人验收为准，本文不预写测试结果；画师出图能力需要在真实环境单独确认。成员布局为团队 workspace + 每成员一个 tab；团队关闭时移除 weeco 创建的 workspace，worktree workspace 只移除成员 tab。UI 原型确认是 Skill 层约定，CLI 不会自动识别 UI 或强制询问。

---

## 1. 角色

| 角色 | 是谁 | 能做什么 | 不能做什么 |
|---|---|---|---|
| 老板 | 用户 | 提目标、定验收边界、决定是否接受 | 不直接管理成员 |
| 负责人 | 当前 Herdr 会话 | 拆任务、招募、派发、参与执行、整合、验收、返工、关闭 | 不能把自己的验收责任转给作者 |
| 工程成员 | 真实 Herdr agent pane | 按任务和 turn 执行、提交报告 | 不能招募、不能验收、不能关闭团队 |
| 自定义员工 | 全局配置 `employees` 中的专业员工，按名字调用 | 完成 `description` 所述的专业交付物并报告 | 不能招募、不能验收、不能关闭团队 |
| 内置画师 | `employees` 中唯一 `builtin: "artist"` 的内置条目，默认以 Codex 启动 | 完成图像类交付物并报告 | 不能验收、不能关闭团队 |

负责人是唯一有招募和关闭权的角色。资深成员也不例外。

默认团队只用内置等级员工：`senior`、`mid`、`junior`、`temp`。自定义员工按任务需要引入，不是默认编制。

---

## 2. 等级

等级只回答“任务要多强、多贵”，不回答“做什么领域”。领域写在 `role` 里。自定义员工不参与定级，按名字和 `description` 选择；下面的等级只用于等级员工。

| 等级 | 判断标准 | 典型任务 |
|---|---|---|
| 资深工程师 `senior` | 需求不全需要自己澄清；跨模块；根因不明；要做方案设计；后果不可逆或代价高；负责最终独立验收 | 架构设计、疑难调试、大范围重构、数据迁移方案、高风险验收 |
| 中级工程师 `mid` | 需求明确；改动局限在一个模块或接口；有现成模式可循 | 常规功能实现、接口开发、代码审查、联调 |
| 初级工程师 `junior` | 机械、单文件、规则明确、有明确样例可照做 | 改配置值、重命名、格式化、按模板补测试、文档措辞 |
| 临时工 `temp` | 只为产生一次性信息或动作，没有可复用交付物 | 探查、复现问题、跑命令、格式转换、信息汇总 |

桌面 App 的界面使用两字标签，与上表一一对应：高级（`senior`）、常规（`mid`）、轻量（`junior`）、临时（`temp`）。

### 定级顺序

按顺序问，命中即停：

1. 后果是否不可逆或代价高（数据迁移、线上变更、安全、对外发布、最终验收）？是 → `senior`。
2. 是否需要跨模块判断、根因定位、方案设计或长上下文？是 → `senior`。
3. 边界是否清晰、改动是否局限在一个模块或接口、是否有现成模式？是 → `mid`。
4. 是否机械、单文件、规则明确、几乎不需要判断？是 → `junior`。
5. 是否只是一次性信息或动作？是 → `temp`。

拿不准定 `mid`，在任务文件里写明不确定点。定级看“难度 × 错误代价”，不看任务字数。任务字面小但结论对外负责，升档。

所有任务都要核验。等级不是验收豁免券。

---

## 3. 任务拆分

### 拆分单位

一个子任务必须同时满足：

1. 有一个可独立检查的交付物（文件、接口、报告、素材）；
2. 有一个明确的负责人；
3. 有一条具体的核验标准。

不满足就继续拆。按交付物切，不按“前端/后端/测试”切。

### 拆分步骤

1. 写清最终交付物和验收标准。
2. 列出能独立验收的交付物，一个交付物一个负责人。
3. 给每个交付物定级（第 2 节）。
4. 标注是否需要自定义员工（名称/理由；用户点名则记录）。
5. 标注依赖和共享文件归属。
6. 决定合并还是独立派发（第 5 节）。
7. 依赖不清或需要用户决定时，先派 `temp` 探查，或只暂停依赖该决定的工作。

### 示例

| 任务 | 拆分与定级 |
|---|---|
| 预览端口 5186 改 5187，验收能启动 | 改动 `junior`；启动核验 `temp`。负责人自己做或派一名初级，加一名检查者 |
| 写 200 字活动通知，缺失信息留空 | 成稿 `junior`；事实与字数核对 `mid`（对外发布，错误代价高） |
| 新增 JWT 登录接口并测试 | 接口实现 `mid`；测试 `junior`；独立审查 `mid`；联调 `temp` |
| SQLite 迁移 Postgres，可回滚 | 迁移方案 `senior`；脚本 `mid`；演练 `temp`；数据独立核验 `senior` |
| 做一张带文案和二维码的海报 | 背景图派画师（Codex）；文案/二维码合成 `junior`；成图检查 `temp` |
| 查线上接口 500 | 复现与定位 `temp`；需要改代码升 `mid`；跨服务根因升 `senior` |
| 批量替换文档旧术语 | 替换 `junior`；抽样核对 `temp` |

### 是否需要自定义员工

默认用等级员工完成；只有任务确实需要 `employees` 中某名员工的专业能力时才指定，没有合适员工就按等级派发。用户点名某名自定义员工时，在任务拆分里记录名称和理由。

内置画师负责无法用代码或文本生成的位图：海报背景、插画、封面、照片质感素材；找不到可用授权素材时才交画师。图表、二维码、截图、精确排版文字、产品界面、事实性示意图交给 `junior` 做确定性生成或合成。视频暂不纳入。

混合任务继续拆。例如“带确定文案和二维码的活动海报”拆成：背景图（画师）＋ 文字/二维码合成（`junior`）＋ 成图检查（`temp`）。

---

## 4. 派发

### 等级对应派发方式

| 等级 | 派发方式 |
|---|---|
| `senior` | 独立负责一个大任务，不和其他大任务合并；可拆出机械部分给 `junior` 并行 |
| `mid` | 一名成员；同一模块、同一文件区的 1–2 个任务可合并 |
| `junior` | 多个互不共享文件的机械任务可合并给一名成员，减少启动开销 |
| `temp` | 负责人自己做，或临时派一名成员并行；不为它保留长期成员 |

同一文件不派给两个并行成员。必须共享时，指定唯一写者，另一方只读或串行等待。

### 复核配对

| 作者等级 | 复核要求 |
|---|---|
| `junior` | 默认由 `mid` 以上复核 |
| `mid` | 独立同级复核即可；高风险事项升到 `senior` |
| `senior` | 高风险结论由另一名 `senior` 独立核验 |

常规小改动不必层层签字，负责人抽查实际产物即可。

### 模型候选

每个等级在配置文件里列一组候选模型，按顺序失败转移。用户只写模型、agent 和强度，其他由 weeco 决定：

```json
{
  "levels": {
    "senior": [
      { "model": "<资深模型名>", "effort": "high" },
      { "agent": "codex", "model": "<另一个资深模型名>" }
    ],
    "mid": [
      { "model": "<中级模型名>", "effort": "medium" }
    ],
    "junior": [
      { "model": "<初级模型名>", "effort": "low" }
    ],
    "temp": [
      { "agent": "pi", "model": "<临时模型名>" }
    ]
  }
}
```

- `model` 可省略；省略或空字符串表示使用该 agent 的 CLI 默认模型。例如 `{ "agent": "omp", "effort": "high" }` 会使用 OMP 自己的默认模型；显式指定 OMP 模型时通常要带 provider 前缀，如 `anthropic/claude-sonnet-4-5`。`agent` 省略时默认 `claude`；`effort` 省略时按等级取内置默认（资深 high、中级 medium、初级和临时 low）。
- 一个等级可以写单个对象或数组；数组顺序就是启动失败转移顺序，第一个是主选，成功后不再转移。
- 策略、重试次数、冷却时间、超时都用内置默认，不出现在用户配置里；需要临时覆盖时用命令行参数。
- 只在一轮工作开始前的启动失败时转移：命令不存在、模型不可用、未登录/欠费、进程立即退出。成员已经启动后运行失败，不会自动换下一个候选。
- `agent_pane_busy`、工作区信任提示、模态向导不换模型，直接报错让负责人检查。
- 一轮工作开始后的失败不自动换模型。成员报 `--blocked` 后，由负责人决定 `send` 返工或 `start --replace --level ...` 换人。
- 记录实际选中的等级、候选、agent 和失败尝试。正式验收用 `--model` 固定模型。

### 自定义员工（含内置画师）

自定义员工是全局配置 `employees` 中的非等级员工，按名字调用。字段只有 `name`、`description`（什么场景需要他）、`agent`、`model`、`effort`；没有 key、内部 ID、Profile、工作类型或权限开关。内置画师是其中唯一 `builtin: "artist"` 的内置条目，不能删除，名字可以修改；`--role artist` / `--role 画师` 始终兼容。

```bash
weeco start --name xiaoming --role 小明 --task /abs/employee-task.md
weeco start --name illustrator --role artist --task /abs/poster-brief.md
```

- **启动匹配**：`--role` 先按 `employees[].name` 精确匹配（去首尾空白，ASCII 大小写不敏感），命中即按该员工启动，只有一个候选；再尝试 `artist`/`画师` 内置别名；都未命中才按等级成员解析，`--role` 作为角色说明。员工模式拒绝 `--agent`、`--level`、`--model`，要改 Agent、模型或强度就改配置。员工启动失败直接报错，不切换等级候选。
- **主动引入**：负责人可以根据 `description` 和当前任务直接决定使用某名自定义员工，不需要用户确认；引入前必须确认该员工存在（`weeco config check` 或 `weeco config show --json`）且其 Agent 已安装（`weeco agents`）。
- **用户点名绝对优先**：用户明确要求用某名自定义员工时，负责人必须优先使用。负责人认为这次不需要该员工，或发现该员工不可用，必须先和用户二次确认；用户坚持使用就必须用。
- **不可用阻塞**：用户点名但员工不可用（配置里找不到、Agent 未安装、配置非法）时，阻塞并让用户修复配置/安装，不得静默换成等级员工或其他员工。负责人主动想用但不可用时，明确告诉用户并让用户选择“修复后使用”还是“明确同意改用等级员工”。
- **改名**：员工名字允许修改；已有成员保留启动时的 `Role` 快照，改名只影响之后的 `start`。用户点名时先用 `weeco config check` 或 `weeco config show --json` 确认当前名字，不靠猜测。
- **同一生命周期**：自定义员工与等级员工使用同一套 `start → 任务 → report → accept`；`accept pass` 立即关闭成员，之后禁止 `send` 和新报告，成员不可复用；`accept fail` 后才用 `send` 返工。仍需按实际任务写任务文件，不自动获得验收、关闭、招募权限。
- **画师交付物**：任务文件写清用途、风格、尺寸、必须出现和禁止出现的元素、版权与使用范围、输出目录；产出由负责人或 `junior` 按第 6 节检查实际文件，画师不能验收自己的成果。

---

## 5. 开发过程

### 工作区选择

- 小型任务：单文件/单模块、无迁移、验收快，直接在当前 checkout 修改。
- 中大型任务：跨文件/模块、新功能、多人并行、数据迁移/发布/安全/不可逆操作，使用 Herdr worktree。
- 不确定时按中大型处理或问用户。

工作区按改动规模、风险和隔离需要选择；纯文档/调研可在当前树，中大型、迁移和发布优先 worktree。判断不看成员身份或任务标签。

worktree 必须在第一个 `weeco start` 之前创建，通过 `--dir` 和 `--team-pane` 指定；`--dir` 是成员工作目录，`--team-pane` 是 worktree 的 root pane，成员会在该 worktree workspace 中各自使用一个 tab，负责人留在原 workspace。已有 run 后不能切换目录或团队 workspace。worktree 从 HEAD 创建，不包含未提交改动；脏工作区先让用户决定提交、stash 或直接在当前树做。已在 linked worktree 中时直接使用，不再嵌套。启动 Claude 成员前，weeco 会把成员工作目录和 worktree 主检出根写入 `~/.claude.json` 的 `projects[].hasTrustDialogAccepted`，避免卡在目录信任弹窗；只写成员使用的路径。交付前在 worktree 内执行 `git status --porcelain` 和 `git branch --show-current`，报告路径、分支、workspace 与未提交文件；是否合并、保留或删除由用户决定。删除前确认没有未提交改动，或用户明确接受丢失，再执行 `herdr worktree remove --workspace <id>`；有未提交内容时不能自动 `--force`。`weeco close` 只关闭成员，不删除 worktree；不要用 `workspace close` 代替清理。

### 计划分级与执行上限

文档或计划里有 P0、P1、P2 等优先级章节时，先读 `workflow.execution_ceiling`：`ask`（默认）时负责人开工前问一次“执行到 P 几”并等待回答；`P0`/`P1`/`P2`/`all` 时直接执行到该级别，不再询问。用户明确说了级别就不再问；“全部执行”“执行完”有歧义，仍要问清；“你定”时默认做到最后一个级别。确认结果写入任务文件的执行上限和验收标准，确认的级别没有全部完成不算交付完成。执行上限只看计划或文档是否有 P0/P1/P2，与成员身份、工作类型无关。

### UI 原型

涉及用户可见界面、布局、视觉、交互、响应式或深色模式时，先读 `workflow.prototype`：`ask`（默认）时负责人先确认是否需要原型；`always` 直接做原型；`never` 跳过专门原型但仍写 UI 验收标准。纯后端、CLI、迁移、内部重构和纯文档不触发；是否触发由实际改动决定，不看成员身份或任务标签。

- 需要：原型作为独立交付物，放 `docs/prototypes/<feature>/`；只写静态原型、关键状态、交互和 `notes.md`，不写生产 UI、不接真实后端。复杂流程用 `senior`，简单组件可用 `mid`。负责人检查、用户确认后，用 `accept` 记录；UI 实现任务引用原型路径。
- 不需要：记录用户决定，任务写清布局、状态、交互、窄屏和深色模式等 UI 验收标准。
- 非 UI 工作可以并行；UI 实现等待原型确认；原型被否时只返工原型。

### 任务文件

每个成员一份任务文件，至少包含：

```text
目标：
等级：
角色：
UI 范围：
是否需要原型（用户确认）：
原型路径：
计划分级与执行上限（执行到 P 几）：
自定义员工（名称/理由，没有写无）：
原始材料位置：
负责的产物或文件：
依赖：
交付位置：
核验标准：
可操作边界：
共享文件归属：
```

任务文件、成员报告、验收备注、GC 日志和探针等过程文件放系统临时目录（如 `/tmp/weeco-<slug>/`）；项目文档、代码、设计、原型和需要长期保留的共享材料放项目内。`weeco start` 只会把 `--task` 指向的单个任务文件复制进 run 目录，不会自动复制任务里引用的共享文件；CLI 也只快照任务、报告和验收备注，其他过程文件需要写进报告或自行保存。

### 负责人操作

```bash
weeco start --name coder --role "实现后端" --level mid --task /abs/backend-task.md
weeco status
weeco status checker --wait
weeco send coder --file /abs/follow-up.md
weeco accept checker --turn 1 --result pass --file /abs/accept-note.txt
weeco finish
```

- 首次 `start` 自动建立 run。记下 run ID；需要显式定位时加 `--run ID`。
- `start` 会确认成员真正进入 `working`。未确认时保留成员 tab，检查后重试或取消，不当作启动失败清理。
- `send` 给成员开新 turn。成员仍在 `working` 时拒绝发送；发送后未确认进入新 turn 会返回未确认错误并保留新 turn，`status` 显示 `delivery: pending`，先检查 pane 再重试。
- `accept pass` 会立即关闭成员；`close` 用于关闭已验收但关闭失败的成员、重试 owned workspace 清理，或 `--cancel --reason` 取消。没有匹配当前报告 `pass` 的成员不能正常关闭。

### 成员执行

- 只改负责范围内的文件或资源，保留他人的改动。
- 按任务文件写明的执行上限交付；任务未写明时按注入的“本次策略”；两者都没有时再向负责人确认，不自行把 P0 或其他最低级别当作终点。
- 任务只要求方案、计划或草稿时，以该交付物为终点，不执行其中的真实操作。
- 修改问题前说明原因和修法。
- 只有会改变行动的缺口才向负责人提问。
- 不递归招募，不调用 `/weeco` 改变角色，不修改信任或权限设置。

### 轮次与报告

```bash
weeco report --run <id> --turn N --file /abs/report.md
weeco report --run <id> --turn N --file /abs/blocked.md --blocked
weeco send lead --run <id> --file /abs/question.md
```

- 必须使用收到的明确 turn。旧轮次报告会被拒绝。
- 新一轮必须做新一轮的工作并单独报告，不能复用旧报告。
- `send lead` 只通信，送达不代表负责人或用户批准。
- 报告后等待返工或关闭。

### 等待

- `status --wait` 一次只等一轮：新报告到达、出现 `missing/replaced/blocked`、或超时后返回；超时退出码仍为 `0`，机器可读信号是 JSON 的 `reason: timeout`。
- `idle`、无输出、超时都不代表完成。
- 超时后核对成员状态和 pane，然后重新 `status --wait`，直到本轮预期报告/阻塞到齐；不要停在“等待成员主动汇报”。

---

## 6. 验收

负责人必须读实际交付物和原始来源，不能只读成员的完成声明。

### 按交付物类型核验

| 交付物 | 核验方式 |
|---|---|
| 代码 | 针对当前版本运行测试、构建、实际启动或 HTTP 联调；检查改动文件 |
| 文档/事实 | 每条结论回查原始材料位置；核对字数、缺失项、对外表述 |
| 方案/计划 | 检查约束、步骤、对账方式、回滚、失败重跑、未验证依赖 |
| 图片 | 打开实际文件；检查尺寸、精确文字、二维码；核对提示词、实际使用的模型和生成参数 |

方案完整不能证明生产操作已执行。模拟检查不能冒充真实用户反馈。计划有范围分档时，按确认的执行上限逐级核对，最终报告列出每级状态；最低级别完成不构成交付完成。

### 独立检查

有独立检查价值时，让检查者从原始要求和证据重新核验，并尝试找反例。另一名作者重复同一结论、或换角色签字，都不算独立。

是否安排由错误代价和影响面决定，不因成员身份或任务标签自动豁免：

- 公开发布或公开说明、生产数据迁移/有损变更、安全与权限边界、跨模块根因、不可逆操作、验收依赖主观判断 → 安排独立检查；
- 低风险、单文件、有完整测试覆盖的小改 → 负责人抽查实际产物即可；
- 常规功能 → 作者自查 + 负责人实测。

独立检查者按第 4 节配对规则选择，并从原始要求出发构造反例。

### 代码清理（`weeco-gc`）

收尾前先看实际改动，不由成员类型或任务标签决定：

1. 运行 `git diff --name-only <base>...HEAD`，加 `git status --porcelain`（含未跟踪文件）。
2. 排除文档、原型、资产与生成物：`docs/**`、`*.md`、`docs/prototypes/**`、`desktop/screenshots/**`、`desktop/resources/**`、图片/字体等资产、`.weeco/tasks/**`、`/tmp` 过程文件；其余按代码/测试/构建配置处理。
3. 没有任何代码文件改动 → 跳过 `weeco-gc`，在交付报告记录“无代码改动，未触发 GC”。
4. 有代码改动 → 按大节点判定（worktree 中大型任务、改动文件 ≥ 5、净增代码 ≥ 200 行、同模块 ≥ 2 轮返工、用户要求清理）和 `policy.code_gc` 执行。
5. 混合改动只对代码部分做 GC；文档/原型/资产不因和代码一起提交而被强制清理。

`code_gc` 的执行细节与两轮 Turn 闭环见负责人 Skill 的「检查、清理与交付」和 `weeco-gc.md`。

### 文档维护与错题进化（`weeco-docs`）

项目文档维护与错题进化由 `policy.doc_evolve` 控制（默认 `auto`，可选 `ask` / `never`），完整规则见 `weeco-docs.md`：

- **角色分工**：全局共享文档（`AGENTS.md`、`CLAUDE.md`、`LESSONS.md`、`docs/subsystems/README.md`、`docs/code-standards.md`）由负责人作为唯一写者串行维护；工程成员只按授权范围同步对应子系统现状文档（`docs/subsystems/<module>.md`），纯内部重构不改文档。
- **新旧项目启用**：新项目在 `auto` 下按需建立最小骨架，不建空壳文件；老项目首次接入时即使 `auto` 也先询问用户一次，沿用既有文档并只补写本次真实改动的子系统。
- **验收与收尾进化**：开发验收阶段核对 `Docs match source`；在 `weeco-gc` 之后、最终交付之前，仅在出现结构变化或真实纠偏（`accept fail`、独立检查反例、`weeco-gc` 新引入 P0 或老板当场纠偏）时沉淀 `LESSONS.md`（无真实纠偏不写）。同类教训跨 3 次不同 Run 达到 `Seen 3×` 时，`auto` 模式下由负责人直接晋升入 `docs/code-standards.md`、从 `LESSONS.md` 剪枝并在交付报告显式披露；`ask` 模式下以建议呈现交用户拍板。

### 返工

发现问题时，写清：

- 现象；
- 期望；
- 依据（原始要求或实测结果）；
- 修复边界。

用 `send` 给相应成员开返工轮。负责人也可以修复自己负责的部分，修改后重查受影响结果。

### 验收结论与记录

负责人必须给出结论：

```bash
weeco accept checker --turn N --result pass --file /abs/accept-note.txt
weeco accept checker --turn N --result fail --file /abs/rework-note.txt
```

结论绑定当前 `turn + revision`，备注记录：

- 核验了哪些产物；
- 实际执行的命令或观察；
- 未验证项；
- 剩余问题。

`pass` 会立即关闭成员；`fail` 后用 `send` 开返工轮，返工说明沿用同一份备注。`pass` 后成员不能接收新任务、不能提交新报告；需要同一 run 内继续工作时，必须新建成员。`close` 只用于关闭已验收但关闭失败的成员、重试 workspace 清理，或 `--cancel` 取消。

### 关闭与完成

- 正常 `close` 只接受当前报告有匹配 `pass` 的已提交成员；`pending`、`fail`、`stale` 都会被拒绝。`accept pass` 正常路径已经自动关闭，通常不需要再手动 `close`。
- 交付边界内检查完成、验收 `pass` 后，负责人确认 `status` 的 `outcome=completed`；若 workspace 清理失败或仍有已验收未关闭成员，用 `finish` 重试。
- 使用 worktree 时，在最后一次 `accept pass` 前报告 worktree 路径、分支、workspace 和 `git status`，询问用户保留还是删除；用户未决定前不删除。删除用 `herdr worktree remove --workspace <id>`，有未提交内容时不得自动 `--force`。`accept pass`/`close` 本身不删除 worktree。
- `run.closed` 不等于 `outcome=completed`：有成员被 `close --cancel`、或有交付物未验收时，outcome 为 `canceled`，不能冒充完成。
- 关闭 run 中最后一个未关闭成员会结束该 run；之后的 `start` 新建 run。要留在同一 run 内继续派活，先 `start` 新成员，再对最后一个旧成员执行 `accept pass`；accepted-open 状态下 `start` 会被拒绝。worktree 场景的新 run 必须重新传 `--dir` 和 `--team-pane`。
- 仍待用户决定或仍需返工时，保留成员。
- 取消使用 `close --cancel --reason "原因"`；取消绕过验收门禁，但结果标记为 `canceled`。

---

## 7. 配置

### 位置与优先级

```text
内置默认 < ~/.weeco/config.json < 命令行参数（v1 不读取项目 .weeco/config.json）
```

没有配置文件时使用内置默认值，行为与当前版本一致（Claude 候选、Codex 画师、不额外指定模型、原型/执行上限询问）。

### 用户可配的内容

每个等级有一组模型候选；顶层 `employees` 数组配置自定义员工，内置画师是其中 `builtin: "artist"` 的一项；`workflow` 块配置执行上限、原型、工作区、独立检查、代码清理（`code_gc`）、文档维护与错题进化（`doc_evolve`）、默认等级、语言、停止条件和超时。未写的字段由内置默认值决定，`weeco policy show` 显示最终生效策略。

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

`<模型名>` 是占位符，不是有效值；`model` 留空表示使用该 Agent 的 CLI 默认模型。用户新增的自定义员工不写 `builtin`（内置画师是唯一例外）；`name` 全局唯一，自定义员工不能占用 `lead`、`all`、`senior`、`mid`、`junior`、`temp`、`artist`、`画师` 等保留名，内置画师可以继续使用或改为 `画师`，但不能使用 `artist`、`lead`、`all` 或等级名；自定义员工的 `description` 必填。旧顶层 `artist` 只做读取兼容：只有 `artist` 时读取为内置画师，`employees` 与 `artist` 同时存在时 `employees` 优先并提示，保存只写 `employees`。

```json
{
  "levels": {
    "senior": [
      { "model": "<资深模型名>", "effort": "high" },
      { "agent": "codex", "model": "<另一个资深模型名>" }
    ],
    "mid": [
      { "model": "<中级模型名>", "effort": "medium" }
    ],
    "junior": [
      { "model": "<初级模型名>", "effort": "low" }
    ],
    "temp": [
      { "agent": "pi", "model": "<临时模型名>" }
    ]
  }
}
```

模型名按本机 CLI 实际支持的名字填写；上面的占位符不是有效值。

### 校验

加载配置时必须检查：

- `--level` 指向存在的等级；缺某个等级时静默使用内置默认（当前不输出警告）；
- 每个等级至少一个候选；
- 候选的 `agent` 只能是 `claude/codex/pi/omp`；
- 模型名为空时使用该 agent 的 CLI 默认模型；
- `effort` 接受小写 CLI 级别形状 `^[a-z][a-z0-9_-]{0,23}$`，不是封闭枚举；App 在有模型目录时再按目录校验；
- `employees` 存在时必须恰好有一个 `builtin: "artist"`，缺失、重复或未知 `builtin` 都报错；
- 员工 `name` 去空白后必填、最长 40 字符、不含控制字符，全表唯一（ASCII 大小写不敏感），自定义员工不得占用保留名；
- 自定义员工 `description` 必填、最长 500 字符；内置画师为空时填默认描述；
- 员工 `agent` 只能是 `claude/codex/pi/omp`，空值内置画师默认 `codex`、自定义员工默认 `claude`；`effort` 沿用等级校验，空值默认 `none`。

未知字段必须报错并指出字段名，不能静默忽略。文件缺失时使用内置默认；文件存在但非法时直接报错，不带着错误配置运行。

`weeco config init` 生成最小模板，`weeco config check` 输出解析后的等级、候选、实际模型和 `employees` 列表（含内置画师标记与描述）；`weeco config show --json` 同时返回 `employees`。

### 命令行

```bash
weeco config init
weeco config check
weeco policy show
weeco start --name checker --role "独立核验" --level senior --task /abs/check.md
weeco start --name coder --role "实现后端" --level mid --model <中级模型名> --task /abs/backend.md
weeco start --name xiaoming --role 小明 --task /abs/employee.md
weeco start --name illustrator --role artist --task /abs/poster-brief.md
weeco accept checker --turn 2 --result pass --file /abs/accept-note.txt
weeco status --json
```

`start` 输出用 `employee: <名字>` 标识自定义员工，`level` 显示 `-`；`status` 用角色快照、`level=-`、实际 `model` 和 agent 展示成员。`config check` 的等级部分示例：

```text
senior: 2 candidates → <资深模型名> (effort=high), <另一个资深模型名> (fallback)
mid:    1 candidate  → <中级模型名> (effort=medium)
junior: 1 candidate  → <初级模型名> (effort=low)
temp:   1 candidate  → <临时模型名> (effort=low)
```

---

## 8. 硬规则

1. 按交付物拆任务，不按岗位拆。
2. 同一文件不并行写；共享文件指定唯一写者。
3. 定级看难度和错误代价，不看字数；拿不准定 `mid`。
4. 所有任务都要核验；`junior` 产出默认由 `mid` 以上复核。
5. 高风险或对外结果由 `senior` 独立核验。
6. 精确文字、二维码、图表、界面截图不用生成式模型。
7. 失败转移只发生在启动阶段；一轮内失败由负责人决定返工或换人。
8. 成员不递归招人；负责人不把验收外包给作者。
9. `idle`、超时、“已完成”文字都不构成验收证据。
10. `accept pass` 会立即关闭成员且成员不可复用；正常关闭必须有匹配当前报告的 `pass`；取消结果标记为 `canceled`，不能冒充完成。
11. 自定义员工按名字启动；用户点名绝对优先，不可用时必须阻塞，不能静默换成等级员工或其他员工。
12. 门禁由实际改动、影响和风险决定，不因成员身份或任务类型豁免；交付报告写明每项门禁是否触发及证据。
