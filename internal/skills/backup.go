package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// newBackupDir creates one backup directory under ~/.weeco/backups.
func newBackupDir(prefix string) (string, error) {
	if err := checkRealParents(BackupRoot()); err != nil {
		return "", err
	}
	if err := os.MkdirAll(BackupRoot(), 0o755); err != nil {
		return "", err
	}
	stamp := time.Now().UTC().Format("20060102T150405")
	return os.MkdirTemp(BackupRoot(), stamp+"-"+safeBackupLabel(prefix)+"-")
}

// backupSet groups one install's replaced files under a single directory.
type backupSet struct {
	label string
	dir   string
}

func (b *backupSet) move(path, rel string) (string, error) {
	if b.dir == "" {
		dir, err := newBackupDir(b.label)
		if err != nil {
			return "", err
		}
		b.dir = dir
	}
	dest := filepath.Join(b.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(path, dest); err != nil {
		return "", fmt.Errorf("backup %s: %w", path, err)
	}
	return dest, nil
}

func safeBackupLabel(label string) string {
	label = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		}
		return '_'
	}, label)
	label = strings.Trim(label, "._-")
	if label == "" {
		return "install"
	}
	return label
}
