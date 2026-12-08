package main

import (
	"bytes"
	"debug/buildinfo"
	"debug/macho"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// runVerify inspects what mygo build produced: each target's resource
// directory must hold the CLI of that target, the skill files and the
// version metadata, and nothing of another platform.
func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	rootFlag := fs.String("root", ".", "repository root")
	distFlag := fs.String("dist", "", "build output directory (default: desktop/<out from mygo.json>)")
	platformsFlag := fs.String("platforms", "", "targets to verify (default: every <goos>-<goarch> under the output directory)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	root, err := absRoot(*rootFlag)
	if err != nil {
		return err
	}
	version, err := readVersion(root)
	if err != nil {
		return err
	}
	cfg, _, err := readMygoConfig(root)
	if err != nil {
		return err
	}
	out := cfg.Out
	if out == "" {
		out = "dist"
	}
	dist := *distFlag
	if dist == "" {
		dist = filepath.Join(root, desktopRel, out)
	}
	if !filepath.IsAbs(dist) {
		dist = filepath.Join(root, dist)
	}
	var want map[string]bool
	if strings.TrimSpace(*platformsFlag) != "" {
		dirs, err := parseBuildTargets(*platformsFlag)
		if err != nil {
			return err
		}
		want = map[string]bool{}
		for _, dir := range dirs {
			want[dir] = true
		}
	}
	entries, err := os.ReadDir(dist)
	if err != nil {
		return fmt.Errorf("reading %s: %w", dist, err)
	}
	var lines []string
	var problems []error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		m := platformDirRE.FindStringSubmatch(e.Name())
		if m == nil || (want != nil && !want[e.Name()]) {
			continue
		}
		t := target{GOOS: m[1], GOARCH: m[2]}
		info, err := verifyArtifact(root, filepath.Join(dist, e.Name()), t, version, cfg.Version)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		lines = append(lines, info)
	}
	if len(problems) > 0 {
		for _, err := range problems {
			fmt.Fprintln(os.Stderr, "desktoppack:", err)
		}
		return fmt.Errorf("%d artifact(s) failed verification", len(problems))
	}
	if len(lines) == 0 {
		return fmt.Errorf("no <goos>-<goarch> build directories in %s", dist)
	}
	for _, l := range lines {
		fmt.Println(l)
	}
	fmt.Printf("verified %d artifact(s) of app %s in %s\n", len(lines), cfg.Version, relTo(root, dist))
	return nil
}

var appBundleRE = regexp.MustCompile(`\.app$`)

func verifyArtifact(root, dir string, t target, version, appVersion string) (string, error) {
	resourceRoot := dir
	if t.GOOS == "darwin" {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", err
		}
		var apps []string
		for _, e := range entries {
			if e.IsDir() && appBundleRE.MatchString(e.Name()) {
				apps = append(apps, e.Name())
			}
		}
		if len(apps) != 1 {
			return "", fmt.Errorf("%s: want one .app, found %d", dir, len(apps))
		}
		resourceRoot = filepath.Join(dir, apps[0], "Contents", "Resources")
		if runtime.GOOS == "darwin" {
			plist := filepath.Join(dir, apps[0], "Contents", "Info.plist")
			out, err := exec.Command("plutil", "-extract", "CFBundleShortVersionString", "raw", plist).Output()
			if err != nil {
				return "", fmt.Errorf("%s: reading CFBundleShortVersionString: %w", plist, err)
			}
			if got := strings.TrimSpace(string(out)); got != appVersion {
				return "", fmt.Errorf("%s: bundle version is %s, mygo.json says %s", plist, got, appVersion)
			}
		}
	}
	bin := filepath.Join(resourceRoot, filepath.FromSlash(cliRel), t.exeName())
	sha, size, err := fileSHA(bin)
	if err != nil {
		return "", fmt.Errorf("%s: the app does not carry the %s CLI: %w", relTo(root, resourceRoot), t, err)
	}

	// The version metadata and skill files the app reads at runtime must
	// be exactly the staged ones, which check validated against the source.
	staged := filepath.Join(root, resourcesRel)
	got, err := os.ReadFile(filepath.Join(resourceRoot, versionJSONName))
	if err != nil {
		return "", fmt.Errorf("%s: %w", relTo(root, resourceRoot), err)
	}
	want, err := os.ReadFile(filepath.Join(staged, versionJSONName))
	if err != nil {
		return "", err
	}
	if !bytes.Equal(got, want) {
		return "", fmt.Errorf("%s/%s differs from the staged one", relTo(root, resourceRoot), versionJSONName)
	}
	if err := verifyFonts(resourceRoot, staged); err != nil {
		return "", err
	}
	for _, name := range skillNames() {
		have, err := os.ReadFile(filepath.Join(resourceRoot, "skills", "weeco", name))
		if err != nil {
			return "", fmt.Errorf("%s: skill %s: %w", relTo(root, resourceRoot), name, err)
		}
		src, err := os.ReadFile(filepath.Join(root, sourceSkillsRel, name))
		if err != nil {
			return "", err
		}
		if !bytes.Equal(have, src) {
			return "", fmt.Errorf("%s: skill %s differs from the source", relTo(root, resourceRoot), name)
		}
	}

	if t.GOARCH == "universal" {
		if err := verifyUniversal(bin); err != nil {
			return "", err
		}
	} else {
		stagedBin := filepath.Join(staged, t.dir(), cliRel, t.exeName())
		stagedSHA, _, err := fileSHA(stagedBin)
		if err != nil {
			return "", err
		}
		if sha != stagedSHA {
			return "", fmt.Errorf("%s (sha256 %s) is not the staged %s CLI (sha256 %s)", bin, sha, t, stagedSHA)
		}
		if err := verifyBinary(bin, t); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%-16s %7.1f MiB  sha256 %s  %s", t, float64(size)/(1<<20), sha[:12], relTo(root, resourceRoot)), nil
}

