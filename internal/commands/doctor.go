package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"weeco/internal/desktop"
)

func cmdDoctor(args []string) int {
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
		fmt.Println("usage: weeco doctor [--json]")
		return 0
	}
	if len(fs.positionals) > 0 {
		return failJSONIf(jsonOut, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.positionals, " ")))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	report, err := desktop.Detect(ctx, desktop.WithWeecoVersion(Version))
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	if jsonOut {
		writeJSON(report)
	} else {
		printReport(report)
	}
	if hasBlocker(report.Findings) {
		return 1
	}
	return 0
}

func printReport(report desktop.Report) {
	herdr := "not installed"
	if report.Herdr.Installed {
		server := "stopped"
		if report.Herdr.ServerRunning {
			server = "running " + report.Herdr.ServerVersion
		}
		herdr = fmt.Sprintf("%s (server: %s, compatible: %v, protocol: %d)",
			displayDash(report.Herdr.Version), server, report.Herdr.Compatible, report.Herdr.Protocol)
	}
	fmt.Printf("herdr: %s\n", herdr)
	for _, agent := range report.Agents {
		state := "not installed"
		if agent.Installed {
			state = displayDash(agent.Version)
		}
		fmt.Printf("agent %-7s %s (login %s, integration %s, skill %s)\n",
			agent.ID, state, agent.Login, displayDash(agent.HerdrIntegration.State), displayDash(string(agent.Skill.State)))
	}
	fmt.Printf("config: %s (valid: %v)\n", report.Config.Path, report.Config.Valid)
	printFindings(report.Findings)
}

func printFindings(findings []desktop.Finding) {
	if len(findings) == 0 {
		fmt.Println("findings: none")
		return
	}
	fmt.Println("findings:")
	for _, finding := range findings {
		fmt.Printf("  [%s] %s: %s\n", finding.Severity, finding.Title, finding.Summary)
	}
}

func hasBlocker(findings []desktop.Finding) bool {
	for _, finding := range findings {
		if finding.Severity == desktop.SeverityBlocker {
			return true
		}
	}
	return false
}
