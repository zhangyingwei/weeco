# Weeco Desktop App

The native MyGo app for Weeco: one window with a sidebar and four pages —
概览 (basic environment check), 成员 (levels and designated employees),
集成 (skill links and Herdr integration), 关于 (versions and diagnostics).
概览 checks config and
Herdr; the App installs its own CLI and skill source, so those only surface
when broken. Agent CLIs, skill links, Herdr integrations and the Herdr
session live on the 集成 page. Everything is drawn by MyGo on the GPU; there
is no web view and no frontend build.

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
~/sdk/go1.27.3/bin/go tool mygo vet .
~/sdk/go1.27.3/bin/go run ./cmd/screenshots -out /tmp/weeco-shots
```

The last command renders the demo (`WEEGO_MOCK`) pages to PNGs for design
review: light and dark, 760×580 narrow, wide, problem states, menus and the
Windows title band. `screenshots/mock/` is the default output directory and
is gitignored; those images are review aids, not committed evidence. The
screenshot tool has no real-data mode and never stands in for the App.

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
- Errors follow one rule: the row or finding shows a Chinese summary with
  the next step, and the original error stays in the finding's `Detail`, the
  row tooltip or its context-menu copy. The App does not rewrite errors
  raised by the root module.
- Model catalogs are a second async question. `internal/desktop` asks each
  Agent's own CLI (`claude` 的 `settings.json` `modelPicker.options` 与
  `$ANTHROPIC_BASE_URL/v1/models`，`codex debug models`,
  `pi --offline --list-models`, `omp models --json`); the 成员 page builds
  its model menu and effort segments from that answer. Claude 只在没有
  picker 时回退到 `claude -p "/model"` 的别名，并明确警告它可能与 TUI
  选择器不同。A failed CLI shows its reason and a reload action, never a
  built-in list.
- Workflow policy lives in the same global config (`workflow`):
  execution ceiling, prototype, workspace, independent check, default level,
  language, stop conditions and timeouts. `weeco policy show [--json]`
  resolves the effective values; `weeco start` injects the member-relevant
  subset into the member prompt. The App edits levels and `employees` only:
  the built-in artist (sole `builtin: "artist"`, cannot be deleted) plus
  custom designated employees with `name`, `description`, `agent`, `model`
  and `effort`; custom rows can be added, edited, removed and undone, while
  the artist can be edited but not removed. It exposes no
  workflow, GC, check, permission or work-type switches, and its saves
  preserve the existing `workflow` block. Legacy `artist` is read as the
  built-in artist; saves write `employees` only.
- On Windows, an Agent command is resolved by searching `PATH` in Go, never
  by parsing `where`. npm writes an extensionless POSIX script next to
  `codex.cmd`/`claude.cmd`, and `where` lists the script first;
  `.exe`/`.cmd`/`.bat`/`.com` win over the bare name. This also keeps
  non-ASCII profile paths intact.
- A materialised copy is not a link: it shows as 「副本（非链接）」and stays
  unchecked. Turning the Agent's switch on backs the existing content up with
  `LinkOptions{Backup:true}` and replaces it with the canonical link; there
  is no separate diff or confirmation dialog. Paths under the home directory
  show as `~/…`; copy and Reveal use the real path.
- After install, the App tries to put the CLI shim's directory on the user
  terminal PATH (a no-op outside Windows). If that write fails, detection
  shows a 「终端 PATH 未更新（不影响 App）」warning with the original error in
  its detail and a recheck action; it never asks the user to edit PATH. The
  App never edits a shell profile or the system PATH, and `/weeco` always
  calls the CLI by absolute path.
- `main.go` opens the real services by default and uses MyGo's updater plugin:
  `mygo.Use(updater.Plugin)`, an app menu with About, "Check for Updates…"
  and Quit plus the standard Edit/Window menus, and the plugin's update window
  for About's 检查更新. `WEEGO_MOCK=1` keeps the in-page update check for
  screenshots and tests and is the only path to demo data.

## Design language

macOS Settings, on every platform:

- A System Settings window with a hidden title bar: the sidebar and content
  run to the top edge, and traffic lights float over the 184 px sidebar. On
  Windows and most Linux desktops, where the native controls sit at the top
  right, a draggable band of the reported height runs above both columns.
  The toolbar shows the page title on the left (概览 / 成员 / 集成 / 关于),
  a drag region, and only that page's transient actions on the right; there
  is no second, centered page header. Content is capped at 1080 px, with
  28 px page padding at desktop widths and 20 px below 820 px.
- Sidebar `#F5F5F7`/`#252525`, content `#FFFFFF`/`#1E1E1E`, a black/
  near-white accent (`#1C1C1E` light, `#F2F2F7` dark) for buttons and
  selection; low-contrast separators and 12 px group cards. Failures,
  warnings, success and info keep semantic red, amber, green and blue, always
  with words and shapes as well. The App's own logo stays black and white.
