# Weeco Desktop App v1 架构与验收契约

- 日期：2026-12-08
- 范围：v1「配置与诊断中心」
- 状态：v1 实现完成；macOS 实机验证；Windows 11 实机验证安装、junction 链接与配置保存；Linux CLI 端到端、Xvfb GUI 与 deb 安装验证通过

## 1. 产品边界

用户视角只有一个产品：**Weeco App**。安装或升级 App 就等于安装或升级 weeco 的所有组件。

v1 做：

- Herdr 环境检测：安装、服务、协议、版本、integration、会话。
- Agent 检测：Claude、Codex、Pi、OMP；版本与 weeco 技能链接状态。
- weeco 技能链接管理：唯一技能源，各 Agent 目录只放链接。
- 全局唯一配置 `~/.weeco/config.json` 的读取、编辑、校验、备份。
- 内置 weeco CLI 的唯一安装、PATH 入口、技能源释放、旧副本迁移。
- App 自身更新：MyGo updater 代码路径与配置契约；签名密钥和发布由发布流程提供。未配置更新源时，About 明确显示“未配置”，不伪造检查成功。
- macOS、Windows、Linux 构建；UI 统一使用 Mac App 设计语言。

v1 不做：

- run / 成员状态面板、通知、验收、关闭、worktree 管理。
- 权限、超时、专业员工（employees）配置；这些尚未接入 runtime。
- 项目级配置 `.weeco/config.json`；后续只认全局配置。
- 自动安装或升级 Herdr 与 Agent CLI；这些一律 L1：只给命令、文档和重新检测。唯一的例外是 Agent 集成页的开关：打开时会运行 `herdr integration install <agent>` 补齐 integration。
- 原始 JSON 编辑器、聊天客户端、Agent 登录管理。

## 2. 关键决策

1. **App = weeco + 其他**：App 内置 weeco CLI；升级 App 即升级 CLI、技能源和链接。
2. **唯一安装**：`~/.weeco/bin/weeco` 是唯一二进制；PATH 入口和 Agent 技能目录只放链接或 shim。
3. **唯一技能源**：`~/.weeco/skills/weeco/`；所有 Agent 目录链接到这里。
4. **全局配置**：只读 `~/.weeco/config.json`；App 不扫描、不提示项目配置，也不提供迁移入口。
5. **L1 外部依赖**：Herdr/Agent 安装、升级仍只展示命令和文档。Agent 集成页的开关是唯一例外：打开时链接 weeco 技能，并在 integration 未就绪时自动运行 `herdr integration install`；关闭只移除技能链接，从不卸载 Herdr integration。
6. **UI**：MyGo 原生 UI，不使用 WebView；所有平台统一 Mac App 设计语言。
7. **MyGo 是薄壳**：业务逻辑放在根模块，App 只做绑定、页面、动画和桌面集成。

## 3. 模块与目录

```
weeco/                         # 根模块，保持 go 1.24
  internal/config/             # 全局配置加载、校验、保存、迁移
  internal/desktop/            # Herdr/Agent 检测与报告（不依赖 MyGo）
  internal/skills/             # 唯一安装、技能源、链接管理（不依赖 MyGo）
  internal/commands/           # CLI：doctor/agents/skill/config show
  desktop/                     # 嵌套模块，go 1.27.3，MyGo 原生 UI
    go.mod                     # module weeco/desktop; replace weeco => ..
    main.go
    mygo.json
    resources/                 # 图标、平台 weeco 二进制、技能文件
    internal/app/              # 绑定层：把根模块服务暴露给 UI
    ui/                        # 页面、组件、主题、动画
```

`desktop` 嵌套模块保证根 CLI 仍可用 Go 1.24 构建；桌面端单独要求 Go 1.27.3+。桌面端可导入 `weeco/internal/...`，因为 module path 在 `weeco` 下。

## 4. 核心接口契约

### 4.1 `internal/config`

