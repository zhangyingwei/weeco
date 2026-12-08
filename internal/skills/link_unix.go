//go:build !windows

package skills

import "os"

// createDirLink creates a directory symlink on macOS and Linux.
func createDirLink(link, target string) (string, error) {
	if err := os.Symlink(target, link); err != nil {
		return "", err
	}
	return LinkKindSymlink, nil
}

// createShim links the PATH entry to the canonical binary.
func createShim(shim, target string) (string, error) {
	if err := os.Symlink(target, shim); err != nil {
		return "", err
	}
	return LinkKindSymlink, nil
}
