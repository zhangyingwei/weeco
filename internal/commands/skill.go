package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"weeco/internal/desktop"
	"weeco/internal/skills"
)

const skillRestartHint = "restart the agent to load the skill; weeco has not verified that the agent loaded it"

const skillUsage = `usage: weeco skill <status|link|unlink> [flags]

  status [--agent ID] [--json]           show each agent's weeco skill state
  link --agent ID [--backup] [--json]    link the canonical skill into an agent
  unlink --agent ID [--json]             remove a weeco-managed link or exact copy

The canonical skill source is ~/.weeco/skills/weeco. Real directories and
foreign links are never replaced without --backup.`

func cmdSkill(args []string) int {
	if len(args) == 0 {
		fmt.Print(skillUsage + "\n")
		return 1
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Print(skillUsage + "\n")
		return 0
	case "status":
		return cmdSkillStatus(args[1:])
	case "link":
		return cmdSkillLink(args[1:])
	case "unlink":
		return cmdSkillUnlink(args[1:])
	default:
		return skillFail(fmt.Errorf("unknown skill command: %s", args[0]), nil, skillJSONRequested(args))
	}
}

type skillCanonical struct {
	Binary   string `json:"binary"`
	SkillDir string `json:"skill_dir"`
	Shim     string `json:"shim"`
}

type skillStatusOutput struct {
	SchemaVersion int                `json:"schema_version"`
	Canonical     skillCanonical     `json:"canonical"`
	Skills        []skills.Status    `json:"skills"`
	Duplicates    []skills.Duplicate `json:"duplicates,omitempty"`
}

type skillActionOutput struct {
	SchemaVersion   int           `json:"schema_version"`
	Skill           skills.Status `json:"skill"`
	RestartRequired bool          `json:"restart_required"`
	Hint            string        `json:"hint"`
}

type skillErrorOutput struct {
	SchemaVersion int            `json:"schema_version"`
	Error         string         `json:"error"`
	Skill         *skills.Status `json:"skill,omitempty"`
}

func cmdSkillStatus(args []string) int {
	fs, err := parseSkillFlags(args, false)
	if err != nil {
		return skillFail(err, nil, skillJSONRequested(args))
	}
	if helpRequested(fs) {
		fmt.Print(skillUsage + "\n")
		return 0
	}
	if len(fs.positionals) != 0 {
		return skillFail(fmt.Errorf("skill status does not accept positional arguments"), nil, fs.bool("json"))
	}
	var statuses []skills.Status
	if name := fs.value("agent"); name != "" {
		agent, err := skills.ParseAgent(name)
		if err != nil {
			return skillFail(err, nil, fs.bool("json"))
		}
		status, err := skills.Detect(agent)
		if err != nil {
			return skillFail(err, &status, fs.bool("json"))
		}
		statuses = []skills.Status{status}
	} else {
		statuses, err = skills.DetectAll()
		if err != nil {
			return skillFail(err, nil, fs.bool("json"))
		}
	}
	duplicates, err := skills.DetectDuplicates()
	if err != nil {
		return skillFail(err, nil, fs.bool("json"))
	}

	if fs.bool("json") {
		writeSkillJSON(skillStatusOutput{
			SchemaVersion: desktop.SchemaVersion,
			Canonical: skillCanonical{
				Binary:   skills.CanonicalBinary(),
				SkillDir: skills.CanonicalSkillDir(),
				Shim:     skills.PathShim(),
			},
			Skills:     statuses,
			Duplicates: duplicates,
		})
		return 0
	}
	for _, status := range statuses {
		line := fmt.Sprintf("%-6s %-13s %s", status.Agent, status.State, status.Path)
		if status.Target != "" {
			line += " -> " + status.Target
		}
		if status.Managed {
			line += " (managed)"
		}
		if status.Detail != "" {
			line += "  " + status.Detail
		}
		fmt.Println(line)
	}
	for _, duplicate := range duplicates {
		fmt.Printf("duplicate: %s  %s\n", duplicate.Path, duplicate.Detail)
	}
	return 0
}

func cmdSkillLink(args []string) int {
	fs, err := parseSkillFlags(args, true)
	if err != nil {
		return skillFail(err, nil, skillJSONRequested(args))
	}
	if helpRequested(fs) {
		fmt.Print(skillUsage + "\n")
		return 0
	}
	agent, err := skillAgentFlag(fs)
	if err != nil {
		return skillFail(err, nil, fs.bool("json"))
	}
	status, err := skills.LinkWithOptions(agent, skills.LinkOptions{Backup: fs.bool("backup")})
	if err != nil {
		return skillFail(err, &status, fs.bool("json"))
	}
	return skillActionDone("linked", status, fs.bool("json"))
}

func cmdSkillUnlink(args []string) int {
	fs, err := parseSkillFlags(args, false)
	if err != nil {
		return skillFail(err, nil, skillJSONRequested(args))
	}
	if helpRequested(fs) {
		fmt.Print(skillUsage + "\n")
		return 0
	}
	agent, err := skillAgentFlag(fs)
	if err != nil {
		return skillFail(err, nil, fs.bool("json"))
	}
	status, err := skills.Unlink(agent)
	if err != nil {
		return skillFail(err, &status, fs.bool("json"))
	}
	return skillActionDone("unlinked", status, fs.bool("json"))
}

func skillActionDone(action string, status skills.Status, jsonOutput bool) int {
	if jsonOutput {
		writeSkillJSON(skillActionOutput{SchemaVersion: desktop.SchemaVersion, Skill: status, RestartRequired: true, Hint: skillRestartHint})
		return 0
	}
	line := fmt.Sprintf("%s %s: %s", action, status.Agent, status.Path)
	if status.Target != "" {
		line += " -> " + status.Target
	}
	fmt.Println(line)
	if status.State != skills.StateUnlinked && status.State != skills.StateLinked {
		fmt.Printf("state: %s", status.State)
		if status.Detail != "" {
			fmt.Printf(" (%s)", status.Detail)
		}
		fmt.Println()
	}
	fmt.Println("note: " + skillRestartHint)
	return 0
}

func skillAgentFlag(fs *flagSet) (skills.AgentID, error) {
	name := fs.value("agent")
	if name == "" {
		return "", fmt.Errorf("--agent is required (claude, codex, pi or omp)")
	}
	if len(fs.positionals) != 0 {
		return "", fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.positionals, " "))
	}
	return skills.ParseAgent(name)
}

func parseSkillFlags(args []string, allowBackup bool) (*flagSet, error) {
	fs, err := parseFlags(args, map[string]bool{"agent": true})
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{"help": true, "json": true}
	if allowBackup {
		allowed["backup"] = true
	}
	for name := range fs.bools {
		if !allowed[name] {
			return nil, fmt.Errorf("unknown skill flag --%s", name)
		}
	}
	return fs, nil
}

func skillFail(err error, status *skills.Status, jsonOutput bool) int {
	if jsonOutput {
		writeSkillJSON(skillErrorOutput{SchemaVersion: desktop.SchemaVersion, Error: err.Error(), Skill: status})
		return 1
	}
	fmt.Fprintf(os.Stderr, "weeco: error: %v\n", err)
	return 1
}

func writeSkillJSON(value any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(value)
}

func skillJSONRequested(args []string) bool {
	for _, arg := range args {
		if arg == "--json" {
			return true
		}
		if value, ok := strings.CutPrefix(arg, "--json="); ok {
			switch strings.ToLower(value) {
			case "1", "true", "yes", "on":
				return true
			}
		}
	}
	return false
}
