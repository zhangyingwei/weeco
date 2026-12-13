package commands

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"weeco/internal/store"
	"weeco/internal/sysutil"
)

const (
	digestMaxLines = 3
	digestMaxRunes = 400
)

// reportDigest projects the start of a report into a small inline summary. It
// is derived from the report itself so a member cannot submit a reassuring
// summary that disagrees with the full text. The full report stays on disk.
func reportDigest(data []byte) string {
	var lines []string
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			if len(lines) > 0 {
				break
			}
			continue
		}
		if len(lines) == 0 && strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
		if len(lines) >= digestMaxLines {
			break
		}
	}
	digest := strings.Join(lines, " ")
	if runes := []rune(digest); len(runes) > digestMaxRunes {
		digest = string(runes[:digestMaxRunes]) + "…"
	}
	return digest
}

func cmdReport(args []string) int {
	fs, err := runtimeFlags(args, []string{"turn", "file"}, []string{"blocked"}, 0)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco report --turn N --file FILE [--blocked] [--run ID]")
		return 0
	}
	turn, err := strconv.Atoi(fs.value("turn"))
	if err != nil || turn < 1 {
		return fail(fmt.Errorf("--turn must match the positive turn number in your assignment"))
	}
	data, err := readText(fs.value("file"))
	if err != nil {
		return fail(err)
	}
	ctx, err := currentRuntime()
	if err != nil {
		return fail(err)
	}
	run, alias, err := resolveRun(ctx, fs.value("run"))
	if err != nil {
		return fail(err)
	}
	runID := run.ID
	var outName, outState, outPath, outDigest string
	var outTurn int
	err = store.UpdateRun(runID, func(run *store.Run) error {
		if alias == "lead" {
			return fmt.Errorf("only members submit reports; the lead verifies actual deliverables")
		}
		m := run.Members[alias]
		if m.Turn != turn {
			return fmt.Errorf("stale report turn %d; current assignment is turn %d", turn, m.Turn)
		}
		if acceptancePassed(m) {
			return fmt.Errorf("member %s already passed; close it instead of submitting another report", alias)
		}
		if m.State != "running" && m.State != "blocked" && m.State != "submitted" {
			return fmt.Errorf("member %s is %s", alias, m.State)
		}
		path := filepath.Join(memberDir(run, m), "reports", fmt.Sprintf("turn-%d-report-%d.md", turn, m.Revision+1))
		if err := sysutil.AtomicWrite(path, data); err != nil {
			return err
		}
		m.Report, m.ReportDigest, m.State = path, reportDigest(data), "submitted"
		if fs.bool("blocked") {
			m.State = "blocked"
		}
		// A submitted report is proof the last delivery reached the member;
		// the send/start pending markers must not outlive it.
		if m.Delivery == "pending" {
			m.Delivery = ""
			m.LastError = ""
		}
		m.Revision++
		outName, outState, outTurn, outPath, outDigest = m.Name, m.State, m.Turn, path, m.ReportDigest
		return nil
	})
	if err != nil {
		return fail(err)
	}
	fmt.Printf("member: %s\nstate: %s\nturn: %d\nreport: %s\ndigest: %s\n", outName, outState, outTurn, outPath, outDigest)
	return 0
}
