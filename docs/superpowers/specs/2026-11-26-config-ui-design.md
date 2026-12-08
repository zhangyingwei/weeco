# weeco 配置体系扩展与桌面配置工具（`weeco config ui`）设计方案

- 日期：2026-11-26
- 状态：待用户评审
- 目标范围：扩展 weeco 全局配置模型并打通运行时闭环；将配置统一收归全局；新增 `weeco config ui` 本地配置工具，重新设计清晰友好的首页全展示桌面配置界面。

---

## 1. 目标与边界

### 1.1 目标
1. **单一配置工具定位**：`weeco config ui` 只负责查看与编辑 weeco 自身的配置与技能内容，不引入运行监控、任务管理、日志查看等非配置功能。
2. **首页直达全部配置**：用户打开首页即可浏览和编辑 weeco 的全部配置，无多级路由、无隐藏弹窗表单。
3. **配置与实现严格闭环**：每一个开放的配置项都必须有真实的运行时读取路径、严格的合法性校验、缺省补全逻辑和自动化测试覆盖，不存在“可写但运行时不生效”的死配置。
4. **清晰友好的体验**：信息分层清楚、每个配置项都有通俗中文说明与默认值参考、显式保存防误改、异常配置文件安全兜底。

### 1.2 非目标
- 不做移动端/手机窄屏适配（桌面浏览器工具）。
- 不引入第三方 Go 依赖或 Node/Vite 前端构建链，保持单一静态 Go 二进制。
- 不开放内部协议约束的修改（如成员别名正则 `^[a-z][a-z0-9_-]{0,63}$`、保留名 `lead`、固定 4 个等级键名）。
- 不管理运行态数据（`~/.weeco/runs/`、`~/.weeco/archives/`、`~/.claude.json` 已有信任条目列表）。

---

## 2. 配置数据模型与全局收归

### 2.1 收归单一全局配置
- **唯一配置文件**：`<WEECO_HOME>/config.json`（默认 `~/.weeco/config.json`）。
- **停用项目级 `.weeco/config.json` 覆盖**：
  - `config.Load(projectDir)` 仅加载全局配置文件，不再合并 `<projectDir>/.weeco/config.json`。
  - 若传入的 `projectDir` 下存在 `.weeco/config.json`，将其路径记录在 `Config.IgnoredProjectConfig` 中：
    - `weeco config check` 输出明确警告：`warning: ignored project config <path> (weeco uses global config only: <global>)`。
    - `weeco start` 向 stderr 输出一次性警告，不阻断运行。
    - `weeco config ui` 在首页顶部显示提示条，说明项目配置已停用，并提供**一键导入到全局草稿**（读取并回填草稿，需用户核对后点击「保存生效」）。
  - `weeco config init --project` 改为返回明确错误，提示项目级配置已停用，请使用 `weeco config init` 或 `weeco config ui` 编辑全局配置。

### 2.2 全局 `~/.weeco/config.json` Schema

所有顶层及嵌套对象均开启 `json.Decoder.DisallowUnknownFields()` 严格校验；5 个 v0.11 历史遗留顶层字段（`worktree_root`、`agent_kind`、`ready_timeout_ms`、`wait_timeout_s`、`team_lead_permission_mode`）继续被识别为遗留字段忽略并在 `config check` 和 UI 中给出清理提示。

```json
{
  "default_level": "mid",
  "levels": {
    "senior": [ { "agent": "claude", "model": "", "effort": "high" } ],
    "mid":    [ { "agent": "claude", "model": "", "effort": "medium" } ],
    "junior": [ { "agent": "claude", "model": "", "effort": "low" } ],
    "temp":   [ { "agent": "claude", "model": "", "effort": "low" } ]
  },
  "employees": {
    "artist": {
      "label": "画师",
      "description": "生成图片素材；依赖 Codex 的图像能力，通常无需单独指定图像模型",
      "agent": "codex",
      "model": "",
      "effort": "none"
    },
    "auditor": {
      "label": "审计员",
      "description": "独立复核关键事实、验收证据与剩余风险，产出审计结论，不代替负责人做最终验收",
      "agent": "claude",
      "model": "",
      "effort": "high"
    },
    "ops": {
      "label": "运维",
      "description": "发布、回滚与线上配置检查，限定在授权窗口内操作",
      "agent": "omp",
      "model": "magpie/deepseek/deepseek-flash",
      "effort": "medium"
    }
  },
  "timeouts": {
    "start_ready_s": 60,
    "send_confirm_s": 15,
    "status_wait_s": 120,
    "herdr_cmd_s": 15
  },
  "permissions": {
    "claude": {
      "mode": "bypassPermissions",
      "skip_dangerous_prompt": true,
      "trust_workspace": true
    },
    "codex": {
      "sandbox": "workspace-write",
      "approval": "never",
      "network_access": true
    },
    "pi": {
      "approve": true
    },
    "omp": {
      "approval_mode": "yolo"
    }
  },
  "guard": {
    "enabled": true
  }
}
```

