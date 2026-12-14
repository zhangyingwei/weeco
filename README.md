# weeco

在 Herdr 中用真实成员协作完成目标，由当前会话负责组织、参与执行和检查结果。

产品形态只有一个桌面 GUI App（macOS、Windows、Linux）。App 安装成功即自足：用户只需另外准备 Herdr 和所用 Agent CLI，不需要配置 PATH、shell profile 或任何 CLI 入口；内部流程统一通过绝对路径调用自带 CLI。

当前 Herdr 会话是唯一负责人；成员在团队 workspace 中各自使用一个 tab，负责人保留原 pane。团队结束后关闭 weeco 创建的 workspace；使用 worktree 时只关闭成员 tab，保留 worktree workspace。人数包含负责人，简单任务由负责人加 1 名成员完成，复杂任务根据交付物、依赖和所需能力增加成员。负责人也可以执行具体工作。

默认团队只用 `senior`、`mid`、`junior`、`temp` 四个内置等级员工，默认取 `policy.default_level`（内置 `mid`）。全局配置的 `employees` 可以配置自定义员工（含内置画师），按名字调用；字段只有 `name`、`description`（什么场景需要他）、`agent`、`model`、`effort`，没有 key、内部 ID、Profile、工作类型或权限开关。内置画师是 `employees` 中唯一 `builtin: "artist"` 的条目，不能删除、名字可改，`--role artist` / `--role 画师` 仍兼容。用户点名某名自定义员工时，该员工优先使用；员工不可用时必须阻塞让用户修复，不能静默换成等级员工。

每个等级的模型候选只写在全局 `~/.weeco/config.json`，用 `weeco config check` 查看实际生效的候选和自定义员工列表；`model` 省略时使用对应 CLI 的默认模型。项目 `.weeco/config.json` 在 v1 中被忽略并给出一次警告，用 `weeco config migrate --project PATH` 把旧项目等级复制到全局文件。执行上限、原型、工作区、独立检查、代码清理（`code_gc`）、文档维护与错题进化（`doc_evolve`）等默认值来自同一文件的 `workflow` 块，用 `weeco policy show [--json]` 查看生效策略。

## 安装

产品形态只有一个桌面 App（macOS、Windows、Linux）。从 Releases 下载最新的 `desktop-v*` 安装包：

- macOS：`weeco-<version>.dmg`
- Windows：`weeco-setup-<version>-amd64.exe` 或 `-arm64.exe`
- Linux：`.deb`、`.rpm` 或 `.tar.gz`

App 安装成功即自足：首次启动会把内置的 weeco CLI 和技能源安装到 `~/.weeco`，并管理 Agent 技能链接；不需要配置 PATH、shell profile 或任何 CLI 入口。需要修复时运行 `~/.weeco/bin/weeco install`（内部命令）。

运行团队需要另外准备 `herdr` 和至少一个已安装并登录的 Agent CLI（`claude`/`codex`/`pi`/`omp`），以及 Herdr 中的负责人 pane；启动哪个 Agent 由等级候选或 `--agent` 决定。App 只检测这些外部依赖，不自动安装或登录。

App 会创建终端 shim（macOS/Linux 为 `~/.local/bin`，Windows 为 `%LOCALAPPDATA%\Weeco\bin`），但 `/weeco` 工作流通过绝对路径调用 CLI，不依赖 PATH。

## 使用

在 Herdr 中打开工作的目录，进入当前 Claude 会话并输入目标，例如：

```text
/weeco 把本地预览端口从5186改为5187，其他不动，验收能启动
```

启动 Claude 成员前，weeco 会把成员工作目录（含 worktree 的主检出根）写入 `~/.claude.json` 的 `projects[].hasTrustDialogAccepted`，因此不会再弹目录信任提示；只写成员实际使用的路径，不改其他项目。首次在全新目录启动时的 bypass 责任确认也已在成员设置中跳过。

