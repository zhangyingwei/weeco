# Weeco Desktop App v1 架构与验收契约

- 日期：2026-12-08
- 范围：v1「配置与诊断中心」
- 状态：v1 配置与诊断中心的契约以本文件为准；自定义员工（`employees`）按第 4.1 节契约实现。平台验证按证据分级：macOS 本机有构建/签名/启动运行记录；Windows 只有旧包在 `10.222.1.86` 的人工实机记录，新 PATH 实现未复验；Linux 只有 Ubuntu 24.04 容器的 CLI/Xvfb/deb 记录。以上均为文档自述，未保存原始日志。

## 1. 产品边界

用户视角只有一个产品：**Weeco App**。安装或升级 App 就等于安装或升级 weeco 的所有组件。

### 产品形态与自足原则（硬约束）

- 对外只有一个桌面 GUI App，覆盖 macOS、Windows、Linux GUI。
- App 安装成功即视为 weeco 组件安装完成；用户唯一需要自己准备的外部环境是 Herdr 和所用 Agent CLI。
- 除这些外部依赖缺失外，App 与技能不得产生任何需要用户处理的配置问题：**不得要求或提示用户配置 PATH、shell profile、CLI 入口或环境变量**。内部调用一律使用绝对路径（`~/.weeco/bin/weeco`，Windows 为 `weeco.exe`；`$WEECO_HOME` 可覆盖），不依赖 PATH。
- 新增功能、诊断告警或文案时，先检查是否引入用户可感知的环境前置条件；违反本原则的设计不进入实现。

v1 做：

- Herdr 环境检测：安装、服务、协议、版本、integration、会话。
- Agent 检测：Claude、Codex、Pi、OMP；版本与 weeco 技能链接状态。
- weeco 技能链接管理：唯一技能源，各 Agent 目录只放链接。
- 全局唯一配置 `~/.weeco/config.json` 的读取、编辑、校验、备份。
- 全局配置 `employees` 的编辑：内置画师 + 用户新增的自定义员工，字段只有 `name`、`description`、`agent`、`model`、`effort`。
- 内置 weeco CLI 的唯一安装、PATH 入口、技能源释放、旧副本迁移。
- App 自身更新：MyGo updater 代码路径与配置契约；发现版本走 `releases.atom`（避开 REST API 限流），更新窗口固定简体中文，失败显示错误码 + 中文说明；签名密钥和发布由发布流程提供。更新入口由 MyGo updater 插件或内置更新器提供：插件模式下 About 的更新状态行显示“点击「检查更新」打开更新窗口。”，不留空行；内置更新器未配置更新源时显示「未配置更新源」；两种模式都不伪造检查成功。
- macOS、Windows、Linux 构建；UI 统一使用 Mac App 设计语言。

v1 不做：

- run / 成员状态面板、通知、验收、关闭、worktree 管理。
- 权限与超时配置；这些尚未接入 runtime。自定义员工（`employees`）按第 4.1 节契约接入配置与启动。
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
- 保持现有 `levels` schema；新增顶层 `employees` 数组：每项 `builtin`（空或 `"artist"`）、`name`、`description`、`agent`、`model`、`effort`。内置画师是唯一 `builtin: "artist"` 的条目，不能删除、名字可改；用户新增的自定义员工不写 `builtin`（内置画师是唯一例外），`description` 必填。名字全局唯一并避开保留名，`agent`/`effort` 沿用候选校验，`model` 留空表示 CLI 默认。旧顶层 `artist` 只做读取兼容：只有它时读取为内置画师，与 `employees` 同时存在时 `employees` 优先并提示；保存只写 `employees`。App、`config check/show` 与 `start --role <名字>` 都读取同一份 `employees`，没有未接线字段。
- 新增顶层 `workflow`：执行上限、原型、工作区、独立检查、代码清理（`code_gc`）、默认等级、语言、停止条件与超时。`weeco policy show [--json]` 输出解析后的生效值和来源；`start` 把成员相关子集写入 member prompt，并用 `ready_timeout_ms` 作为 Agent 启动超时；`status --wait` 用 `wait_timeout_s` 作为默认超时。App 当前编辑 levels/employees，不改 workflow，但保存时必须保留已有 `workflow` 块；`ready_timeout_ms`/`wait_timeout_s` 旧顶层字段作为兼容回退读取。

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