### 2.3 Go 解码零值防护规则
- `fileConfig`（JSON 反序列化中间层）中所有可选子结构体、可选 `bool` 与可选 `int` 字段均定义为指针（`*bool`、`*int`、`*Candidate`、`*fileTimeouts`、`*filePermissions`、`*fileGuard`）。
- 省略字段（`nil`）回退至内置默认值；显式填写非法值（例如 `start_ready_s: 0` 或 `mode: "unknown"`）直接校验报错，绝不静默替换。
- 解析后的运行时 `Config` 结构体全部使用值类型字段（非指针），确保调用方无 nil 判断负担。

### 2.4 字段校验与运行时接线映射

所有枚举值均已对照本机 `claude`、`codex`、`pi`、`omp` 真实 `--help` 输出核实：

| 分组 | 字段 | 允许值与范围 | 内置默认值 | 运行时消费点 |
| --- | --- | --- | --- | --- |
| 默认等级 | `default_level` | `senior` / `mid` / `junior` / `temp` | `mid` | `config.Resolve`、`commands/start.go`（未传 `--level` 时先加载配置再取 `cfg.DefaultLevel`） |
| 等级候选 | `levels.<level>[]` | `level` 限 4 个内置键；数组非空；`agent` 限 `claude`/`codex`/`pi`/`omp`（省略=`claude`）；`model` 任意字符串（空=CLI 默认）；`effort` 限 `low`/`medium`/`high`/`none`（省略按等级补 `high`/`medium`/`low`/`low`） | 4 级均为 `[{claude, "", none}]` | `commands/start.go` 候选筛选与按序失败转移；`commands/agentstart.go` CLI 参数拼装 |
| 自定义员工 | `employees.<key>` | 键名即启动别名，须匹配 `^[a-z][a-z0-9_-]{0,31}$`，不得为 `lead`，不得重复；`label` 必填且全表唯一（中文名亦可作为 `--role` 匹配值）；`description` 为职责说明，写入成员提示词；`agent`/`model`/`effort` 同 `Candidate` 校验；内置键 `artist`、`auditor` 必须存在、不可删除，缺失时由内置默认补回 | `artist = 画师/codex/CLI 默认/none`、`auditor = 审计员/claude/CLI 默认/high` | `commands/start.go`：`--role` 先按 key 再按 label 精确匹配员工档案；命中则使用其 agent/model/effort，拒绝 `--level`/`--model`，`--agent` 必须与档案一致；成员记录新增 `employee` 字段用于 `--replace` 比对；`memberPrompt` 追加「岗位说明：<description>」。未命中的 `--role` 仍为自由文本，走等级候选 |
| 运行超时 | `timeouts.start_ready_s` | 整数 `5..600`（秒） | `60` | `commands/start.go` 传入 `herdr.AgentStart(..., cfg.Timeouts.StartReadyS*1000, ...)` |
| 运行超时 | `timeouts.send_confirm_s` | 整数 `3..300`（秒） | `15` | `commands/start.go` 首轮投递后 `AgentWait` 与 `commands/send.go` 返工投递后 `AgentWait` |
| 运行超时 | `timeouts.status_wait_s` | 整数 `5..3600`（秒） | `120` | `commands/status.go` 未显式传 `--timeout` 时的默认 `--wait` 超时 |
| 运行超时 | `timeouts.herdr_cmd_s` | 整数 `3..300`（秒） | `15` | `internal/herdr` 默认命令超时（`start`/`status`/`send` 严格加载配置后通过 `herdr.SetDefaultTimeout` 注入；`close`/`report` 采用尽力读取，配置损坏时打印 stderr 警告并回退 15s，保证任何时候都能正常收尾关闭团队） |
| Claude 权限 | `permissions.claude.mode` | `bypassPermissions` / `auto` / `acceptEdits` / `dontAsk` / `manual` / `plan` | `bypassPermissions` | `commands/agentstart.go` 传 `--permission-mode <mode>` |
| Claude 权限 | `permissions.claude.skip_dangerous_prompt` | `bool` | `true` | `commands/agentstart.go` 写入 `claude-guard-settings.json` 的 `skipDangerousModePermissionPrompt`（为 `false` 时不写入该键） |
| Claude 权限 | `permissions.claude.trust_workspace` | `bool` | `true` | `commands/start.go` 控制启动前是否调用 `acceptClaudeWorkspaceTrust(run.Dir)` |
| Codex 权限 | `permissions.codex.sandbox` | `workspace-write` / `read-only` / `danger-full-access` | `workspace-write` | `commands/agentstart.go` 传 `--sandbox <sandbox>` |
| Codex 权限 | `permissions.codex.approval` | `never` / `on-request` | `never` | `commands/agentstart.go` 传 `--ask-for-approval <approval>` |
| Codex 权限 | `permissions.codex.network_access` | `bool` | `true` | `commands/agentstart.go` 传 `-c sandbox_workspace_write.network_access=true\|false` |
| Pi 权限 | `permissions.pi.approve` | `bool` | `true` | `commands/agentstart.go`：`true` 传 `--approve`，`false` 传 `--no-approve` |
| OMP 权限 | `permissions.omp.approval_mode` | `yolo` / `write` / `always-ask-cached` / `always-ask` | `yolo` | `commands/agentstart.go` 传 `--approval-mode=<mode>` |
| 命令护栏 | `guard.enabled` | `bool` | `true` | `commands/start.go` & `commands/agentstart.go`：`true` 时挂载 Claude `PreToolUse` Bash hook 及 Pi/OMP `tool_call` guard 扩展；`false` 时跳过 hook/extension 注入 |

