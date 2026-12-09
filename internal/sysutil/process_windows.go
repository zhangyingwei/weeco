//go:build windows

package sysutil

import (
	"os/exec"
	"strconv"
	"syscall"
)

func setProcessGroup(c *exec.Cmd) {
	// Start the child in its own process group so a timeout can terminate the
	// whole tree instead of only the direct child.
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

// hideWindow keeps a console child of the desktop app from opening a console
// window; the process group is set separately when a timeout is used.
func hideWindow(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.HideWindow = true
}

func killProcessGroup(pid int) error {
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
}
