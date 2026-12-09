//go:build !windows

package skills

// RegisterUserPath is a no-op outside Windows. macOS and Linux use shell
// profiles, which weeco deliberately does not edit.
func RegisterUserPath(dir string) (bool, error) { return false, nil }
