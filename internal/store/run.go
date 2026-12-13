package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"weeco/internal/sysutil"
)

// RunSchemaVersion is the current run.json record shape. A record without the
// field is the pre-versioned shape and reads as 0.
const RunSchemaVersion = 1

type Run struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	LeadPane      string `json:"lead_pane"`
	LeadSession   string `json:"lead_session"`
	Workspace     string `json:"workspace"`
	TabID         string `json:"tab_id"`
	Dir           string `json:"dir"`
	TeamPane      string `json:"team_pane,omitempty"`
	TeamWorkspace string `json:"team_workspace,omitempty"`
	TeamTab       string `json:"team_tab,omitempty"`
	// TeamWorkspaceOwned is true when weeco created TeamWorkspace and must
	// close it once every member tab is gone.
	TeamWorkspaceOwned bool               `json:"team_workspace_owned,omitempty"`
	Members            map[string]*Member `json:"members"`
	Closed             bool               `json:"closed"`
	// Outcome is completed only when every member closed normally after a
	// matching pass. A run with a cancelled or unaccepted member is canceled.
	Outcome      string `json:"outcome,omitempty"`
	CleanupError string `json:"cleanup_error,omitempty"`
}

type Member struct {
	Name         string    `json:"name"`
	Agent        string    `json:"agent"`
	Kind         string    `json:"kind,omitempty"`
	PaneID       string    `json:"pane_id"`
	TabID        string    `json:"tab_id,omitempty"`
	WorkspaceID  string    `json:"workspace_id,omitempty"`
	Session      string    `json:"session"`
	Role         string    `json:"role"`
	Level        string    `json:"level,omitempty"`
	Model        string    `json:"model,omitempty"`
	Effort       string    `json:"effort,omitempty"`
	Task         string    `json:"task"`
	TaskSHA      string    `json:"task_sha"`
	State        string    `json:"state"`
	Turn         int       `json:"turn"`
	Report       string    `json:"report,omitempty"`
	ReportDigest string    `json:"report_digest,omitempty"`
	Revision     int       `json:"revision"`
	Seen         int       `json:"seen"`
	SeenLive     string    `json:"seen_live,omitempty"`
	LastError    string    `json:"last_error,omitempty"`
	Attempts     []Attempt `json:"attempts,omitempty"`
	AcceptedTurn int       `json:"accepted_turn,omitempty"`
	AcceptedRev  int       `json:"accepted_revision,omitempty"`
	Verdict      string    `json:"verdict,omitempty"`
	AcceptNote   string    `json:"accept_note,omitempty"`
	AcceptedAt   string    `json:"accepted_at,omitempty"`
	// Canceled marks a member closed through the explicit cancel path. A
	// cancelled member never contributes to a completed run.
	Canceled bool `json:"canceled,omitempty"`
	// Delivery is "pending" when a prompt was accepted by Herdr but the member
	// never visibly started the new turn. A confirmed send or start clears it.
	Delivery string `json:"delivery,omitempty"`
}

// Attempt records one model candidate the lead tried before a member started.
type Attempt struct {
	Agent  string `json:"agent"`
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
	Error  string `json:"error,omitempty"`
}

var validID = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

func ValidID(id string) bool { return validID.MatchString(id) }

func NewID(prefix string) (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

func RunDir(id string) string { return filepath.Join(Home(), "runs", id) }

func SaveRun(run *Run) error {
	if !ValidID(run.ID) {
		return fmt.Errorf("invalid run id %q", run.ID)
	}
	run.SchemaVersion = RunSchemaVersion
	return sysutil.WriteJSON(filepath.Join(RunDir(run.ID), "run.json"), run)
}

func LoadRun(id string) (*Run, error) {
	if !ValidID(id) {
		return nil, fmt.Errorf("invalid run id %q", id)
	}
	var run Run
	if err := sysutil.ReadJSON(filepath.Join(RunDir(id), "run.json"), &run); err != nil {
		return nil, err
	}
	if run.ID != id || run.LeadPane == "" || run.Members == nil {
		return nil, fmt.Errorf("invalid run record %s", id)
	}
	for name, m := range run.Members {
		if !ValidID(name) || m == nil || m.Name != name {
			return nil, fmt.Errorf("invalid member record in %s", id)
		}
	}
	return &run, nil
}

func Runs() ([]*Run, error) {
	paths, err := filepath.Glob(filepath.Join(Home(), "runs", "*", "run.json"))
	if err != nil {
		return nil, err
	}
	var runs []*Run
	for _, path := range paths {
		run, err := LoadRun(filepath.Base(filepath.Dir(path)))
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func MemberNames(run *Run) []string {
	names := make([]string, 0, len(run.Members))
	for name := range run.Members {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// runLockPath keeps per-run locks outside the run directory so prune can
// remove a run directory while holding its lock, on every platform.
func runLockPath(id string) string {
	return filepath.Join(Home(), "runs", ".locks", id+".lock")
}

// withRuntimeFile runs fn while holding an exclusive lock on path, creating the
// parent directory and the lock file as needed.
func withRuntimeFile(path string, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := lockRuntimeFile(f); err != nil {
		return err
	}
	defer unlockRuntimeFile(f)
	return fn()
}

// RunLock serializes one run's read-modify-write section. Different runs use
// different files, so a slow lifecycle command for one team never blocks
// status, report, accept or close for another. The critical section must stay
// short: never hold it across herdr.AgentStart/AgentWait/AgentPrompt.
func RunLock(id string, fn func() error) error {
	if !ValidID(id) {
		return fmt.Errorf("invalid run id %q", id)
	}
	return withRuntimeFile(runLockPath(id), fn)
}

// ReadRun loads one run under its lock, so a caller sees a record that is not
// half-way through another command's read-modify-write section.
func ReadRun(id string) (*Run, error) {
	var run *Run
	err := RunLock(id, func() error {
		loaded, err := LoadRun(id)
		if err != nil {
			return err
		}
		run = loaded
		return nil
	})
	return run, err
}

// RemoveRunLock drops a per-run lock file after its run directory is gone.
// Best effort: a leftover empty lock file is harmless.
func RemoveRunLock(id string) error {
	if !ValidID(id) {
		return nil
	}
	err := os.Remove(runLockPath(id))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// UpdateRun reloads under the per-run lock, applies fn to the fresh record and
// saves it. Callers pass only the fields their command owns; fn must not call
// RunLock/ReadRun/UpdateRun for the same run (the lock is not re-entrant).
func UpdateRun(id string, fn func(*Run) error) error {
	return RunLock(id, func() error {
		run, err := LoadRun(id)
		if err != nil {
			return err
		}
		if err := fn(run); err != nil {
			return err
		}
		return SaveRun(run)
	})
}

// RuntimeLock also serializes creation, so repeated starts from one pane cannot
// create separate teams. Keep its critical sections short: resolving a pane's
// run and creating a run record. Per-run read-modify-write uses RunLock.
func RuntimeLock(fn func() error) error {
	return withRuntimeFile(filepath.Join(Home(), "runs", ".lock"), fn)
}
