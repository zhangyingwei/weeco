//go:build windows

package desktop

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps detection's console children from opening a console
// window on Windows.
func hideWindow(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.HideWindow = true
}
