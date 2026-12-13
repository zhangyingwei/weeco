package commands

import (
	"fmt"
	"sort"
	"strings"

	"weeco/internal/store"
)

// memberCanceled treats the legacy "cancelled: ..." LastError marker as a
// cancellation so runs written before the explicit field keep their meaning.
func memberCanceled(m *store.Member) bool {
	return m.Canceled || strings.HasPrefix(m.LastError, "cancelled:")
}

func openMemberNames(run *store.Run) []string {
	names := make([]string, 0, len(run.Members))
	for name, m := range run.Members {
		if m != nil && m.State != "closed" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// acceptedOpenMembers are members whose current report passed but whose tab is
// still open. This is only a transient retry state when close failed; it must
// block new work in the same run.
func acceptedOpenMembers(run *store.Run) []string {
	names := make([]string, 0, len(run.Members))
	for name, m := range run.Members {
		if m != nil && m.State != "closed" && acceptancePassed(m) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func outcomeForClosedRun(run *store.Run) string {
	for _, m := range run.Members {
		if m == nil || memberCanceled(m) || !acceptancePassed(m) {
			return "canceled"
		}
	}
	return "completed"
}

// runOutcome reads the persisted outcome, deriving it for records written
// before the field existed.
func runOutcome(run *store.Run) string {
	if !run.Closed {
		return ""
	}
	if run.Outcome != "" {
		return run.Outcome
	}
	return outcomeForClosedRun(run)
}

// finalizeRun is the only place that may set Closed. It runs after member
// close, performs owned-workspace cleanup, and records whether the team
// completed or ended with cancellations/unaccepted work.
//
// UpdateRun does not save when its callback returns an error. Retryable
// cleanup failures therefore record CleanupError/Closed in the run and are
// returned after the lock is released.
func finalizeRun(runID string) (closed bool, outcome string, pending []string, err error) {
	var finalErr error
	var resultOutcome string
	var resultClosed bool
	var resultPending []string
	err = store.UpdateRun(runID, func(run *store.Run) error {
		resultPending = openMemberNames(run)
		if len(resultPending) > 0 {
			run.Closed = false
			return nil
		}
		if run.TeamWorkspaceOwned {
			for _, m := range run.Members {
				if m != nil && m.TabID != "" {
					finalErr = fmt.Errorf("member %s still has tab %s; retry close", m.Name, m.TabID)
					run.CleanupError = finalErr.Error()
					run.Closed = false
					return nil
				}
			}
			if cleanupErr := cleanupOwnedWorkspace(run); cleanupErr != nil {
				finalErr = fmt.Errorf("workspace cleanup failed: %w", cleanupErr)
				run.CleanupError = finalErr.Error()
				run.Closed = false
				return nil
			}
		}
		resultOutcome = outcomeForClosedRun(run)
		run.Outcome = resultOutcome
		run.CleanupError = ""
		run.Closed = true
		resultClosed = true
		return nil
	})
	if err != nil {
		return false, "", nil, err
	}
	if finalErr != nil {
		return false, "", resultPending, finalErr
	}
	return resultClosed, resultOutcome, resultPending, nil
}
