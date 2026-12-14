# Weeco App 构建与打包

本文说明 `desktop/` 的 MyGo App 如何构建、注入资源、签名和发布。App 的实现与 UI 见 [architecture.md](architecture.md)。

## 1. 工具链

| 用途 | 版本 | 说明 |
|---|---|---|
| 根模块 `weeco` CLI | Go 1.24+ | `go.mod` 保持 `go 1.24` |
| `desktop/` App | Go 1.27.3+ | 本机 `~/sdk/go1.27.3/bin/go`；CI 用 1.27.3 |
| MyGo | `v1.0.0-beta.9` | `desktop/go.mod` 的 tool 依赖：`go tool mygo` |
| NSIS（可选） | 3.x | 只在 Windows 上自动下载；macOS/Linux 交叉编译 Windows 安装包时需 `makensis` |

根模块和桌面模块是不同 Go 版本，不要用根模块的 `go` 覆盖桌面模块的 `go tool mygo`。`scripts/desktop-build.sh` 默认用 `~/sdk/go1.27.3/bin/go`（存在时），可用 `DESKTOP_GO` 覆盖；根 CLI 用 `GO`（默认 `go`）。

## 2. 命令

```bash
make desktop-check     # 版本一致性、资源完整性、私钥扫描；不构建（新检出先跑 stage/build）
make desktop-stage     # 只构建并放置本机平台的 CLI、技能与版本元数据
make desktop-dev       # stage + go tool mygo dev
make desktop-build     # stage + 本机平台 go tool mygo build + 产物核验
make desktop-dist      # 全平台矩阵构建 + 产物核验
make desktop-verify    # 核验 desktop/build 里的已有产物
make desktop-clean     # 删除构建产物与生成的资源
```

等价的直接入口：

```bash
scripts/desktop-build.sh stage|check|dev|build|dist|verify [platform]
scripts/desktop-build.ps1 stage|check|dev|build|dist|verify   # PowerShell（Windows）
```

环境变量：

- `GO`：根模块与打包工具的 `go` 命令。
- `DESKTOP_GO`：桌面模块的 `go`（1.27.3+）。
- `MYGO_BUILD_FLAGS`：追加给 `mygo build` 的参数，例如没有 NSIS 时的 `-skip-installer`。
- `DESKTOPPACK_GOOS` / `DESKTOPPACK_GOARCH`：覆盖“本机平台”，用于在 CI 里模拟目标。

## 3. 资源布局与平台隔离

`desktop/resources/` 是 MyGo 的 `PathResources`。打包脚本只放生成物：

```text
desktop/resources/
  version.json                    # App/CLI/技能版本与技能哈希
  skills/weeco/SKILL.md           # 与 internal/assets/files/skills/weeco 逐字节一致
  skills/weeco/member-prompt.md
  skills/weeco/weeco-docs.md
  skills/weeco/weeco-gc.md
  darwin-arm64/cli/weeco/weeco
  darwin-amd64/cli/weeco/weeco
  windows-amd64/cli/weeco/weeco.exe
  windows-arm64/cli/weeco/weeco.exe
  linux-amd64/cli/weeco/weeco
  linux-arm64/cli/weeco/weeco
```

MyGo 的规则：`resources/<goos>-<goarch>/` 只进入该平台的 App，其中的内容被提升到资源根目录。因此运行时 App 只看到：

```text
<PathResources>/version.json
<PathResources>/skills/weeco/{SKILL.md,member-prompt.md,weeco-docs.md,weeco-gc.md}
<PathResources>/cli/weeco/weeco    # Windows 为 weeco.exe
```

`darwin/universal` 由 `darwin-arm64` 与 `darwin-amd64` 合并，MyGo 会把两个 CLI 用 lipo 合并成一个 universal 二进制。CLI 放在 `cli/weeco/` 而不是 `weeco/`：Linux 的 App 可执行文件本身叫 `weeco`，资源顶层的 `weeco/` 会与它冲突（`mygo build` 报 resource would replace the app's own weeco）。**不要**在 `resources/` 根目录放 `weeco/`：那会进入所有平台；`check` 会直接失败。平台目录必须用 `goos-goarch`，`macos-*`、`win-*`、`x64` 之类的别名会让 MyGo 报错或发到所有平台，`check` 也会拒绝。

