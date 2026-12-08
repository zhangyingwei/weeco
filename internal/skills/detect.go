package skills

import (
	"errors"
	"os"
	"path/filepath"
)

// Detect reports one agent's skill link state.
func Detect(agent AgentID) (Status, error) {
	return detectWith(agent, inspectSource())
}

// DetectAll reports all agents in stable order. Detection continues past a
// single agent's filesystem error; the error aggregates them.
func DetectAll() ([]Status, error) {
	src := inspectSource()
	statuses := make([]Status, 0, len(AgentIDs()))
	var errs []error
	for _, agent := range AgentIDs() {
		status, err := detectWith(agent, src)
		if err != nil {
			errs = append(errs, err)
		}
		statuses = append(statuses, status)
	}
	return statuses, errors.Join(errs...)
}

func detectWith(agent AgentID, src sourceStatus) (Status, error) {
	if !agent.Valid() {
		_, err := ParseAgent(string(agent))
		return Status{Agent: agent}, err
	}
	canonical := CanonicalSkillDir()
	status := Status{Agent: agent, Path: AgentSkillDir(agent), Canonical: canonical}
	info, err := os.Lstat(status.Path)
	if os.IsNotExist(err) {
		status.State = sourceUnlinkedState(src)
		status.Detail = src.detail
		return status, nil
	}
	if err != nil {
		return status, err
	}

	// On Windows, Go 1.23+ reports junctions as ModeIrregular rather than
	// ModeSymlink; detect them through Readlink as well. This matters because
	// weeco creates directory junctions on Windows.
	if info.Mode()&os.ModeSymlink != 0 || isReparseLink(status.Path) {
		status.Target = linkTarget(status.Path)
		if sameDir(status.Target, canonical) {
			status.Managed = true
			if _, err := os.Stat(status.Path); err != nil {
				status.State = StateBroken
				status.Detail = "link target is missing"
				return status, nil
			}
			if !src.exists {
				status.State = StateBroken
				status.Detail = src.detailOr("link target is not a usable skill source")
				return status, nil
			}
			if src.stale {
				status.State = StateSourceStale
				status.Detail = src.detail
				return status, nil
			}
			status.State = StateLinked
			return status, nil
		}
		status.State = StateForeign
		status.Detail = "link does not point at the canonical skill source"
		return status, nil
	}

	if info.IsDir() {
		if src.exists && copyMatches(status.Path, canonical) {
			status.State = StateCopy
			status.Detail = "real directory copy of the skill; not a link to the canonical source"
			return status, nil
		}
		status.State = StateConflict
		status.Detail = "real directory occupies the skill path"
		return status, nil
	}

	status.State = StateConflict
	status.Detail = "skill path is not a directory or link"
	return status, nil
}

func sourceUnlinkedState(src sourceStatus) State {
	switch {
	case !src.exists:
		return StateSourceMissing
	case src.stale:
		return StateSourceStale
	default:
		return StateUnlinked
	}
}

// linkTarget returns the absolute, cleaned destination of a symlink or Windows
// junction.
func linkTarget(path string) string {
	raw, err := os.Readlink(path)
	if err != nil {
		return ""
	}
	if !filepath.IsAbs(raw) {
		raw = filepath.Join(filepath.Dir(path), raw)
	}
	return filepath.Clean(raw)
}

// sameDir compares two paths as the same directory, resolving links when both
// sides exist.
func sameDir(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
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

// copyMatches reports whether dir is exactly the canonical tree: same relative
// file set and byte content. Extra or missing files make it unsafe to treat as
// a weeco-managed copy.
func copyMatches(dir, canonical string) bool {
	got, err := readSkillTree(dir)
	if err != nil {
		return false
	}
	want, err := readSkillTree(canonical)
	if err != nil {
		return false
	}
	if len(got) != len(want) {
		return false
	}
	for name, data := range want {
		other, ok := got[name]
		if !ok || string(other) != string(data) {
			return false
		}
	}
	return true
}