无需项目初始化。安装不写项目 CLAUDE.md，也不修改全局权限；启动 Claude 成员时只为其工作目录写入信任记录。由 weeco 启动的成员默认获得最大授权：Claude 使用 bypassPermissions，PI 以最大工具权限运行并加载 guard 扩展，Codex 使用不弹审批的 workspace-write 沙箱（开启网络以访问 Herdr socket）。测试目录之外的破坏性命令会被拦截。技能只在显式调用 `/weeco` 时启用，普通对话按原有方式进行。

## 桌面 App（v1）

`desktop/` 是 MyGo 原生桌面 App：用户只安装/升级一个 App，它内置唯一一份 weeco CLI、技能源和 Agent 技能链接管理。成员页编辑 `levels` 与 `employees`：可查看、新增、编辑、删除自定义员工，内置画师可查看和编辑但不能删除；字段只有 `name`、`description`、`agent`、`model`、`effort`，不提供 workflow、GC、检查、权限或工作类型开关。保存写 `employees` 并保留已有 `workflow` 块，旧 `artist` 只读取兼容。平台验证记录统一写在 [architecture](docs/desktop-app/architecture.md) 第 8 节和 [packaging](docs/desktop-app/packaging.md) 第 9–12 节，三者口径一致：

- macOS：本机（macOS 26.2 arm64，2026-12-08，`make desktop-dist`）有构建、ad hoc 签名与 4 秒启动记录，属文档自述，未保存原始日志。
- Windows：机器 `10.222.1.86`（Windows 10.0.26200）有过旧包的人工实机记录（安装、junction、配置保存、更新错误对话框）。日期、命令与原始输出未留存；仅作历史记录，不代表当前包已验证。新 PATH 实现未在 Windows 复验。
- Linux：Ubuntu 24.04 容器完成过 CLI 端到端检查、Xvfb 启动冒烟和 `dpkg -i` 安装记录；最终构建复跑容器时被 SIGKILL，未触及 App 二进制，不能算最终二进制的冒烟。

Wayland、真实 Linux 桌面、Windows 深色模式、新包更新下载/安装与 RPM 实装均未验证。构建入口、资源契约、签名与 updater 配置见 [构建与打包](docs/desktop-app/packaging.md)。

## 如何协作

负责人读取已有材料、明确目标与交付边界，按依赖和能力分工；动手前用要点说明目标、分工、顺序、验收与关键假设，说明后直接开始，只有会改变行动的缺口才问用户。任务文件、报告、验收备注等过程文件放 `/tmp/weeco-<slug>/`；项目文档、设计和交付物写到项目内或任务约定位置。

规则唯一来源：[团队工作模型](docs/weeco-team-model.md) 定义等级、自定义员工、拆分、派发、复核、验收与关闭；[快速开始](docs/weeco-quickstart.md) 给出可执行命令示例；执行上限、UI 原型、worktree、独立检查、代码清理和 `stop_before` 的默认值来自 `weeco policy show`。门禁由实际改动、影响和风险决定，不看成员身份或任务类型。负责人 Skill 由 App 安装后在会话内自包含加载，不需要另读本页。

几条不能省的边界：

- 成员必须是真实 Herdr Agent/pane，不能用 Agent/Task 工具或角色扮演代替；成员不能再招募成员。subagent 只用于成员本任务内的局部工作。
- 每个成员一份任务文件，写清目标、等级、边界、原始材料、负责文件、依赖、交付位置、执行上限和核验标准；共享文件先定唯一写者。
- 由 weeco 启动的成员默认获得最大授权：Claude `bypassPermissions` + PreToolUse guard，PI/OMP 最大权限 + `tool_call` guard，Codex `workspace-write` 沙箱（开启网络以访问 Herdr socket）。guard 只覆盖 Bash，不是完整沙箱；任务文件必须写明可操作范围。
- 负责人必须核验实际产物和原始来源，`idle`、超时和“已完成”文字都不算证据；`accept pass` 记录验收并立即关闭成员，验收结论必须记录核验产物、实际执行、未验证项与剩余问题。

