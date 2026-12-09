package main

import (
	"crypto/ed25519"
	"debug/buildinfo"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var platformDirRE = regexp.MustCompile(`^(darwin|linux|windows)-([a-z0-9]+)$`)

// runCheck proves the staged resources are complete and that app, CLI and
// skill versions agree before mygo build turns them into installers.
func runCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	rootFlag := fs.String("root", ".", "repository root")
	require := fs.String("require", "", `resource directories that must be present: "matrix", "host", or a platform list`)
	noExec := fs.Bool("no-exec", false, "do not run the host CLI")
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
	defaultVersion, err := goVersionDefault(root)
	if err != nil {
		return err
	}
	if defaultVersion != version {
		return fmt.Errorf("VERSION is %s but internal/commands.Version defaults to %s", version, defaultVersion)
	}
	cfg, cfgPath, err := readMygoConfig(root)
	if err != nil {
		return err
	}
	if cfg.Version == "" {
		return fmt.Errorf("%s has no version; the app bundle needs one", cfgPath)
	}
	if cfg.Updates != nil {
		if err := checkUpdates(cfg, cfgPath, root); err != nil {
			return err
		}
	}
	if err := checkResourcesExclude(cfg, cfgPath); err != nil {
		return err
	}

	resources := filepath.Join(root, resourcesRel)
	if _, err := os.Stat(filepath.Join(resources, "weeco")); err == nil {
		return fmt.Errorf("%s exists and would ship to every platform; remove it", filepath.Join(resources, "weeco"))
	}
	skillsSrc := filepath.Join(root, sourceSkillsRel)
	srcHash, err := hashSkills(skillsSrc)
	if err != nil {
		return err
	}
	m, err := readMeta(filepath.Join(resources, versionJSONName))
	if err != nil {
		return fmt.Errorf("reading staged metadata: %w", err)
	}
	switch {
	case m.Schema != metaSchema:
		return fmt.Errorf("%s has schema %d, want %d", versionJSONName, m.Schema, metaSchema)
	case m.AppVersion != cfg.Version:
		return fmt.Errorf("%s names app version %s, %s has %s", versionJSONName, m.AppVersion, cfgPath, cfg.Version)
	case m.CLIVersion != version:
		return fmt.Errorf("%s names CLI version %s, VERSION is %s", versionJSONName, m.CLIVersion, version)
	case m.SkillsVersion != version || m.SkillsHash != srcHash:
		return fmt.Errorf("%s names skill %s (hash %s), want %s hash %s; run stage again", versionJSONName, m.SkillsVersion, m.SkillsHash, version, srcHash)
	}
	if err := checkStagedSkills(root, resources); err != nil {
		return err
	}
	if err := checkFonts(root, resources); err != nil {
		return err
	}
	fmt.Printf("versions agree: app=%s cli=%s skill=%s (sha256 %s)\n", cfg.Version, version, version, srcHash[:12])

	// Every platform directory under resources must be a complete,
	// correctly built staging, and nothing named like a platform may slip
	// through to all platforms.
	entries, err := os.ReadDir(resources)
	if err != nil {
		return fmt.Errorf("reading %s: %w", resources, err)
	}
	seen := map[string]bool{}
	var problems []error
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "skills" {
			continue
		}
		dir := e.Name()
		m := platformDirRE.FindStringSubmatch(dir)
		if m == nil {
			if looksLikePlatformAlias(dir) {
				problems = append(problems, fmt.Errorf("%s would ship to every platform; name platform resources <goos>-<goarch>", filepath.Join(resourcesRel, dir)))
			}
			continue
		}
		t := target{GOOS: m[1], GOARCH: m[2]}
		seen[dir] = true
		info, err := checkPlatformDir(root, resources, t, version)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		fmt.Println(info)
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	required, err := parseRequire(*require)
	if err != nil {
		return err
	}
	for _, dir := range required {
		if !seen[dir] {
			problems = append(problems, fmt.Errorf("%s is missing; stage that platform before building it", filepath.Join(resourcesRel, dir)))
		}
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	if len(seen) == 0 {
		return fmt.Errorf("no platform resources under %s; run stage first", resourcesRel)
	}

	if !*noExec {
		host := target{GOOS: hostGOOS(), GOARCH: hostGOARCH()}
		if seen[host.dir()] {
			bin := filepath.Join(resources, host.dir(), cliRel, host.exeName())
			out, err := exec.Command(bin, "version").CombinedOutput()
			if err != nil {
				return fmt.Errorf("running %s version: %w\n%s", bin, err, out)
			}
			want := "weeco " + version
			if got := strings.TrimSpace(string(out)); got != want {
				return fmt.Errorf("%s version says %q, want %q", bin, got, want)
			}
			fmt.Printf("host CLI reports %q\n", want)
		}
	}
	if secrets := scanSecrets(root); len(secrets) > 0 {
		return fmt.Errorf("private key material in the repository: %s", strings.Join(secrets, ", "))
	}
	fmt.Println("check passed")
	return nil
}

func checkStagedSkills(root, resources string) error {
	src := filepath.Join(root, sourceSkillsRel)
	dst := filepath.Join(resources, "skills", "weeco")
	entries, err := os.ReadDir(dst)
	if err != nil {
		return fmt.Errorf("staged skills: %w", err)
	}
	want := map[string]bool{}
	for _, name := range skillNames() {
		want[name] = true
		wantB, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			return err
		}
		gotB, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil {
			return fmt.Errorf("staged skill %s: %w", name, err)
		}
		if string(gotB) != string(wantB) {
			return fmt.Errorf("staged skill %s differs from %s; run stage again", name, filepath.Join(sourceSkillsRel, name))
		}
	}
	for _, e := range entries {
		if !e.IsDir() && !want[e.Name()] {
			return fmt.Errorf("staged skills hold %s, which the weeco skill does not ship; run stage again", e.Name())
		}
	}
	return nil
}

