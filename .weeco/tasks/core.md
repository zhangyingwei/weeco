# Task: Core runtime、检测与 CLI JSON

## 目标

在根模块实现 v1 的纯 Go 核心：全局唯一配置、Herdr/Agent 检测、稳定 JSON 报告。交付后，桌面 APP 和 CLI 都调用同一套逻辑。

## 等级

senior。涉及 runtime 行为变更、跨平台进程探测、配置迁移和对外 JSON 契约。

## 边界

负责：

- `internal/config/`：全局唯一加载、忽略项目配置并警告、原子保存、备份、项目配置迁移。
- `internal/desktop/`：报告类型、Herdr 检测、Agent 检测、配置视图；不依赖 MyGo。
- `internal/commands/root.go`：加入 `doctor`、`agents`、`config show`、`skill` 分发。
- `internal/commands/doctor.go`、`agents.go`、`config_show.go`：JSON 输出。
- 对应测试与 fixture。
- README / 快速开始中与全局配置、JSON 命令相关的说明。

不负责：

- `internal/skills/`（另一名成员负责安装与链接）。
- `desktop/`（MyGo APP，另一名成员负责）。
- 修改 Herdr、Agent CLI、系统 PATH。
- 权限、超时、专业员工等未接线配置。

## 原始材料

- `docs/desktop-app/architecture.md`（本任务契约）
- 当前 `internal/config/config.go`、`internal/commands/config.go`、`internal/commands/start.go`
- 本机 `herdr status --json`、`herdr integration status`、`herdr api snapshot` 真实输出

## 交付物

1. `config.Load(projectDir)` 只读全局；`Config.IgnoredProjectConfig` 记录被忽略的项目配置；`config init --project` 明确报错；`config check` 与 `start` 输出一次性警告。
2. `config.SaveGlobal`：校验后原子写，写前备份为 `config.json.bak`（或带时间戳），失败不破坏原文件。
3. `config.MigrateProject(path)`：读取旧项目配置，合并到全局 levels；不删除旧文件。
4. `internal/desktop`：
   - `Detect(ctx)` 汇总 Herdr、Agent、配置。
   - `DetectHerdr` 解析 `herdr status --json`、`herdr integration status`、`herdr api snapshot`；每项有 severity/finding/actions。
   - `DetectAgents` 通过登录 shell PATH 探测 Claude/Codex/Pi/OMP，读版本；登录状态未知就不要猜。
   - 解析失败显示 unknown/warning，不能显示正常。
   - 支持测试注入 command runner 和 HOME，避免测试真的调用 herdr。
5. CLI：
   - `weeco doctor --json`
   - `weeco agents --json`
   - `weeco config show --json`
   - JSON 含 schema_version；错误也返回 JSON。
6. 测试：
   - `herdr status --json` 正常/服务未运行/协议不兼容/fixture。
   - `herdr integration status` current/outdated/not_installed/解析失败。
   - Agent PATH 探测（假脚本）、版本解析、未知登录状态。
   - 项目配置忽略 + 警告、迁移、保存备份、损坏配置。
   - `go test ./...` 和 `go vet ./...` 通过（Go 1.24 兼容）。

## 依赖

- `internal/skills` 由另一成员提供；`Report.Skills` 可以先接一个接口或空切片，最终合并。
- `desktop/` 由另一成员消费；JSON 字段保持稳定。

## 执行上限

完整交付上述范围；不要扩展到 UI、权限、超时、employees 或 Herdr 自动安装。

## 核验标准

- 实际运行 `go test ./...`、`go vet ./...`，输出贴报告。
- 用真实 `herdr status --json` 跑一次 `weeco doctor --json`，确认字段与状态合理；不能把未验证项写成正常。
- 提供一个 fixture 覆盖 `herdr integration status` 文本解析。
- 不修改 `internal/skills` 或 `desktop/` 的文件。
