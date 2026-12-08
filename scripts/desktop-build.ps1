# Builds the Weeco desktop app on Windows, with the weeco CLI and skill
# staged as resources of the matching platform.
#
#   powershell -File scripts/desktop-build.ps1 stage
#   powershell -File scripts/desktop-build.ps1 check
#   powershell -File scripts/desktop-build.ps1 dev
#   powershell -File scripts/desktop-build.ps1 build
#   powershell -File scripts/desktop-build.ps1 dist
#   powershell -File scripts/desktop-build.ps1 verify
#
# The desktop module needs Go 1.27.3 or later on PATH (or GO set); the root
# module builds with Go 1.24 or later. MYGO_BUILD_FLAGS adds flags to
# mygo build, e.g. "-skip-installer" without NSIS.
param(
    [ValidateSet("stage", "check", "dev", "build", "dist", "verify")]
    [string]$Mode = "build"
)

$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
$Go = if ($env:GO) { $env:GO } else { "go" }
$Matrix = "darwin/universal,windows/amd64,windows/arm64,linux/amd64,linux/arm64"
$StagedMatrix = "darwin/arm64,darwin/amd64,windows/amd64,windows/arm64,linux/amd64,linux/arm64"

function Fail([string]$Message) {
    Write-Error "desktop-build: $Message"
    exit 1
}

function Get-HostPlatform {
    $os = (& $Go env GOOS).Trim()
    $arch = (& $Go env GOARCH).Trim()
    if ($LASTEXITCODE -ne 0 -or -not $os -or -not $arch) {
        Fail "could not read GOOS/GOARCH from $Go"
    }
    return "$os/$arch"
}

function Invoke-Desktoppack([string[]]$Arguments) {
    Push-Location $Root
    try {
        & $Go run ./scripts/desktoppack @Arguments
        if ($LASTEXITCODE -ne 0) { Fail "desktoppack $($Arguments -join ' ') failed" }
    } finally {
        Pop-Location
    }
}

function Invoke-Mygo([string[]]$Arguments) {
    Push-Location (Join-Path $Root "desktop")
    try {
        $flags = @()
        if ($env:MYGO_BUILD_FLAGS) { $flags = $env:MYGO_BUILD_FLAGS -split '\s+' }
        & $Go tool mygo @Arguments @flags
        if ($LASTEXITCODE -ne 0) { Fail "go tool mygo $($Arguments -join ' ') failed" }
    } finally {
        Pop-Location
    }
}

function Assert-Desktop {
    foreach ($file in @("desktop/go.mod", "desktop/main.go")) {
        if (-not (Test-Path (Join-Path $Root $file))) {
            Fail "$file is missing; the App member provides the desktop module"
        }
    }
    $goMod = Get-Content (Join-Path $Root "desktop/go.mod") -Raw
    if ($goMod -notmatch '(?m)^tool github\.com/egoist/mygo/cmd/mygo$') {
        Fail "desktop/go.mod lacks 'tool github.com/egoist/mygo/cmd/mygo', so 'go tool mygo' cannot run"
    }
}

$HostPlatform = Get-HostPlatform

switch ($Mode) {
    "stage" {
        Invoke-Desktoppack @("stage", "--root", $Root, "--go", $Go, "--platforms", $HostPlatform)
        Invoke-Desktoppack @("check", "--root", $Root, "--require", $HostPlatform)
    }
    "check" {
        Invoke-Desktoppack @("check", "--root", $Root)
    }
    "dev" {
        Assert-Desktop
        Invoke-Desktoppack @("stage", "--root", $Root, "--go", $Go, "--platforms", $HostPlatform)
        Invoke-Desktoppack @("check", "--root", $Root, "--require", $HostPlatform)
        Invoke-Mygo @("dev")
    }
    "build" {
        Assert-Desktop
        Invoke-Desktoppack @("stage", "--root", $Root, "--go", $Go, "--platforms", $HostPlatform)
        Invoke-Desktoppack @("check", "--root", $Root, "--require", $HostPlatform)
        Invoke-Mygo @("build", "-platform", $HostPlatform)
        Invoke-Desktoppack @("verify", "--root", $Root, "--platforms", $HostPlatform)
    }
    "dist" {
        Assert-Desktop
        Invoke-Desktoppack @("stage", "--root", $Root, "--go", $Go, "--platforms", $StagedMatrix)
        Invoke-Desktoppack @("check", "--root", $Root, "--require", "matrix")
        Invoke-Mygo @("build", "-platform", $Matrix)
        Invoke-Desktoppack @("verify", "--root", $Root, "--platforms", $Matrix)
    }
    "verify" {
        Invoke-Desktoppack @("verify", "--root", $Root)
    }
}
