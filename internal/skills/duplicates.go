package skills

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

// Duplicate is a skill or binary copy that should be reported, never deleted
// automatically.
type Duplicate struct {
	Kind   string  `json:"kind"`
	Agent  AgentID `json:"agent,omitempty"`
	Path   string  `json:"path"`
	Target string  `json:"target,omitempty"`
	Detail string  `json:"detail"`
}

// DetectDuplicates reports other weeco binaries on PATH, real skill copies in
// agent directories and legacy skill locations. Only the canonical install and
// its own shim are excluded.
func DetectDuplicates() ([]Duplicate, error) {
	var duplicates []Duplicate
	seen := map[string]bool{}
	add := func(duplicate Duplicate) {
		path := filepath.Clean(duplicate.Path)
		if seen[path] {
			return
		}
		seen[path] = true
		duplicate.Path = path
		duplicates = append(duplicates, duplicate)
	}

	canonicalBinary := CanonicalBinary()
	shim := PathShim()
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		for _, name := range binaryNames() {
			candidate := filepath.Join(dir, name)
			if samePathString(candidate, shim) {
				continue
			}
			info, err := os.Stat(candidate)
			if err != nil || info.IsDir() || !executable(info.Mode()) {
				continue
			}
			if sameFile(candidate, canonicalBinary) {
				continue
			}
			add(Duplicate{Kind: "path_binary", Path: candidate, Detail: "extra weeco executable on PATH; the canonical install is " + canonicalBinary})
		}
	}

	src := inspectSource()
	for _, agent := range AgentIDs() {
		status, err := detectWith(agent, src)
		if err != nil {
			return duplicates, err
		}
		switch status.State {
		case StateLinked, StateUnlinked, StateSourceMissing, StateSourceStale:
			continue
		}
		detail := status.Detail
		switch status.State {
		case StateConflict:
			detail = "real directory or file shadows the weeco skill link"
		case StateForeign:
			detail = "foreign link; it does not point at the canonical skill source"
		case StateCopy:
			detail = "materialised copy; the canonical source is " + status.Canonical
		case StateBroken:
			detail = "broken skill link"
		}
		add(Duplicate{Kind: "agent_skill", Agent: agent, Path: status.Path, Target: status.Target, Detail: detail})
	}

	for _, legacy := range legacySkillDirs() {
		if _, err := os.Lstat(legacy.path); err == nil {
			add(Duplicate{Kind: "agent_skill", Agent: legacy.agent, Path: legacy.path, Detail: legacy.detail})
		} else if !os.IsNotExist(err) {
			return duplicates, err
		}
	}

	sort.Slice(duplicates, func(i, j int) bool { return duplicates[i].Path < duplicates[j].Path })
	return duplicates, nil
}

func binaryNames() []string {
	if runtime.GOOS == "windows" {
		return []string{"weeco.exe"}
	}
	return []string{"weeco"}
}

func executable(mode os.FileMode) bool {
	if runtime.GOOS == "windows" {
		return mode.IsRegular()
	}
	return mode.IsRegular() && mode.Perm()&0o111 != 0
}

func samePathString(a, b string) bool {
	if runtime.GOOS == "windows" {
		return equalFoldPath(a, b)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func equalFoldPath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func sameFile(a, b string) bool {
	aInfo, err := os.Stat(a)
	if err != nil {
		return false
	}
	bInfo, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(aInfo, bInfo)
}
