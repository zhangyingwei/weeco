package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Link kinds reported by InstallReport and used in status details.
const (
	LinkKindSymlink  = "symlink"
	LinkKindJunction = "junction"
	LinkKindHardlink = "hardlink"
	LinkKindCopy     = "copy"
)

// LinkOptions controls how an existing non-weeco path is handled. Backup must
// be set only after the caller asked the user; weeco never silently moves a
// real directory or a foreign link.
type LinkOptions struct {
	Backup bool
}

// Link creates the agent skill link when the canonical source is usable.
func Link(agent AgentID) (Status, error) {
	return LinkWithOptions(agent, LinkOptions{})
}

// LinkWithOptions creates or repairs the agent skill link.
func LinkWithOptions(agent AgentID, opts LinkOptions) (Status, error) {
	if _, err := ParseAgent(string(agent)); err != nil {
		return Status{Agent: agent}, err
	}
	src := inspectSource()
	status, err := detectWith(agent, src)
	if err != nil {
		return status, err
	}
	if !src.exists {
		return status, fmt.Errorf("%w: %s", ErrSourceMissing, src.detailOr("run install to release the weeco skill source"))
	}

	backupPath := ""
	switch status.State {
	case StateLinked:
		return status, nil
	case StateSourceStale:
		// A link already points at the source; the source itself needs install.
		if status.Managed {
			return status, nil
		}
	case StateUnlinked:
		// Create below.
	case StateBroken:
		if err := os.Remove(status.Path); err != nil {
			return status, fmt.Errorf("remove dangling link %s: %w", status.Path, err)
		}
	case StateCopy, StateForeign, StateConflict:
		if !opts.Backup {
			return status, fmt.Errorf("%w: %s at %s; review it, then retry with backup to preserve a copy", ErrConflict, status.State, status.Path)
		}
		backup, err := backupMove(status.Path, string(agent), "weeco")
		if err != nil {
			return status, err
		}
		backupPath = backup
	default:
		return status, fmt.Errorf("cannot link from state %q", status.State)
	}

	if err := checkRealParents(AgentSkillDir(agent)); err != nil {
		return status, err
	}
	if err := os.MkdirAll(filepath.Dir(status.Path), 0o755); err != nil {
		return status, err
	}
	_, linkErr := createDirLink(status.Path, CanonicalSkillDir())
	if linkErr != nil {
		if runtime.GOOS != "windows" {
			return status, linkErr
		}
		// Windows: a junction can fail on restricted volumes; fall back to a
		// materialised copy and report it as such, never as a link.
		if err := copySkillDir(CanonicalSkillDir(), status.Path); err != nil {
			_ = os.RemoveAll(status.Path)
			return status, fmt.Errorf("create junction: %v; copy fallback: %w", linkErr, err)
		}
		next, err := detectWith(agent, inspectSource())
		next.Detail = fmt.Sprintf("junction unavailable (%v); installed a copy", linkErr)
		return next, err
	}
	next, err := detectWith(agent, inspectSource())
	if err != nil {
		return next, err
	}
	if backupPath != "" {
		if next.Detail != "" {
			next.Detail += "; "
		}
		next.Detail += "previous path backed up to " + backupPath
	}
	if next.State != StateLinked && next.State != StateSourceStale {
		return next, fmt.Errorf("created link but verification reports state %q", next.State)
	}
	return next, nil
}

// Unlink removes a weeco-managed link, or a byte-identical materialised copy.
// Foreign links and real directories are never touched.
func Unlink(agent AgentID) (Status, error) {
	if _, err := ParseAgent(string(agent)); err != nil {
		return Status{Agent: agent}, err
	}
	src := inspectSource()
	status, err := detectWith(agent, src)
	if err != nil {
		return status, err
	}
	switch status.State {
	case StateUnlinked, StateSourceMissing, StateSourceStale:
		if !status.Managed {
			return status, nil
		}
		if err := os.Remove(status.Path); err != nil {
			return status, err
		}
	case StateLinked, StateBroken:
		if !status.Managed {
			return status, fmt.Errorf("%w: refusing to remove %s", ErrConflict, status.Path)
		}
		if err := os.Remove(status.Path); err != nil {
			return status, fmt.Errorf("remove link %s: %w", status.Path, err)
		}
	case StateCopy:
		if !src.exists || !copyMatches(status.Path, CanonicalSkillDir()) {
			return status, fmt.Errorf("%w: copy at %s differs from the canonical source; refusing to delete it", ErrConflict, status.Path)
		}
		if err := os.RemoveAll(status.Path); err != nil {
			return status, fmt.Errorf("remove skill copy %s: %w", status.Path, err)
		}
	case StateForeign, StateConflict:
		return status, fmt.Errorf("%w: %s is not managed by weeco; refusing to remove it", ErrConflict, status.Path)
	default:
		return status, fmt.Errorf("cannot unlink from state %q", status.State)
	}
	return detectWith(agent, inspectSource())
}

// backupMove renames a path into ~/.weeco/backups and returns the new path.
// Renames keep the operation atomic on one filesystem and never copy user data
// through a link.
func backupMove(path, agent, leaf string) (string, error) {
	dir, err := newBackupDir(agent)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(dir, leaf)
	if err := os.Rename(path, dest); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("backup %s: %w", path, err)
	}
	return dest, nil
}

// copySkillDir materialises the canonical skill tree at dst. dst must not
// already exist.
func copySkillDir(src, dst string) error {
	files, err := readSkillTree(src)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("copy destination already exists: %s", dst)
	} else if !os.IsNotExist(err) {
		return err
	}
	for name, data := range files {
		path := filepath.Join(dst, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
