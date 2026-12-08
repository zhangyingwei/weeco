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
- 自动安装或升级 Herdr、Agent CLI、Herdr integration；这些一律 L1：只给命令、文档和重新检测。
- 原始 JSON 编辑器、聊天客户端、Agent 登录管理。

## 2. 关键决策

1. **App = weeco + 其他**：App 内置 weeco CLI；升级 App 即升级 CLI、技能源和链接。
2. **唯一安装**：`~/.weeco/bin/weeco` 是唯一二进制；PATH 入口和 Agent 技能目录只放链接或 shim。
3. **唯一技能源**：`~/.weeco/skills/weeco/`；所有 Agent 目录链接到这里。
4. **全局配置**：只读 `~/.weeco/config.json`；App 不扫描、不提示项目配置，也不提供迁移入口。
5. **L1 外部依赖**：Herdr/Agent 相关修复只展示命令和文档，不代跑。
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
- `DetectHerdr(ctx)`：解析 `herdr status --json`、`herdr integration status`、`herdr api snapshot`。
- `DetectAgents(ctx)`：通过登录 shell PATH 探测四个 Agent；读取版本；不猜登录状态。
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
- 只删除指向唯一技能源的链接；真实目录、foreign 链接不动。
- 冲突：备份后替换前必须询问；提供查看差异/取消。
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
- integration `not_installed`/`outdated`：warning；给 `herdr integration install <agent>`。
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

单窗口，侧边栏三项 + 关于：

1. **概览**：环境体检。只列需要处理的 findings；正常项折叠；L1 命令卡片支持复制；`重新检测`。
2. **成员配置**：成员分两类——**等级成员**（高级/常规/轻量/临时，按工作复杂度；四张 1.586:1 的银行卡比例卡片横向等分排列，顺序固定，随窗口宽度自适应；窄窗口保底 98pt 高保证内容可读；选中卡用强调色描边和勾选标记；卡面有金属渐变、细密纹理、角落水印和受光边缘）与**技能成员**（画师，按工作类型；同样可配置 Agent/模型/思考强度，配置写入全局 `artist`）。等级成员支持候选编辑（agent/model/effort 行）、拖动或菜单上移/下移、增删；技能成员是单候选，不参与等级切换和排序；保存/丢弃/校验。切换等级时，卡片和下方编辑器一起过渡。
3. **Agent 集成**：已安装 Agent 列表；weeco 技能勾选/状态/修复；未安装折叠。
4. **关于**：App/CLI/技能版本、路径、检查更新、复制诊断信息。

首次启动复用概览作为清单：Herdr → Agent 链接 → 成员配置。不弹多步向导。

## 7. Mac App 设计语言（铁律）

所有平台统一，不做平台各自原生风格。

- 字体：macOS 用系统 SF；Windows/Linux 用 Inter（随 App 打包），字号与字重按 Mac HIG。
- 颜色：浅色 `#FFFFFF` 内容、`#F5F5F7` 侧边栏、`#007AFF` 强调；深色 `#1E1E1E`/`#252525`/`#0A84FF`；分隔线低对比。
- 控件：6–10px 圆角；28–32px 控件高度；inset grouped 表单；状态用 8px 圆点 + 文案，不只靠颜色。Agent/模型行和菜单用品牌色徽标，思考强度、画师、候选数等用语义图标；图标为自绘 SVG，不使用第三方品牌素材。
- 布局：220px 侧边栏；其他页内容最大宽度 760px，成员配置为 960px 以容纳四张自适应卡片；统一 16/24px 间距；工具栏左标题右操作。
- 交互：150–200ms ease-out；页面淡入/滑入；折叠展开；toast 从底部滑入；等级卡片横向等分排列、顺序固定，随窗口宽度自适应；下方编辑器随等级切换淡出/滑入；尊重「减少动态效果」。少量固定选项用 segmented control（思考强度），较多选项用 pop-up button（Agent），可输入的值用 combo box（模型）；控件按下即反馈，菜单/选项打开期间保持高亮。
- 键盘：⌘S 保存、⌘R 重新检测、Esc 关闭弹层、Tab 焦点顺序完整。
- 无障碍：所有控件有 label/role；状态不只靠颜色；焦点环可见。
- 空状态：一句说明 + 一个主操作，不堆装饰。