- `Load(projectDir string)` 只读全局 `~/.weeco/config.json`；若 `projectDir/.weeco/config.json` 存在，记录到 `Config.IgnoredProjectConfig`，不合并。桌面 App 使用 `LoadGlobalAt`，不扫描项目目录，因此界面中没有项目配置提示。
- `config init --project` 返回明确错误，说明项目配置已停用。
- `config check` / `weeco start` 发现被忽略的项目配置时输出一次性警告。
- 新增 `SaveGlobal(*Config) error`：原子写、先备份、校验后写。
- 新增 `MigrateProject(projectPath string) error`：读取项目配置并覆盖全局对应 levels；不删除项目文件。
- 保持现有 `levels` schema；新增顶层 `artist`：技能成员画师的单候选（`agent`/`model`/`effort`），缺省为 `codex` + CLI 默认模型 + `none`。App、`config check/show` 与 `start --role artist` 都读取它，没有未接线字段。
- 新增顶层 `workflow`：执行上限、原型、工作区、独立检查、默认等级、团队人数、语言、停止条件与超时。`weeco policy show [--json]` 输出解析后的生效值和来源；`start` 把成员相关子集写入 member prompt，并用 `ready_timeout_ms` 作为 Agent 启动超时；`status --wait` 用 `wait_timeout_s` 作为默认超时。App 当前编辑 levels/artist，不改 workflow，但保存时必须保留已有 `workflow` 块；`ready_timeout_ms`/`wait_timeout_s` 旧顶层字段作为兼容回退读取。

### 4.2 `internal/desktop`

纯 Go，可单测，不依赖 MyGo。

```go
type Severity string // ok | info | warning | blocker

type Action struct {
    Kind  string // copy | open_url | navigate | recheck
    Label string
    Value string
    Hint  string
}

type Finding struct {
    ID       string
    Title    string
    Severity Severity
    Summary  string
    Detail   string
    Evidence []string
    Actions  []Action
}

type IntegrationStatus struct {
    State   string // current | outdated | not_installed | unknown
    Version string
    Path    string
}

type HerdrReport struct {
    Installed         bool
    Binary            string
    Version           string
    Channel           string
    ServerRunning     bool
    ServerVersion     string
    Compatible        bool
    Protocol          int
    Socket            string
    RestartNeeded     bool
    ServerBinaryStale bool
    SessionAvailable  bool
    Integrations      map[string]IntegrationStatus
    Findings          []Finding
}

type AgentReport struct {
    ID               string // claude | codex | pi | omp
    Name             string
    Installed        bool
    Version          string
    Binary           string
    Login            string // unknown unless a stable CLI query exists
    Supported        bool
    HerdrIntegration IntegrationStatus
    Skill            skills.Status
    Findings         []Finding
}

type Report struct {
    GeneratedAt time.Time
    Herdr       HerdrReport
    Agents      []AgentReport
    Skills      []skills.Status
    Config      ConfigReport
    Findings    []Finding
    Versions    Versions
}
```

- `Detect(ctx) (Report, error)`：一次汇总 Herdr、Agent、技能、配置。
- `DetectModelCatalogs(ctx)`：按各 Agent CLI 自己的模型命令读取候选项与思考强度——Claude 先看本机 `~/.claude/settings.json` 是否提供 `modelPicker.options`（与 TUI 选择器同源），若存在 `ANTHROPIC_BASE_URL` 再查标准 `/v1/models` 合并每个模型的 `supported_reasoning_levels`；两者都不可用时回退到 `claude -p "/model"` 的别名并明确警告（因此没有自定义 picker 的机器也能用）。Codex `codex debug models`、Pi `pi --offline --list-models` + `~/.pi/agent` 模型配置、OMP `omp models --json`；并从各 CLI 配置解析未传 `--model` 时的默认模型。单个 CLI 缺失、超时或输出无法解析时，该 Agent 的目录带明确错误/警告；不静默回退到内置清单。
- `DetectHerdr(ctx)`：解析 `herdr status --json`、`herdr integration status`、`herdr api snapshot`。
- `DetectAgents(ctx)`：Unix 通过交互登录 shell PATH、Windows 通过进程 PATH 探测四个 Agent；Windows 不解析 `where`，避免 npm 无扩展名 POSIX shim 排在 `.cmd` 前，同时避免控制台代码页破坏非 ASCII 路径。读取版本；不猜登录状态。
- 解析失败必须表示为 warning/unknown，不能显示为正常。
- 所有命令调用有超时；evidence 保留原始关键字段。

### 4.3 `internal/skills`