> 注：`cmdStart` 统一在启动前置加载一次全局 `Config`，使得 `--role <员工>` 与历史简写 `--agent <kind>` 路径同样完整应用 `timeouts`、`permissions` 与 `guard` 配置，不再提前短路跳过加载。
>
> 员工匹配规则补充：`--role` 与员工档案匹配时不区分大小写（仅 ASCII 键），并按「key 精确 → label 精确」顺序；匹配成功后该成员不再读取 `levels`，`status` 显示 `employee: ops`。删除自定义员工只影响后续启动，已启动成员保留其 `agent|model|effort` 快照。

### 2.5 原子写入与保存校验
- 在 `internal/config` 新增 `SaveFile(path string, cfg *Config) error`（及 `ValidateConfig(*Config) error`、`Marshal(cfg *Config) ([]byte, error)`）：
  1. 先对内存 `Config` 运行完整校验（规则与 `Load` 100% 同源）；
  2. 格式化输出 2 空格缩进 JSON 并补末尾换行；
  3. 通过 `sysutil.AtomicWrite`（临时文件 + `Sync` + `Rename`）原子写盘，保证正在运行的 `weeco start` 不会读到半写文件。

### 2.6 技能文件运行时闭环与升级防覆写

1. **`member-prompt.md` 磁盘优先读取**：
   - 新增 `loadMemberPrompt() ([]byte, error)`：优先检查 `filepath.Join(store.SkillDir(), "weeco", "member-prompt.md")`。
   - 若文件存在：读取并返回内容；若文件内容去除空白后为空或读取出错，返回明确错误提示，不静默回退。
   - 若文件不存在（如尚未执行 `weeco install`）：回退读取内嵌 `assets.Read(assets.MemberPrompt)`。
   - `commands/start.go` 改用 `loadMemberPrompt()`，使配置页对 `member-prompt.md` 的修改在下一次招募成员时立即生效。

