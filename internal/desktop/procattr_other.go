//go:build !windows

package desktop

import "os/exec"

// hideWindow is a no-op outside Windows.
func hideWindow(c *exec.Cmd) {}