```go
type AgentID string // claude | codex | pi | omp

type State string
// unlinked | linked | broken | foreign | conflict | copy | source_missing | source_stale

type Status struct {
    Agent     AgentID
    State     State
    Path      string
    Target    string
    Canonical string
    Managed   bool
    Detail    string
}

type AssetSource interface {
    Version() string
    Binary() ([]byte, error)
    SkillFiles() ([]SkillFile, error)
}

func CanonicalBinary() string
func CanonicalSkillDir() string
func Detect(agent AgentID) (Status, error)
func Link(agent AgentID) (Status, error)
func Unlink(agent AgentID) (Status, error)
func DetectAll() ([]Status, error)
func Install(src AssetSource, opts InstallOptions) (InstallReport, error)
func DetectDuplicates() ([]Duplicate, error)
```

固定路径：

| Agent | 技能链接位置 | 说明 |
|---|---|---|
| Claude | `~/.claude/skills/weeco` | symlink |
| Codex | `~/.codex/skills/weeco` | symlink；Codex 已有 symlink 先例 |
| Pi | `~/.pi/agent/skills/weeco` | symlink；本机已有大量 symlink |
| OMP | `~/.agents/skills/weeco` | OMP 从 `.agent/skills`、`.agents/skills` 发现 |

- macOS/Linux：目录 symlink。
- Windows：优先目录 junction；失败时降级复制并在 UI 标记「副本」，不能伪装成链接。
- 关闭只删除指向唯一技能源的链接；真实目录、foreign 链接不因关闭被改动。
- 冲突：打开 Agent 开关时自动备份原内容并替换为唯一技能源链接，不再弹确认或差异对话框。
- 安装：原子写二进制和技能源；写 `~/.weeco/install.json`（版本、技能哈希）；创建 PATH shim。
- 旧副本检测：`~/.claude/skills/weeco` 真实目录、PATH 上多个 weeco、其他 Agent 的 weeco 目录。

### 4.4 CLI 契约

新增/调整：

```
weeco doctor --json          # Herdr + Agent + 技能 + 配置报告
weeco agents --json          # Agent 与技能链接状态
weeco config show --json     # 只读全局配置；不扫描 cwd 的项目配置
weeco config migrate --project PATH
weeco skill status --json
weeco skill link --agent claude|codex|pi|omp --json
weeco skill unlink --agent claude|codex|pi|omp --json
```

所有 JSON 输出稳定、带 schema 版本；错误也返回 JSON（`{"error": "..."}` + 非零退出码）。

## 5. Herdr 检测

证据来源：

- `herdr status --json`
- `herdr integration status`（文本，需 fixture 测试）
- `herdr api snapshot`
- `herdr --version`

状态与动作：

- 未安装：blocker；按 OS 给安装命令 + 文档。
- 服务未运行：blocker；给启动命令。
- `compatible=false` / `endpoint_compatible=false`：blocker；给更新/修复指引。
- `restart_needed` / `server_binary_stale`：warning；给重启说明，提示活跃会话风险。
- integration `not_installed`/`outdated`：warning；给 `herdr integration install <agent>`；也可在 Agent 集成页打开该 Agent 的开关自动安装。
- 无会话：info；说明配置可用，但启动团队需 Herdr 的 Agent pane。
- 版本低于 `weeco doctor` 维护的最低版本：blocker；否则未验证版本给 warning。

安装命令（L1，只复制/打开文档）：

- macOS/Linux: `curl -fsSL https://herdr.dev/install.sh | sh`
- Windows PowerShell: `powershell -ExecutionPolicy Bypass -c "irm https://herdr.dev/install.ps1 | iex"`
- Windows CMD: `curl.exe -fsSLo install.cmd https://herdr.dev/install.cmd && install.cmd && del install.cmd`
- 更新：直接安装 `herdr update`；包管理器安装按来源提示。
- 文档：`https://herdr.dev/tui/docs/install/`

App 不执行以上命令。

## 6. UI 信息架构

单窗口。侧边栏只有页面导航（无品牌头、无底部版本块），四个入口使用两字标签：概览、成员、集成、关于。每个页面顶部是居中的页头（图标、标题、一句说明）；页面操作放在内容区的行内，和它操作的状态放在一起，工具栏只显示成员页模型目录的临时读取状态。

