# weeco

在 Herdr 中用真实成员协作完成目标，由当前会话负责组织、参与执行和检查结果。

产品形态只有一个桌面 GUI App（macOS、Windows、Linux）。App 安装成功即自足：用户只需另外准备 Herdr 和所用 Agent CLI，不需要配置 PATH、shell profile 或任何 CLI 入口；内部流程统一通过绝对路径调用自带 CLI。

v0.12.2 在 v0.12.1 的 Windows 构建基础上，增加一键安装脚本。当前 Herdr 会话是唯一负责人；成员在团队 workspace 中各自使用一个 tab，负责人保留原 pane。团队结束后关闭 weeco 创建的 workspace；使用 worktree 时只关闭成员 tab，保留 worktree workspace。人数包含负责人，简单任务由负责人加 1 名成员完成，复杂任务根据交付物、依赖和所需能力增加成员。负责人也可以执行具体工作。

成员分为 `senior`、`mid`、`junior`、`temp` 四个等级，默认取 `policy.default_level`（内置 `mid`）。每个等级的模型候选只写在全局 `~/.weeco/config.json`，用 `weeco config check` 查看实际生效的候选；`model` 省略时使用对应 CLI 的默认模型。项目 `.weeco/config.json` 在 v1 中被忽略并给出一次警告，用 `weeco config migrate --project PATH` 把旧项目等级复制到全局文件。需要生成图片时使用画师：`--role artist`；画师读取全局 `artist` 配置（Agent/模型/强度，内置默认 Codex），不单独配置图像模型。执行上限、原型、工作区、独立检查、代码清理（`code_gc`）等默认值来自同一文件的 `workflow` 块，用 `weeco policy show [--json]` 查看生效策略。

## 安装与使用

从源码构建需要 Go 1.24+。运行团队需要可用的 `herdr`、至少一个已安装并登录的 Agent CLI（`claude`/`codex`/`pi`/`omp`），以及 Herdr 中的负责人 pane；启动哪个 Agent 由等级候选或 `--agent` 决定。

从 Release 一键安装二进制和技能：

```bash
curl -fsSL https://github.com/zhangyingwei/weeco/releases/download/v0.12.2/install.sh | bash
```

Windows PowerShell：

```powershell
irm https://github.com/zhangyingwei/weeco/releases/download/v0.12.2/install.ps1 | iex
```

脚本会校验 `SHA256SUMS`，把二进制下载到 PATH shim 目录（`WEECO_BIN_DIR` 可覆盖），随后执行 `weeco install`：安装唯一二进制 `~/.weeco/bin/weeco`（Windows 为 `~/.weeco\bin\weeco.exe`）、释放唯一技能源 `~/.weeco/skills/weeco`，并在 PATH shim 目录创建入口；`herdr` 和 `claude` 只检测，不自动安装或登录。

PATH shim 目录：macOS/Linux 为 `~/.local/bin`，Windows 为 `%LOCALAPPDATA%\Weeco\bin`（与 App 相同）。安装时（`weeco install` 或 App 首次启动）在 Windows 自动把默认目录追加到**当前用户 Path**，只追加、不删除，不改系统 Path；新终端生效。`WEECO_BIN_DIR`、`--bin-dir` 或 `--no-path` 可关闭自动注册；注册失败时安装输出手动配置提示。PATH shim 只是终端便利；桌面 App 的工作流（`/weeco` 技能）通过绝对路径调用已安装 CLI，不要求用户配置 PATH。

从源码安装：

```bash
make install
```

已有二进制可运行 `weeco install` 安装或升级唯一二进制与技能源：`~/.weeco/bin/weeco`、`~/.weeco/skills/weeco/`、元数据 `~/.weeco/install.json` 和 PATH shim。安装不再直接写 Agent 技能目录；用 App 或 `weeco skill link --agent claude|codex|pi|omp` 建立链接，重启对应 Agent 后生效。

在 Herdr 中打开工作的目录，进入当前 Claude 会话并输入目标，例如：

```text
/weeco 把本地预览端口从5186改为5187，其他不动，验收能启动
```

启动 Claude 成员前，weeco 会把成员工作目录（含 worktree 的主检出根）写入 `~/.claude.json` 的 `projects[].hasTrustDialogAccepted`，因此不会再弹目录信任提示；只写成员实际使用的路径，不改其他项目。首次在全新目录启动时的 bypass 责任确认也已在成员设置中跳过。