单窗口单实例，默认窗口 `960×700`（最小 `760×580`）。侧边栏宽 `184px`，只有页面导航（无品牌头、无底部版本块），四个入口采用精炼两字导航：**概览、成员、集成、关于**。顶部 44px 工具栏左对齐显示当前页面标题（与下方最大 `1080px` 流式内容列严格对齐），右侧承载全局窗口级临时状态（成员页模型目录加载/失败、存在校验错误时的「N 处问题未落盘」），内容滚动后工具栏底部自动出现 1px 分隔线。四页均去掉顶部整行冗长导语；后台环境探测不阻塞整页渲染，成员与关于页首帧立即可用。

1. **概览**：顶部为紧凑 50px **环境就绪状态条**（绿点 `环境就绪` + `全局配置`、`Herdr vX`、`N / M Agent 已启用` 状态芯片 + 时间与旋转刷新按钮；全局配置芯片支持右键「在文件管理器中显示 / 复制路径 / 重新检测」）。存在未解决的基础环境问题时，就绪条转红（严重度分级在诊断卡内通过文案与图标区分），并在下方通过常驻容器以 160ms 高度+透明度平滑展开**诊断与修复卡**（展示严重度、详情、凹面等宽证据、深色修复命令条与就地复制、`重新检测` 及右键菜单）。主体为统一宽幅点阵纸面 **「快速上手 · 三幕微缩实景画卷」**（`01 接入 Agent` 附 `前往集成 ›` → `02 打开项目` 微缩 Herdr 终端 → `03 发送 /weeco` 附就地 `复制 /weeco`，使用正版微笑小章鱼与真实彩色 Agent 徽标，原生适配浅/深色，右上角支持一键「收起/展开」）。
2. **成员**：顶部为 **4 级职级工牌矩阵**（`高级 / 常规(默认) / 轻量 / 临时`；窗口 `>= 860px` 时 1×4 一字排开，`< 860px` 自动折为 2×2），每张工牌带 4 格递增阶梯刻度标、极短定位词、24px 彩色 Agent 徽标 + 主力模型/强度预览、备选数 `+N` 与错误红点 `● N`。点击任意工牌直接切换下方 **原位候选链编辑卡**（无抽屉、无遮罩，原位 140ms 交叉淡入）：每条候选压成 **44px 单行横排**（拖拽序号 · Agent 弹出菜单 · 凹面模型 ComboBox · 宽屏行内分段 / 窄屏紧凑下拉思考强度 · 上下移/删除与右键菜单），顶部右侧提供 `+ 添加备选`。下方为 **自定义员工列表**：内置画师置顶，其后为用户新增的自定义员工，按同一结构展示 `name`、`description`、Agent 徽标与模型/强度。点击行原位展开编辑 `name`、`description`、`agent`、`model`、`effort`，支持新增、编辑、删除和撤销；内置画师行没有删除操作。列表只编辑员工资源，不提供 workflow、GC、检查、权限或工作类型开关；信息结构沿用 `docs/prototypes/config-ui/` 的员工分组，不引入原型的 key、alias 或 permissions 字段。**即时生效（Instant Apply）**：每次有效变更自动校验并立即落盘 `~/.weeco/config.json`（模型文本输入在 Enter / 失焦 / 选定菜单项时提交一次）；存在校验错误时行内持久标红且不覆盖坏配置，顶部工牌同步红框红点，同时通过 `SetDocumentEdited(true)` 在原生窗口关闭灯显示未落盘标记；支持成员页作用域内存撤销/重做栈（⌘Z / ⇧⌘Z，文本框聚焦时归文本框自身撤销）。
3. **集成**：面向 4 → 20+ Agent 扩展的高密度目录清单。顶部 34px 单行工具栏含状态筛选轨道（`全部 / 已安装 / 已启用 / 未安装` 带实时计数）、`⌘F` 实时搜索框、检测时间与刷新按钮。已安装分组每行紧凑 `46px`（左列 22px 徽标/首字母彩标 + 名称 + 等宽版本 | 中列等宽技能目录路径 + 复制/访达图标 | 状态点 | 原生弹簧开关，深色开启态滑块自动反色）；开启开关自动链接技能（备份替换冲突）并安装 Herdr integration，失败时行内持久报错；整行支持原生右键菜单。未安装分组每行 `40px`，提供 `安装文档 ↗` 按钮并支持一键收起/展开。
4. **关于**：顶部居中 `52×52` 黑白 Weeco 图标 + `Weeco` + 版本胶囊。下方为居中 `620px` 单张统一卡片：顶部三列组件版本（`weeco CLI` / `技能源` / `Herdr`）、3 条路径行（`配置文件` / `技能源` / `可执行文件`，右对齐等宽路径 + 就地复制 ✓ + `RevealPath` 图标与右键菜单）、底行软件更新状态 + `检查更新` + 主色实心 `复制诊断信息`（原地变 `已复制`）。