1. **概览**：基础环境体检，单一分组检查列表。页头只说明用途；「基础环境」分组末尾是「最近检测」行，显示检测时间、状态徽标（检查中 / N 项需要处理 / 一切正常）和「重新检测」，状态与操作同处一行。检查列表在「基础环境」分组内。每一行是一个基础检查项，描述检查什么，而不是问题标题；检查项按固定顺序逐项展示：全局配置 → Herdr 安装与本地服务 → 最近检测。weeco 自身的 CLI、技能源和安装入口由 App 安装并维护，对用户来说 App 与 weeco 是一体的，因此正常情况下不显示「weeco 安装」或「唯一技能源」检查项；只有安装失败、PATH 不匹配或技能源异常时，才在对应位置显示问题行。Agent CLI、技能链接、Herdr integration 和 Herdr 会话属于 Agent 集成功能，由 Agent 集成页负责，不在概览中重复检查，也不计入概览的状态徽标和侧栏计数。每行使用同一高度：标题 + 一行摘要/详情；更长的详情和修复命令放在行的悬停提示里，复制命令仍由行尾文字按钮完成。首次检测和重新检测期间直接显示同一份基础检查列表，每行带「检查中」spinner，而不是整页 loading。检查有问题时，检查项标题保持不变，行内直接显示问题摘要；修复操作是行尾的红色文字按钮（复制命令 / 打开文档 / 前往 / 重新检测），不在行下放按钮。通过的检查项在行尾显示「通过」。检查项、Agent 列表、版本和路径都来自检测报告，不写死某台机器的状态；报告中没有的检查项不显示，未知 finding 归入「其他检查」。
2. **成员配置**：页头说明用途；「等级成员」分组内是「等级」行：左侧显示当前等级的候选数与问题数（不重复等级名），行尾是四段 segmented control（高级/常规/轻量/临时），顺序固定；有问题的等级在分段内显示红点，保存被阻止时用户能直接看到问题在哪个等级。分组下方显示当前等级的定级说明；当前等级为默认等级时注明「未指定等级时使用常规」，「默认」徽标带同样说明的 tooltip。成员分两类——**等级成员**与**技能成员**（画师，配置写入全局 `artist`）。等级成员按顺序尝试，候选 1 为主选，启动失败后自动尝试下一个候选；支持候选编辑（agent/model/effort 行）、拖动或菜单上移/下移、增删。技能成员是单候选，没有备选，不参与等级切换和排序；画师默认 Codex，可换成其他 Agent。Agent 菜单只列出检测报告里已安装的 Agent（候选和画师共用同一行）；首次检测完成前保留全部选项；检测完成后，当前值若指向未安装 Agent 仍保留显示，组下方显示警告但不阻止保存；没有任何已安装 Agent 时菜单显示不可选提示。新增候选默认使用第一个已安装的 Agent。模型菜单与思考强度分段来自本机各 Agent CLI 的实时目录，不在代码里写死；整体读取失败显示在工具栏，单个 Agent 失败显示在对应候选行下，并提供「重新读取」，不显示内置模型。切换等级时，编辑器在原位淡出/淡入（不做上下位移）。成员配置使用显式保存：有未保存更改时侧栏的「成员」显示「未保存」徽标，关闭窗口或退出 App 会先确认；保存前校验不通过会阻止保存。
3. **Agent 集成**：页头下方是「最近检测」行，显示检测时间、「已安装 / 已启用」计数和「重新检测」；工具栏不再放页面操作。每个已安装 Agent 一行：官方徽标、名称、版本和一个开关；开关本身就是状态，不再用单独一行重复「已启用 / 未启用」。点击开关后该行先显示 spinner，技能链接与 integration 安装在后台执行；成功后才切换开关，失败保持原状并在行内显示错误。该 Agent 的 CLI 探测或版本读取失败时，行内显示问题摘要；未安装仍由「未安装」分组表达。打开开关时自动把该 Agent 处理到可用状态：技能未链接则链接；冲突、副本、外部链接则备份原内容后替换为唯一技能源链接；Herdr integration 不是 current 则自动运行 `herdr integration install <agent>`。开关开启即代表技能与 integration 都就绪，任一步失败则开关回到关闭并提示失败。关闭开关只移除技能链接，不修改、不卸载 Herdr integration。页面上不解释冲突原因，也不提供确认或查看差异步骤。未安装的 Agent 直接列在「未安装」分组，不折叠。检测中页面直接显示每个 Agent 一行「检查中」。Agent 列表、版本与状态都来自检测报告。
4. **关于**：页头是 App 标识、名称和版本。「组件」组显示 CLI 与技能源版本；「路径」组显示 CLI、技能源和配置路径；「操作」组提供环境检测、检查更新和复制诊断信息；「环境检测」行显示最近检测时间与基础环境结果，并提供「重新检测」。App 拥有的组件归在「组件」，不再与 App 并列成产品版本；不解释不存在的功能。

