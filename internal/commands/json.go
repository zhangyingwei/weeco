package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"weeco/internal/desktop"
)

// hasFlag reports whether --name (or --name=true) appears before parsing, so
// flag errors can still honor --json.
func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == name || arg == name+"=true" {
			return true
		}
	}
	return false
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
	writeJSON(errorReport{SchemaVersion: desktop.SchemaVersion, Error: err.Error()})
	return 1
}