技能目录是各平台共享的；它没有平台相关内容，所以 universal 合并不会冲突。

### 运行时契约

App 侧读取顺序固定：

1. `version.json`：`schema`、`appVersion`、`cliVersion`、`skillsVersion`、`skillsHash`。
2. `cli/weeco/weeco[.exe]`：安装到 `~/.weeco/bin` 的唯一 CLI。
3. `skills/weeco/*`：安装到 `~/.weeco/skills/weeco` 的唯一技能源。

`version.json` 示例：

```json
{
  "schema": 1,
  "appVersion": "1.1.3",
  "cliVersion": "0.13.3",
  "skillsVersion": "0.13.3",
  "skillsHash": "<构建时计算的 64 位十六进制>"
}
```

## 4. 版本模型与一致性检查

三个版本来源不同，**不要求数值相同**：

| 名称 | 来源 | 当前值 |
|---|---|---|
| App 版本 | `desktop/mygo.json` 的 `version` | `1.1.3`（App v1） |
| CLI 版本 | 仓库根 `VERSION` 文件；同时必须等于 `internal/commands/root.go` 的默认 `Version` | `0.13.3` |
| 技能版本 | 随 CLI 同一次提交发布，取 CLI 版本 | `0.13.3` |
| 技能哈希 | `SKILL.md` + `member-prompt.md` + `weeco-docs.md` + `weeco-gc.md` 的确定性 SHA-256 | 构建时计算 |

独立 CLI release 不再是产品入口：CLI 与技能随 App 发布，`desktop-v*` release 是唯一的用户安装/升级渠道；`VERSION` 仍用于 App 内置 CLI 的版本标识。

`desktoppack check` 在以下任一情况失败：

- `VERSION` 与 `internal/commands/root.go` 的默认 `Version` 不一致（避免桌面端直接 import 时显示旧版本）。
- `version.json` 的 `appVersion` 与 `mygo.json` 不一致，或 `cliVersion`/`skillsVersion` 与 `VERSION` 不一致。
- 暂存技能与 `internal/assets/files/skills/weeco/` 不是逐字节相同，或技能哈希不符。
- 平台目录里的 CLI 与其 `.pack` 侧车记录的哈希/大小/平台不一致。
- 平台目录里的 CLI 的 Go build info 不是该 `GOOS/GOARCH`（防止串台）。
- `resourcesExclude` 会排除 `weeco` 或 `skills`。
- 仓库内出现私钥文件或私钥内容（`*.key`、`*.pfx`、`*.p12`、`*.pem`、`id_rsa` 等）。

技能哈希算法（便于其他工具复现）：按 `SKILL.md`、`member-prompt.md`、`weeco-docs.md`、`weeco-gc.md` 排序，对每个文件写入一行 `<name> <size>\n`，再写入文件字节，全部送入 SHA-256。实现见 `scripts/desktoppack/main.go` 的 `hashSkills`。

`VERSION` 是 CLI 发布的唯一来源：`Makefile`、`desktoppack` 和 CI 都读它；修改版本时同时改 `internal/commands/root.go` 的默认值。App 版本升级只改 `desktop/mygo.json`。

## 5. 平台矩阵与产物

`make desktop-dist` 一条命令完成暂存与构建：

```text
go tool mygo build -platform darwin/universal,windows/amd64,windows/arm64,linux/amd64,linux/arm64
```

| 平台 | 产物（`desktop/build/<target>/`） | 说明 |
|---|---|---|
| `darwin/universal` | `Weeco.app`、`weeco-1.1.3.dmg` | 需要 macOS 做签名与 DMG；未配置签名时 ad hoc |
| `windows/amd64` | `Weeco.exe` + 资源、`weeco-setup-1.1.3-amd64.exe` | 安装包需要 NSIS；macOS 上无 NSIS 时只出绿色版 |
| `windows/arm64` | 同上 | 同上 |
| `linux/amd64` | `weeco` + 资源、`.tar.gz`（含 App 安装脚本）、`.deb`、`.rpm`、PKGBUILD | `linux.webview=false`，只依赖 GTK4 |
| `linux/arm64` | 同上 | 交叉编译；未做真机启动 |