首次启动直接通过概览页的「环境就绪条 + 快速上手三幕画卷」完成引导，不弹多步向导。

## 7. Mac App 设计语言与原生桌面集成

所有平台统一视觉语言，同时补齐原生桌面系统行为：

- 字体：全部内置，不读取系统字体。英文/数字用 Inter，中文用 Noto Sans SC；Windows 上 Noto Sans SC 作为主字体，macOS/Linux 用 Inter → Noto Sans SC 级联。等宽文本用 JetBrains Mono；缺字体时 App 启动失败。
- 图标与材质：macOS 使用 App bundle 的 `icon.png`；Windows/Linux 通过 `Window.SetIcon` 设置同一图标。窗口启用 `Vibrancy: VibrancySidebar`，`View` 依据 `Context.Vibrancy()` 在有材质时将 Root 置透明、侧栏叠 0.45 半透明底色以透出 macOS 原生毛玻璃与 Windows 11 Mica；无材质环境回落实色 `#F5F5F7`/`#252525`。窗口失焦时侧栏与顶栏标题柔和降对比度。
- 颜色：黑白品牌主色——浅色 `#1C1C1E`、深色 `#F2F2F7`；浅色 `#FFFFFF` 内容 / `#F5F5F7` 侧栏，深色 `#1E1E1E` / `#252525`；输入框与代码块使用 `fieldBG`（`#FFFFFF` / `#1E1E1E`）确保深色下有清晰凹面层次。语义色用于状态提示且始终配合文字/图标。
- 控件与密度：卡片与分组圆角 12px（快速上手画板 16px），候选单行 44px、集成已安装行 46px / 未安装行 40px；普通只读行无整行 Hover，仅整行可点击项带 Hover。废除泛滥的底部 Toast，复制用就地微反馈，错误行内/区域持久展示。四页核心数据与操作项均接入原生右键上下文菜单（`ContextMenu`）。
- 布局与跨平台标题栏：默认窗口 `960×700`、最小 `760×580`；隐藏原生标题栏；macOS 红绿灯浮在 184px 侧栏顶部拖拽区；Windows/Linux 右上角有原生窗口控制按钮时，窗口顶部贯通全宽铺设等高可拖拽 `titleBand`（左段 184px 侧栏色带 Weeco 标识，右段内容色），下方侧栏与内容从同一水平线起始。四页内容列与顶栏内层统一最大宽度 `1080px`（左右内边距 28px，`< 820px` 收为 20px）。
- 菜单栏与窗口生命周期：全中文五段菜单栏（应用/文件/编辑/显示/窗口），包含 `关于 Weeco`（直接切至关于页）、`检查更新…`、标准隐藏/退出、`关闭窗口`、标准编辑（撤销/重做/剪贴板）、`显示`（⌘1–⌘4 切页与选中同步、⌘R 重新检测）及窗口菜单。Windows 启用 Mica 材质后无常驻经典菜单栏，按 `Alt`/`F10` 弹出菜单；Windows/Linux 上编辑菜单的「撤销/重做」启用态跟随文本焦点，成员页非文本焦点下通过 `Ctrl+Z` / `Ctrl+Shift+Z` 触发配置撤销/重做。启用单实例锁（`RequestSingleInstanceLock` + `OnSecondInstance` 唤起已有窗口）；macOS 注册 `OnActivate` 与 `OnWindowAllClosed` 支持关窗留驻 Dock 并再次点击重开；窗口标题动态显示 `Weeco — <页名>`。
- 交互与动效：切页仅 120ms 轻淡入（无横向推入位移）；等级切换原位 140ms 交叉淡入淡出；故障诊断卡 160ms ease-out 高度+透明度平滑展开（减少动态效果下高度即时变化、保留柔和淡入）；开关弹簧动画；尊重「减少动态效果」。
- 键盘与无障碍：⌘1–⌘4 切页、⌘F 聚焦集成搜索、⌘R 重新检测、⌘Z / ⇧⌘Z 成员页撤销重做、⌘W 关窗、Esc 关闭弹层、完整 Tab 焦点与控件 label/role。