## 8. 构建与打包

- 桌面模块使用 Go 1.27.3+；本机路径 `~/sdk/go1.27.3/bin/go`。
- MyGo 固定 `v1.0.0-beta.6`。
- `desktop/resources/cli/weeco/` 放当前平台 CLI 二进制（放在 `cli/` 下，避免与 Linux 的可执行文件名 `weeco` 冲突）；`desktop/resources/skills/weeco/` 放技能文件；构建脚本在 `mygo build` 前注入目标平台文件。见 `docs/desktop-app/packaging.md`。
- 构建目标：macOS universal、Windows amd64/arm64、Linux amd64/arm64。
- App 首次运行从 `PathResources` 安装到 `~/.weeco/bin`、`~/.weeco/skills/weeco`，然后创建 PATH shim 和 Agent 链接。
- Windows PATH：App 检测 `%LOCALAPPDATA%\Weeco\bin` 是否在 PATH；不在时给复制说明和诊断 warning。v1 不自动写注册表，避免未经确认修改用户环境。
- MyGo updater：签名更新；标签前缀 `desktop-v`，避免与 CLI release 冲突。私钥不入库；未配置公钥/发布源时更新入口保持禁用。
- 验证：macOS 本机；Windows 11（10.222.1.86，Windows 10.0.26200）实机完成安装/升级、首次安装布局、Claude/Pi/OMP 探测、junction 链接/取消/重检、配置保存与重启持久化、CLI status/config、更新检查错误对话框；PATH 未自动写入（L1，界面提示正确）。Linux 在 Ubuntu 24.04 容器完成 CLI 端到端 60 项检查；Xvfb 下完成首屏与四页渲染、假 Agent/Herdr 探测、Claude 链接与重检；`dpkg -i` 安装路径与二进制哈希校验通过。Wayland、真实 Linux 桌面、Windows 深色模式、更新下载/安装与 RPM 实装未验证。

## 9. 测试与验收

必须提供：

- `go test ./...`（根模块）通过。
- `cd desktop && go test ./...` 通过。
- `go vet ./...`（根模块 + desktop）通过。
- MyGo `go tool mygo build` 在 macOS 成功，App 可启动。
- 检测 fixture 测试：Herdr status JSON、integration 文本、agent 版本、link 状态。
- 链接测试：symlink/junction、broken、foreign、conflict、copy、source stale。
- 配置测试：global-only、项目配置忽略警告、迁移、原子保存、备份。
- UI 测试：首页 findings、成员配置保存/校验、等级成员/技能成员分类、画师 Agent/强度配置、等级卡片横向排列与窗口宽度自适应、切换与摘要（候选数与问题）、拖动到末尾与菜单上移/下移、Agent/模型徽标、模型 combo box 下拉与自定义值、Agent 集成勾选/冲突弹窗、⌘S/⌘R、深色模式。
- 跨平台：Windows 构建与启动（10.222.0.11）；Linux 构建；记录未验证项。
- 真实验收：安装 App → 自动安装 weeco → 链接 Agent → 编辑 levels → 重启 Agent 后 `/weeco` 可见；旧副本迁移。

## 10. 关键风险

- MyGo beta.6 很新；接口可能变。固定版本，UI 层薄，发现问题可降级到 Wails。
- Go 1.27.3 与根模块 1.24 并存；CI 要分别跑。
- Windows junction 已在 10.222.1.86 验证。Go 1.23+ 的 `os.Lstat` 把 junction 报告为 `ModeIrregular`，检测已改为同时用 `os.Readlink` 识别（2026-12-08）。PATH 仍按 L1 只提示不写入。
- Linux GTK4/OpenGL 环境差异；至少记录目标发行版与依赖。
- OMP 技能发现路径需在真实 OMP 上验证；未验证前 UI 标「实验性」而不是假装可用。