`verify` 会逐个检查：App 里的 `version.json` 与暂存一致、技能逐字节一致、CLI 哈希等于暂存产物、Go build info 的 `GOOS/GOARCH` 与目录一致；`darwin/universal` 额外要求 arm64 与 amd64 两个 slice。Windows installer 与 Linux 包的内容来自同一具名暂存目录，不由本工具解包核验。

## 6. 签名与公证

macOS：

- 本机开发/验证默认 ad hoc 签名（`macos.signingIdentity` 留空，MyGo 用 `-`）。Gatekeeper 在其他机器上会拦截。
- 发布时在 `mygo.json` 设置 `macos.signingIdentity`（Developer ID Application）与 `macos.notarize`，或 CI 用 `-sign`/`macos.signCommand`（非 macOS 上可用 `rcodesign`）。
- 资源里的 CLI 由 MyGo 随 App 一起签名；universal CLI 先 lipo 再签名。

Windows：

- 未配置 `windows.certificate`/`windows.signCommand` 时产物未签名，SmartScreen 会警告。
- 证书口令只从环境变量 `MYGO_WINDOWS_CERTIFICATE_PASSWORD` 读取；`.pfx` 不入库。
- 在 macOS/Linux 交叉签名需要 `osslsigncode`。

Linux：包不做代码签名；如需仓库签名，由发布流程在包生成后处理。

### Windows PATH

- shim 固定在 `%LOCALAPPDATA%\Weeco\bin`，与 App 的安装目录一致；App 安装器和 `weeco install` 都安装到此处。
- App 安装器调用 `weeco install` 时不传 `--bin-dir`，默认目录就是上者；`WEECO_BIN_DIR` 只作为显式覆盖。
- App 首次启动的 `ensureInstall` 和 `weeco install` 会把默认 shim 目录追加到当前用户 Path（`HKCU\Environment\Path`）：只追加、不删除，保留 REG_SZ/REG_EXPAND_SZ 类型，广播 `WM_SETTINGCHANGE`，并同步当前进程 PATH，使重检立即生效。
- NSIS 安装器通过 `windows.installerInclude: installer.nsh` 在 `customInstall` 运行内置 CLI 的 `install`，安装完成即写入 CLI、技能源和用户 Path，不依赖首次启动；CLI 安装失败时回退到 `Weeco.exe --register-path`。便携包和 App 升级由运行时安装步骤补上。
- `WEECO_BIN_DIR`、`--bin-dir` 和 `--no-path` 不自动注册；注册失败不阻断安装，只在诊断中显示“终端 PATH 未更新（不影响 App）”并保留原始错误。weeco 绝不写系统 Path，也不改 shell profile。
- PATH 注册只是终端便利：App 的 `/weeco` 技能始终通过绝对路径（`~/.weeco/bin/weeco[.exe]`）调用 CLI，注册失败也不会阻断 App 工作流。App 不以“weeco 不在 PATH”要求用户处理；注册失败只显示一条“终端 PATH 未更新（不影响 App）”的诊断提示，原始错误放在详情里，重新检测会自动重试注册。
- 卸载 App 不删除 `~/.weeco`、`%LOCALAPPDATA%\Weeco\bin` 或用户 Path 项：CLI 与技能源独立于 App 保留，仍可单独使用。

## 7. MyGo updater

更新密钥已生成（2026-12-08，仓库外）：

| 项 | 位置 |
|---|---|
| 公钥 | `/Users/zhangyw/.config/mygo/update-keys/weeco/mygo-update.pub`，内容已写入 `desktop/mygo.json` 的 `updates.publicKey` |
| 私钥 | `/Users/zhangyw/.config/mygo/update-keys/weeco/mygo-update.key`（0600，**仓库外**；不提交、不打印） |

`desktop/mygo.json` 的更新配置：