- Bundled type on every platform: Inter for English and numbers, Noto Sans
  SC for Chinese; Windows makes Noto Sans SC the primary face because
  DirectWrite's CJK fallback does not resolve the bundled family, while
  macOS and Linux use the Inter → Noto Sans SC cascade. JetBrains Mono for
  paths and commands. 13 pt body, 11 pt captions, 15 pt page title.
- 成员 edits apply immediately: each valid change is written in place, with
  no 未保存 bar, no ⌘S and no close-window confirmation. This covers level
  candidate chains and the designated-employee list (built-in artist plus
  custom employees; the artist row has no delete action). An invalid edit
  stays inline, is never written, and the native title dot marks that
  validation state. ⌘Z / ⇧⌘Z undo and redo persisted edits. Agent switches
  also apply immediately.
- Dense rows: candidate rows are 44 pt, integration rows 46 pt, and the
  uninstalled-CLI rows 40 pt. Groups are one rounded surface with hairline
  separators, not a card per row.
- Pages cross-fade in over 120 ms. The level editor and its notices use
  MyGo's transitions, which drop pose motion when the desktop reduces it.
- Shortcuts: ⌘1–⌘4 switch pages, ⌘R rechecks, ⌘Z / ⇧⌘Z undo and redo, and
  ⌘F focuses the 集成 search. Tab order follows the layout.
- Window: 960×700 by default, minimum 760×580. The sidebar keeps a native
  material where the platform provides one; elsewhere it uses its solid
  tint. The window title is `Weeco — <page>`.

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
  download and install it. The update window is configured as Simplified
  Chinese (`updater.Options{Language: "zh-Hans"}`); failures are designed to
  show a stable code such as `UPD-403` with a plain-Chinese explanation.
  Signing keys and a published `desktop-v` release are required before
  updates work. The update window was not clicked or screenshotted in this
  repository, and no update-window image is committed.
- All UI text uses bundled fonts: Inter for English and numbers, Noto Sans
  SC for Chinese, and JetBrains Mono for paths and commands. Windows uses
  Noto Sans SC as the primary face (DirectWrite's CJK fallback does not
  resolve the bundled family); macOS and Linux use the Inter → Noto Sans SC
  cascade. The App stops at startup if a bundled face is missing; it never
  falls back to a system font.
- On this development machine the app is built and tested on macOS only;
  CI runs desktop tests and builds on macOS, Linux and Windows (see
  `docs/desktop-app/packaging.md` §8), but no Windows/Linux UI launch or
  real-machine validation is claimed here. Windows/Linux history is recorded
  in `docs/desktop-app/architecture.md`.
- Turning an Agent's switch on resolves a conflicting skill link by backing
  up the existing content and replacing it; there is no separate diff or
  confirmation dialog.
- The repository does not commit real-window screenshots. `screenshots/mock/`
  is generated and ignored, and must not be presented as a real build.
- `WEECO_HOME` and `WEECO_BIN_DIR` isolate install tests and data; agent
  skill directories still come from the real `HOME`, so no link is written
  to the user's home by the screenshot tool.
