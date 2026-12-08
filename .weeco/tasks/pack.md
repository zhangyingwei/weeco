# Task: 构建、内嵌资源与跨平台打包

## 目标

让 `desktop/` 的 MyGo APP 能按平台打包，并把对应平台的 weeco CLI 与技能文件作为资源注入；完成 macOS/Windows/Linux 构建脚本、版本一致性检查和 Windows 10.222.0.11 验证。

## 等级

mid。边界清晰的构建工程，但涉及跨平台和 Windows 远程验证。

## 边界

负责：

- 根 `Makefile` 的 desktop 目标；`scripts/` 下的构建脚本（sh/ps1）。
- `desktop/resources/weeco/` 与 `desktop/resources/skills/weeco/` 的生成规则（产物可 gitignore）。
- 版本注入：App 版本、CLI 版本、技能版本一致性。
- MyGo 打包配置的构建部分（与 App 成员协调 `desktop/mygo.json`；App 拥有文件内容，Pack 不随意改 UI 配置）。
- GitHub Actions / CI 草案（可选，但至少给出可复现命令）。
- Windows 10.222.0.11 验证：构建、启动、junction/PATH 冒烟；需要 SSH 信息时向负责人报告，不猜凭据。

不负责：

- UI 页面/主题/交互（App）。
- 检测/链接/配置逻辑（Core/Install）。
- Herdr/Agent 安装、系统级 PATH 修改策略（由架构文档约束，App 实现需与负责人确认）。

## 原始材料

- `docs/desktop-app/architecture.md`
- MyGo 文档：构建与分发、自动更新、配置、资源路径
- 本机 MyGo 冒烟结果：`/tmp/mygo-smoke` 已成功 `go tool mygo build`，产出 9.8MB app + DMG

## 交付物

1. `make desktop-dev`、`make desktop-build`、`make desktop-dist`（或等价脚本）：
   - 先构建根模块 `weeco` 目标平台二进制；
   - 复制到 `desktop/resources/weeco/`；
   - 复制 `internal/assets/files/skills/weeco/*` 到 `desktop/resources/skills/weeco/`；
   - 写入版本元数据；
   - 调 `go tool mygo build`。
2. 目标平台矩阵：darwin/universal、windows/amd64、windows/arm64、linux/amd64、linux/arm64；每平台资源不能串台。
3. 版本一致性检查：App/CLI/技能版本或哈希不一致时构建失败。
4. Windows 验证：
   - 通过 SSH/远程执行在 10.222.0.11 构建或运行安装包；
   - 验证 App 启动、首次安装到 `%LOCALAPPDATA%\\Weeco\\bin`、junction 链接、PATH 可见性；
   - 记录实际命令、结果、未验证项。拿不到凭据就明确阻塞，不伪造。
5. Linux：至少交叉编译；如环境允许，在容器/Xvfb 做启动冒烟并记录依赖（GTK4/OpenGL）。
6. MyGo updater 配置草案：签名密钥占位、`desktop-v` 标签前缀、GitHub release 流程；不要在仓库提交私钥。
7. README/构建文档：开发、打包、签名、更新、已知依赖。

## 依赖

- App 提供可构建的 `desktop/` 骨架和 `mygo.json`。
- Core/Install 完成后才能做真实端到端安装验证；先做构建脚本骨架。

## 执行上限

完整交付构建与打包；不扩展 UI 功能，不做自动发布到生产环境。

## 核验标准

- 在 macOS 实际执行构建，贴产物路径与大小。
- Windows 远程验证有实际输出；没有访问条件就报告阻塞。
- 构建脚本重复执行结果一致；资源版本不串台。
- 不提交签名私钥、令牌或用户凭据。
