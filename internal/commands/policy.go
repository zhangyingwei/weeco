package commands

import (
	"fmt"
	"strings"

	"weeco/internal/config"
)

func cmdPolicy(args []string) int {
	if len(args) == 0 || helpRequestedFor(args) {
		fmt.Print(`usage: weeco policy <show>

  show  print the resolved workflow policy; --json for a stable report
`)
		if len(args) == 0 {
			return 1
		}
		return 0
	}
	switch args[0] {
	case "show":
		return policyShow(args[1:])
	default:
		return fail(fmt.Errorf("unknown policy command: %s", args[0]))
	}
}

func policyShow(args []string) int {
	jsonOut := jsonRequested(args)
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
		fmt.Println("usage: weeco policy show [--json]")
		return 0
	}
	if len(fs.positionals) > 0 {
		return failJSONIf(jsonOut, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.positionals, " ")))
	}
	cfg, err := config.LoadGlobal()
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	workflow := cfg.WorkflowPolicy()
	source := cfg.Sources
	if len(source) == 0 {
		source = []string{"built-in"}
	}
	if jsonOut {
		return writeJSON(struct {
			SchemaVersion int             `json:"schema_version"`
			Source        []string        `json:"source"`
			Policy        config.Workflow `json:"policy"`
		}{commandSchemaVersion, source, workflow})
	}
	fmt.Printf("source: %s\n", strings.Join(source, " + "))
	fmt.Print(workflow.Describe())
	return 0
}
