package commands

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"weeco/internal/herdr"
	"weeco/internal/store"
	"weeco/internal/sysutil"
)

func cmdSend(args []string) int {
	fs, err := runtimeFlags(args, []string{"file"}, nil, 1)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco send <ALIAS|lead> --file FILE [--run ID]")
		return 0
	}
	target, err := fs.positional(0, "member alias or lead")
	if err != nil {
		return fail(err)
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
	if run.Closed {
		return fail(fmt.Errorf("run %s is closed", run.ID))
	}
	runID := run.ID

	if target == "lead" {
		run, err := store.ReadRun(runID)
		if err != nil {
			return fail(err)
		}
		if alias == "lead" {
			return fail(fmt.Errorf("lead cannot message itself"))
		}
		agents, err := herdr.List("agent", "")
		if err != nil {
			return fail(err)
		}
		a := herdr.ByPane(agents, run.LeadPane)
		if a == nil || herdr.Session(a) != run.LeadSession {
			return fail(fmt.Errorf("lead session is unavailable"))
		}
		message := fmt.Sprintf("weeco %s member %s: %s", run.ID, alias, data)
		if err := herdr.AgentPrompt(run.LeadPane, message, false, 0); err != nil {
			return fail(err)
		}
		fmt.Println("sent to lead")
		return 0
	}

	if err := requireLead(alias); err != nil {
		return fail(err)
	}
	run, err = store.ReadRun(runID)
	if err != nil {
		return fail(err)
	}
	m := run.Members[target]
	if m == nil {
		return fail(fmt.Errorf("unknown member %s", target))
	}
	if m.State == "closed" || m.State == "failed" {
		return fail(fmt.Errorf("member %s is %s", target, m.State))
	}
	if acceptancePassed(m) {
		return fail(fmt.Errorf("member %s already passed; close it before sending new work", target))
	}
	agents, err := herdr.List("agent", "")
	if err != nil {
		return fail(err)
	}
	if err := verifyMember(run, m, agents); err != nil {
		return fail(err)
	}
	if a := herdr.ByPane(agents, m.PaneID); a != nil && herdr.String(a, "agent_status") == "working" {
		return fail(fmt.Errorf("member %s is still working; wait for its report or inspect the pane before sending", target))
	}

	old := *m
	newTurn := m.Turn + 1
	directive := filepath.Join(memberDir(run, m), fmt.Sprintf("instruction-%d.md", newTurn))
	if err := sysutil.AtomicWrite(directive, data); err != nil {
		return fail(err)
	}
	// Commit the new turn in a short locked section; the prompt below runs
	// without a lock so status and other runs are never blocked by delivery.
	restored := false
	err = store.UpdateRun(runID, func(latest *store.Run) error {
		if latest.Closed {
			return fmt.Errorf("run %s is closed", run.ID)
		}
		current := latest.Members[target]
		if current == nil {
			return fmt.Errorf("unknown member %s", target)
		}
		if acceptancePassed(current) {
			return fmt.Errorf("member %s already passed; close it before sending new work", target)
		}
		if current.Turn != old.Turn || current.State != old.State || current.Revision != old.Revision {
			return fmt.Errorf("member %s changed while sending; inspect it and retry", target)
		}
		current.Turn = newTurn
		current.Report, current.ReportDigest, current.State, current.LastError, current.Delivery = "", "", "running", "", ""
		current.Seen, current.SeenLive = current.Revision, ""
		return nil
	})
	if err != nil {
		return fail(err)
	}
	m.Turn, m.Report, m.ReportDigest, m.State, m.LastError, m.Delivery = newTurn, "", "", "running", "", ""
	m.Seen, m.SeenLive = m.Revision, ""

	message := memberPrompt(run, m, directive)
	if err := herdr.AgentPrompt(m.PaneID, message, false, 0); err != nil {
		var commandErr *herdr.CommandError
		if errors.As(err, &commandErr) && commandErr.Code == "agent_blocked" {
			restoreErr := store.UpdateRun(runID, func(latest *store.Run) error {
				current := latest.Members[target]
				if current == nil {
					return fmt.Errorf("member %s disappeared", target)
				}
				// A report for the new turn means the member did receive it;
				// never restore an older completion claim then.
				if current.Turn != newTurn || current.Revision != old.Revision {
					return nil
				}
				*current = old
				restored = true
				return nil
			})
			if restoreErr != nil {
				return fail(fmt.Errorf("%v; restore assignment: %w", err, restoreErr))
			}
			if !restored {
				return fail(fmt.Errorf("instruction was not sent; member %s advanced past turn %d, inspect it: %w", target, newTurn, err))
			}
			return fail(fmt.Errorf("instruction was not sent; current turn %d is unchanged: %w", old.Turn, err))
		}
		// Delivery can be ambiguous after a timeout. Keep the new turn, never
		// restore an older completion claim; the lead can inspect and retry.
		if saveErr := markDeliveryPending(runID, target, newTurn, "delivery not confirmed: "+err.Error()); saveErr != nil {
			return fail(fmt.Errorf("%v; save: %w", err, saveErr))
		}
		return fail(fmt.Errorf("delivery not confirmed: %s; inspect member before resending", err))
	}
	// Herdr reports prompt success even when the pane sits on a modal
	// dialog. Wait for the member to actually start this turn.
	if err := herdr.AgentWait(m.PaneID, []string{"working"}, 15*time.Second); err != nil {
		reason := "delivery not confirmed: " + err.Error()
		if saveErr := markDeliveryPending(runID, target, newTurn, reason); saveErr != nil {
			return fail(fmt.Errorf("%v; save: %w", err, saveErr))
		}
		return fail(fmt.Errorf("instruction may not have reached member %s; inspect its pane: %s", m.Name, reason))
	}
	if err := store.UpdateRun(runID, func(latest *store.Run) error {
		current := latest.Members[target]
		if current == nil || current.Turn != newTurn {
			return nil
		}
		current.Delivery = ""
		if current.State == "running" {
			current.LastError = ""
		}
		return nil
	}); err != nil {
		return fail(err)
	}
	fmt.Printf("sent: %s\nturn: %d\n", m.Name, m.Turn)
	return 0
}

// markDeliveryPending records that the prompt was accepted but the member was
// not observed starting the turn. It never touches a turn that advanced
// concurrently.
func markDeliveryPending(runID, name string, turn int, reason string) error {
	return store.UpdateRun(runID, func(latest *store.Run) error {
		current := latest.Members[name]
		if current == nil || current.Turn != turn {
			return nil
		}
		current.Delivery = "pending"
		current.LastError = reason
		return nil
	})
}
