package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"weeco/internal/skills"
	"weeco/internal/sysutil"
)

// installAssetSource exposes the CLI's embedded binary and skill files to the
// single-install helper.
type installAssetSource struct {
	version string
	binary  []byte
}

func (s installAssetSource) Version() string { return s.version }

func (s installAssetSource) Binary() ([]byte, error) { return s.binary, nil }

func (s installAssetSource) SkillFiles() ([]skills.SkillFile, error) {
	files, err := skillFiles()
	if err != nil {
		return nil, err
	}
	out := make([]skills.SkillFile, 0, len(files))
	for _, file := range files {
		out = append(out, skills.SkillFile{Name: file.name, Data: file.data})
	}
	return out, nil
}

func cmdInstall(args []string) int {
	fs, err := parseFlags(args, map[string]bool{"bin-dir": true})
	if err != nil {
		return fail(err)
	}
	for name := range fs.bools {
		if name != "help" && name != "force" && name != "dry-run" && name != "no-path" {
			return fail(fmt.Errorf("unknown install flag --%s", name))
		}
	}
	if helpRequested(fs) {
		fmt.Print(`usage: weeco install [--bin-dir PATH] [--force] [--dry-run] [--no-path]

Installs the unique weeco binary at ~/.weeco/bin/weeco, releases the canonical
skill source at ~/.weeco/skills/weeco, writes ~/.weeco/install.json and creates
a PATH shim (~/.local/bin/weeco; Windows %LOCALAPPDATA%\Weeco\bin).
--bin-dir overrides the shim directory. On Windows the install also adds the
default shim directory to the current user's PATH; --no-path skips that, and
WEECO_BIN_DIR or --bin-dir is never registered automatically. Agent skill
directories are not written; use the App or ` + "`weeco skill link --agent ID`" + ` to link them.
`)
		return 0
	}
	if len(fs.positionals) != 0 {
		return fail(fmt.Errorf("install does not accept positional arguments"))
	}

	options := skills.InstallOptions{Force: fs.bool("force"), DryRun: fs.bool("dry-run")}
	if dir := fs.value("bin-dir"); dir != "" {
		path, err := filepath.Abs(sysutil.ExpandHome(dir))
		if err != nil {
			return fail(err)
		}
		options.Shim = filepath.Join(path, skills.BinaryName())
	}

	self, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	binary, err := os.ReadFile(self)
	if err != nil {
		return fail(fmt.Errorf("read current binary: %w", err))
	}
	report, err := skills.Install(installAssetSource{version: Version, binary: binary}, options)
	if err != nil {
		return fail(err)
	}
	if !options.DryRun && !fs.bool("no-path") && options.Shim == "" {
		if _, err := os.Lstat(report.Shim); err == nil {
			changed, err := skills.RegisterUserPath(filepath.Dir(report.Shim))
			if err != nil {
				report.Warnings = append(report.Warnings, "PATH: "+err.Error())
			} else {
				report.PathUpdated = changed
			}
		}
	}
	printInstallReport(report)
	return 0
}

func printInstallReport(report skills.InstallReport) {
	prefix := ""
	if report.DryRun {
		prefix = "(dry-run) "
	}
	if report.Changed {
		fmt.Printf("%sinstalled weeco %s\n", prefix, report.Version)
	} else {
		fmt.Printf("%salready up to date: weeco %s\n", prefix, report.Version)
	}
	fmt.Printf("  binary:   %s\n", report.Binary)
	fmt.Printf("  skills:   %s (%s)\n", report.SkillDir, strings.Join(report.SkillFiles, ", "))
	fmt.Printf("  manifest: %s\n", report.Manifest)
	if report.Shim != "" {
		kind := report.ShimKind
		if kind == "" {
			kind = "executable"
		}
		fmt.Printf("  shim:     %s (%s)\n", report.Shim, kind)
	}
	if report.PathUpdated {
		fmt.Println("  path:     added the shim directory to the current user PATH (open a new terminal)")
	}
	if report.PreviousVersion != "" && report.PreviousVersion != report.Version {
		fmt.Printf("  previous: %s\n", report.PreviousVersion)
	}
	if report.Backup != "" {
		fmt.Printf("  backup:   %s\n", report.Backup)
	}
	for _, warning := range report.Warnings {
		fmt.Printf("warning: %s\n", warning)
	}
	if report.DryRun {
		fmt.Println("dry-run: no files changed")
		return
	}
	fmt.Println("next: link the skill from the App or run `weeco skill link --agent claude` for each agent")
	fmt.Println("note: " + skillRestartHint)
}
