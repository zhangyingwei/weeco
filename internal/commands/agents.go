package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"weeco/internal/desktop"
	"weeco/internal/skills"
)

type agentsPayload struct {
	SchemaVersion int                   `json:"schema_version"`
	GeneratedAt   time.Time             `json:"generated_at"`
	Agents        []desktop.AgentReport `json:"agents"`
	Skills        []skills.Status       `json:"skills"`
	Findings      []desktop.Finding     `json:"findings"`
}

func cmdAgents(args []string) int {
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
		fmt.Println("usage: weeco agents [--json]")
		return 0
	}
	if len(fs.positionals) > 0 {
		return failJSONIf(jsonOut, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.positionals, " ")))
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	set := desktop.DetectAgentSet(ctx)
	if jsonOut {
		writeJSON(agentsPayload{
			SchemaVersion: commandSchemaVersion,
			GeneratedAt:   set.GeneratedAt,
			Agents:        set.Agents,
			Skills:        set.Skills,
			Findings:      set.Findings,
		})
	} else {
		for _, agent := range set.Agents {
			state := "not installed"
			if agent.Installed {
				state = displayDash(agent.Version)
			}
			fmt.Printf("%-7s %-14s %s (login %s, skill %s)\n",
				agent.ID, state, displayDash(agent.Binary), agent.Login, displayDash(string(agent.Skill.State)))
		}
		printFindings(set.Findings)
	}
	if hasBlocker(set.Findings) {
		return 1
	}
	return 0
}
