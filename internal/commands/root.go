package commands

import (
	"fmt"
	"os"
	"runtime"
)

// Version is overridden by the build.
var Version = "0.13.3"

const usageText = `weeco: a Skill and real Herdr agents for one team

usage: weeco <command> [flags]

commands:
  start    recruit a Herdr member from the current lead pane
  status   inspect members or wait for new reports
  send     send work, decisions or progress
  report   submit this member's result or blocker
  accept   record that the lead accepted a submitted turn
  close    close this run's member panes
  finish   close accepted members, clean up and finalize the run
  prune    delete local records of closed runs
  config   write, show or migrate the global model configuration
  policy   print the resolved workflow policy
  doctor   report the Herdr, Agent, skill and config environment
  agents   report installed Agents and weeco skill links
  skill    inspect or repair Agent skill links
  install  install the binary and the weeco Skill
  version  print the version

run ` + "`weeco <command> --help`" + ` for command flags.
`

func Run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usageText)
		return 1
	}
	if args[0] == "version" {
		return cmdVersion(args[1:])
	}
	if args[0] == "--version" {
		fmt.Printf("weeco %s\n", Version)
		return 0
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Print(usageText)
		return 0
	case "start":
		return cmdStart(args[1:])
	case "status":
		return cmdStatus(args[1:])
	case "send":
		return cmdSend(args[1:])
	case "report":
		return cmdReport(args[1:])
	case "accept":
		return cmdAccept(args[1:])
	case "close":
		return cmdClose(args[1:])
	case "finish":
		return cmdFinish(args[1:])
	case "prune":
		return cmdPrune(args[1:])
	case "config":
		return cmdConfig(args[1:])
	case "policy":
		return cmdPolicy(args[1:])
	case "doctor":
		return cmdDoctor(args[1:])
	case "agents":
		return cmdAgents(args[1:])
	case "skill":
		return cmdSkill(args[1:])
	case "install":
		return cmdInstall(args[1:])
	case "guard":
		return cmdGuard(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "weeco: unknown command: %s\n", args[0])
		return 1
	}
}

func fail(err error) int             { fmt.Fprintf(os.Stderr, "weeco: error: %v\n", err); return 1 }
func helpRequested(fs *flagSet) bool { return fs.bool("help") }

type versionReport struct {
	SchemaVersion int    `json:"schema_version"`
	Version       string `json:"version"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
}

// cmdVersion keeps the default output exactly "weeco <version>" because the
// packaging check parses it; --json adds the machine-readable shape.
func cmdVersion(args []string) int {
	jsonOut := jsonRequested(args)
	fs, err := parseFlags(args, nil)
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco version [--json]")
		return 0
	}
	for name := range fs.bools {
		if name != "json" && name != "help" {
			return failJSONIf(jsonOut, fmt.Errorf("unknown flag --%s", name))
		}
	}
	if len(fs.positionals) > 0 {
		return failJSONIf(jsonOut, fmt.Errorf("version takes no arguments"))
	}
	if jsonOut {
		return writeJSON(versionReport{SchemaVersion: commandSchemaVersion, Version: Version, OS: runtime.GOOS, Arch: runtime.GOARCH})
	}
	fmt.Printf("weeco %s\n", Version)
	return 0
}