## 8. 构建与打包

- 桌面模块使用 Go 1.27.3+；本机路径 `~/sdk/go1.27.3/bin/go`。
- MyGo 固定 `v1.0.0-beta.9`（beta.9 修复了快速滚轮缓动回弹导致的页面抖动）。
- `desktop/resources/cli/weeco/` 放当前平台 CLI 二进制（放在 `cli/` 下，避免与 Linux 的可执行文件名 `weeco` 冲突）；`desktop/resources/skills/weeco/` 放技能文件；构建脚本在 `mygo build` 前注入目标平台文件。见 `docs/desktop-app/packaging.md`。
- 构建目标：macOS universal、Windows amd64/arm64、Linux amd64/arm64。
- App 首次运行从 `PathResources` 安装到 `~/.weeco/bin`、`~/.weeco/skills/weeco`，然后创建 PATH shim 和 Agent 链接。
- Windows PATH：安装器与 App 首次启动把默认 shim 目录追加到当前用户 Path；细节见 packaging 第 6 节。PATH 只是终端便利，`/weeco` 始终用绝对路径调用 CLI。
- MyGo updater：签名更新；标签前缀 `desktop-v`，避免与 CLI release 冲突。私钥不入库；未配置公钥/发布源时 `mygo.Updater.Enabled()` 为 false，检查更新返回未配置结果并在 About 显示「未配置更新源」，不伪造检查成功。
- 平台记录口径：以下为历史记录（文档自述，日期/命令/原始输出未留存），不代表当前包在对应平台已复验；当前开发机只在 macOS 构建/测试，CI 在三平台运行测试/构建（见 packaging §8），但未在 Windows/Linux 启动 App 或实机复验。
- 验证（均为文档自述，未保存原始日志；没有原始记录的不写成已验证）：
  - macOS：本机 macOS 26.2 arm64，2026-12-08，`make desktop-dist` 完成构建、ad hoc 签名和 4 秒启动冒烟；实际产物尺寸与 release 资产见 packaging 第 12 节。
  - Windows：`10.222.1.86`（Windows 10.0.26200）用旧包完成安装/升级、首次安装布局、Claude/Pi/OMP 探测、junction 链接/取消/重检、配置保存与重启持久化、CLI status/config、更新检查错误对话框；当时 PATH 未由安装步骤写入，新 PATH 实现待 Windows 实机复验。日期、命令与原始输出未留存；仅作历史记录，不代表当前包已验证。`10.222.0.11` 无可用 SSH，未完成构建/启动验证。
  - Linux：Ubuntu 24.04 容器（linux/amd64，Rosetta 模拟）完成 CLI 端到端 60 项检查；Xvfb（GTK 4.14.5）下完成首屏与四页渲染、假 Agent/Herdr 探测、Claude 链接与重检；`dpkg -i` 安装路径与二进制哈希校验通过。该 Xvfb 冒烟使用当天 16:5x 的构建；最终构建复跑容器时 `apt-get update` 阶段被 SIGKILL（exit 137），未触及 App 二进制，不能算最终二进制的冒烟。
  - 未验证：Wayland、真实 Linux 桌面、linux/arm64 运行、Windows 深色模式、新包更新下载/安装、RPM 实装。