2. **`weeco install` 保留用户手改**：
   - `installManifest`（`~/.weeco/installed.json`）新增字段 `SkillHashes map[string]string`（`json:"skill_hashes,omitempty"`），键为清理后的绝对路径，值为安装时写入内容的 SHA-256 hex。
   - 执行 `weeco install` 安装技能文件时：
     - 若文件属于旧 manifest 且 `previous.SkillHashes[cleanPath]` 非空，计算当前磁盘文件 SHA-256：
       - 若当前哈希 != 上次安装哈希，且磁盘内容 != 新版内嵌内容：
         - 非 `--force`：跳过覆写，打印 `<path>: kept (modified by user; use --force to overwrite)`，**不标记冲突失败**；在新的 `installed.json` 中保留原 `previous.SkillHashes[cleanPath]`，确保下次升级继续保护用户修改。
         - `--force`：覆写为新版内嵌内容，并更新 `SkillHashes[cleanPath]` 为新内容哈希。
     - 若文件不存在、或磁盘哈希等于上次安装哈希、或旧 manifest 无 `SkillHashes`（兼容 v0.12.2 首次升级）：正常创建/更新并记录新哈希。
     - 跨版本边界保护：当用户尚未重跑新版 `weeco install`（`installed.json` 仍为 v0.12.2 无 `skill_hashes`）但先通过 `weeco config ui` 编辑保存了技能文件时，`POST /api/save` 会自动为 `installed.json` 补录该文件的内置默认哈希，使后续 `weeco install` 也能准确识别用户修改并予以保留。

3. **技能文本随配置模型同步**：
   - `SKILL.md` 里「画师固定 Codex、不接受 --level/--model」的硬编码描述改为：专属员工由 `employees` 定义，内置画师（Codex）与审计员；用 `weeco start --role <别名|中文名>` 启动，专属员工不接受 `--level`/`--model`，`weeco config check` 可查看全部员工档案。
   - `member-prompt.md` 补一句：CLI 注入的身份信息会包含岗位说明（`description`），成员按岗位边界交付，不越界。
   - 这两处文本本身也由配置页可编辑，改动随技能文件一起纳入哈希保护。

---

## 3. CLI 命令、本地 HTTP 服务与四类 CLI 探测

### 3.1 CLI 命令扩展
- `weeco config ui [--port N] [--no-open] [--idle-timeout DURATION]`
  - `--port`：默认 `0`（随机空闲端口），强制仅绑定 `127.0.0.1`。
  - `--no-open`：仅输出本地 URL，不自动打开系统默认浏览器。
  - `--idle-timeout`：默认 `30m`，`0` 禁用空闲退出。前端每 60s 发送心跳维持活跃；无请求超过阈值或收到 `SIGINT`/`SIGTERM` 时调用 `server.Shutdown` 优雅退出。
  - 终端输出：
    ```text
    weeco config ui listening on http://127.0.0.1:<port>/?token=<token>
    press Ctrl+C to stop
    ```
  - 自动打开浏览器：macOS 使用 `open`，Linux 使用 `xdg-open`，Windows 使用 `rundll32 url.dll,FileProtocolHandler`（失败时仅打印提示不终止服务）。
- `weeco config check`：调用扩展后的 `cfg.Describe()`，完整输出全局来源、默认等级、4 级候选链、全部员工档案（含内置标记）、4 项超时、4 类 Agent 权限、护栏状态、遗留字段与旧项目配置警告。
- `weeco config init`：支持 `--force`；传入 `--project` 时明确报错并说明配置已收归全局。

### 3.2 本地服务包划分（`internal/configui`）
保持职责隔离，拆为清晰小文件：
- `internal/configui/server.go`：HTTP 路由注册、token 生成与鉴权中间件、同源校验、空闲计时器与优雅关闭。
- `internal/configui/handlers.go`：各 `/api/*` JSON 处理器、配置/技能读写、旧项目配置读取导入。
- `internal/configui/discover.go`：四类 Agent CLI（`claude`/`codex`/`pi`/`omp`）与 `herdr` 的并发只读探测与本地模型清单读取。
- `internal/configui/envinfo.go`：路径环境变量解析、`installed.json` 状态读取、旧 slash 命令 `weeco.md` 冲突检测。
- `internal/configui/web/`（`//go:embed web/*`）：`index.html`、`styles.css`、`app.js`。