无需项目初始化。安装不写项目 CLAUDE.md，也不修改全局权限；启动 Claude 成员时只为其工作目录写入信任记录。由 weeco 启动的成员默认获得最大授权：Claude 使用 bypassPermissions，PI 以最大工具权限运行并加载 guard 扩展，Codex 使用不弹审批的 workspace-write 沙箱（开启网络以访问 Herdr socket）。测试目录之外的破坏性命令会被拦截。技能只在显式调用 `/weeco` 时启用，普通对话按原有方式进行。

## 桌面 App（v1）

`desktop/` 是 MyGo 原生桌面 App：用户只安装/升级一个 App，它内置唯一一份 weeco CLI、技能源和 Agent 技能链接管理。macOS 已实机验证；Windows 11 已实机验证安装、junction 链接、配置保存与更新错误路径；Linux 已通过 CLI 端到端、Xvfb GUI 与 deb 安装验证。Wayland、真实 Linux 桌面、Windows 深色模式、更新下载/安装与 RPM 实装仍未验证。构建需要 Go 1.27.3：

```bash
make desktop-check     # 版本/资源/私钥检查（需先 stage）
make desktop-build     # 本机平台构建
make desktop-dist      # darwin/universal + Windows + Linux 全矩阵
```

构建脚本会把对应平台的 `weeco` CLI 与技能注入 `desktop/resources/`，App 再从 `PathResources` 安装到 `~/.weeco/`。平台矩阵、资源契约、签名与 updater 配置见 [构建与打包](docs/desktop-app/packaging.md)。

## 如何协作

负责人读取已有材料、明确目标和交付边界，按依赖与能力分工。动手前先用简短要点说明理解的目标、分工、执行顺序、验收方式和关键假设，让用户能尽早发现偏差；说明后直接开始，用户可随时打断。只有用户明确要求先确认、`policy.prototype=ask` 且涉及 UI 原型确认、或 `policy.execution_ceiling=ask` 且需要确认执行上限时才暂停等待。只有会改变行动的缺口才问用户；既有授权内继续工作，不在每一轮重复问开工。项目文档、设计、计划和交付物写在项目内或任务约定位置；`/tmp` 只用于临时文件，任务引用的共享材料必须能在项目或 run 目录中保留。

文档或计划里有 P0/P1/P2 优先级章节时，负责人必须在开工前问一次“执行到 P 几”。“全部执行”“执行完”有歧义，仍要问；用户说“你定”时默认做到最后一个级别。确认结果写入任务文件和验收标准，确认的级别没有全部完成不算交付完成。

涉及用户可见界面、布局、视觉、交互、响应式或深色模式时，默认（`policy.prototype=ask`）负责人必须先确认是否需要原型；`always` 直接做原型，`never` 跳过专门原型但仍写 UI 验收标准。这是“说明后直接开始”的例外。需要原型时，先在项目 `docs/prototypes/<feature>/` 产出可查看的静态原型和关键状态，用户确认后再写生产 UI；后端等非 UI 工作可以并行，UI 实现等待原型确认。

开工前还要按问题规模选择工作区：小型任务直接在当前 checkout 修改；中大型任务用 Herdr worktree 隔离。worktree 必须在第一个 `weeco start` 之前创建，并通过 `--dir` 和 `--team-pane` 指定；`--dir` 是成员工作目录，`--team-pane` 是 worktree 的 root pane，成员会出现在该 worktree workspace 中，每人一个 tab，负责人仍留在原 pane/workspace。worktree 从 HEAD 创建，不会带上未提交改动，脏工作区要先和用户确认提交、stash 或直接在当前树做。交付前要在 worktree 内检查 `git status`，报告路径、分支、workspace 和未提交文件，由用户决定保留还是删除。删除使用 `herdr worktree remove --workspace <id>`；有未提交内容时不能自动 `--force`。`weeco close` 只关闭成员和 run，不删除 worktree，也不能用 `workspace close` 代替清理。

用户只要计划、方案或草稿时，团队检查该产物后交付，不执行其中列出的操作。

成员必须是真实 Herdr Agent/pane，不能用 Agent/Task 工具或会话里的角色扮演代替；成员也不能再创建新的 Herdr 成员。subagent 可用于成员本任务内的局部工作。共享目录中的写入先明确归属，避免相互覆盖。成员提交成果和核验依据后等待，负责人检查实际产物与原始来源，发现问题后让相应成员返工。