## 命令

| 命令 | 用途 |
|---|---|
| `start --name ALIAS --role TEXT --task FILE [--level LEVEL] [--model MODEL] [--agent claude\|codex\|pi\|omp] [--dir PATH] [--team-pane PANE] [--replace]` | 启动成员，首名成员自动建立 run；等级默认取 `policy.default_level`（内置默认 `mid`）；`--role` 可传 `employees` 中的员工名字（含内置画师 `artist`/`画师`），员工模式拒绝 `--agent`/`--level`/`--model`；`--dir` 指定 worktree 或其他工作目录，`--team-pane` 指定 worktree 的 root pane，成员在该 worktree workspace 中各自使用一个 tab |
| `status [ALIAS] [--wait --timeout SEC] [--json]` | 查询成员与当前工作，按需等待 |
| `send <ALIAS\|lead> --file FILE` | 给成员开启新 turn，或向负责人通信 |
| `report --turn N --file FILE [--blocked]` | 成员提交指定轮次的成果或阻塞 |
| `accept [ALIAS] --turn N --result pass\|fail --file NOTE` | 负责人记录验收结论和依据；`pass` 立即关闭成员，之后禁止 `send`/新报告；`fail` 后保留成员返工 |
| `close [ALIAS] [--cancel --reason TEXT]` | 关闭已验收但关闭失败的成员、重试 workspace 清理，或取消成员；取消需说明原因；不删除 worktree |
| `finish` | 关闭已验收成员并重试 owned workspace 清理；存在 running/pending/fail 成员时拒绝 |
| `prune [--dry-run]` | 删除已关闭 run 的本地记录；未关闭 run 保留，不触碰 pane 和 worktree |
| `config init [--force]` / `config check` / `config show [--json]` | 生成、查看全局模型配置；`config init --project` 会明确报错 |
| `config migrate --project PATH` | 把旧项目 `.weeco/config.json` 的等级复制到全局配置；不删除旧文件 |
| `policy show [--json]` | 查看解析后的 workflow 策略：执行上限、原型、工作区、独立检查、代码清理、默认等级、语言、停止条件与超时 |
| `install [--bin-dir PATH] [--force] [--dry-run] [--no-path]` | 内部/修复：安装或升级 App 自带的 CLI、技能源、安装元数据和 PATH shim；由 App 安装器/首次启动调用；Windows 默认把默认 shim 目录加入当前用户 Path，`--no-path` 关闭 |
| `skill status [--agent ID] [--json]` / `skill link --agent ID [--backup] [--json]` / `skill unlink --agent ID [--json]` | 查看、创建或移除四个 Agent 的 weeco 技能链接；冲突目录需 `--backup` |
| `doctor [--json]` | 汇总 Herdr、Agent、技能链接与全局配置的诊断报告 |
| `agents [--json]` | 输出四个 Agent 的安装、版本与 weeco 技能链接状态 |
| `version [--json]` | 默认输出 `weeco <version>`；`--json` 返回 schema、version、os、arch |

`weeco doctor` 通过交互登录 shell（读取 `.zshrc`/`.bashrc` 等）解析 Herdr 与 Agent 的绝对路径，避免从 GUI 启动时 PATH 缺项导致误报；`weeco doctor` 以 Herdr `0.9.3` 为已验证的最低版本；更低版本报告为 blocker，无法解析的版本报告为 warning。`config check` 和 `start` 会警告被忽略的项目配置；`config show`、`doctor` 与桌面 APP 只读全局文件，不扫描当前目录。`doctor`、`agents`、`config show`、`status`、`policy show` 与 `version --json` 的 JSON 输出带 `schema_version`；出错时同样返回 JSON 和非零退出码。Herdr 与 Agent 的修复只给命令和文档（L1），weeco 不代为安装或修改 Agent 配置。

