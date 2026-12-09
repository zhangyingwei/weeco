package skills

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// pathListHas reports whether dir is one of the entries in a PATH-style list.
// Windows compares case-insensitively and both sides ignore a trailing
// separator.
func pathListHas(list, dir string) bool {
	target := normalizePathEntry(dir)
	if target == "" {
		return false
	}
	for _, entry := range filepath.SplitList(list) {
		if normalizePathEntry(entry) == target {
			return true
		}
	}
	return false
}

func normalizePathEntry(entry string) string {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return ""
	}
	entry = filepath.Clean(entry)
	if runtime.GOOS == "windows" {
		return strings.ToLower(entry)
	}
	return entry
}

// appendPathList adds dir to a PATH-style list without changing the existing
// entries. An empty list becomes dir; a list already containing dir is
// returned as-is.
func appendPathList(list, dir string) string {
	if pathListHas(list, dir) {
		return list
	}
	list = strings.TrimRight(list, string(os.PathListSeparator))
	if list == "" {
		return dir
	}
	return list + string(os.PathListSeparator) + dir
}
