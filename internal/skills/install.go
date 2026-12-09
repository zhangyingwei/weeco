package skills

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"weeco/internal/sysutil"
)

// InstallOptions controls a weeco install. Force replaces content weeco does
// not own after backing it up; DryRun only reports the plan.
type InstallOptions struct {
	Force  bool
	DryRun bool
	// Shim overrides the PATH shim path. Empty uses PathShim().
	Shim string
}

// InstallReport describes what Install changed and where the previous content
// was preserved.
type InstallReport struct {
	Version         string   `json:"version"`
	Binary          string   `json:"binary"`
	BinarySHA256    string   `json:"binary_sha256"`
	BinaryUpdated   bool     `json:"binary_updated"`
	SkillDir        string   `json:"skill_dir"`
	SkillFiles      []string `json:"skill_files"`
	SkillsUpdated   bool     `json:"skills_updated"`
	Manifest        string   `json:"manifest"`
	Shim            string   `json:"shim"`
	ShimKind        string   `json:"shim_kind,omitempty"`
	Backup          string   `json:"backup,omitempty"`
	PreviousVersion string   `json:"previous_version,omitempty"`
	Changed         bool     `json:"changed"`
	// PathUpdated reports that the install added the shim directory to the
	// current user's PATH (Windows only). It is set by the install command,
	// not by Install itself.
	PathUpdated bool     `json:"path_updated,omitempty"`
	DryRun      bool     `json:"dry_run,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
}

type preparedSkill struct {
	rel  string
	data []byte
	sha  string
}

// Install writes the single weeco binary, the canonical skill source, the
// install metadata and the PATH shim. Previous content is renamed into
// ~/.weeco/backups and restored if any later step fails.
func Install(src AssetSource, opts InstallOptions) (InstallReport, error) {
	shim := PathShim()
	if opts.Shim != "" {
		shim = opts.Shim
	}
	report := InstallReport{Binary: CanonicalBinary(), SkillDir: CanonicalSkillDir(), Shim: shim}
	if src == nil {
		return report, fmt.Errorf("asset source is nil")
	}
	version := strings.TrimSpace(src.Version())
	if version == "" {
		return report, fmt.Errorf("asset source has no version")
	}
	binary, err := src.Binary()
	if err != nil {
		return report, fmt.Errorf("read bundled binary: %w", err)
	}
	if len(binary) == 0 {
		return report, fmt.Errorf("bundled binary is empty")
	}
	files, err := prepareSkillFiles(src)
	if err != nil {
		return report, err
	}
	report.Version = version
	report.BinarySHA256 = sysutil.SHA256Bytes(binary)
	for _, file := range files {
		report.SkillFiles = append(report.SkillFiles, file.rel)
	}

	manifestPath := InstallManifestPath()
	previous, found, err := readInstallManifest()
	if err != nil {
		return report, err
	}
	if found {
		report.PreviousVersion = previous.Version
	}
	oldManifest, err := readManifestBytes(manifestPath, found)
	if err != nil {
		return report, err
	}
	if info, err := os.Lstat(manifestPath); err == nil && !info.Mode().IsRegular() {
		return report, fmt.Errorf("%w: install metadata is not a regular file: %s", ErrConflict, manifestPath)
	} else if err != nil && !os.IsNotExist(err) {
		return report, err
	}
	for _, target := range []string{report.Binary, report.SkillDir, manifestPath} {
		if err := checkRealParents(target); err != nil {
			return report, err
		}
	}

	binExists, binSame, binConflict, err := inspectBinary(report.Binary, binary)
	if err != nil {
		return report, err
	}
	binReplace := !binSame
	if binReplace && binConflict != "" && !opts.Force {
		return report, fmt.Errorf("%w: %s: %s", ErrConflict, binConflict, report.Binary)
	}

	skillState, err := inspectSkillDir(report.SkillDir, files, found, previous)
	if err != nil {
		return report, err
	}
	skillReplace := !skillState.current
	if skillReplace && skillState.conflict != "" && !opts.Force {
		return report, fmt.Errorf("%w: %s: %s", ErrConflict, skillState.conflict, report.SkillDir)
	}
	if skillReplace && skillState.exists && skillState.conflict == "" && !skillState.owned && !opts.Force {
		if len(skillState.unknown) > 0 {
			return report, fmt.Errorf("%w: %s contains unknown files not listed in %s: %s; review them, then retry with force to back them up",
				ErrConflict, report.SkillDir, manifestPath, strings.Join(skillState.unknown, ", "))
		}
		return report, fmt.Errorf("%w: %s is not recorded in %s; review it, then retry with force to back it up", ErrConflict, report.SkillDir, manifestPath)
	}

	manifestCurrent := manifestMatches(previous, found, version, report.Binary, report.BinarySHA256, report.SkillDir, files)
	report.Changed = binReplace || skillReplace || !manifestCurrent
	report.Manifest = manifestPath
	if opts.DryRun {
		report.DryRun = true
		report.BinaryUpdated = binReplace
		report.SkillsUpdated = skillReplace
		return report, nil
	}

	rollback := &installRollback{manifestPath: manifestPath, manifestExisted: found, manifestData: oldManifest}
	success := false
	defer func() {
		if !success {
			rollback.restore()
		}
	}()

	backups := &backupSet{label: previous.Version + "-to-" + version}
	if binReplace {
		if binExists {
			backup, err := backups.move(report.Binary, "bin/"+BinaryName())
			if err != nil {
				return report, err
			}
			rollback.moved = append(rollback.moved, movedPath{report.Binary, backup})
		}
		if err := sysutil.AtomicWriteMode(report.Binary, binary, 0o755); err != nil {
			return report, fmt.Errorf("write binary: %w", err)
		}
		rollback.created = append(rollback.created, report.Binary)
		report.BinaryUpdated = true
	}
	if skillReplace {
		var tree map[string][]byte
		var treeErr error
		if skillState.exists {
			tree, treeErr = readSkillTree(report.SkillDir)
			if !skillState.repair {
				switch {
				case treeErr != nil:
					backup, err := backups.move(report.SkillDir, "skills/weeco")
					if err != nil {
						return report, err
					}
					rollback.moved = append(rollback.moved, movedPath{report.SkillDir, backup})
				case len(tree) > 0:
					backup, err := backups.move(report.SkillDir, "skills/weeco")
					if err != nil {
						return report, err
					}
					rollback.moved = append(rollback.moved, movedPath{report.SkillDir, backup})
				default:
					if err := os.Remove(report.SkillDir); err != nil && !os.IsNotExist(err) {
						return report, err
					}
				}
			}
		}
		if skillState.repair {
			if treeErr != nil {
				return report, treeErr
			}
			created, err := writeMissingSkillFiles(report.SkillDir, files, tree)
			rollback.created = append(rollback.created, created...)
			if err != nil {
				return report, fmt.Errorf("repair skill source: %w", err)
			}
		} else {
			if err := writeSkillTree(report.SkillDir, files); err != nil {
				return report, fmt.Errorf("write skill source: %w", err)
			}
			rollback.created = append(rollback.created, report.SkillDir)
		}
		report.SkillsUpdated = true
	}

	if !manifestCurrent {
		manifest := InstallManifest{
			Schema:          1,
			Version:         version,
			Binary:          report.Binary,
			BinarySHA256:    report.BinarySHA256,
			SkillDir:        report.SkillDir,
			Skills:          skillHashes(files),
			InstalledAt:     sysutil.NowISO(),
			PreviousVersion: previous.Version,
			Backup:          backups.dir,
		}
		if err := sysutil.WriteJSON(manifestPath, manifest); err != nil {
			return report, fmt.Errorf("write install metadata: %w", err)
		}
	}

	kind, changed, warning := installShim(backups, shim)
	report.ShimKind = kind
	if changed {
		report.Changed = true
	}
	if warning != "" {
		report.Warnings = append(report.Warnings, warning)
	}
	if !pathDirOnPath(filepath.Dir(report.Shim)) {
		report.Warnings = append(report.Warnings, fmt.Sprintf("%s is not on PATH; add it to your shell profile", filepath.Dir(report.Shim)))
	}
	if backups.dir != "" {
		report.Backup = backups.dir
	}
	success = true
	return report, nil
}

func prepareSkillFiles(src AssetSource) ([]preparedSkill, error) {
	raw, err := src.SkillFiles()
	if err != nil {
		return nil, fmt.Errorf("read bundled skill files: %w", err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("bundled skill has no files")
	}
	seen := map[string]bool{}
	var files []preparedSkill
	hasSkill := false
	for _, file := range raw {
		rel := filepath.ToSlash(strings.TrimSpace(file.Name))
		if rel == "" || rel == "." || strings.Contains(rel, `\`) || path.IsAbs(rel) || path.Clean(rel) != rel {
			return nil, fmt.Errorf("invalid skill file name %q", file.Name)
		}
		if !filepath.IsLocal(filepath.FromSlash(rel)) {
			return nil, fmt.Errorf("skill file escapes the source directory: %q", file.Name)
		}
		if seen[rel] {
			return nil, fmt.Errorf("duplicate skill file %q", rel)
		}
		seen[rel] = true
		if rel == "SKILL.md" {
			hasSkill = true
		}
		files = append(files, preparedSkill{rel: rel, data: file.Data, sha: sysutil.SHA256Bytes(file.Data)})
	}
	if !hasSkill {
		return nil, fmt.Errorf("bundled skill is missing SKILL.md")
	}
	return files, nil
}

func readManifestBytes(path string, exists bool) ([]byte, error) {
	if !exists {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read install metadata: %w", err)
	}
	return data, nil
}

func inspectBinary(bin string, want []byte) (exists, same bool, conflict string, err error) {
	info, err := os.Lstat(bin)
	if os.IsNotExist(err) {
		return false, false, "", nil
	}
	if err != nil {
		return false, false, "", err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		return true, false, "canonical binary path is a link", nil
	case info.IsDir():
		return true, false, "canonical binary path is a directory", nil
	case !info.Mode().IsRegular():
		return true, false, "canonical binary path is not a regular file", nil
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		return true, false, "", err
	}
	return true, bytes.Equal(data, want), "", nil
}

type skillDirState struct {
	exists   bool
	current  bool
	owned    bool
	repair   bool
	unknown  []string
	conflict string
}

func inspectSkillDir(dir string, files []preparedSkill, manifestFound bool, manifest InstallManifest) (skillDirState, error) {
	var state skillDirState
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	state.exists = true
	if !info.IsDir() {
		state.conflict = "canonical skill path is not a real directory"
		return state, nil
	}
	tree, treeErr := readSkillTree(dir)
	if treeErr != nil {
		state.conflict = "cannot inspect canonical skill directory: " + treeErr.Error()
		return state, nil
	}
	state.current = skillTreeEqual(tree, files)
	state.owned = skillOwnedBy(tree, manifestFound, manifest)
	state.unknown = unknownSkillFiles(tree, manifestFound, manifest)
	if len(tree) == 0 {
		state.owned = true
	}
	// Missing files are repaired in place; changed existing content still goes
	// through the backup path.
	state.repair = state.owned && !state.current && skillTreeContentsMatch(tree, files)
	return state, nil
}

func skillTreeEqual(tree map[string][]byte, files []preparedSkill) bool {
	if len(tree) != len(files) {
		return false
	}
	for _, file := range files {
		data, ok := tree[file.rel]
		if !ok || !bytes.Equal(data, file.data) {
			return false
		}
	}
	return true
}

func skillOwnedBy(tree map[string][]byte, found bool, manifest InstallManifest) bool {
	if !found {
		return false
	}
	for name := range tree {
		if _, ok := manifest.Skills[name]; !ok {
			return false
		}
	}
	return true
}

func unknownSkillFiles(tree map[string][]byte, found bool, manifest InstallManifest) []string {
	var unknown []string
	for name := range tree {
		if !found {
			unknown = append(unknown, name)
			continue
		}
		if _, ok := manifest.Skills[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	return unknown
}

// skillTreeContentsMatch reports whether every present file equals the bundled
// payload. Missing files do not affect this check.
func skillTreeContentsMatch(tree map[string][]byte, files []preparedSkill) bool {
	wanted := make(map[string][]byte, len(files))
	for _, file := range files {
		wanted[file.rel] = file.data
	}
	for name, data := range tree {
		want, ok := wanted[name]
		if !ok || !bytes.Equal(data, want) {
			return false
		}
	}
	return true
}

func manifestMatches(manifest InstallManifest, found bool, version, bin, binHash, skillDir string, files []preparedSkill) bool {
	if !found {
		return false
	}
	if manifest.Version != version || manifest.Binary != bin || manifest.BinarySHA256 != binHash || manifest.SkillDir != skillDir {
		return false
	}
	want := skillHashes(files)
	if len(manifest.Skills) != len(want) {
		return false
	}
	for name, hash := range want {
		if manifest.Skills[name] != hash {
			return false
		}
	}
	return true
}

func skillHashes(files []preparedSkill) map[string]string {
	hashes := make(map[string]string, len(files))
	for _, file := range files {
		hashes[file.rel] = file.sha
	}
	return hashes
}

func writeMissingSkillFiles(dir string, files []preparedSkill, tree map[string][]byte) ([]string, error) {
	var written []string
	for _, file := range files {
		if _, ok := tree[file.rel]; ok {
			continue
		}
		target := filepath.Join(dir, filepath.FromSlash(file.rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return written, err
		}
		if err := sysutil.AtomicWriteMode(target, file.data, 0o644); err != nil {
			return written, err
		}
		written = append(written, target)
	}
	return written, nil
}

func writeSkillTree(dir string, files []preparedSkill) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, file := range files {
		target := filepath.Join(dir, filepath.FromSlash(file.rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := sysutil.AtomicWriteMode(target, file.data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

type movedPath struct {
	original string
	backup   string
}

type installRollback struct {
	manifestPath    string
	manifestExisted bool
	manifestData    []byte
	moved           []movedPath
	created         []string
}

func (r *installRollback) restore() {
	for i := len(r.created) - 1; i >= 0; i-- {
		_ = os.RemoveAll(r.created[i])
	}
	for i := len(r.moved) - 1; i >= 0; i-- {
		_ = os.MkdirAll(filepath.Dir(r.moved[i].original), 0o755)
		_ = os.Rename(r.moved[i].backup, r.moved[i].original)
	}
	if r.manifestExisted {
		if r.manifestData != nil {
			_ = sysutil.AtomicWrite(r.manifestPath, r.manifestData)
		}
	} else {
		_ = os.Remove(r.manifestPath)
	}
}

// installShim makes the PATH entry point at the canonical binary. A shim
// failure is reported as a warning: the binary and skill source still work.
func installShim(backups *backupSet, shim string) (kind string, changed bool, warning string) {
	target := CanonicalBinary()
	if err := checkRealParents(shim); err != nil {
		return "", false, "PATH shim: " + err.Error()
	}
	info, err := os.Lstat(shim)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(shim), 0o755); err != nil {
			return "", false, "PATH shim: " + err.Error()
		}
		kind, err := createShim(shim, target)
		if err != nil {
			return "", false, "PATH shim: " + err.Error()
		}
		return kind, true, ""
	}
	if err != nil {
		return "", false, "PATH shim: " + err.Error()
	}
	if info.IsDir() {
		return "", false, fmt.Sprintf("conflict: PATH shim path is a directory: %s", shim)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		if sameDir(linkTarget(shim), target) {
			return LinkKindSymlink, false, ""
		}
		return replaceShim(shim, target, backups)
	}
	data, err := os.ReadFile(shim)
	if err != nil {
		return "", false, "PATH shim: " + err.Error()
	}
	if runtime.GOOS == "windows" {
		targetData, err := os.ReadFile(target)
		if err == nil && bytes.Equal(data, targetData) {
			// A regular file is a valid Windows shim (hardlink or copy).
			return "", false, ""
		}
	}
	return replaceShim(shim, target, backups)
}

func replaceShim(shim, target string, backups *backupSet) (string, bool, string) {
	backup, err := backups.move(shim, "shim/"+BinaryName())
	if err != nil {
		return "", false, "PATH shim: " + err.Error()
	}
	kind, err := createShim(shim, target)
	if err != nil {
		_ = os.Rename(backup, shim)
		return "", false, "PATH shim: " + err.Error()
	}
	return kind, true, ""
}

func pathDirOnPath(dir string) bool {
	target := filepath.Clean(dir)
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		entry = filepath.Clean(entry)
		if runtime.GOOS == "windows" {
			if strings.EqualFold(entry, target) {
				return true
			}
			continue
		}
		if entry == target {
			return true
		}
	}
	return false
}
