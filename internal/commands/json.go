package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// jsonRequested reports whether a command was asked for JSON before flags are
// parsed, so flag errors can still honor it. It accepts the same truthy forms
// parseFlags accepts for a boolean flag; a later occurrence wins.
func jsonRequested(args []string) bool {
	jsonOut := false
	for _, arg := range args {
		if arg == "--" {
			// Everything after -- is positional.
			break
		}
		if arg == "--json" {
			jsonOut = true
			continue
		}
		if !strings.HasPrefix(arg, "--json=") {
			continue
		}
		if parsed, ok := parseBoolValue(strings.TrimPrefix(arg, "--json=")); ok {
			jsonOut = parsed
		}
	}
	return jsonOut
}

// writeJSON prints indented JSON and returns the process status.
func writeJSON(value any) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(value); err != nil {
		fmt.Fprintf(os.Stderr, "weeco: error: %v\n", err)
		return 1
	}
	return 0
}

// commandSchemaVersion is the CLI JSON contract version. It is deliberately
// independent of the desktop report schema so a desktop report change cannot
// silently alter the CLI shape.
const commandSchemaVersion = 1

type errorReport struct {
	SchemaVersion int    `json:"schema_version"`
	Error         string `json:"error"`
}

// failJSONIf keeps machine-readable output for errors when --json was asked
// for. Without --json it falls back to the human error on stderr.
func failJSONIf(jsonOut bool, err error) int {
	if !jsonOut {
		return fail(err)
	}
	writeJSON(errorReport{SchemaVersion: commandSchemaVersion, Error: err.Error()})
	return 1
}
