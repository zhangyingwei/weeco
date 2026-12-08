//go:build !windows

package skills

// isReparseLink is Windows-only; other platforms report links through
// os.Lstat's ModeSymlink.
func isReparseLink(string) bool {
	return false
}
