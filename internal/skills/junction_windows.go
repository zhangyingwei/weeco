//go:build windows

package skills

import "os"

// isReparseLink reports whether path is a name-surrogate link that Lstat did
// not mark as ModeSymlink. Since Go 1.23, os.Lstat reports junctions
// (IO_REPARSE_TAG_MOUNT_POINT) as ModeIrregular instead of ModeSymlink, but
// os.Readlink reads both symlinks and junctions. weeco creates junctions on
// Windows, so detection must use Readlink rather than the mode bit alone.
func isReparseLink(path string) bool {
	_, err := os.Readlink(path)
	return err == nil
}