```json
{
  "updates": {
    "publicKey": "<32 字节 Ed25519 公钥的 base64，44 字符>",
    "github": "zhangyingwei/weeco",
    "tagPrefix": "desktop-v",
    "deltas": 3
  }
}
```

- `tagPrefix` 固定 `desktop-v`：桌面版标签为 `desktop-v1.1.3`，不会与旧 CLI 标签（`v0.12.x`）混淆；MyGo 通过 prefix 找最新的桌面 release。独立 CLI release 已停发，CLI 随 App 发布。
- **普通构建不需要私钥**：没有 `MYGO_UPDATER_PRIVATE_KEY`（或仓库外的 `updates.privateKey`）时，`mygo build` 输出 `Not signing an update: set MYGO_UPDATER_PRIVATE_KEY or updates.privateKey`，仍正常产出 App、DMG、Windows 安装包、Linux 包；只是不产签名更新归档。`make desktop-build` / `make desktop-dist` 因此可离线复现。
- 发布构建：设置 `MYGO_UPDATER_PRIVATE_KEY`（CI secret）后执行 `go tool mygo build -platform ... -upload`，生成签名归档、`update-<target>.json`、delta，并上传到该版本 GitHub release（草稿）或 `updates.s3` 桶。
- 历史条件（1.0.0 发布前）：仓库没有 `desktop-v*` release / 更新清单，App 的“检查更新”会显示“还没有可用的桌面版本（UPD-404）”。`desktop-v1.0.0`、`desktop-v1.0.1`、`desktop-v1.0.2`、`desktop-v1.1.0`、`desktop-v1.1.1`、`desktop-v1.1.2`、`desktop-v1.1.3` 均已发布并带 `update-*.json`，当前读者不应再把 UPD-404 当成现状。
- 更新发现不依赖 GitHub REST API：App 通过 `https://github.com/zhangyingwei/weeco/releases.atom` 找到最新的 `desktop-v*`（跳过含 `-` 的预发布标签），再下载该 release 的签名清单 `update-<target>.json`。这样不会触发未认证 REST API 的 60 次/小时限流。
- 更新窗口固定简体中文；检查/下载失败统一输出「错误码 + 中文说明 + 截断后的原始错误」，码表见 `desktop/update_source.go`（`UPD-101` 网络、`UPD-102` 超时、`UPD-403` 访问被拒/限流、`UPD-404` 无桌面版本、`UPD-500` 服务异常、`UPD-901` 清单异常、`UPD-902` 下载失败、`UPD-903` 不安全地址）。
- 顺序：先跑 `make desktop-check`/`make desktop-dist`，再改 `mygo.json` 的 app 版本并打 `desktop-v<app version>` 标签；App 与 CLI 的版本各自独立。
- `check` 会拒绝：缺少/非法 `publicKey`、`tagPrefix` 不是 `desktop-v`、`github` 不是 `owner/name`、`privateKey` 在仓库内，以及仓库中出现私钥文件。
- 私钥丢失会使已安装 App 无法再接受新更新；妥善保管（密码管理器/CI secret）。

## 8. CI 草案

`.github/workflows/desktop.yml` 在 `macos-15`、`ubuntu-24.04`、`windows-latest` 三个平台运行：三平台都跑根模块 `go vet ./...`、`cd desktop && go test ./...`、`cd desktop && go vet ./...`、`cd desktop && go tool mygo vet .`；根模块 `go test ./...` 只在 unix 运行（测试会构建 fake Herdr 二进制并依赖 POSIX shell）。随后 unix 跑 `make desktop-build`、Windows 跑 `scripts/desktop-build.ps1 build`，三平台都上传 `desktop/build/`。正式发布 job 未启用自动上传；需要时手动执行上面的 `-upload` 命令，密钥用仓库 secret 注入。

CI 注意：

- Linux 构建机不需要编译期 GTK 头文件（MyGo 用 purego，无 cgo）；运行冒烟需要 GTK4。
- Windows 上 `mygo build` 会自动下载 NSIS；`go.mod` 的 tool 依赖需要 Go 1.27.3+。
- macOS universal 构建需要两个架构的 CLI 都已暂存；`desktop-dist` 会先 stage `darwin/arm64,darwin/amd64`。

