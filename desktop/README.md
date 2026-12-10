# Weeco Desktop App

The native MyGo app for Weeco: one window with a sidebar and four pages —
概览 (basic environment check), 成员配置 (member levels), Agent 集成 (skill
links and Herdr integration), 关于 (versions and diagnostics). 概览 checks config and Herdr; the App installs its own CLI and skill source,
so those only surface when broken. Agent CLIs, skill links, Herdr
integrations and the Herdr session live on the Agent page. Everything is
drawn by MyGo on the GPU; there is no web view and no frontend build.

## Run

```sh
cd desktop
~/sdk/go1.27.3/bin/go tool mygo dev      # live reload
~/sdk/go1.27.3/bin/go tool mygo build    # build/darwin-*/Weeco.app
```

Set `WEECO_PAGE=overview|members|agents|about` to open on one page, which the
screenshot tool and acceptance use (`WEEGO_PAGE` is kept as an alias).
`WEEGO_MOCK=1` runs the demo data; the default is the real Core/Install
wiring.

## Check

```sh
~/sdk/go1.27.3/bin/go test ./...
~/sdk/go1.27.3/bin/go vet ./...
~/sdk/go1.27.3/bin/go tool mygo vet .    # view-model and style checks
~/sdk/go1.27.3/bin/go run ./cmd/screenshots
```

`cmd/screenshots` renders the demo (`WEEGO_MOCK`) pages in light and dark, a
narrow window, the dirty save bar and the model menu to `screenshots/mock/`.
The real-data screenshots are `screenshots/real-*.png`.

## Layers

- `internal/app` holds the domain types the UI shows (`Report`, `Config`,
  `SkillStatus`), validation, and the service interfaces. `real.go` binds
  them to `weeco/internal/desktop`, `internal/skills` and `internal/config`:
  it installs the bundled CLI/skill source when the manifest is missing or
  stale (`skills.Install`), and every detection repeats that dry-run so a
  recheck repairs a deleted source. It maps the report, saves configuration
  atomically, migrates a legacy project configuration, links with an explicit
  backup when the target is occupied, and reads versions from
  `~/.weeco/install.json`. `mock.go` remains for `WEEGO_MOCK=1`.
- `ui` is the window: theme, components, pages and state. It imports only
  `internal/app`; it never shells out, reads `~/.weeco` or reimplements
  detection, linking or persistence.
- Detection runs on `ui.NewAsync`: the window opens at once, `ui.Loading`
  shows while the probe runs, and `ui.Errored` offers a retry. A failed
  install becomes a blocker finding; it never falls back to mock data.
- Model catalogs are a second async question. `internal/desktop` asks each
  Agent's own CLI (`claude` 的 `settings.json` `modelPicker.options` 与
  `$ANTHROPIC_BASE_URL/v1/models`，`codex debug models`,
  `pi --offline --list-models`, `omp models --json`); the members page
  builds its model menu and effort segments from that answer. Claude 只在
  没有 picker 时回退到 `claude -p "/model"` 的别名，并明确警告它可能与
  TUI 选择器不同。A failed CLI shows its reason and a reload action, never
  a built-in list.
- Workflow policy lives in the same global config (`workflow`):
  execution ceiling, prototype, workspace, independent check, default level,
  team size, language, stop conditions and timeouts. `weeco policy show
  [--json]` resolves the effective values; `weeco start` injects the
  member-relevant subset into the member prompt. The App edits levels and
  artist only, but its saves preserve the existing `workflow` block.
- On Windows, an Agent command is resolved by searching `PATH` in Go, never
  by parsing `where`. npm writes an extensionless POSIX script next to
  `codex.cmd`/`claude.cmd`, and `where` lists the script first;
  `.exe`/`.cmd`/`.bat`/`.com` win over the bare name. This also keeps
  non-ASCII profile paths intact.
- A materialised copy is not a link: it shows as 「副本（非链接）」and stays
  unchecked. Turning the Agent's switch on backs the existing content up with
  `LinkOptions{Backup:true}` and replaces it with the canonical link.
  Paths under the home directory show as `~/…`; copy and Reveal use the real
  path.