### 3.3 本地安全机制
1. **一次性 Token + HttpOnly Cookie**：启动时使用 `crypto/rand` 生成 16 字节随机 hex token。首次打开 `GET /?token=<token>` 校验通过后写入 `weeco_ui_token=<token>; Path=/; HttpOnly; SameSite=Strict` Cookie 并 `302` 重定向至 `/`，避免 token 留在浏览器地址栏或 Referer。
2. **API 鉴权与防 CSRF**：
   - 所有 `/api/*` 校验 Cookie 或 `X-Weeco-Token` 头，使用 `subtle.ConstantTimeCompare` 比对。
   - 所有写请求（`POST`）校验 `Origin`（若存在必须精确等于 `http://127.0.0.1:<port>`）且 `Content-Type` 为 `application/json`。
   - 仅监听 `127.0.0.1`，不对外网暴露。

### 3.4 HTTP API 契约

| 方法与路径 | 用途 | 请求体 | 响应要点 |
| --- | --- | --- | --- |
| `GET /` & `/assets/*` | 提供嵌入式页面与静态资源 | 无 | HTML / CSS / JS |
| `GET /api/state` | 读取完整配置、技能与环境快照（快路径，不等待 CLI 探测） | 无 | `{ version, config_path, config_exists, config_error, config_raw, config, defaults, describe, formatted_json, legacy_fields, ignored_project_config, skills, env }` |
| `GET /api/discovery` | 探测 `herdr` 与 4 类 Agent CLI 版本与本地模型清单（支持 `?refresh=1` 绕过缓存） | 无 | `{ updated_at, herdr, agents: { claude, codex, pi, omp } }` |
| `POST /api/preview` | 实时校验前端草稿并生成等价 `config check` 摘要和格式化 JSON | `{ config }` | `{ valid, errors: [{ path, message }], describe, formatted_json }` |
| `POST /api/save` | 校验并原子保存配置与修改过的技能文件 | `{ config, skills: { skill?: string, member?: string } }` | 校验失败返回 `400` + 字段级错误列表（不写任何文件）；成功返回 `200` + 最新 `state` |
| `POST /api/import-project` | 读取启动目录的旧 `.weeco/config.json` 并合并成建议草稿（不写盘） | 无 | `{ path, config, warnings }` |
| `POST /api/heartbeat` | 刷新空闲退出计时器 | `{}` | `{ ok: true }` |
| `POST /api/shutdown` | 用户主动结束本地配置服务 | `{}` | `{ ok: true }` 后异步关闭服务 |

### 3.5 四类 Agent CLI 本地模型探测（`discover.go`）
与 `better-herder-ui` 的 `localModels` 逻辑对齐，纯 Go 实现，**只读声明与模型目录，不读取任何鉴权凭据文件**：
- **子进程隔离环境**：仅保留基础路径与区域变量（`PATH`、`HOME`、`TMPDIR`、`TMP`、`TEMP`、`LANG`、`LC_ALL`、`LC_CTYPE`、Windows 基础变量、`PI_*`），不透传宿主进程里的 provider token 环境变量。
- **并发与超时**：4 个 Agent 与 `herdr` 并发 goroutine 探测；`--version`/`--help` 超时 6s；模型清单最大保留 500 条，正则校验模型 ID（`^[\w][\w./:+-]{0,255}(?:\[[\w]+\])?$`，过滤 URL）。
- **探测来源**：
  - **Claude**：读取 `<CLAUDE_CONFIG_DIR 或 ~/.claude>/settings.json` 的 `modelPicker.options`，置顶当前 `ANTHROPIC_MODEL` 或 `settings.model`；若无 picker，回退解析 `claude --help` 中 `--model` 的别名列表。
  - **Codex**：优先执行 `codex debug models`（超时 8s，筛选 `visibility == "list"` 按 `priority` 排序）；失败回退 `<CODEX_HOME 或 ~/.codex>/models_cache.json`；置顶 `<CODEX_HOME 或 ~/.codex>/config.toml` 根级 `model = ...`。
  - **OMP**：执行 `omp models --json --no-extensions`（超时 15s，失败后隔 500ms 重试 1 次，筛选 `kind == "" || kind == "chat"`）；置顶 `<PI_CODING_AGENT_DIR 或 ~/.omp/agent>/config.yml` 的 `modelRoles.default`。
  - **Pi**：执行 `pi --offline --no-extensions --no-mcp --no-context-files --list-models`（超时 5s，附带 `PI_OFFLINE=1`），解析表格 `<provider> <id>`；置顶 `<PI_CODING_AGENT_DIR 或 ~/.pi/agent>/settings.json` 的 `defaultProvider/defaultModel`。
  - **Herdr**：执行 `herdr --version` 检查安装状态与版本。