## 9. 测试与验收

必须提供：

- `go test ./...`（根模块）通过。
- `cd desktop && go test ./...` 通过。
- `go vet ./...`（根模块 + desktop）通过。
- MyGo `go tool mygo build` 在 macOS 成功，App 可启动。
- 检测 fixture 测试：Herdr status JSON、integration 文本、agent 版本、link 状态。
- 链接测试：symlink/junction、broken、foreign、conflict、copy、source stale。
- 配置测试：global-only、项目配置忽略警告、迁移、原子保存、备份、`employees` 校验（builtin/保留名/重复名/description）与旧 `artist` 迁移。
- UI 测试：首页就绪条/诊断高度展开/快速上手三幕动作、成员 4 级工牌 1×4 与窄屏 2×2 自适应、原位候选链单行编辑与 7 档强度不裁切、自定义员工列表与内置画师不可删除、员工增删改与撤销、窄屏自适应、未安装 Agent 警告、拖动排序与菜单上移/下移/删除、Agent/模型徽标、模型 combo box 下拉与自定义值、模型目录按 Agent 动态生成、切换模型后强度项跟随、CLI 目录失败显式提示、集成页筛选/搜索/⌘F/未安装折叠/多 Agent 跟随报告/开关自动链接与卸载、即时落盘、无效配置不落盘与原生 `SetDocumentEdited`、成员页限定 `⌘Z`/`⇧⌘Z` 与文本框撤销隔离、`⌘1`–`⌘4`/`⌘R`、四页右键菜单与 `RevealPath`、Vibrancy 布局、Windows 标题带、深色模式。
- 跨平台：Windows 构建（10.222.0.11 无可用 SSH，启动验证见第 8 节旧包记录）；Linux 构建；记录未验证项。
- 真实验收：安装 App → 自动安装 weeco → 链接 Agent → 编辑 levels 与 employees → 重启 Agent 后 `/weeco` 可见；旧副本迁移。

## 10. 关键风险

- MyGo beta.9 很新；接口可能变。固定版本，UI 层薄，发现问题可降级到 Wails。
- Go 1.27.3 与根模块 1.24 并存；CI 要分别跑。
- Windows junction 已在 10.222.1.86 的旧包上验证（文档自述，无原始日志）。Go 1.23+ 的 `os.Lstat` 把 junction 报告为 `ModeIrregular`，检测已改为同时用 `os.Readlink` 识别（2026-12-08）。PATH 改由安装步骤追加到当前用户 Path；注册失败时只显示不阻断的界面诊断提示（不影响 App，重检自动重试），不要求用户配置 PATH。
- Linux GTK4/OpenGL 环境差异；至少记录目标发行版与依赖。
- OMP 技能发现路径需在真实 OMP 上验证；未验证前 UI 标「实验性」而不是假装可用。
