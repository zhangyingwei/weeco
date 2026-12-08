package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"weeco/internal/store"
	"weeco/internal/sysutil"
)

// BinaryName is the installed executable name for the current platform.
func BinaryName() string {
	if runtime.GOOS == "windows" {
		return "weeco.exe"
	}
	return "weeco"
}

// CanonicalBinary is the single weeco executable used by the App.
func CanonicalBinary() string {
	return filepath.Join(store.Home(), "bin", BinaryName())
}

// CanonicalSkillDir is the single weeco skill source.
func CanonicalSkillDir() string {
	return filepath.Join(store.Home(), "skills", "weeco")
}

// InstallManifestPath records the installed version, hashes and backup path.
func InstallManifestPath() string {
	return filepath.Join(store.Home(), "install.json")
}

// BackupRoot holds pre-upgrade binaries, skill sources and replaced agent
// directories.
func BackupRoot() string {
	return filepath.Join(store.Home(), "backups")
}

// PathShim is the executable that should be on PATH.
func PathShim() string {
	if dir := os.Getenv("WEECO_BIN_DIR"); dir != "" {
		return filepath.Join(sysutil.ExpandHome(dir), BinaryName())
	}
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(sysutil.HomeDir(), "AppData", "Local")
		}
		return filepath.Join(base, "Weeco", "bin", BinaryName())
	}
	return filepath.Join(sysutil.HomeDir(), ".local", "bin", BinaryName())
}

// AgentSkillDir is the path each agent discovers the weeco skill from.
func AgentSkillDir(agent AgentID) string {
	home := sysutil.HomeDir()
	switch agent {
	case AgentClaude:
		return filepath.Join(home, ".claude", "skills", "weeco")
	case AgentCodex:
		return filepath.Join(home, ".codex", "skills", "weeco")
	case AgentPi:
		return filepath.Join(home, ".pi", "agent", "skills", "weeco")
	case AgentOMP:
		return filepath.Join(home, ".agents", "skills", "weeco")
	}
	return ""
}

// legacySkillDirs lists older agent skill locations that may still hold a copy.
func legacySkillDirs() []struct {
	agent  AgentID
	path   string
	detail string
} {
	home := sysutil.HomeDir()
	return []struct {
		agent  AgentID
		path   string
		detail string
	}{
		{AgentOMP, filepath.Join(home, ".agent", "skills", "weeco"), "legacy OMP discovers ~/.agent/skills; the current location is ~/.agents/skills"},
	}
}

// checkRealParents refuses a target whose existing parents are not real
// directories, so an install or link never writes through a symlinked parent.
func checkRealParents(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	for parent := filepath.Dir(abs); ; parent = filepath.Dir(parent) {
		info, err := os.Lstat(parent)
		if err == nil && !info.IsDir() {
			return fmt.Errorf("conflict: parent is not a real directory: %s", parent)
		}
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("inspect %s: %w", parent, err)
		}
		if parent == filepath.Dir(parent) {
			return nil
		}
	}
}