- **降级策略**：任一 CLI 未安装或探测失败，模型下拉保留 `CLI 默认`（空字符串）并支持直接输入任意自定义模型 ID；同时在环境诊断卡片中显示清晰失败原因。

---

## 4. 新版配置页信息架构与交互设计

### 4.1 相比旧版原型的核心重设计改进
1. **去掉挤压式左侧预览栏**：原版左侧同时挤下导航与 JSON 预览，导致主内容区局促且 JSON 难读。新版改为**窄左目录（208px，仅分组跳转与状态标）+ 宽敞单列主内容（最大 880px）+ 右侧按需抽屉（460px）**查看 `config.json` 与 `weeco config check` 实时摘要。
2. **首屏全局速览条**：打开页面第一眼即可看清“默认等级与主模型 / 自定义员工 / 护栏开关 / 本机 CLI 就绪度”，不必翻完整页才心里有数。
3. **每项配置“白话三要素”**：每个设置项统一呈现「中文标题 + `config.json` 字段名等宽小标 + 一句白话解释（说明在什么命令、什么时机生效）」，对可能引发阻塞或安全风险的选项提供行内温和警示。
4. **显式保存工作流**：修改先进入草稿，清晰标识变动项和变更总数，通过「保存生效 (`⌘S/Ctrl+S`)」原子落盘，支持「放弃修改」和单分组「恢复默认」，避免编辑半成品影响正在执行的 `weeco start`。

### 4.2 页面骨架布局

```text
+---------------------------------------------------------------------------------+
| [W] weeco 配置 v0.12.2  |  ~/.weeco/config.json [复制]    [明/暗] [JSON/摘要]   |
|                         |           [● 3 项未保存]  [放弃修改]  [保存生效 ⌘S]   |
+---------------------------------------------------------------------------------+
|  左侧固定目录 (208px)   |  主内容区（单列居中，最大 880px，所有配置直接平铺）    |
|                         |                                                       |
|  · 配置速览             |  [异常提示横幅（条件显示：损坏JSON / 旧项目配置提示）] |
|  · 团队等级     4 级 ●  |  [首屏配置速览条：默认等级 | 自定义员工 | 护栏 | CLI] |
|  · 自定义员工    3 位    |                                                       |
|  · 运行超时             |  ── 1. 团队等级与默认等级 ─────────── [恢复默认] ──   |
|  · 权限与护栏           |     默认等级分段选择 + 4 张等级候选链卡片             |
|  · SKILL.md     158行   |                                                       |
|  · member-prompt 15行   |  ── 2. 自定义员工 ─────────── [内置恢复默认] [+新建] ─ |
|  · 环境与诊断           |     每员工一卡：名称/别名/Agent/模型/强度/职责说明     |
|                         |     画师、审计员为内置项，可改不可删                   |
|                         |                                                       |
|                         |  ── 3. 运行超时 ───────────────────── [恢复默认] ──   |
|                         |     2×2 卡片网格（启动/投递/等待/Herdr 命令超时）     |
|                         |                                                       |
|                         |  ── 4. 权限与安全护栏 ─────────────── [恢复默认] ──   |
|                         |     破坏性命令护栏总开关 + 规则清单                   |
|                         |     2×2 网格（Claude / Codex / Pi / OMP 权限）        |
|                         |                                                       |
|                         |  ── 5. 技能与成员提示词 ───────────────────────────   |
|                         |     SKILL.md 编辑器（源码/预览/展开/恢复内置默认）    |
|                         |     member-prompt.md 编辑器（同上）                   |
|                         |                                                       |
|                         |  ── 6. 环境与内置约束（只读）──────────────────────   |
|                         |     本机 CLI 探测详情 + 安装路径/环境变量 + 固定协议  |
+-------------------------+-------------------------------------------------------+
                                                (点击顶栏按钮滑出右侧 460px 抽屉：
                                                 Tab 1: 生效摘要 (config check)
                                                 Tab 2: config.json 语法高亮 + 复制)
```

