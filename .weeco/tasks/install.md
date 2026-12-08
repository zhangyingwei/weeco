# Task: 唯一安装、技能源与 Agent 链接

## 目标

实现 `internal/skills`：把 App 内置的 weeco 安装为唯一一份，释放唯一技能源，并在 Claude/Codex/Pi/OMP 目录创建/移除链接；提供 CLI `weeco skill ...` 和完整测试。

## 等级

senior。涉及跨平台链接、Windows junction、冲突/迁移、文件系统边界。

## 边界

负责：

- `internal/skills/`：路径、AssetSource、Install、Detect、Link、Unlink、DetectAll、DetectDuplicates。
- `internal/commands/skill.go`：`status/link/unlink`，支持 `--json`。
- 根模块 `internal/commands/root.go` 中 `skill` 分发由 Core 成员加入；若尚未加入，先只实现 `cmdSkill`，不要改 root.go。
- 对应测试与 fixture。
- 必要时新增 `internal/sysutil` 的原子写/链接辅助，但先检查已有实现，避免重复。

不负责：

- Herdr/Agent 检测（Core）。
- MyGo APP（App 成员）。
- 修改 Agent 的全局权限、安装 Agent CLI、执行 Herdr 命令。
- 权限/超时/employees 配置。

## 原始材料

- `docs/desktop-app/architecture.md`
- `internal/commands/install.go`（现有复制安装逻辑，可复用 manifest/冲突处理思路）
- `internal/store/paths.go`、`internal/sysutil/`
- 本机目录事实：
  - Claude `~/.claude/skills/`
  - Codex `~/.codex/skills/`（已有 symlink 先例）
  - Pi `~/.pi/agent/skills/`（已有 symlink 先例）
  - OMP 从 `.agent/skills` 与 `.agents/skills` 发现（用户 home 为 `~/.agents/skills`）

## 交付物

1. 规范路径：
   - 二进制：`~/.weeco/bin/weeco`（Windows `weeco.exe`）
   - 技能源：`~/.weeco/skills/weeco/{SKILL.md,member-prompt.md}`
   - 安装元数据：`~/.weeco/install.json`（版本、技能哈希、安装时间）
   - PATH shim：macOS/Linux `~/.local/bin/weeco`；Windows 目标目录 `%LOCALAPPDATA%\\Weeco\\bin`
2. `AssetSource` 接口 + `Install`：原子写、可执行位、技能源版本/哈希、旧版本备份/回滚信息；不直接依赖 MyGo。
3. 链接适配器：
   - Claude `~/.claude/skills/weeco`
   - Codex `~/.codex/skills/weeco`
   - Pi `~/.pi/agent/skills/weeco`
   - OMP `~/.agents/skills/weeco`
4. 状态：unlinked/linked/broken/foreign/conflict/copy/source_missing/source_stale；`Managed` 只对指向唯一源的链接为 true。
5. 应用/移除：
   - 真实目录冲突：先备份，再询问；不静默覆盖。
   - 只删除 Weeco 管理的链接；foreign/真实目录不动。
   - Windows：优先目录 junction；失败降级复制并标记 `copy`。
   - 操作后提示需要重启 Agent 才生效；不声称验证了 Agent 加载。
6. 重复检测：PATH 上多个 weeco、旧 `~/.claude/skills/weeco` 真实目录、其他 Agent 的旧副本；只报告，不自动删除未知文件。
7. CLI：`weeco skill status --json`、`link --agent X --json`、`unlink --agent X --json`；错误也返回 JSON。
8. 测试：
   - 临时 HOME 下 link/unlink/status 全状态。
   - broken/foreign/conflict/copy/source stale。
   - Windows 构建至少能编译；junction 逻辑用 build tag 隔离，能在 Windows 机器上跑测试。
   - `go test ./...`、`go vet ./...`。

## 依赖

- Core 的 `internal/desktop` 会 import 本包的 `Status`；先交付 `types.go` + `Detect/Link/Unlink`，再补安装器细节。
- App 成员会消费 `Status` 和 CLI JSON。

## 执行上限

完整交付上述范围；不要扩展到 UI、Herdr 检测、Agent 安装/登录或系统级 PATH 修改（Windows PATH 注册留给 App/Pack 任务）。

## 核验标准

- 实际创建临时 HOME，验证四类链接与冲突/副本状态；贴命令与结果。
- Windows 相关逻辑至少交叉编译通过；若 10.222.0.11 可用，跑一次 junction 测试并记录。
- `go test ./...`、`go vet ./...` 通过。
- 不修改 `internal/desktop` 或 `desktop/` 的文件。