## 9. Linux 运行依赖与冒烟

v1 原生 UI 走 MyGo 的 GTK4 后端，`linux.webview=false`，因此包不需要 WebKitGTK。运行依赖：

- GTK4（`libgtk-4-1`/`gtk4`）、GLib/GObject、Graphene、Pango/Cairo、GDK Pixbuf（由 GTK4 带入）。
- X11 或 Wayland；无头环境需要 Xvfb/Weston 才能启动窗口。

冒烟方式（有图形会话时）：

```bash
./desktop/build/linux-amd64/weeco          # 需要 GTK4 可加载
xvfb-run -a ./desktop/build/linux-amd64/weeco
```

### 字体

- `desktop/resources/fonts/` 随 App 打包：Inter Regular(400)/Medium(500)/SemiBold(600)（英文/数字）、Noto Sans SC 可变字体（中文）、JetBrains Mono Regular（等宽），以及各自 OFL 许可证。
- `theme.fontFamily` 使用字体族列表 `Inter, Noto Sans SC`：英文由 Inter 绘制，Inter 缺少的中文经级联由 Noto Sans SC 补上。`theme.monoFamily` 使用 `JetBrains Mono, Noto Sans SC`。
- App 启动时 `desktop/internal/appfont.Register` 把三个 family 注册到 MyGo；任一文件缺失或不可读时 `main` 直接失败，不回退系统字体。这样安装包在系统字体变化后仍保持同一套字形。
- 三个 family 都有各自的 OFL 文件；字体 README 记录来源和许可。`go test ./internal/appfont` 验证 family 已注册。
- 未满足：没有做字体渲染的像素对比，也没有验证 Windows/Linux 实机上的字重观感。

已做冒烟（2026-12-08 记录，文档自述，未保存原始日志）：Ubuntu 24.04（linux/amd64 容器，Rosetta 模拟）+ GTK 4.14.5 + Xvfb，挂载 `desktop/build/linux-amd64` 后运行 App，10 秒未退出（timeout 124），只有缺少 dbus session 的 Gtk-WARNING，没有致命错误。该次冒烟使用 16:5x 的 App 构建；最终构建复跑容器时，`apt-get update` 阶段被 SIGKILL（exit 137，宿主 Docker 2 核/7.8 GB），未触及 App 二进制，不能算作最终二进制的 Linux 冒烟。未验证：Wayland、真实桌面环境、linux/arm64 运行。

## 10. Windows 验证状态

Windows 涉及两台机器：`10.222.0.11` 的 SSH 公钥被拒绝（`Permission denied (publickey,password,keyboard-interactive)`），历史审计也记录该机没有可用 SSH；`10.222.1.86` 有旧包的人工实机记录。

以下是历史记录（文档自述，日期/命令/原始输出未留存），不代表当前包在对应平台已复验；当前开发机只在 macOS 构建/测试，CI 在三平台运行测试/构建（见 §8），但未在 Windows/Linux 启动 App 或实机复验。因此：

- 已完成（历史记录，文档自述）：`windows/amd64`、`windows/arm64` 交叉编译，资源与版本检查，产物结构核验；本机安装 NSIS 3.13 后生成过 `weeco-setup-1.0.0-*.exe`。实际字节以 release 资产为准：`weeco-setup-1.0.0-amd64.exe` 16,758,325、`weeco-setup-1.0.0-arm64.exe` 15,424,206（`gh release view desktop-v1.0.0`，2026-12-10 查询）。
- 探测结果：`ssh`（22 端口开放）返回 `Permission denied (publickey,password,keyboard-interactive)`；445 开放但 `smbutil view -N` 返回 authentication error；5985/3389 关闭或过滤。
- 另一台 Windows `10.222.1.86`（Windows 10.0.26200）有旧包的人工实机记录：安装/升级、首次安装到 `%LOCALAPPDATA%\Weeco\bin`、junction 链接/取消/重检、配置保存与重启持久化、CLI status/config、更新检查错误对话框（`architecture.md` 第 8 节，文档自述）。日期、命令与原始输出未留存；仅作历史记录，不代表当前包已验证。
- 待复验：新版 App/CLI 在 Windows 安装时写入当前用户 Path 的注册表实现（旧包验证时 PATH 未自动写入）；新包在新 PATH 实现下的安装、junction 与更新路径都未在 Windows 复验。
- 需要：可用的 SSH 账户/密钥（或远程桌面手工执行），以及 NSIS（或接受无安装包的绿色版验证）。