### 4.3 各分组交互细则
1. **团队等级与默认等级**：
   - 顶部提供默认等级分段选择（`senior` / `mid` / `junior` / `temp`），在对应等级卡片标题旁同步亮起「默认」标签。
   - 每张等级卡片内展示有序候选行：`[顺序徽标：主选/备选N]` `[Agent 彩色选择器]` `[可搜索/可手输自定义 ID 的模型选择器]` `[思考强度：低/中/高/不指定]` `[上移/下移/拖拽/删除]`。
   - 模型选择器支持：未探测完成前立即显示「CLI 默认」和微小加载态，不阻塞编辑；探测完成后展示带搜索过滤的本地模型清单；输入任意非预设 ID 时直接提示「回车使用自定义模型 ID」。
   - 每个等级至少保留 1 条候选（仅剩 1 条时禁用删除按钮并提示原因）。
2. **自定义员工**：
   - 每名员工一张卡片，直接展示并可编辑：名称（自定义为输入框，内置为只读文本）、别名 `key`、Agent、模型、思考强度、职责说明（单行，写入成员提示词）。
   - 内置员工（`artist` 画师、`auditor` 审计员）名称与别名锁定，删除按钮显示「内置不可删」并禁用；其余字段可编辑。
   - 「+ 新建员工」立即插入一张待编辑卡片并聚焦名称输入，默认别名 `staffN`（自动避让重复）；别名实时校验格式、保留名、与内置/他人重复，名称实时校验非空与唯一。
   - 删除为两步确认（点击后按钮变红显示「确认删除？」，再次点击才删除）；「内置员工恢复默认」只重置画师/审计员，保留自定义员工。
   - 卡片顶部标注「内置 / 自定义」与「未保存」，与左目录的未保存圆点、顶栏计数联动。
3. **运行超时**：
   - 4 项数字输入（单位 `s`），附带最小值/最大值即时校验、默认值标注与单项/整组恢复默认。
4. **权限与安全护栏**：
   - 护栏开关下方以紧凑标签列出被拦截的命令范围（`sudo`、目录外 `rm`/`find -delete`/`git` 破坏命令/`dd`/`chmod`/`chown`/`mv`/`cp`/重定向）。关闭时展示高可见度风险提示条。
   - 针对容易引发成员启动阻塞或通信中断的组合给出行内提示：
     - Claude 模式非 `bypassPermissions` 或关闭 `skip_dangerous_prompt` / `trust_workspace` → 提示可能导致成员停在审批或目录信任弹窗。
     - Codex 关闭 `network_access` → 提示成员将无法通过 Herdr socket 调用 `weeco report`/`weeco send`；审批设为 `on-request` → 提示可能触发交互审批阻塞。
     - OMP `approval_mode` 非 `yolo` → 提示工具调用可能等待手动审批。
5. **技能与成员提示词**：
   - `SKILL.md` 与 `member-prompt.md` 均直接展开在首页，支持源码（带行号、Tab 缩进）与 Markdown 预览切换、一键展开/收起高度、一键复制磁盘路径、与内嵌默认比对的「已自定义」徽标、两步确认的「恢复内置默认」。
   - 标题副文注明：`SKILL.md` 供 `/weeco` 负责人直接读取，`member-prompt.md` 由 `weeco start` 读取；升级 `weeco install` 默认保留手改内容。
6. **环境与内置约束（只读）**：
   - 本机 CLI 状态表（`herdr`、`claude`、`codex`、`pi`、`omp`）：版本、可执行状态、已探测模型数、异常原因、「重新探测」按钮。
   - 路径与环境变量表（`WEECO_HOME`、`WEECO_BIN_DIR`、`WEECO_SKILL_DIR`、`WEECO_COMMAND_DIR`、`CLAUDE_CONFIG_DIR`）：实际解析路径、来源徽标（环境变量 / 默认值）、一键复制；下方显示 `installed.json` 版本/安装时间与旧 `weeco.md` 冲突检测状态。
   - 内部固定约束卡片：简明列出不可修改的协议约束（成员别名规则、保留名 `lead`、固定 4 个等级键）。

