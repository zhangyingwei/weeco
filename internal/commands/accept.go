package commands

import (
	"fmt"
	"path/filepath"
	"strconv"

	"weeco/internal/store"
	"weeco/internal/sysutil"
)

func cmdAccept(args []string) int {
	fs, err := runtimeFlags(args, []string{"turn", "file", "result"}, nil, 1)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco accept [ALIAS] --turn N --result pass|fail --file NOTE [--run ID]")
		return 0
	}
	turn, err := strconv.Atoi(fs.value("turn"))
	if err != nil || turn < 1 {
		return fail(fmt.Errorf("--turn must be the positive turn number being accepted"))
	}
	result := fs.value("result")
	if result != "pass" && result != "fail" {
		return fail(fmt.Errorf("--result must be pass or fail"))
	}
	note, err := readText(fs.value("file"))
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

	var name, notePath, report string
	var acceptedTurn int
	err = store.UpdateRun(runID, func(run *store.Run) error {
		if err := requireLead(alias); err != nil {
			return err
		}
		if len(fs.positionals) == 1 {
			name = fs.positionals[0]
		} else if len(run.Members) == 1 {
			for member := range run.Members {
				name = member
			}
		} else {
			return fmt.Errorf("specify which member to accept")
		}
		m := run.Members[name]
		if m == nil {
			return fmt.Errorf("unknown member %s", name)
		}
		if m.Turn != turn {
			return fmt.Errorf("member %s is on turn %d, not turn %d", name, m.Turn, turn)
		}
		if m.State != "submitted" {
			return fmt.Errorf("member %s is %s; only a submitted report can be accepted", name, m.State)
		}
		// The revision keeps a second report or acceptance in the same turn
		// from overwriting the earlier note.
		path := filepath.Join(memberDir(run, m), "accepts", fmt.Sprintf("turn-%d-rev-%d-accept.md", turn, m.Revision))
		if err := sysutil.AtomicWrite(path, note); err != nil {
			return err
		}
		m.AcceptedTurn = turn
		m.AcceptedRev = m.Revision
		m.Verdict = result
		m.AcceptNote = path
		m.AcceptedAt = sysutil.NowISO()
		notePath, report, acceptedTurn = path, m.Report, m.Turn
		return nil
	})
	if err != nil {
		return fail(err)
	}
	fmt.Printf("member: %s\nturn: %d\nresult: %s\nreport: %s\nnote: %s\n", name, acceptedTurn, result, report, notePath)
	if result == "fail" {
		fmt.Printf("next: send the rework with weeco send %s --file %s\n", name, notePath)
		return 0
	}

	// A pass is terminal for this member. Close it in the same command so the
	// lead cannot leave accepted work open by forgetting a second action.
	closedNow, closeErr := closeMember(runID, name, false, "")
	if closeErr != nil {
		return fail(fmt.Errorf("pass recorded; close failed: %w; retry: weeco close %s", closeErr, name))
	}
	if closedNow {
		fmt.Printf("closed: %s\n", name)
	}
	closed, outcome, _, finalizeErr := finalizeRun(runID)
	if finalizeErr != nil {
		return fail(fmt.Errorf("member %s closed; run finalization failed: %w; retry: weeco finish", name, finalizeErr))
	}
	if closed {
		printRunResult(outcome, run.Dir)
	}
	return 0
}