成员来自当前等级配置的候选；`--level`/`--model` 用于筛选，只传 `--agent codex|pi|omp` 时直接指定该 Agent（兼容旧用法）。Claude 以 `bypassPermissions` 启动并挂 PreToolUse guard；Codex 以 `workspace-write` 沙箱和 `--ask-for-approval never` 启动，写入限定在工作区和 `~/.weeco/runs`（运行状态，用于加锁和上报），并开启 `network_access` 以便成员通过 Herdr socket 上报；PI 以最大权限启动并挂 `tool_call` guard；OMP 以 `--approval-mode yolo` 启动，复用 PI 的 `tool_call` guard 扩展。测试目录之外的破坏性命令会被拦截；Claude/PI/OMP 的 guard 是护栏，脚本混淆仍可能绕过，且只覆盖 Bash 命令，Claude/PI/OMP 的文件写入工具不受其检查；Codex 由原生沙箱限制写入范围。该设置只作用于 weeco 启动的成员，不修改你的当前会话或全局权限配置；负责人必须在任务文件中写明可操作范围和交付边界。

独立检查需要独立读取原始要求和证据、尝试反例；换角色签字不能证明正确。检查深度随错误代价调整。idle、超时和“已完成”文字都不构成验收证据。验收必须给出 `pass` 或 `fail` 结论；`pass` 才允许正常关闭成员。

## 命令

| 命令 | 用途 |
|---|---|
| `start --name ALIAS --role TEXT --task FILE [--level LEVEL] [--model MODEL] [--agent claude\|codex\|pi\|omp] [--dir PATH] [--team-pane PANE] [--replace]` | 启动成员，首名成员自动建立 run；等级默认取 `policy.default_level`（内置默认 `mid`），画师用 `--role artist`，`--dir` 指定 worktree 或其他工作目录，`--team-pane` 指定 worktree 的 root pane，成员在该 worktree workspace 中各自使用一个 tab |
| `status [ALIAS] [--wait --timeout SEC] [--json]` | 查询成员与当前工作，按需等待 |
| `send <ALIAS\|lead> --file FILE` | 给成员开启新 turn，或向负责人通信 |
| `report --turn N --file FILE [--blocked]` | 成员提交指定轮次的成果或阻塞 |
| `accept [ALIAS] --turn N --result pass\|fail --file NOTE` | 负责人记录验收结论和依据；`pass` 后才允许正常 `close` |
| `close [ALIAS] [--cancel --reason TEXT]` | 关闭指定成员或当前团队；取消需说明原因；不删除 worktree |
| `prune [--dry-run]` | 删除已关闭 run 的本地记录；未关闭 run 保留，不触碰 pane 和 worktree |
| `config init [--force]` / `config check` / `config show [--json]` | 生成、查看全局模型配置；`config init --project` 会明确报错 |
| `config migrate --project PATH` | 把旧项目 `.weeco/config.json` 的等级复制到全局配置；不删除旧文件 |
| `policy show [--json]` | 查看解析后的 workflow 策略：执行上限、原型、工作区、独立检查、代码清理、默认等级、语言、停止条件与超时 |
| `install [--bin-dir PATH] [--force] [--dry-run] [--no-path]` | 安装唯一二进制、技能源、安装元数据和 PATH shim；Windows 默认把默认 shim 目录加入当前用户 Path，`--no-path` 关闭；不写 Agent 技能目录 |
| `skill status [--agent ID] [--json]` / `skill link --agent ID [--backup] [--json]` / `skill unlink --agent ID [--json]` | 查看、创建或移除四个 Agent 的 weeco 技能链接；冲突目录需 `--backup` |
| `doctor [--json]` | 汇总 Herdr、Agent、技能链接与全局配置的诊断报告 |
| `agents [--json]` | 输出四个 Agent 的安装、版本与 weeco 技能链接状态 |

`weeco doctor` 通过交互登录 shell（读取 `.zshrc`/`.bashrc` 等）解析 Herdr 与 Agent 的绝对路径，避免从 GUI 启动时 PATH 缺项导致误报；`weeco doctor` 以 Herdr `0.9.3` 为已验证的最低版本；更低版本报告为 blocker，无法解析的版本报告为 warning。`config check` 和 `start` 会警告被忽略的项目配置；`config show`、`doctor` 与桌面 APP 只读全局文件，不扫描当前目录。`doctor`、`agents` 和 `config show` 的 JSON 输出带 `schema_version`；出错时同样返回 JSON 和非零退出码。Herdr 与 Agent 的修复只给命令和文档（L1），weeco 不代为安装或修改 Agent 配置。

以上命令均以 `weeco` 为前缀，支持 `--run ID` 显式定位。成员身份、任务、控制目录、当前 turn 和报告命令由 CLI 注入。报告归属成员 pane，必须携带收到的 turn，不能自动取最新轮次把旧结果冒充新结果。

