package commands

import (
	"fmt"

	"weeco/internal/config"
	"weeco/internal/desktop"
)

// configShow prints the resolved global configuration. It never reads the
// current directory's project config. With --json it emits a stable payload.
func configShow(args []string) int {
	jsonOut := hasFlag(args, "--json")
	fs, err := parseFlags(args, map[string]bool{})
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	for name := range fs.bools {
		if name != "json" && name != "help" {
			return failJSONIf(jsonOut, fmt.Errorf("unknown flag --%s", name))
		}
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco config show [--json]")
		return 0
	}
	cfg, err := config.LoadGlobal()
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	report := desktop.ConfigReportOf(cfg, config.GlobalPath())
	if !jsonOut {
		fmt.Print(cfg.Describe())
		fmt.Printf("file: %s\n", report.Path)
		return 0
	}
	return writeJSON(struct {
		SchemaVersion int                  `json:"schema_version"`
		Config        desktop.ConfigReport `json:"config"`
	}{desktop.SchemaVersion, report})
}
