#!/usr/bin/env bash
# Builds the Weeco desktop app, with the weeco CLI and skill staged as
# resources of the matching platform.
#
#   scripts/desktop-build.sh stage    [platform]  # stage the CLI and skill only
#   scripts/desktop-build.sh check                # versions, resources, secrets
#   scripts/desktop-build.sh dev                  # stage + go tool mygo dev
#   scripts/desktop-build.sh build                # stage + go tool mygo build (host)
#   scripts/desktop-build.sh dist                 # stage matrix + build matrix
#   scripts/desktop-build.sh verify               # inspect desktop/build
#
# Environment: GO (root toolchain, default go), DESKTOP_GO (Go 1.27.3+,
# default ~/sdk/go1.27.3/bin/go when present), MYGO_BUILD_FLAGS.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
mode="${1:-build}"
if [ $# -gt 0 ]; then shift; fi

go_bin="${GO:-go}"
desktop_go="${DESKTOP_GO:-}"
if [ -z "$desktop_go" ]; then
  if [ -x "$HOME/sdk/go1.27.3/bin/go" ]; then
    desktop_go="$HOME/sdk/go1.27.3/bin/go"
  else
    desktop_go="$go_bin"
  fi
fi

host="$("$go_bin" env GOOS)/$("$go_bin" env GOARCH)"
matrix="darwin/universal,windows/amd64,windows/arm64,linux/amd64,linux/arm64"
staged_matrix="darwin/arm64,darwin/amd64,windows/amd64,windows/arm64,linux/amd64,linux/arm64"

die() {
  printf 'desktop-build: %s\n' "$*" >&2
  exit 1
}

require_desktop() {
  [ -f "$root/desktop/go.mod" ] || die "desktop/go.mod is missing; the App member provides the desktop module"
  [ -f "$root/desktop/main.go" ] || die "desktop/main.go is missing; the App member provides the app"
  if ! grep -qE '^tool github\.com/egoist/mygo/cmd/mygo$' "$root/desktop/go.mod"; then
    die "desktop/go.mod lacks 'tool github.com/egoist/mygo/cmd/mygo', so 'go tool mygo' cannot run"
  fi
}

desktoppack() {
  ( cd "$root" && GO="$go_bin" "$go_bin" run ./scripts/desktoppack "$@" )
}

mygo() {
  ( cd "$root/desktop" && "$desktop_go" tool mygo "$@" )
}

stage() {
  local platforms="$1"
  desktoppack stage --root "$root" --go "$go_bin" --platforms "$platforms"
}

check() {
  desktoppack check --root "$root" "$@"
}

case "$mode" in
  stage)
    stage "${1:-$host}"
    check --require "${1:-$host}"
    ;;
  check)
    check "$@"
    ;;
  dev)
    require_desktop
    stage "$host"
    check --require "$host"
    mygo dev
    ;;
  build)
    require_desktop
    stage "$host"
    check --require "$host"
    # shellcheck disable=SC2086 # MYGO_BUILD_FLAGS is a list of flags.
    mygo build -platform "$host" ${MYGO_BUILD_FLAGS:-}
    desktoppack verify --root "$root" --platforms "$host"
    ;;
  dist)
    require_desktop
    stage "$staged_matrix"
    check --require matrix
    # shellcheck disable=SC2086
    mygo build -platform "$matrix" ${MYGO_BUILD_FLAGS:-}
    desktoppack verify --root "$root" --platforms "$matrix"
    ;;
  verify)
    desktoppack verify --root "$root" "$@"
    ;;
  *)
    die "unknown mode $mode; want stage, check, dev, build, dist or verify"
    ;;
esac