拿到访问方式后执行：

```powershell
# 在 10.222.0.11 上
git clone <repo>; cd <repo>
go build -o weeco.exe ./cmd/weeco
.\weeco.exe version
# 或运行构建好的 Weeco.exe / weeco-setup-<version>-amd64.exe
# 验证：
Test-Path "$env:LOCALAPPDATA\Weeco\bin\weeco.exe"
Get-Command weeco
Get-Item "$env:USERPROFILE\.claude\skills\weeco" | Select-Object LinkType,Target
```

## 11. 已知限制

- MyGo 仍是 beta.9，构建/资源/更新接口可能变化；升级版本需要重跑本文件的命令与 `check`。
- 技能哈希算法由本仓库定义；`internal/skills` 的 `install.json` 若用不同算法，需要在 App/Install 合并时统一。
- `verify` 不打开 DMG/安装包/`.deb` 逐个解包，只核对构建目录中的实际 App 资源。
- Windows：`10.222.1.86` 只有旧包的人工实机记录；`10.222.0.11` 无可用 SSH，新实现未在 Windows 实机复验。Linux 只在 Xvfb/amd64 容器里做过启动冒烟（且最终构建复跑失败），未在真实桌面与 arm64 上运行。见第 9、10 节。

## 12. 构建记录与产物尺寸

### 历史 1.0.0 本机记录（2026-12-08，macOS 26.2 arm64，Go 1.27.3）

```bash
make desktop-dist
```

文档自述、未保存原始日志：`desktoppack check` 通过（app=1.0.0，cli=0.12.2，skill=0.12.2，sha256 `1830ade0…`）；6 个平台目录的 build info 与侧车哈希一致；宿主 CLI 输出 `weeco 0.12.2`；`desktoppack verify` 通过 5 个构建目标（darwin/universal 的两个 slice 均在）。App 启动冒烟：单实例逻辑会激活旧窗口并退出 0（不是崩溃）；`open -n Weeco.app` 强开新实例后 4 秒仍在运行，随后手动结束；App 首次运行安装的 CLI sha256 与 universal 资源一致；ad hoc 签名 `codesign --verify --deep --strict` 通过。重复 `stage` 两次 CLI 哈希相同（`-trimpath`，同一提交）。

该次本地 `desktop/build/` 已不存在，本地字节数无法复核。下面的尺寸来自 `desktop-v1.0.0` release 资产，不是构建目录：

| `desktop-v1.0.0` 资产 | 字节 |
|---|---|
| `weeco-1.0.0.dmg` | 25,910,272 |
| `weeco-setup-1.0.0-amd64.exe` | 16,758,325 |
| `weeco-setup-1.0.0-arm64.exe` | 15,424,206 |
| `weeco_1.0.0_amd64.deb` | 22,501,816 |
| `weeco-1.0.0-linux-amd64.tar.gz` | 22,512,016 |

查询方式：`gh release view desktop-v1.0.0 --json assets`（2026-12-10）。

### 当前 1.1.3 release 资产

| `desktop-v1.1.3` 资产 | 字节 |
|---|---|
| `weeco-1.1.3.dmg` | 26,015,744 |
| `weeco-setup-1.1.3-amd64.exe` | 16,837,421 |
| `weeco-setup-1.1.3-arm64.exe` | 15,492,591 |
| `weeco_1.1.3_amd64.deb` | 22,600,738 |
| `weeco-1.1.3-linux-amd64.tar.gz` | 22,613,513 |

查询方式：`gh release view desktop-v1.1.3 --json assets`（2026-12-14）。本地 `make desktop-dist` 产物字节数与 release 资产一致，并通过 `desktoppack verify` 5 目标核验。
