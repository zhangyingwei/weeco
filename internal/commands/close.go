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
	if fs.bool("cancel") && strings.TrimSpace(fs.value("reason")) == "" {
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
	if len(fs.positionals) == 1 {
		name := fs.positionals[0]
		if snapshot.Members[name] == nil {
			return fail(fmt.Errorf("unknown member %s", name))
		}
		names = []string{name}
	}

	var failures []string
	for _, name := range names {
		var (
			identityChanged bool
			closeErr        error
			closedNow       bool
		)
		// Validation, the Herdr close call and the state write share one
		// per-run critical section: a report cannot land a new revision
		// between the acceptance check and the close. The lock is per run, so
		// other runs and lock-free status reads are unaffected.
		err := store.UpdateRun(runID, func(latest *store.Run) error {
			m := latest.Members[name]
			if m == nil {
				return fmt.Errorf("unknown member %s", name)
			}
			if m.State == "closed" {
				return nil
			}
			if !fs.bool("cancel") && m.State != "submitted" {
				return fmt.Errorf("member %s is %s; verify a submission or cancel with a reason", name, m.State)
			}
			if !fs.bool("cancel") && m.State == "submitted" && !acceptancePassed(m) {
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
			if fs.bool("cancel") {
				m.LastError = "cancelled: " + fs.value("reason")
			}
			closedNow = true
			return nil
		})
		if err != nil {
			return fail(err)
		}
		switch {
		case identityChanged:
			failures = append(failures, name+": pane identity changed")
		case closeErr != nil:
			failures = append(failures, name+": "+closeErr.Error())
		case closedNow:
			fmt.Printf("closed: %s\n", name)
		}
	}

	// The final Closed computation, the workspace cleanup and the layout save
	// share one per-run critical section: prune cannot delete the record
	// between "Closed written" and "workspace cleaned", and a member that
	// joined or was replaced during close is detected instead of being
	// silently left inside a half-closed run.
	var closed bool
	var raceFailures []string
	var cleanupErr error
	err = store.UpdateRun(runID, func(latest *store.Run) error {
		raceFailures = closeRaceFailures(snapshotTurns, latest.Members)
		latest.Closed = true
		for _, m := range latest.Members {
			if m.State != "closed" {
				latest.Closed = false
			}
		}
		if len(raceFailures) > 0 {
			latest.Closed = false
		}
		// Only a fully closed run with no failures owns workspace cleanup: a
		// partial close must leave the team workspace and legacy panes alone.
		// If Herdr cannot close the workspace, keep the run open so its layout
		// is not pruned away and a retry can finish the cleanup.
		if latest.Closed && len(failures) == 0 {
			if err := cleanupOwnedWorkspace(latest); err != nil {
				cleanupErr = err
				latest.Closed = false
			}
		}
		closed = latest.Closed
		return nil
	})
	if err != nil {
		return fail(err)
	}
	failures = append(failures, raceFailures...)
	if cleanupErr != nil {
		failures = append(failures, "workspace cleanup failed: "+cleanupErr.Error())
	}
	if len(failures) > 0 {
		return fail(fmt.Errorf("close incomplete: %s; retry close", strings.Join(failures, "; ")))
	}
	if closed && !wasClosed {
		fmt.Println("run closed; next start creates a new run")
		if snapshot.Dir != "" {
			fmt.Printf("run dir kept: %s\n", snapshot.Dir)
		}
	}
	return 0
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
