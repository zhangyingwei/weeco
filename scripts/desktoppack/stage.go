package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// runStage builds the CLI for each platform into its own resource
// directory and copies the skill files every platform shares.
func runStage(args []string) error {
	fs := flag.NewFlagSet("stage", flag.ContinueOnError)
	rootFlag, platformsFlag := parseCommon(fs)
	goPath := fs.String("go", envOr("GO", "go"), "go command used to build the CLI")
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
		return fmt.Errorf("VERSION is %s but internal/commands.Version defaults to %s; raise both together", version, defaultVersion)
	}
	cfg, cfgPath, err := readMygoConfig(root)
	if err != nil {
		return err
	}
	if cfg.Version == "" {
		return fmt.Errorf("%s has no version", cfgPath)
	}
	targets, err := parsePlatforms(*platformsFlag)
	if err != nil {
		return err
	}
	resources := filepath.Join(root, resourcesRel)
	// A weeco directory at the root of resources would ship to every
	// platform: the CLI lives in resources/<goos>-<goarch>/cli/weeco.
	if _, err := os.Stat(filepath.Join(resources, "weeco")); err == nil {
		return fmt.Errorf("%s exists and would ship to every platform; remove it (the CLI lives in resources/<goos>-<goarch>/cli/weeco)", filepath.Join(resources, "weeco"))
	}

	skillsSrc := filepath.Join(root, sourceSkillsRel)
	hash, err := hashSkills(skillsSrc)
	if err != nil {
		return err
	}
	if err := copySkills(skillsSrc, filepath.Join(resources, "skills", "weeco")); err != nil {
		return err
	}
	m := meta{
		Schema:        metaSchema,
		AppVersion:    cfg.Version,
		CLIVersion:    version,
		SkillsVersion: version,
		SkillsHash:    hash,
	}
	if err := writeJSON(filepath.Join(resources, versionJSONName), m); err != nil {
		return err
	}
	fmt.Printf("staged skill %s (sha256 %s)\n", version, hash[:12])

	for _, t := range targets {
		if err := buildTarget(root, resources, *goPath, t, version); err != nil {
			return err
		}
	}
	fmt.Printf("staged %d platform(s) for app %s with CLI %s\n", len(targets), cfg.Version, version)
	return nil
}

func copySkills(src, dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, name := range skillNames() {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, name), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func buildTarget(root, resources, goPath string, t target, version string) error {
	packDir := filepath.Join(root, packRel)
	if err := os.MkdirAll(packDir, 0o755); err != nil {
		return err
	}
	// The layout before cli/ shipped the CLI as <goos>-<goarch>/weeco,
	// which collides with the Linux executable of the app.
	os.RemoveAll(filepath.Join(resources, t.dir(), "weeco"))
	binDir := filepath.Join(resources, t.dir(), cliRel)
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	out := filepath.Join(binDir, t.exeName())
	tmp := filepath.Join(packDir, "."+t.dir()+"-"+t.exeName())

	ldflags := "-s -w -X weeco/internal/commands.Version=" + version
	cmd := exec.Command(goPath, "build", "-trimpath", "-ldflags", ldflags, "-o", tmp, "./cmd/weeco")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+t.GOOS, "GOARCH="+t.GOARCH, "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building the CLI for %s: %w", t, err)
	}
	if t.GOOS != "windows" {
		if err := os.Chmod(tmp, 0o755); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, out); err != nil {
		return err
	}
	sha, size, err := fileSHA(out)
	if err != nil {
		return err
	}
	sc := sidecar{
		Schema:     metaSchema,
		Platform:   t.String(),
		GOOS:       t.GOOS,
		GOARCH:     t.GOARCH,
		CLIVersion: version,
		SHA256:     sha,
		Size:       size,
	}
	if err := writeJSON(filepath.Join(packDir, t.dir()+".json"), sc); err != nil {
		return err
	}
	fmt.Printf("staged %-16s %7.1f MiB  sha256 %s\n", t, float64(size)/(1<<20), sha[:12])
	return nil
}