首次启动复用概览作为清单：Herdr → Agent 链接 → 成员配置。不弹多步向导。

## 7. Mac App 设计语言（铁律）

所有平台统一，不做平台各自原生风格。

- 字体：全部内置，不读取系统字体。英文/数字用 Inter，中文用 Noto Sans SC；Windows 上 Noto Sans SC 作为主字体（DirectWrite 的 CJK fallback 不解析内置族），macOS/Linux 用 Inter → Noto Sans SC 的族列表级联。等宽文本用 JetBrains Mono；缺字体时 App 启动失败，避免安装后被系统字体变化影响。字号与字重按 Mac HIG。
- 图标：macOS 使用 App bundle 的 `icon.png`；Windows/Linux 通过 `Window.SetIcon` 使用同一 `icon.png` 作为窗口/任务栏图标。检测与安装的控制台子进程在 Windows 上以隐藏窗口运行（`HideWindow`），不弹出黑框。
- 颜色：黑白主色——浅色用近黑 `#1C1C1E`，深色用近白 `#F2F2F7`。浅色 `#FFFFFF` 内容、`#F5F5F7` 侧边栏；深色 `#1E1E1E`/`#252525`。主按钮、选中态、焦点环、开关使用主色；失败/错误用红色、警告用琥珀色、通过/成功用绿色、提示用蓝色，状态同时有文字和图标，不只靠颜色。App 自身的 Logo 保持黑白；Agent/模型徽标保留各自的彩色。
- 控件：分组圆角 12px、行高 52px、行间分隔线左右内缩 16px；行尾使用开关、pop-up、combo box、segmented control 等标准控件，不做自定义大按钮。Agent/模型徽标使用各产品公开的标识图形和品牌色；来源与许可见 `docs/desktop-app/icon-sources.md`。
- 布局：窗口使用隐藏标题栏。macOS 红绿灯浮在侧栏上，侧栏顶部留出红绿灯占位并作为拖动区；Windows/Linux 右侧出现原生最小化/最大化/关闭按钮时，窗口顶部先铺一条与按钮等高的可拖动标题带（左段侧栏色、右段内容色），侧栏和内容都从带下方开始，避免工具栏操作被原生按钮遮挡。200px 侧边栏，侧栏只有页面导航（无品牌头、无底部版本块）；四页统一内容最大宽度 760px；页面顶部是居中页头（56px 图标块、22px 标题、13px 说明），页面操作放在内容行内，工具栏只显示临时状态；统一 16/24px 间距。
- 交互：150–200ms ease-out；页面淡入；折叠展开；toast 从底部滑入；等级成员编辑器随等级切换在原位淡出/淡入（不做上下位移，避免切换时整块内容抖动）；尊重「减少动态效果」。等级和思考强度用 segmented control，Agent 用 pop-up button，模型用可输入的 combo box；控件按下即反馈，菜单/选项打开期间保持高亮。
- 键盘：⌘S 保存、⌘R 重新检测、Esc 关闭弹层、Tab 焦点顺序完整。
- 无障碍：所有控件有 label/role；状态不只靠颜色；焦点环可见。
- 空状态：一句说明 + 一个主操作，不堆装饰。

## 8. 构建与打包