`send lead` 只通信，送达不等于取得决定或授权。负责人在交付边界内检查实际交付物后必须给出验收结论；待用户决定或仍需返工时保留相关成员 tab。`close` 保留负责人主 pane，关闭动作本身不证明成果通过；它也不会删除 worktree，worktree 的保留或删除要单独确认。`accept <alias> --turn N --result pass|fail --file NOTE` 记录结论和依据；`pass` 绑定当前 turn 和报告 revision，之后有新报告或新 turn 会过期，`fail` 后用 `send` 打回返工。正常 `close` 要求当前报告有匹配的 `pass`，`pending`、`fail`、`stale` 都会被拒绝；`close --cancel` 用于取消。`start` 会确认成员真正开始任务；未确认时保留成员 tab 并报错，负责人检查后用 `send` 重试或 `close --cancel` 结束。`send` 会等待成员真正开始新 turn；如果成员仍在 `working`，命令会拒绝，负责人应先等当前报告或检查成员 tab；如果 tab 停在确认提示或模态向导上，命令返回未确认错误，负责人需检查后重试。

## 运行记录与边界

最小运行记录保存在 `~/.weeco/runs/<id>/run.json`，并保留任务、报告快照。`status` 先返回报告开头摘要和完整报告路径；负责人按摘要决定是否打开全文，验收仍以实际产物与原始来源为准。CLI 管理成员与通信，成果仍由团队按实际任务交付；负责人核对当前版本、原始来源和实际观察，说明未验证项与剩余问题。已关闭 run 的本地记录用 `weeco prune` 删除（`--dry-run` 先预览）；未关闭的 run 一律保留，`prune` 不关闭成员、不删除 worktree。

v0.12.2 沿用 v0.11.0 的扁平命令接口，增加等级、画师和验收记录，不提供旧流程兼容层。安装器把旧二进制、技能源和 PATH shim 重命名到 `~/.weeco/backups/` 后再写入新内容；Windows 默认把默认 shim 目录追加到当前用户 Path（`--no-path` 关闭）。未知用户文件会报告冲突，需 `--force` 才备份并替换。安装不再写 Agent 技能目录或旧 slash 命令。升级不会回滚历史信任设置；归档位置与处理结果见安装输出。

## 开发与验证

```bash
go test ./...
go vet ./...
make build
```

自动回归覆盖成员生命周期、会话隔离、轮次检查、过期报告、阻塞、投递失败、等待、清理失败、栅栏规则以及 Claude/Codex/PI 三种启动参数，并通过 `go test -race ./...`。真实 Herdr 环境用 Python + Vue 记事本项目验证了 Claude 成员的主要流程：负责人写需求与任务、两名成员并行实现、backend/checker 正常提交报告、负责人独立运行测试与 HTTP 集成、独立 checker 发现后端 id 越界缺陷、`send` 返工修复；当时前端成员因 `npm` 构建被审批拒绝而提交 blocked，构建由负责人完成并以 cancel 关闭，不是所有成员都正常提交。

v0.12.2 的等级、候选失败转移、画师和 `accept` 目前只经过自动回归（fake Herdr），尚未在真实 Herdr 环境验证；画师固定使用 Codex 后能否稳定产出图片，也需要单独做真实冒烟。

真实测试暴露并修复了两个审批相关问题：成员上报曾被 auto 分类器判为缺少授权；成员 pane 停在模态提示时 herdr 仍报告 prompt 成功。现在 Claude 成员以 `bypassPermissions` 启动并挂 PreToolUse guard，Codex 使用 `workspace-write` 沙箱，PI/OMP 使用 `tool_call` guard；`send` 会等待成员真正进入 `working`。Claude/PI/OMP 的 guard 是护栏，不是沙箱，脚本混淆或解释器内删除仍可能绕过；Codex 的沙箱限制写入范围。成员权限与栅栏边界必须在任务中写清；小样本也不能证明任意领域任务都可靠。

另外做了针对三种 agent 的定向真实验证：Claude 进程在 `bypassPermissions` 和生成的 settings 下，PreToolUse guard 拦截了工作目录外删除并放行目录内删除；PI 与 Codex 都能作为真实 Herdr 成员启动并通过 `weeco report` 上报，PI 的 `tool_call` guard 拦截目录外删除，Codex 的 workspace-write 沙箱拒绝工作区外写入。这验证的是启动、栅栏与上报链路，不等于完整的多人协作端到端结论。

完整操作示例见 [快速开始](docs/weeco-quickstart.md)。