// verifyFonts checks that the app carries the bundled Inter faces
// byte-for-byte when they were staged.
func verifyFonts(resourceRoot, staged string) error {
	src := filepath.Join(staged, "fonts")
	if _, err := os.Stat(filepath.Join(src, fontNames()[0])); err != nil {
		return nil // a build without bundled fonts falls back to system fonts
	}
	for _, name := range fontNames() {
		want, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			return err
		}
		got, err := os.ReadFile(filepath.Join(resourceRoot, "fonts", name))
		if err != nil {
			return fmt.Errorf("%s: bundled font %s: %w", resourceRoot, name, err)
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("%s: bundled font %s differs from the staged one", resourceRoot, name)
		}
	}
	return nil
}

func verifyBinary(bin string, t target) error {
	bi, err := buildinfo.ReadFile(bin)
	if err != nil {
		return fmt.Errorf("%s: %w", bin, err)
	}
	settings := buildinfoSettings(bi)
	if settings["GOOS"] != t.GOOS || settings["GOARCH"] != t.GOARCH {
		return fmt.Errorf("%s is %s/%s, want %s", bin, settings["GOOS"], settings["GOARCH"], t)
	}
	return nil
}

// verifyUniversal checks a darwin/universal CLI: both slices present and
// built for darwin.
func verifyUniversal(bin string) error {
	f, err := macho.OpenFat(bin)
	if err != nil {
		return fmt.Errorf("%s is not a universal binary: %w", bin, err)
	}
	defer f.Close()
	raw, err := os.Open(bin)
	if err != nil {
		return err
	}
	defer raw.Close()
	if len(f.Arches) != 2 {
		return fmt.Errorf("%s has %d architectures, want arm64 and amd64", bin, len(f.Arches))
	}
	seen := map[string]bool{}
	for _, a := range f.Arches {
		bi, err := buildinfo.Read(io.NewSectionReader(raw, int64(a.Offset), int64(a.Size)))
		if err != nil {
			return fmt.Errorf("%s: reading the %s slice: %w", bin, a.Cpu, err)
		}
		settings := buildinfoSettings(bi)
		if settings["GOOS"] != "darwin" {
			return fmt.Errorf("%s: the %s slice is for %s", bin, a.Cpu, settings["GOOS"])
		}
		seen[settings["GOARCH"]] = true
	}
	for _, arch := range []string{"arm64", "amd64"} {
		if !seen[arch] {
			return fmt.Errorf("%s has no %s slice", bin, arch)
		}
	}
	return nil
}