以上命令均以 `weeco` 为前缀；`start`、`status`、`send`、`report`、`accept`、`close`、`finish` 额外支持 `--run ID` 显式定位。普通成员推荐用 `--level`/`--model` 在全局等级候选里选；只传 `--agent claude|codex|pi|omp` 时直接指定该 Agent（兼容旧用法）。`--role` 先按 `employees[].name` 精确匹配，命中即按该自定义员工单候选启动；`--role artist`/`画师` 指向内置画师；都未命中才按等级成员解析。员工改名只影响之后的 `start`，已有成员保留启动时的角色快照；不新增 `--work-type`、`--employee` 或工作类型标签。成员身份、任务、控制目录、当前 turn 和报告命令由 CLI 注入。报告归属成员 pane，必须携带收到的 turn，不能自动取最新轮次把旧结果冒充新结果。

`send lead` 只通信，送达不等于取得决定或授权。负责人在交付边界内检查实际交付物后必须给出验收结论；待用户决定或仍需返工时保留相关成员 tab。`accept <alias> --turn N --result pass|fail --file NOTE` 记录结论和依据；`pass` 绑定当前 turn 和报告 revision，并立即关闭成员，之后不能 `send`、不能新报告，也不能复用；`fail` 后用 `send` 打回返工。`close` 用于关闭已验收但关闭失败的成员、重试 workspace 清理，或 `--cancel` 取消；`finish` 统一关闭已验收成员并重试清理，存在 running/pending/fail 成员时拒绝。`start` 会确认成员真正开始任务；未确认时保留成员 tab 并报错，负责人检查后用 `send` 重试或 `close --cancel` 结束。`send` 会等待成员真正开始新 turn；如果成员仍在 `working`，命令会拒绝，负责人应先等当前报告或检查成员 tab；如果 tab 停在确认提示或模态向导上，命令返回未确认错误，负责人需检查后重试。

## 运行记录与边界

`accept pass` 会立即关闭成员；关闭最后一个未关闭成员时结束 run，输出 `run completed` 或 `run closed (canceled)`，下一次 `start` 新建 run。要留在同一 run 内继续派活，先 `start` 新成员，再对最后一个旧成员执行 `accept pass`；accepted-open 状态下 `start` 会被拒绝。

最小运行记录保存在 `~/.weeco/runs/<id>/run.json`，并保留任务、报告快照。`status` 先返回报告开头摘要和完整报告路径；负责人按摘要决定是否打开全文，验收仍以实际产物与原始来源为准。CLI 管理成员与通信，成果仍由团队按实际任务交付；负责人核对当前版本、原始来源和实际观察，说明未验证项与剩余问题。已关闭 run 的本地记录用 `weeco prune` 删除（`--dry-run` 先预览）；未关闭的 run 一律保留，`prune` 不关闭成员、不删除 worktree。

v0.13.3 在 v0.13.2 扁平命令接口的基础上新增内嵌技能规范 `weeco-docs.md` 与 `workflow.doc_evolve` 策略（默认 `auto`，支持 `ask`/`never`），在 `/weeco` 开发周期内按“共享文件唯一写者 + `Docs match source` + `Seen 3×` 晋升剪枝”自动维护目标项目文档与错题本；其余命令接口（`finish`、`accept` 自动关闭、等级、自定义员工 `employees`、验收记录、报告摘要和 `prune` 未知 flag 校验）保持不变，不提供旧流程兼容层。App 首次启动/内部安装器把旧二进制、技能源和 PATH shim 重命名到 `~/.weeco/backups/` 后再写入新内容；Windows 默认把默认 shim 目录追加到当前用户 Path（`--no-path` 关闭）。未知用户文件会报告冲突，需 `--force` 才备份并替换。安装不再写 Agent 技能目录或旧 slash 命令。升级不会回滚历史信任设置；归档位置与处理结果见安装输出。

