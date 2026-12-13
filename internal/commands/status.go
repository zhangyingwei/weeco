package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"weeco/internal/config"
	"weeco/internal/herdr"
	"weeco/internal/store"
)

// runtimeMemberView is the stable status member shape. It is explicit instead
// of embedding *store.Member so an internal store field cannot silently join
// the JSON contract.
type runtimeMemberView struct {
	Name         string          `json:"name"`
	Agent        string          `json:"agent"`
	Kind         string          `json:"kind,omitempty"`
	State        string          `json:"state"`
	Turn         int             `json:"turn"`
	Revision     int             `json:"revision"`
	Role         string          `json:"role"`
	Level        string          `json:"level,omitempty"`
	Model        string          `json:"model,omitempty"`
	Effort       string          `json:"effort,omitempty"`
	PaneID       string          `json:"pane_id"`
	TabID        string          `json:"tab_id,omitempty"`
	WorkspaceID  string          `json:"workspace_id,omitempty"`
	Session      string          `json:"session"`
	Task         string          `json:"task"`
	TaskSHA      string          `json:"task_sha"`
	Report       string          `json:"report,omitempty"`
	ReportDigest string          `json:"report_digest,omitempty"`
	LastError    string          `json:"last_error,omitempty"`
	Attempts     []store.Attempt `json:"attempts,omitempty"`
	AcceptedTurn int             `json:"accepted_turn,omitempty"`
	AcceptedRev  int             `json:"accepted_revision,omitempty"`
	Verdict      string          `json:"verdict,omitempty"`
	AcceptNote   string          `json:"accept_note,omitempty"`
	AcceptedAt   string          `json:"accepted_at,omitempty"`
	Seen         int             `json:"seen"`
	SeenLive     string          `json:"seen_live,omitempty"`
	Delivery     string          `json:"delivery,omitempty"`
	Live         string          `json:"live"`
	Accept       string          `json:"accept,omitempty"`
}

func newRuntimeMemberView(m *store.Member, live string) runtimeMemberView {
	return runtimeMemberView{
		Name:         m.Name,
		Agent:        m.Agent,
		Kind:         m.Kind,
		State:        m.State,
		Turn:         m.Turn,
		Revision:     m.Revision,
		Role:         m.Role,
		Level:        m.Level,
		Model:        m.Model,
		Effort:       m.Effort,
		PaneID:       m.PaneID,
		TabID:        m.TabID,
		WorkspaceID:  m.WorkspaceID,
		Session:      m.Session,
		Task:         m.Task,
		TaskSHA:      m.TaskSHA,
		Report:       m.Report,
		ReportDigest: m.ReportDigest,
		LastError:    m.LastError,
		Attempts:     append([]store.Attempt(nil), m.Attempts...),
		AcceptedTurn: m.AcceptedTurn,
		AcceptedRev:  m.AcceptedRev,
		Verdict:      m.Verdict,
		AcceptNote:   m.AcceptNote,
		AcceptedAt:   m.AcceptedAt,
		Seen:         m.Seen,
		SeenLive:     m.SeenLive,
		Delivery:     m.Delivery,
		Live:         live,
		Accept:       acceptanceState(m),
	}
}

// statusJSONWriter overrides the status --json destination; nil means the
// current os.Stdout. Tests that run a concurrent start replace it instead of
// swapping os.Stdout, which would race with the start's own output.
var statusJSONWriter io.Writer

func writeStatusJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	w := statusJSONWriter
	if w == nil {
		w = os.Stdout
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

// applySeenUpdates copies Seen/SeenLive from the status snapshot only when the
// member still is the same assignment: same turn, revision and state. A report,
// a send or a --replace that changed any of them is new work, never read.
func applySeenUpdates(latest, snapshot *store.Run, names []string) {
	for _, name := range names {
		current, seen := latest.Members[name], snapshot.Members[name]
		if current == nil || seen == nil {
			continue
		}
		if current.Turn != seen.Turn || current.Revision != seen.Revision || current.State != seen.State {
			continue
		}
		current.Seen, current.SeenLive = seen.Seen, seen.SeenLive
	}
}

type runtimeStatus struct {
	SchemaVersion      int                 `json:"schema_version"`
	Run                string              `json:"run"`
	LeadPane           string              `json:"lead_pane"`
	TeamPane           string              `json:"team_pane,omitempty"`
	TeamTab            string              `json:"team_tab,omitempty"`
	TeamWorkspace      string              `json:"team_workspace,omitempty"`
	TeamWorkspaceOwned bool                `json:"team_workspace_owned,omitempty"`
	Dir                string              `json:"dir"`
	Closed             bool                `json:"closed"`
	Outcome            string              `json:"outcome,omitempty"`
	CleanupError       string              `json:"cleanup_error,omitempty"`
	PendingClose       []string            `json:"pending_close,omitempty"`
	Reason             string              `json:"reason"`
	Members            []runtimeMemberView `json:"members"`
}

func cmdStatus(args []string) int {
	jsonOut := jsonRequested(args)
	fs, err := runtimeFlags(args, []string{"timeout"}, []string{"wait", "json"}, 1)
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco status [ALIAS] [--wait --timeout SECONDS] [--json] [--run ID]")
		return 0
	}
	timeout := 120.0
	if cfg, err := config.LoadGlobal(); err == nil {
		if wf := cfg.WorkflowPolicy(); wf.WaitTimeoutS > 0 {
			timeout = float64(wf.WaitTimeoutS)
		}
	}
	if text := fs.value("timeout"); text != "" {
		timeout, err = strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(timeout) || math.IsInf(timeout, 0) || timeout <= 0 || timeout > 3600 {
			return failJSONIf(jsonOut, fmt.Errorf("--timeout must be between 0 and 3600 seconds"))
		}
	}
	ctx, err := currentRuntime()
	if err != nil {
		return failJSONIf(jsonOut, err)
	}
	deadline := time.Now().Add(time.Duration(timeout * float64(time.Second)))
	for {
		out := runtimeStatus{SchemaVersion: commandSchemaVersion, Members: []runtimeMemberView{}}
		ready := !fs.bool("wait")

		// Resolution is a read of atomic run.json files and takes no lock, so
		// a starting team never hides behind another command's critical
		// section. Slow Herdr calls below hold no run lock either.
		run, alias, err := resolveRun(ctx, fs.value("run"))
		if err != nil {
			return failJSONIf(jsonOut, err)
		}
		out.Run, out.LeadPane, out.Closed = run.ID, run.LeadPane, run.Closed
		out.TeamPane, out.TeamTab, out.TeamWorkspace = run.TeamPane, run.TeamTab, run.TeamWorkspace
		out.TeamWorkspaceOwned = run.TeamWorkspaceOwned
		out.Dir = run.Dir
		out.Outcome = runOutcome(run)
		out.CleanupError = run.CleanupError
		out.PendingClose = acceptedOpenMembers(run)

		agents, err := herdr.List("agent", "")
		if err != nil {
			return failJSONIf(jsonOut, err)
		}
		names := store.MemberNames(run)
		if len(fs.positionals) == 1 {
			name := fs.positionals[0]
			if run.Members[name] == nil {
				return failJSONIf(jsonOut, fmt.Errorf("unknown member %s", name))
			}
			names = []string{name}
		}
		changed := false
		var changedNames []string
		for _, name := range names {
			m := run.Members[name]
			live := "missing"
			a := herdr.ByPane(agents, m.PaneID)
			if m.State == "closed" {
				live = "closed"
			} else if a != nil {
				live = herdr.String(a, "agent_status")
				if !liveMemberMatches(a, m) {
					live = "replaced"
				}
			}
			attention := live == "missing" || live == "replaced" || live == "blocked"
			if m.Revision > m.Seen || (attention && live != m.SeenLive) {
				ready = true
				if fs.bool("wait") && alias == "lead" {
					m.Seen, m.SeenLive = m.Revision, live
					changed = true
					changedNames = append(changedNames, name)
				}
			}
			if !attention && m.SeenLive != "" && fs.bool("wait") && alias == "lead" {
				m.SeenLive = ""
				changed = true
				changedNames = append(changedNames, name)
			}
			out.Members = append(out.Members, newRuntimeMemberView(m, live))
		}
		if run.Closed {
			ready = true
			out.Reason = "closed"
		}
		if changed {
			err := store.UpdateRun(run.ID, func(latest *store.Run) error {
				applySeenUpdates(latest, run, changedNames)
				return nil
			})
			if err != nil {
				return failJSONIf(jsonOut, err)
			}
		}
		if !ready && !time.Now().Before(deadline) {
			ready = true
			out.Reason = "timeout"
		}
		if ready {
			if out.Reason == "" {
				if fs.bool("wait") {
					out.Reason = "attention"
				} else {
					out.Reason = "snapshot"
				}
			}
			if jsonOut {
				if err := writeStatusJSON(out); err != nil {
					fmt.Fprintf(os.Stderr, "weeco: error: %v\n", err)
					return 1
				}
			} else {
				fmt.Printf("run: %s\nlead: %s\noutcome: %s\nteam_pane: %s\nteam_workspace: %s\ndir: %s\nreason: %s\n", out.Run, out.LeadPane, displayDash(out.Outcome), displayDash(out.TeamPane), displayDash(out.TeamWorkspace), out.Dir, out.Reason)
				if len(out.PendingClose) > 0 {
					fmt.Printf("pending_close: %s\n", strings.Join(out.PendingClose, ", "))
				}
				if out.CleanupError != "" {
					fmt.Printf("warning: cleanup: %s\n", out.CleanupError)
				}
				for _, v := range out.Members {
					fmt.Printf("%-16s state=%-10s live=%-10s turn=%d level=%s model=%s role=%s tab=%s accept=%s attempts=%d\n",
						v.Name, v.State, v.Live, v.Turn, displayDash(v.Level), displayDash(v.Model), displayDash(v.Role), displayDash(v.TabID), displayDash(v.Accept), len(v.Attempts))
					if v.Delivery != "" {
						fmt.Printf("  delivery: %s\n", v.Delivery)
					}
					if v.ReportDigest != "" {
						fmt.Printf("  digest: %s\n", v.ReportDigest)
					}
					if v.Report != "" {
						fmt.Printf("  report: %s\n", v.Report)
					}
					switch v.Accept {
					case "pending":
						fmt.Printf("  accepted: pending\n")
					case "stale":
						fmt.Printf("  accepted: stale (turn %d, report or turn changed)\n", v.AcceptedTurn)
					case "pass", "fail":
						fmt.Printf("  accepted: %s (turn %d, %s) note=%s\n", v.Accept, v.AcceptedTurn, v.AcceptedAt, v.AcceptNote)
					}
					if v.LastError != "" {
						fmt.Printf("  warning: %s\n", v.LastError)
					}
				}
				if out.Reason == "timeout" {
					fmt.Println("next: no new report yet; run status --wait again or inspect the member tabs")
				}
			}
			return 0
		}
		pause := time.Until(deadline)
		if pause > 500*time.Millisecond {
			pause = 500 * time.Millisecond
		}
		if pause > 0 {
			time.Sleep(pause)
		}
	}
}
