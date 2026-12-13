package commands

import (
	"fmt"
	"strings"

	"weeco/internal/herdr"
	"weeco/internal/store"
)

func cmdClose(args []string) int {
	fs, err := runtimeFlags(args, []string{"reason"}, []string{"cancel"}, 1)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco close [ALIAS] [--cancel --reason TEXT] [--run ID]")
		return 0
	}
	cancel := fs.bool("cancel")
	reason := fs.value("reason")
	if cancel && strings.TrimSpace(reason) == "" {
		return fail(fmt.Errorf("--cancel requires --reason"))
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
	if err := requireLead(alias); err != nil {
		return fail(err)
	}
	snapshot, err := store.ReadRun(runID)
	if err != nil {
		return fail(err)
	}
	wasClosed := snapshot.Closed
	snapshotTurns := make(map[string]int, len(snapshot.Members))
	for name, m := range snapshot.Members {
		snapshotTurns[name] = m.Turn
	}
	names := store.MemberNames(snapshot)
	all := len(fs.positionals) == 0
	if !all {
		name := fs.positionals[0]
		if snapshot.Members[name] == nil {
			return fail(fmt.Errorf("unknown member %s", name))
		}
		names = []string{name}
	}

	var failures []string
	for _, name := range names {
		closedNow, err := closeMember(runID, name, cancel, reason)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		if closedNow {
			fmt.Printf("closed: %s\n", name)
		}
	}

	// A member can join or be replaced during the close. The finalizer sees
	// open members and keeps the run open; for close-all, surface that race
	// explicitly so the caller knows to retry.
	if latest, readErr := store.ReadRun(runID); readErr != nil {
		failures = append(failures, readErr.Error())
	} else {
		failures = append(failures, closeRaceFailures(snapshotTurns, latest.Members)...)
	}

	closed, outcome, pending, finalizeErr := finalizeRun(runID)
	if finalizeErr != nil {
		failures = append(failures, "finalization failed: "+finalizeErr.Error())
	}
	if !closed && all && len(failures) == 0 && len(pending) > 0 {
		failures = append(failures, "open members: "+strings.Join(pending, ", ")+"; retry close")
	}
	if len(failures) > 0 {
		return fail(fmt.Errorf("close incomplete: %s; retry close", strings.Join(failures, "; ")))
	}
	if closed && !wasClosed {
		printRunResult(outcome, snapshot.Dir)
	}
	return 0
}

// closeMember closes one member and clears its tab identity. It does not
// finalize the run; callers do that after all requested member closes.
func closeMember(runID, name string, cancel bool, reason string) (bool, error) {
	if cancel && strings.TrimSpace(reason) == "" {
		return false, fmt.Errorf("--cancel requires --reason")
	}
	var (
		identityChanged bool
		closeErr        error
		closedNow       bool
	)
	// Validation, the Herdr close call and the state write share one per-run
	// critical section: a report cannot land a new revision between the
	// acceptance check and the close.
	err := store.UpdateRun(runID, func(latest *store.Run) error {
		m := latest.Members[name]
		if m == nil {
			return fmt.Errorf("unknown member %s", name)
		}
		if m.State == "closed" {
			return nil
		}
		if !cancel && m.State != "submitted" {
			return fmt.Errorf("member %s is %s; verify a submission or cancel with a reason", name, m.State)
		}
		if !cancel && m.State == "submitted" && !acceptancePassed(m) {
			if m.Verdict == "fail" && m.AcceptedTurn == m.Turn && m.AcceptedRev == m.Revision {
				return fmt.Errorf("member %s was rejected; send rework or close --cancel", name)
			}
			return fmt.Errorf("member %s has not passed acceptance; run: weeco accept %s --turn %d --result pass --file <note>", name, name, m.Turn)
		}
		if m.PaneID != "" && m.PaneID == latest.LeadPane {
			return fmt.Errorf("refusing to close the lead pane")
		}
		agents, err := herdr.List("agent", "")
		if err != nil {
			return err
		}
		if liveAgent := herdr.ByPane(agents, m.PaneID); liveAgent != nil && !liveMemberMatches(liveAgent, m) {
			identityChanged = true
			return nil
		}
		if m.TabID != "" {
			if err := herdr.TabClose(m.TabID); err != nil && !herdr.IsNotFound(err) {
				closeErr = err
			}
		} else if m.PaneID != "" {
			workspace := m.WorkspaceID
			if workspace == "" {
				workspace, _ = runTeamLocation(latest)
			}
			panes, err := herdr.List("pane", workspace)
			if err != nil {
				return err
			}
			if pane := herdr.ByPane(panes, m.PaneID); pane != nil {
				_, legacyTab := runTeamLocation(latest)
				if herdr.String(pane, "tab_id") != legacyTab {
					identityChanged = true
					return nil
				}
				if err := herdr.PaneClose(m.PaneID); err != nil && !herdr.IsNotFound(err) {
					closeErr = err
				}
			}
		}
		if closeErr != nil {
			m.LastError = closeErr.Error()
			return nil
		}
		m.State = "closed"
		m.LastError = ""
		m.Delivery = ""
		m.PaneID, m.TabID, m.WorkspaceID, m.Session = "", "", "", ""
		m.Canceled = cancel
		if cancel {
			m.LastError = "cancelled: " + reason
		}
		closedNow = true
		return nil
	})
	if err != nil {
		return false, err
	}
	if identityChanged {
		return false, fmt.Errorf("member %s: pane identity changed", name)
	}
	if closeErr != nil {
		return false, fmt.Errorf("member %s: %w", name, closeErr)
	}
	return closedNow, nil
}

func printRunResult(outcome, dir string) {
	if outcome == "completed" {
		fmt.Println("run completed; next start creates a new run")
	} else {
		fmt.Println("run closed (canceled); next start creates a new run")
	}
	if dir != "" {
		fmt.Printf("run dir kept: %s\n", dir)
	}
}

// closeRaceFailures reports members that joined or were replaced after the
// close snapshot. Members that were already open at snapshot time and were not
// selected for this partial close are not failures.
func closeRaceFailures(snapshotTurns map[string]int, members map[string]*store.Member) []string {
	var failures []string
	for name, m := range members {
		if m == nil || m.State == "closed" {
			continue
		}
		turn, existed := snapshotTurns[name]
		if !existed {
			failures = append(failures, fmt.Sprintf("member %s joined during close; retry close", name))
			continue
		}
		if m.Turn != turn {
			failures = append(failures, fmt.Sprintf("member %s was replaced during close; retry close", name))
		}
	}
	return failures
}