- 桌面模块使用 Go 1.27.3+；本机路径 `~/sdk/go1.27.3/bin/go`。
- MyGo 固定 `v1.0.0-beta.9`（beta.9 修复了快速滚轮缓动回弹导致的页面抖动）。
- `desktop/resources/cli/weeco/` 放当前平台 CLI 二进制（放在 `cli/` 下，避免与 Linux 的可执行文件名 `weeco` 冲突）；`desktop/resources/skills/weeco/` 放技能文件；构建脚本在 `mygo build` 前注入目标平台文件。见 `docs/desktop-app/packaging.md`。
- 构建目标：macOS universal、Windows amd64/arm64、Linux amd64/arm64。
- App 首次运行从 `PathResources` 安装到 `~/.weeco/bin`、`~/.weeco/skills/weeco`，然后创建 PATH shim 和 Agent 链接。
- Windows PATH：安装器的 `customInstall` 先运行内置 CLI 的 `install`，失败时回退到 `Weeco.exe --register-path`；App 首次启动的 `ensureInstall` 和 `weeco install` 重复同一幂等步骤，覆盖便携包、升级和 CLI 安装。只追加、不删除默认 shim 目录，保留 REG_SZ/REG_EXPAND_SZ 类型并广播环境变更，当前进程 PATH 同步更新。`WEECO_BIN_DIR`、`--bin-dir` 和 `--no-path` 不自动注册；注册失败时回退为可复制命令。v1 不写系统 Path，也不改 shell profile。
- MyGo updater：签名更新；标签前缀 `desktop-v`，避免与 CLI release 冲突。私钥不入库；未配置公钥/发布源时更新入口保持禁用。
- 验证：macOS 本机；Windows 11（10.222.1.86，Windows 10.0.26200）实机完成安装/升级、首次安装布局、Claude/Pi/OMP 探测、junction 链接/取消/重检、配置保存与重启持久化、CLI status/config、更新检查错误对话框；PATH 已改由安装步骤写入当前用户 Path（旧包验证时未写入；新实现待 Windows 实机复验）。Linux 在 Ubuntu 24.04 容器完成 CLI 端到端 60 项检查；Xvfb 下完成首屏与四页渲染、假 Agent/Herdr 探测、Claude 链接与重检；`dpkg -i` 安装路径与二进制哈希校验通过。Wayland、真实 Linux 桌面、Windows 深色模式、更新下载/安装与 RPM 实装未验证。

## 9. 测试与验收

必须提供：

- `go test ./...`（根模块）通过。
- `cd desktop && go test ./...` 通过。
- `go vet ./...`（根模块 + desktop）通过。
- MyGo `go tool mygo build` 在 macOS 成功，App 可启动。
- 检测 fixture 测试：Herdr status JSON、integration 文本、agent 版本、link 状态。
- 链接测试：symlink/junction、broken、foreign、conflict、copy、source stale。
- 配置测试：global-only、项目配置忽略警告、迁移、原子保存、备份。
- UI 测试：首页 findings、成员配置保存/校验、等级成员/技能成员分类、画师 Agent/强度配置、等级分段切换与窄窗口自适应、等级说明与默认说明、分段问题圆点、未安装 Agent 警告、切换与摘要（候选数与问题）、拖动到末尾与菜单上移/下移、Agent/模型徽标、模型 combo box 下拉与自定义值、模型目录按 Agent 动态生成、切换模型后强度项跟随、CLI 目录失败时显式提示且不回退、跨 Agent 切换清除不兼容模型、Agent 集成开关自动链接/替换冲突/安装 integration、关闭只取消链接、未保存侧栏标记与关闭确认、⌘S/⌘R、深色模式。
- 跨平台：Windows 构建与启动（10.222.0.11）；Linux 构建；记录未验证项。
- 真实验收：安装 App → 自动安装 weeco → 链接 Agent → 编辑 levels → 重启 Agent 后 `/weeco` 可见；旧副本迁移。

## 10. 关键风险

- MyGo beta.9 很新；接口可能变。固定版本，UI 层薄，发现问题可降级到 Wails。
- Go 1.27.3 与根模块 1.24 并存；CI 要分别跑。
- Windows junction 已在 10.222.1.86 验证。Go 1.23+ 的 `os.Lstat` 把 junction 报告为 `ModeIrregular`，检测已改为同时用 `os.Readlink` 识别（2026-12-08）。PATH 改由安装步骤追加到当前用户 Path；注册失败时回退为界面提示。
- Linux GTK4/OpenGL 环境差异；至少记录目标发行版与依赖。
- OMP 技能发现路径需在真实 OMP 上验证；未验证前 UI 标「实验性」而不是假装可用。
