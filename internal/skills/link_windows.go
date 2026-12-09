//go:build windows

package skills

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"weeco/internal/sysutil"
)

// createDirLink prefers a directory junction: it needs no developer mode or
// elevation, unlike a symbolic link. The caller falls back to a copy when it
// fails, and the resulting directory is reported as `copy`.
func createDirLink(link, target string) (string, error) {
	comspec := os.Getenv("COMSPEC")
	if comspec == "" {
		comspec = "cmd.exe"
	}
	// /d skips AutoRun commands; /c terminates the command after mklink.
	cmd := exec.Command(comspec, "/d", "/s", "/c", "mklink", "/J", link, target)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("mklink /J: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return LinkKindJunction, nil
}

// createShim prefers a hardlink (no privilege, no extra copy), then a symbolic
// link, then a copy.
func createShim(shim, target string) (string, error) {
	if err := os.Link(target, shim); err == nil {
		return LinkKindHardlink, nil
	}
	if err := os.Symlink(target, shim); err == nil {
		return LinkKindSymlink, nil
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return "", err
	}
	if err := sysutil.AtomicWriteMode(shim, data, 0o755); err != nil {
		return "", err
	}
	return LinkKindCopy, nil
}