## 开发与验证

```bash
go test ./...
go vet ./...
make build
```

修改技能源或 CLI 后，本地验证桌面资源前先运行 `go run ./scripts/desktoppack stage`（CI 的 build 会自动 stage），再运行 `go run ./scripts/desktoppack check -no-exec`；`desktop/resources` 是 gitignore 的生成物。

自动回归覆盖成员生命周期、会话隔离、轮次检查、过期报告、阻塞、投递失败、等待、清理失败、栅栏规则以及 Claude/Codex/PI 三种启动参数；0.12.2 基线的 `go test ./...`、`go test -race ./...` 与 `go vet ./...` 曾全绿（审计记录）。本轮改动后的全量测试与静态检查由负责人合并前执行，本页不预写结果。

真实 Herdr 环境用 Python + Vue 记事本项目跑过 Claude 成员的主要流程：负责人写需求与任务、两名成员并行实现、backend/checker 正常提交报告、负责人独立运行测试与 HTTP 集成、独立 checker 发现后端 id 越界缺陷、`send` 返工修复；当时前端成员因 `npm` 构建被审批拒绝而提交 blocked，构建由负责人完成并以 cancel 关闭，不是所有成员都正常提交。这属于文档自述：日期、机器、命令与原始输出均未留存，仓库内无法复核。

v0.13.3 已在真实 Herdr 环境用原生 HTML 无限画布画板新项目（4 轮）与存量老项目（1 轮）验证 `weeco-docs` 的新项目建骨架、`/clear` 跨会话错题传承、纯内部重构零文档扰动、`Seen 3×` 自治晋升剪枝以及老项目首次询问不毁原文档。v0.13.2 已在真实 Herdr 环境用贪吃蛇 HTML 项目（OMP 成员）验证 `start → report → 独立核对 → accept fail → send 返工 → accept pass 自动关闭 → run completed → workspace 自动关闭` 主路径；`finish` 重试与 `close --cancel` 路径目前由自动化测试（fake Herdr）覆盖。v0.13.0 的自定义员工启动、配置可见、报告、验收与关闭链路已在真实 Herdr 环境用 OMP 冒烟；另用小型 Go 修复任务验证了实现、隐藏验收、独立核对与返工闭环。等级、候选失败转移、画师、`send` 投递确认、`status --wait` 超时、多成员并发关闭与运行锁并发仍主要经过自动回归（fake Herdr）。画师默认使用 Codex 后能否稳定产出图片，需要单独做真实冒烟。

真实测试暴露并修复了两个审批相关问题：成员上报曾被 auto 分类器判为缺少授权；成员 pane 停在模态提示时 herdr 仍报告 prompt 成功。现在 Claude 成员以 `bypassPermissions` 启动并挂 PreToolUse guard，Codex 使用 `workspace-write` 沙箱，PI/OMP 使用 `tool_call` guard；`send` 会等待成员真正进入 `working`。Claude/PI/OMP 的 guard 是护栏，不是沙箱，脚本混淆或解释器内删除仍可能绕过；Codex 的沙箱限制写入范围。成员权限与栅栏边界必须在任务中写清；小样本也不能证明任意领域任务都可靠。

另外做了针对三种 agent 的定向真实验证：Claude 进程在 `bypassPermissions` 和生成的 settings 下，PreToolUse guard 拦截了工作目录外删除并放行目录内删除；PI 与 Codex 都能作为真实 Herdr 成员启动并通过 `weeco report` 上报，PI 的 `tool_call` guard 拦截目录外删除，Codex 的 workspace-write 沙箱拒绝工作区外写入。这验证的是启动、栅栏与上报链路，不等于完整的多人协作端到端结论。以上同为文档自述：日期、机器、命令与原始输出未留存，仓库内无法复核。

完整操作示例见 [快速开始](docs/weeco-quickstart.md)。
