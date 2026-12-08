# Weeco Desktop App

The native MyGo app for Weeco: one window with a sidebar and four pages —
概览 (environment check), 成员配置 (member levels), Agent 集成 (skill
links), 关于 (versions and diagnostics). Everything is drawn by MyGo on the
GPU; there is no web view and no frontend build.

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
narrow window, the dirty save bar and the conflict dialog to
`screenshots/mock/`. The real-data screenshots are `screenshots/real-*.png`.

## Layers

- `internal/app` holds the domain types the UI shows (`Report`, `Config`,
  `SkillStatus`), validation, and the service interfaces. `real.go` binds
  them to `weeco/internal/desktop`, `internal/skills` and `internal/config`:
  it installs the bundled CLI/skill source when the manifest is missing or
  stale (`skills.Install`), and every detection repeats that dry-run so a
  recheck repairs a deleted source. It maps the report, saves configuration
  atomically, migrates a legacy project configuration, links with an explicit
  backup on conflict, compares actual files for the conflict dialog, and
  reads versions from `~/.weeco/install.json`. `mock.go` remains for
  `WEEGO_MOCK=1`.
- `ui` is the window: theme, components, pages and state. It imports only
  `internal/app`; it never shells out, reads `~/.weeco` or reimplements
  detection, linking or persistence.
- Detection runs on `ui.NewAsync`: the window opens at once, `ui.Loading`
  shows while the probe runs, and `ui.Errored` offers a retry. A failed
  install becomes a blocker finding; it never falls back to mock data.
- A materialised copy is not a link: it shows as 「副本（非链接）」, stays
  unchecked, and replacing it asks first and uses `LinkOptions{Backup:true}`.
  Paths under the home directory show as `~/…`; copy and Reveal use the real
  path.
- After install, detection checks `skills.PathShim()` and `exec.LookPath`
  against the canonical binary. A missing or mismatched entry is a warning
  with the `export PATH=…` line to copy; the App never edits a shell profile.
- `main.go` opens the real services by default and uses MyGo's updater plugin:
  `mygo.Use(updater.Plugin)`, an app menu with About, "Check for Updates…"
  and Quit plus the standard Edit/Window menus, and the plugin's update window
  for About's 检查更新. `WEEGO_MOCK=1` keeps the in-page update check for
  screenshots and tests and is the only path to demo data.

## Design language

macOS, on every platform:

- Sidebar `#F5F5F7`/`#252525`, content `#FFFFFF`/`#1E1E1E`, accent
  `#007AFF`/`#0A84FF`; low-contrast separators; state tones carry text as
  well as color.
- 13 pt body, 11 pt captions, 20 pt page title, 220 px sidebar, 760 px
  content maximum, 24 px page padding, 30 px controls, 7–10 px radii.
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

- MyGo updates are wired, but this build has no update feed, so About says
  「未配置更新源」instead of pretending to be up to date. Signing keys and
  a published `desktop-v` release are required before updates work.
- Inter (Regular/Medium/SemiBold) ships in `resources/fonts/` and is
  registered on Windows/Linux; characters Inter lacks (CJK, some symbols)
  fall back to the system font. macOS uses SF.
- Windows and Linux were not launched here; only macOS was built and run.
- The conflict dialog compares real files (same/different/only-existing/
  only-source), but does not show textual diffs.
- `WEECO_HOME` and `WEECO_BIN_DIR` isolate install tests and real-data
  screenshots; agent skill directories still come from the real `HOME`,
  so no link is written to the user's home by the screenshots.
