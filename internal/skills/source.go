package skills

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"weeco/internal/sysutil"
)

// InstallManifest is written to ~/.weeco/install.json. Skills maps a path
// relative to SkillDir to its SHA-256 digest.
type InstallManifest struct {
	Schema          int               `json:"schema"`
	Version         string            `json:"version"`
	Binary          string            `json:"binary"`
	BinarySHA256    string            `json:"binary_sha256"`
	SkillDir        string            `json:"skill_dir"`
	Skills          map[string]string `json:"skills"`
	InstalledAt     string            `json:"installed_at"`
	PreviousVersion string            `json:"previous_version,omitempty"`
	Backup          string            `json:"backup,omitempty"`
}

// SkillFile is one file of an AssetSource skill payload. Name is relative to
// the canonical skill directory.
type SkillFile struct {
	Name string
	Data []byte
}

// AssetSource supplies the binary and skill payload bundled with the App.
type AssetSource interface {
	Version() string
	Binary() ([]byte, error)
	SkillFiles() ([]SkillFile, error)
}

type sourceStatus struct {
	// exists is true only for a real canonical skill directory that contains a
	// regular SKILL.md.
	exists bool
	// stale is true when the directory exists but its contents do not match
	// install.json, or when the metadata is missing or unreadable.
	stale  bool
	detail string
}

func (s sourceStatus) detailOr(fallback string) string {
	if s.detail != "" {
		return s.detail
	}
	return fallback
}

func readInstallManifest() (InstallManifest, bool, error) {
	var manifest InstallManifest
	found, err := sysutil.ReadJSONOr(InstallManifestPath(), &manifest)
	return manifest, found, err
}

// inspectSource checks the canonical skill directory against install.json.
func inspectSource() sourceStatus {
	dir := CanonicalSkillDir()
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return sourceStatus{detail: "canonical skill source is missing"}
	}
	if err != nil {
		return sourceStatus{stale: true, detail: "cannot inspect canonical skill source: " + err.Error()}
	}
	if !info.IsDir() {
		return sourceStatus{stale: true, detail: "canonical skill path is not a real directory"}
	}
	skillInfo, err := os.Lstat(filepath.Join(dir, "SKILL.md"))
	if os.IsNotExist(err) {
		return sourceStatus{stale: true, detail: "canonical skill source has no SKILL.md"}
	}
	if err != nil {
		return sourceStatus{stale: true, detail: "cannot inspect SKILL.md: " + err.Error()}
	}
	if !skillInfo.Mode().IsRegular() {
		return sourceStatus{stale: true, detail: "canonical SKILL.md is not a regular file"}
	}

	var manifest InstallManifest
	found, err := sysutil.ReadJSONOr(InstallManifestPath(), &manifest)
	if err != nil {
		return sourceStatus{stale: true, detail: err.Error()}
	}
	if !found {
		return sourceStatus{exists: true, stale: true, detail: "install metadata ~/.weeco/install.json is missing"}
	}
	if manifest.Version == "" || len(manifest.Skills) == 0 {
		return sourceStatus{exists: true, stale: true, detail: "install metadata has no version or skill hashes"}
	}
	if manifest.SkillDir != "" && filepath.Clean(manifest.SkillDir) != filepath.Clean(dir) {
		return sourceStatus{exists: true, stale: true, detail: "install metadata points at a different skill directory: " + manifest.SkillDir}
	}

	current, err := readSkillTree(dir)
	if err != nil {
		return sourceStatus{exists: true, stale: true, detail: err.Error()}
	}
	for name, want := range manifest.Skills {
		data, ok := current[name]
		if !ok {
			return sourceStatus{exists: true, stale: true, detail: "installed skill file is missing: " + name}
		}
		if sysutil.SHA256Bytes(data) != want {
			return sourceStatus{exists: true, stale: true, detail: "installed skill file changed: " + name}
		}
	}
	if len(current) != len(manifest.Skills) {
		var extra []string
		for name := range current {
			if _, ok := manifest.Skills[name]; !ok {
				extra = append(extra, name)
			}
		}
		sort.Strings(extra)
		return sourceStatus{exists: true, stale: true, detail: "unexpected files in canonical skill source: " + strings.Join(extra, ", ")}
	}
	return sourceStatus{exists: true}
}

// readSkillTree returns every regular file under dir keyed by slash-separated
// relative path. It never follows symlinks.
func readSkillTree(dir string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return os.ErrInvalid
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}