// checkFonts validates the bundled faces: present together, readable by a
// text engine, and their OFL licenses beside them.
func checkFonts(root, resources string) error {
	dir := filepath.Join(resources, "fonts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	present := map[string]bool{}
	for _, e := range entries {
		present[e.Name()] = true
	}
	var problems []error
	for _, name := range fontNames() {
		if !present[name] {
			problems = append(problems, fmt.Errorf("%s is missing next to the other bundled faces", filepath.Join(resourcesRel, "fonts", name)))
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if !isFontFile(b) {
			problems = append(problems, fmt.Errorf("%s is not a TrueType/OpenType font", name))
		}
	}
	for _, name := range fontLicenseNames() {
		if !present[name] {
			problems = append(problems, fmt.Errorf("%s: the bundled faces need %s", filepath.Join(resourcesRel, "fonts"), name))
		}
	}
	return errors.Join(problems...)
}

// isFontFile reports whether data starts with a TrueType, OpenType or
// collection header.
func isFontFile(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	switch string(data[:4]) {
	case "OTTO", "true", "ttcf":
		return true
	}
	return data[0] == 0 && data[1] == 1 && data[2] == 0 && data[3] == 0
}

// checkPlatformDir validates one staged CLI and its sidecar, which ties the
// binary to the version and to the platform directory it sits in.
func checkPlatformDir(root, resources string, t target, version string) (string, error) {
	if _, err := os.Stat(filepath.Join(resources, t.dir(), "weeco")); err == nil {
		return "", fmt.Errorf("%s/weeco is the old CLI layout and collides with the Linux app executable; stage again", filepath.Join(resourcesRel, t.dir()))
	}
	dir := filepath.Join(resources, t.dir(), cliRel)
	bin := filepath.Join(dir, t.exeName())
	sha, size, err := fileSHA(bin)
	if err != nil {
		return "", fmt.Errorf("%s: %w", filepath.Join(resourcesRel, t.dir()), err)
	}
	sc, err := readSidecar(filepath.Join(root, packRel, t.dir()+".json"))
	if err != nil {
		return "", fmt.Errorf("%s: %w", filepath.Join(packRel, t.dir()+".json"), err)
	}
	switch {
	case sc.Platform != t.String():
		return "", fmt.Errorf("%s names platform %s, want %s", t.dir(), sc.Platform, t.String())
	case sc.CLIVersion != version:
		return "", fmt.Errorf("%s was staged for CLI %s, VERSION is %s", t.dir(), sc.CLIVersion, version)
	case sc.SHA256 != sha || sc.Size != size:
		return "", fmt.Errorf("%s changed after staging (sha256 %s, sidecar has %s); stage again", bin, sha, sc.SHA256)
	}
	bi, err := buildinfo.ReadFile(bin)
	if err != nil {
		return "", fmt.Errorf("%s is not a Go binary: %w", bin, err)
	}
	settings := buildinfoSettings(bi)
	if settings["GOOS"] != t.GOOS || settings["GOARCH"] != t.GOARCH {
		return "", fmt.Errorf("%s is built for %s/%s, want %s", bin, settings["GOOS"], settings["GOARCH"], t)
	}
	return fmt.Sprintf("%-16s %7.1f MiB  sha256 %s", t, float64(size)/(1<<20), sha[:12]), nil
}

func readSidecar(path string) (sidecar, error) {
	var sc sidecar
	b, err := os.ReadFile(path)
	if err != nil {
		return sc, err
	}
	if err := json.Unmarshal(b, &sc); err != nil {
		return sc, err
	}
	return sc, nil
}

// checkResourcesExclude refuses an exclusion that would leave the CLI or the
// skill out of the app.
func checkResourcesExclude(cfg mygoConfig, cfgPath string) error {
	first := func(p string) string {
		p = strings.TrimPrefix(p, "/")
		if i := strings.IndexByte(p, '/'); i >= 0 {
			return p[:i]
		}
		return p
	}
	for _, p := range cfg.ResourcesExclude {
		f := first(p)
		if f == "**" || matchSimple(f, "weeco") || matchSimple(f, "skills") {
			return fmt.Errorf("%s: resourcesExclude %q would leave the CLI or the skill out of the app", cfgPath, p)
		}
	}
	return nil
}

func matchSimple(pattern, name string) bool {
	ok, err := filepath.Match(pattern, name)
	return err == nil && ok
}

// checkUpdates validates the updater settings of mygo.json: the public key,
// the desktop-v tag prefix that keeps desktop releases apart from CLI ones,
// and a private key that stays out of the repository.
func checkUpdates(cfg mygoConfig, cfgPath, root string) error {
	u := cfg.Updates
	if u.PublicKey == "" {
		return fmt.Errorf("%s: updates.publicKey is empty; run go tool mygo keygen", cfgPath)
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(u.PublicKey))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return fmt.Errorf("%s: updates.publicKey is not the base64 Ed25519 key go tool mygo keygen writes", cfgPath)
	}
	if strings.Count(u.GitHub, "/") != 1 {
		return fmt.Errorf("%s: updates.github %q is not owner/name", cfgPath, u.GitHub)
	}
	if u.TagPrefix != "desktop-v" {
		return fmt.Errorf("%s: updates.tagPrefix is %q, want desktop-v so desktop releases do not collide with CLI v tags", cfgPath, u.TagPrefix)
	}
	if u.PrivateKey != "" {
		p := u.PrivateKey
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, desktopRel, p)
		}
		if rel, err := filepath.Rel(root, p); err == nil && !strings.HasPrefix(rel, "..") {
			return fmt.Errorf("%s: updates.privateKey %q is inside the repository; keep it outside or set MYGO_UPDATER_PRIVATE_KEY", cfgPath, u.PrivateKey)
		}
	}
	return nil
}

