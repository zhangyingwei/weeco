package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"weeco/internal/config"
	"weeco/internal/sysutil"
)

func cmdConfig(args []string) int {
	if len(args) == 0 || helpRequestedFor(args) {
		fmt.Print(`usage: weeco config <init|check|show|migrate>

  init     write the global config file (~/.weeco/config.json)
  check    print the resolved levels and candidates
  show     print the global configuration; --json for a stable report
  migrate  copy a legacy project config into the global file: --project PATH

Project configuration (.weeco/config.json) is not read in v1. Use migrate to
copy its levels into the global file.
`)
		if len(args) == 0 {
			return 1
		}
		return 0
	}
	switch args[0] {
	case "init":
		return configInit(args[1:])
	case "check":
		return configCheck(args[1:])
	case "show":
		return configShow(args[1:])
	case "migrate":
		return configMigrate(args[1:])
	default:
		return fail(fmt.Errorf("unknown config command: %s", args[0]))
	}
}

func helpRequestedFor(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

func configInit(args []string) int {
	fs, err := parseFlags(args, map[string]bool{})
	if err != nil {
		return fail(err)
	}
	for name := range fs.bools {
		if name != "project" && name != "force" && name != "help" {
			return fail(fmt.Errorf("unknown flag --%s", name))
		}
	}
	if len(fs.positionals) > 0 {
		return fail(fmt.Errorf("unexpected arguments: %s", strings.Join(fs.positionals, " ")))
	}
	if fs.bool("project") {
		return fail(fmt.Errorf("project configuration is not supported in v1; %s is ignored. Write the global file %s instead",
			filepath.Join(".weeco", "config.json"), config.GlobalPath()))
	}
	path := config.GlobalPath()
	if _, err := os.Stat(path); err == nil && !fs.bool("force") {
		return fail(fmt.Errorf("%s already exists; use --force to replace it", path))
	}
	if fs.bool("force") {
		if err := config.BackupFile(path); err != nil {
			return fail(err)
		}
	}
	if err := sysutil.AtomicWrite(path, config.Template()); err != nil {
		return fail(err)
	}
	fmt.Printf("config: %s\n\nEdit it using this shape:\n%s\n", path, config.Example)
	return 0
}

func configCheck(args []string) int {
	fs, err := parseFlags(args, map[string]bool{})
	if err != nil {
		return fail(err)
	}
	for name := range fs.bools {
		if name != "help" {
			return fail(fmt.Errorf("unknown flag --%s", name))
		}
	}
	if len(fs.positionals) > 0 {
		return fail(fmt.Errorf("unexpected arguments: %s", strings.Join(fs.positionals, " ")))
	}
	dir, err := os.Getwd()
	if err != nil {
		return fail(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		return fail(err)
	}
	warnIgnoredProject(cfg)
	fmt.Print(cfg.Describe())
	return 0
}

func configMigrate(args []string) int {
	jsonOut := jsonRequested(args)
	fs, err := parseFlags(args, map[string]bool{"project": true})
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	for name := range fs.bools {
		if name != "json" && name != "help" {
			return failJSONIf(jsonOut, fmt.Errorf("unknown flag --%s", name))
		}
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco config migrate --project PATH [--json]")
		return 0
	}
	if len(fs.positionals) > 0 {
		return failJSONIf(jsonOut, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.positionals, " ")))
	}
	project := fs.value("project")
	if project == "" {
		return failJSONIf(jsonOut, fmt.Errorf("--project is required (project directory or .weeco/config.json)"))
	}
	if err := config.MigrateProject(project); err != nil {
		return failJSONIf(jsonOut, err)
	}
	if jsonOut {
		return writeJSON(struct {
			SchemaVersion int    `json:"schema_version"`
			Migrated      string `json:"migrated"`
			Global        string `json:"global"`
		}{commandSchemaVersion, project, config.GlobalPath()})
	}
	fmt.Printf("migrated: %s -> %s\n", project, config.GlobalPath())
	return 0
}

// warnIgnoredProject prints the one warning each invocation shows when a
// legacy project configuration exists. v1 stops reading project files.
func warnIgnoredProject(cfg *config.Config) {
	for _, path := range cfg.IgnoredProjectConfig {
		fmt.Fprintf(os.Stderr, "weeco: warning: ignoring %s; only the global configuration %s is read. Copy it with `weeco config migrate --project %s`.\n",
			path, config.GlobalPath(), filepath.Dir(filepath.Dir(path)))
	}
}