- After install, detection checks `skills.PathShim()` and searches `PATH`
  itself (never the current directory, where the App's own `Weeco.exe` would
  match `weeco` on Windows) against the canonical binary. On Windows the
  NSIS installer's `customInstall` (`installer.nsh`) runs the bundled CLI's
  `install` (falling back to `Weeco.exe --register-path`); the App's first
  run and `weeco install` repeat the same idempotent step, so the warning is
  a fallback for a failed registry write or a custom
  `WEECO_BIN_DIR`/`--bin-dir` install. It offers an `export PATH=…` line
  (macOS) or PowerShell command (Windows). The App never edits a shell
  profile or the system PATH.
- `main.go` opens the real services by default and uses MyGo's updater plugin:
  `mygo.Use(updater.Plugin)`, an app menu with About, "Check for Updates…"
  and Quit plus the standard Edit/Window menus, and the plugin's update window
  for About's 检查更新. `WEEGO_MOCK=1` keeps the in-page update check for
  screenshots and tests and is the only path to demo data.

## Design language

macOS Settings, on every platform:

- A System Settings window: the window uses a hidden title bar, so the
  sidebar and content run to the top edge and the traffic lights float over
  the sidebar. On Windows and Linux, where the native controls sit at the
  top right, a draggable band of the reported height is drawn above both
  columns, so the toolbar never runs under them. The sidebar is navigation
  only (no brand header, no footer version block); each page opens with a
  centered header (icon, title, one-line description), and content sits in
  inset groups — 52 pt rows, 12 px radius, separators inset 16 px, section
  headings above each group. The toolbar holds only page actions, never the
  page title.
- Sidebar `#F5F5F7`/`#252525`, content `#FFFFFF`/`#1E1E1E`, a black/
  near-white accent (`#1C1C1E` light, `#F2F2F7` dark) for buttons and
  selection; low-contrast separators. Failures, warnings, success and info
  keep semantic red, amber, green and blue, always with words and shapes as
  well. The App's own logo stays black and white.
- Bundled type on every platform: Inter for English and numbers, Noto Sans
  SC for Chinese; Windows makes Noto Sans SC the primary face because
  DirectWrite's CJK fallback does not resolve the bundled family, while
  macOS and Linux use the Inter → Noto Sans SC cascade. JetBrains Mono for
  paths and commands.
- Member edits are a draft: the sidebar marks 未保存, ⌘S saves, and closing
  the window or quitting asks before discarding. Agent switches apply
  immediately; only member configuration has a draft.
- 13 pt body, 11 pt captions, 22 pt page header, 200 px sidebar, 760 px
  content maximum, 24 px page padding, 30 px controls, 12 px groups.
- Pages fade and slide in over 160 ms; disclosures and toasts use MyGo's
  motion, which drops pose motion when the desktop reduces it.
- ⌘S saves, ⌘R rechecks, Esc closes dialogs, Tab order is the layout.

## Install on first launch

The app reads `mygo.App.Path(mygo.PathResources)`: `version.json`,
`cli/weeco/weeco`, `skills/weeco/*`. It dry-runs `skills.Install`; if the
installed manifest, binary and skill hashes already match, nothing is
written. Otherwise it installs atomically to `~/.weeco` and creates the PATH
shim. A conflict with content weeco does not own is a blocker, never a silent
overwrite.

## Known limits

- MyGo updates run through a custom source: it discovers the newest
  `desktop-v*` release from `releases.atom` (not GitHub's rate-limited REST
  API), fetches the signed `update-<target>.json`, and lets MyGo verify,
  download and install it. The update window is always Simplified Chinese;
  failures show a stable code such as `UPD-403` with a plain-Chinese
  explanation. Signing keys and a published `desktop-v` release are required
  before updates work.
- All UI text uses bundled fonts: Inter for English and numbers, Noto Sans
  SC for Chinese, and JetBrains Mono for paths and commands. Windows uses
  Noto Sans SC as the primary face (DirectWrite's CJK fallback does not
  resolve the bundled family); macOS and Linux use the Inter → Noto Sans SC
  cascade. The App stops at startup if a bundled face is missing; it never
  falls back to a system font.
- Windows and Linux were not launched here; only macOS was built and run.
- Turning an Agent's switch on resolves a conflicting skill link by backing
  up the existing content and replacing it; there is no separate diff or
  confirmation dialog.
- `WEECO_HOME` and `WEECO_BIN_DIR` isolate install tests and real-data
  screenshots; agent skill directories still come from the real `HOME`,
  so no link is written to the user's home by the screenshots.