func looksLikePlatformAlias(name string) bool {
	lower := strings.ToLower(name)
	for _, prefix := range []string{"macos", "mac", "osx", "win32", "win64", "win", "darwin", "linux", "windows"} {
		if strings.HasPrefix(lower, prefix+"-") || strings.HasPrefix(lower, prefix+"_") {
			return true
		}
	}
	return false
}

var secretNameRE = regexp.MustCompile(`(?i)(^id_(rsa|ed25519|ecdsa)$|\.(key|pfx|p12|pem)$|^mygo-update\.key$)`)

// scanSecrets finds private key material committed or staged by accident.
func scanSecrets(root string) []string {
	var found []string
	skip := map[string]bool{".git": true, "dist": true, ".pack": true, ".mygo": true, "node_modules": true, ".packtmp": true}
	var walk func(dir string)
	walk = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			p := filepath.Join(dir, name)
			if e.IsDir() {
				if skip[name] {
					continue
				}
				walk(p)
				continue
			}
			if strings.HasSuffix(name, ".pub") {
				continue
			}
			if secretNameRE.MatchString(name) {
				found = append(found, relTo(root, p))
				continue
			}
			info, err := e.Info()
			if err != nil || info.Size() > 1<<20 {
				continue
			}
			switch strings.ToLower(filepath.Ext(name)) {
			case ".md", ".go", ".json", ".yml", ".yaml", ".sh", ".ps1", ".txt":
				b, err := os.ReadFile(p)
				if err == nil && strings.Contains(string(b), "PRIVATE KEY"+"-----") {
					found = append(found, relTo(root, p))
				}
			}
		}
	}
	for _, d := range []string{desktopRel, "scripts", ".github"} {
		walk(filepath.Join(root, d))
	}
	return found
}

func relTo(root, p string) string {
	if rel, err := filepath.Rel(root, p); err == nil {
		return rel
	}
	return p
}