### 4.4 显式保存、草稿追踪与异常兜底
1. **草稿差异追踪**：前端维护 `savedState`（磁盘已保存快照）与 `draftState`（当前编辑状态），逐分组计算修改计数，更新顶栏「N 项未保存更改」与左目录分组上的修改标记点。
2. **保存流程**：点击「保存生效」或按 `⌘S/Ctrl+S` → `POST /api/save` → 服务端校验并原子写入 → 成功则刷新 `savedState`、清零变更计数并展示轻量 Toast；失败则保留草稿并把字段级错误精准标红定位到对应输入框。
3. **离开拦截**：存在未保存改动时注册 `beforeunload` 提醒；点击「放弃修改」弹窗确认或两步确认后恢复至 `savedState`。
4. **损坏 `config.json` 兜底与空白初始化**：
   - 当 `~/.weeco/config.json` 尚不存在时（`config_exists: false`、`config_error: ""`），首页正常加载内置默认配置并提示“当前使用内置默认，尚未生成配置文件”，用户点击「保存生效」即可原子创建文件。
   - 当 `/api/state` 返回 `config_error` 非空时，首页顶部展示醒目错误横幅（列出原始错误原因 + 可折叠查看损坏的原始 JSON 文本）；
   - 页面不自动覆写原文件，禁用保存按钮，直到用户点击「加载内置默认以修复」或手动修改后点击「覆盖保存修复」。
5. **独立原型预览模式**：同步更新 `docs/prototypes/config-ui/index.html` 与新版设计对齐，直接双击打开时自动运行离线演示数据（支持体验完整布局、草稿变更、抽屉预览、验证警示与明暗主题），无报错。

---

## 5. 测试与验证计划

严格落实配置与实现闭环，覆盖 4 层验证：
1. **`internal/config` 单元测试**：
   - `Builtin()` 全字段默认值正确；
   - 省略 `bool`/`int` 字段不误变 `false`/`0`，显式传 `false` 生效，显式传越界超时或非法枚举报错；
   - 5 个 v0.11 遗留字段继续兼容并记录警告；
   - 单一全局读取与 `IgnoredProjectConfig` 检测（并同步迁移现有 `config_test.go`、`start_level_test.go` 中依赖项目级配置的用例为全局配置，补充忽略旧项目配置并输出警告的专项测试）；
   - `employees`：内置画师/审计员可省略并由默认补回、内置键不可删除、自定义员工别名格式与保留名校验、别名/名称重复报错、职责说明往返无损；
   - `SaveFile` 校验失败不写盘、成功原子写入且可被 `Load` 无损回读；
   - `Describe()` 输出包含全部 6 组有效配置与警告信息。
2. **`internal/commands` 单元测试**：
   - `weeco start` 使用配置的 `default_level`、`employees`（内置画师/审计员与自定义员工、按 key/label 匹配、`--replace` 比对、拒绝 `--level`/`--model`、职责说明注入）、`timeouts.start_ready_s`、`timeouts.send_confirm_s`、`permissions.*`（所有 4 个 Agent 原生参数与 settings）、`guard.enabled=false` 时不注入 hook/extension；
   - `weeco start` 优先读取 `<WEECO_SKILL_DIR>/weeco/member-prompt.md`，缺失时回退内嵌，空文件报错；
   - `weeco send` 读取 `timeouts.send_confirm_s`；`weeco status --wait` 读取 `timeouts.status_wait_s`；`herdr` 使用 `timeouts.herdr_cmd_s`；
   - `weeco install` 写入 `skill_hashes`，二次升级遇到用户手改技能文件时保留修改且退出码为 0，`--force` 时覆盖并更新哈希；
   - `weeco config init --project` 返回明确停用错误；`weeco config check` 展示旧项目配置警告。
3. **`internal/configui` 单元测试**：
   - 鉴权（无 token 拒访、token 换 Cookie、`Origin` 跨站拒绝）；
   - `/api/state`（正常、无配置文件、损坏 JSON 兜底、旧项目配置检测）；
   - `/api/preview` 与 `/api/save`（正常写入、字段校验失败拒绝写入且不破坏原文件）；
   - `/api/import-project` 读取并合并旧项目配置；
   - 四类 CLI 本地模型解析器（Claude `modelPicker`/help 别名、Codex catalog/cache/toml、OMP JSON/config.yml、Pi 表格/settings.json）使用纯临时目录/fixture 覆盖，不依赖本机真实环境。
4. **整库质量与端到端验证**：
   - `go test -race ./...`、`go vet ./...`、`make build` 全通过；
   - 启动真实 `weeco config ui`，在浏览器中验证页面渲染、明暗主题、抽屉预览、模型搜索/自定义输入、显式保存、刷新持久化与 `weeco config check` 一致性。
