package commands

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"weeco/internal/store"
)

func TestStatusJSONContract(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)

	code, output := runtimeOutput(t, "status", "--json")
	if code != 0 {
		t.Fatalf("status failed: %s", output)
	}
	var payload struct {
		SchemaVersion int    `json:"schema_version"`
		Run           string `json:"run"`
		Reason        string `json:"reason"`
		Members       []struct {
			Name         string `json:"name"`
			State        string `json:"state"`
			Live         string `json:"live"`
			Accept       string `json:"accept"`
			PaneID       string `json:"pane_id"`
			TaskSHA      string `json:"task_sha"`
			ReportDigest string `json:"report_digest"`
		} `json:"members"`
	}
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("invalid status JSON %q: %v", output, err)
	}
	if payload.SchemaVersion != 1 || payload.Run == "" || payload.Reason != "snapshot" {
		t.Fatalf("status payload = %+v", payload)
	}
	if len(payload.Members) != 1 || payload.Members[0].Name != "writer" || payload.Members[0].PaneID == "" ||
		payload.Members[0].TaskSHA == "" || payload.Members[0].Live == "" || payload.Members[0].Accept != "pending" {
		t.Fatalf("member view = %+v", payload.Members)
	}

	code, output = runtimeOutput(t, "status", "--json=1")
	if code != 0 || !strings.Contains(output, `"schema_version": 1`) {
		t.Fatalf("status --json=1 = %d %s", code, output)
	}

	code, output = runtimeOutput(t, "status", "missing", "--json")
	if code == 0 {
		t.Fatal("unknown member accepted")
	}
	var errPayload struct {
		SchemaVersion int    `json:"schema_version"`
		Error         string `json:"error"`
	}
	if err := json.Unmarshal([]byte(output), &errPayload); err != nil {
		t.Fatalf("status error is not JSON: %q", output)
	}
	if errPayload.SchemaVersion != 1 || !strings.Contains(errPayload.Error, "unknown member") {
		t.Fatalf("error payload = %+v", errPayload)
	}

	t.Setenv("HERDR_ENV", "")
	code, output = runtimeOutput(t, "status", "--json")
	if code == 0 {
		t.Fatal("status outside Herdr succeeded")
	}
	if err := json.Unmarshal([]byte(output), &errPayload); err != nil || errPayload.SchemaVersion != 1 || errPayload.Error == "" {
		t.Fatalf("context error is not JSON: %q (%v)", output, err)
	}
}

func TestJSONRequested(t *testing.T) {
	cases := map[string]struct {
		args []string
		want bool
	}{
		"none":      {nil, false},
		"bare":      {[]string{"--json"}, true},
		"one":       {[]string{"--json=1"}, true},
		"yes":       {[]string{"--json=yes"}, true},
		"on":        {[]string{"--json=on"}, true},
		"upper":     {[]string{"--json=TRUE"}, true},
		"off":       {[]string{"--json=0"}, false},
		"false":     {[]string{"--json=false"}, false},
		"last wins": {[]string{"--json=1", "--json=false"}, false},
		"unknown":   {[]string{"--json=maybe"}, false},
		"after --":  {[]string{"--", "--json"}, false},
	}
	for name, tc := range cases {
		if got := jsonRequested(tc.args); got != tc.want {
			t.Errorf("%s: jsonRequested(%v) = %v, want %v", name, tc.args, got, tc.want)
		}
	}
}

func TestJSONFlagFormsOnCommands(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"levels":{"mid":[{"model":"m"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, form := range []string{"--json=1", "--json=yes", "--json=on"} {
		code, stdout, stderr := captureOutput(t, func() int { return configShow([]string{form}) })
		if code != 0 {
			t.Fatalf("config show %s = %d, stderr = %s", form, code, stderr)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(stdout), &payload); err != nil || payload["schema_version"] != float64(1) {
			t.Fatalf("config show %s did not emit JSON: %q", form, stdout)
		}
		code, stdout, stderr = captureOutput(t, func() int { return policyShow([]string{form}) })
		if code != 0 {
			t.Fatalf("policy show %s = %d, stderr = %s", form, code, stderr)
		}
		if err := json.Unmarshal([]byte(stdout), &payload); err != nil || payload["schema_version"] != float64(1) {
			t.Fatalf("policy show %s did not emit JSON: %q", form, stdout)
		}
	}
	for name, call := range map[string]func() int{
		"doctor --json=1": func() int { return cmdDoctor([]string{"--json=1"}) },
		"agents --json=yes": func() int {
			return cmdAgents([]string{"--json=yes"})
		},
	} {
		_, stdout, stderr := captureOutput(t, call)
		var payload map[string]any
		if err := json.Unmarshal([]byte(stdout), &payload); err != nil || payload["schema_version"] != float64(1) {
			t.Fatalf("%s did not emit JSON schema 1: %q (%s)", name, stdout, stderr)
		}
	}
}

func TestConfigCommandsRejectUnknownFlagsAndArguments(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	calls := map[string]func() int{
		"config show -json":    func() int { return configShow([]string{"-json"}) },
		"config show extra":    func() int { return configShow([]string{"extra"}) },
		"config migrate extra": func() int { return configMigrate([]string{"--project", t.TempDir(), "extra"}) },
		"policy show extra":    func() int { return policyShow([]string{"extra"}) },
		"policy show bogus":    func() int { return policyShow([]string{"--bogus"}) },
		"agents extra":         func() int { return cmdAgents([]string{"extra"}) },
		"doctor extra":         func() int { return cmdDoctor([]string{"extra"}) },
		"version bogus":        func() int { return Run([]string{"version", "--bogus"}) },
		"version extra":        func() int { return Run([]string{"version", "extra"}) },
	}
	for name, call := range calls {
		code, _, _ := captureOutput(t, call)
		if code == 0 {
			t.Errorf("%s was accepted", name)
		}
	}
	code, _, stderr := captureOutput(t, func() int { return configCheck([]string{"--json"}) })
	if code == 0 || !strings.Contains(stderr, "unknown flag --json") {
		t.Fatalf("config check --json = %d %q", code, stderr)
	}
}

func TestVersionCommand(t *testing.T) {
	code, stdout, stderr := captureOutput(t, func() int { return Run([]string{"version"}) })
	if code != 0 || stdout != "weeco "+Version+"\n" {
		t.Fatalf("version = %d %q %q", code, stdout, stderr)
	}
	code, stdout, stderr = captureOutput(t, func() int { return Run([]string{"--version"}) })
	if code != 0 || stdout != "weeco "+Version+"\n" {
		t.Fatalf("--version = %d %q %q", code, stdout, stderr)
	}
	code, stdout, stderr = captureOutput(t, func() int { return Run([]string{"version", "--json"}) })
	if code != 0 {
		t.Fatalf("version --json = %d %q", code, stderr)
	}
	var payload struct {
		SchemaVersion int    `json:"schema_version"`
		Version       string `json:"version"`
		OS            string `json:"os"`
		Arch          string `json:"arch"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("version JSON %q: %v", stdout, err)
	}
	if payload.SchemaVersion != 1 || payload.Version != Version || payload.OS == "" || payload.Arch == "" {
		t.Fatalf("version payload = %+v", payload)
	}
}

func TestConfigInitForceBacksUp(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	t.Chdir(t.TempDir())
	path := filepath.Join(home, "config.json")
	old := `{"levels":{"mid":[{"model":"old"}]}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"config", "init", "--force"}); code != 0 {
		t.Fatal("config init --force failed")
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("config.json.bak missing: %v", err)
	}
	if string(backup) != old {
		t.Fatalf("backup = %q, want %q", backup, old)
	}
	replaced, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(replaced) == old {
		t.Fatal("--force did not replace the config")
	}
}

func TestAcceptNotesIncludeRevision(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	if code := Run([]string{"accept", "writer", "--turn", "1", "--result", "fail", "--file", f.result}); code != 0 {
		t.Fatal("first accept failed")
	}
	first := f.run(t).Members["writer"].AcceptNote
	if !strings.Contains(first, "turn-1-rev-1-accept.md") {
		t.Fatalf("first note = %q", first)
	}
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("second report failed")
	}
	f.asLead(t)
	acceptPass(t, f, "writer", "1")
	second := f.run(t).Members["writer"].AcceptNote
	if !strings.Contains(second, "turn-1-rev-2-accept.md") || second == first {
		t.Fatalf("second note = %q, first = %q", second, first)
	}
	for _, path := range []string{first, second} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("accept note %s missing: %v", path, err)
		}
	}
}

func TestClosePrintsLifecycleHint(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	dir := f.run(t).Dir
	code, output := runtimeOutput(t, "accept", "writer", "--turn", "1", "--result", "pass", "--file", f.result)
	if code != 0 {
		t.Fatalf("accept failed: %s", output)
	}
	if !strings.Contains(output, "closed: writer") {
		t.Fatalf("missing member close hint: %s", output)
	}
	if !strings.Contains(output, "run completed; next start creates a new run") {
		t.Fatalf("missing run lifecycle hint: %s", output)
	}
	if !strings.Contains(output, "run dir kept: "+dir) {
		t.Fatalf("missing run dir hint %q: %s", dir, output)
	}
}

func TestSendRecordsPendingDelivery(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	t.Setenv("FAKE_HERDR_FAIL", "agent wait")
	if Run([]string{"send", "writer", "--file", f.task}) == 0 {
		t.Fatal("unconfirmed delivery reported success")
	}
	m := f.run(t).Members["writer"]
	if m.Delivery != "pending" || m.LastError == "" || m.Turn != 2 {
		t.Fatalf("delivery state = %+v", m)
	}
	_, output := runtimeOutput(t, "status")
	if !strings.Contains(output, "delivery: pending") {
		t.Fatalf("status does not show pending delivery: %s", output)
	}
	_, output = runtimeOutput(t, "status", "--json")
	if !strings.Contains(output, `"delivery": "pending"`) {
		t.Fatalf("JSON does not show pending delivery: %s", output)
	}
	t.Setenv("FAKE_HERDR_FAIL", "")
	if Run([]string{"send", "writer", "--file", f.task}) != 0 {
		t.Fatal("confirmed send failed")
	}
	if m := f.run(t).Members["writer"]; m.Delivery != "" {
		t.Fatalf("confirmed send did not clear delivery: %+v", m)
	}
}

func TestStartChecksHerdrMinimumVersion(t *testing.T) {
	f := setupRuntime(t)
	t.Setenv("FAKE_HERDR_VERSION", "0.9.2")
	code, stderr := runtimeErrorOutput(t, "start", "--name", "writer", "--role", "写作", "--task", f.task)
	if code == 0 {
		t.Fatal("start accepted an old Herdr")
	}
	if !strings.Contains(stderr, "0.9.2") || !strings.Contains(stderr, "0.9.3") || !strings.Contains(stderr, "herdr update") {
		t.Fatalf("version error = %q", stderr)
	}
	paths, err := filepath.Glob(filepath.Join(f.home, "runs", "*", "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 0 {
		t.Fatalf("old Herdr still created a run: %v", paths)
	}

	t.Setenv("FAKE_HERDR_VERSION", "not-a-version")
	code, _, stderr = captureOutput(t, func() int {
		return Run([]string{"start", "--name", "writer", "--role", "写作", "--task", f.task})
	})
	if code != 0 {
		t.Fatalf("unparsable version blocked start: %s", stderr)
	}
	if !strings.Contains(stderr, "cannot parse") {
		t.Fatalf("unparsable version was silent: %q", stderr)
	}
}

func TestStartStaysObservableDuringSlowAgentStart(t *testing.T) {
	f := setupRuntime(t)
	t.Setenv("FAKE_HERDR_DELAY_AGENT_START_MS", "1200")
	done := make(chan int, 1)
	go func() {
		done <- Run([]string{"start", "--name", "writer", "--role", "写作", "--task", f.task})
	}()

	deadline := time.Now().Add(5 * time.Second)
	var runID string
	for time.Now().Before(deadline) {
		paths, err := filepath.Glob(filepath.Join(f.home, "runs", "*", "run.json"))
		if err == nil && len(paths) == 1 {
			id := filepath.Base(filepath.Dir(paths[0]))
			if run, err := store.ReadRun(id); err == nil && run.Members["writer"] != nil && run.Members["writer"].State == "starting" {
				runID = id
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if runID == "" {
		t.Fatal("member record was never observable as starting")
	}

	start := time.Now()
	var buf bytes.Buffer
	oldWriter := statusJSONWriter
	statusJSONWriter = &buf
	code := Run([]string{"status", "--json"})
	statusJSONWriter = oldWriter
	output := buf.String()
	if code != 0 {
		t.Fatalf("status failed while start was running: %s", output)
	}
	if elapsed := time.Since(start); elapsed > 700*time.Millisecond {
		t.Fatalf("status blocked for %s while start was slow", elapsed)
	}
	var payload struct {
		Members []struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"members"`
	}
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("status JSON %q: %v", output, err)
	}
	state := ""
	for _, m := range payload.Members {
		if m.Name == "writer" {
			state = m.State
		}
	}
	if state != "starting" {
		t.Fatalf("status member state = %q, want starting (%s)", state, output)
	}
	if code := <-done; code != 0 {
		t.Fatalf("start failed: %d", code)
	}
	run, err := store.ReadRun(runID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Members["writer"].State != "running" {
		t.Fatalf("start did not commit the running state: %+v", run.Members["writer"])
	}
}

func TestStatusJSONWriteFailureReturnsNonZero(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asLead(t)
	old := statusJSONWriter
	t.Cleanup(func() { statusJSONWriter = old })
	statusJSONWriter = failingStatusWriter{}

	code, stdout, stderr := captureOutput(t, func() int {
		return Run([]string{"status", "--json"})
	})
	if code == 0 {
		t.Fatal("status --json reported success although writing the payload failed")
	}
	if stdout != "" {
		t.Fatalf("failed status --json left partial stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "status write failed") {
		t.Fatalf("write failure is not on stderr: %q", stderr)
	}
}

type failingStatusWriter struct{}

func (failingStatusWriter) Write([]byte) (int, error) {
	return 0, errors.New("status write failed")
}

func TestCloseValidatesAndClosesInOneCriticalSection(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	runID := f.run(t).ID
	if err := store.UpdateRun(runID, func(run *store.Run) error {
		m := run.Members["writer"]
		m.AcceptedTurn, m.AcceptedRev, m.Verdict = 1, m.Revision, "pass"
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	ready := filepath.Join(t.TempDir(), "tab-close-ready")
	t.Setenv("FAKE_HERDR_DELAY_TAB_CLOSE_MS", "500")
	t.Setenv("FAKE_HERDR_TAB_CLOSE_READY_FILE", ready)
	closeDone := make(chan int, 1)
	go func() { closeDone <- Run([]string{"close"}) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("close never reached the tab-close step")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// close holds the run lock and is paused in tab close. The member pane is
	// still alive, so this report reaches the record instead of failing on
	// context discovery.
	f.asMember(t, "writer")
	code, stderr := runtimeErrorOutput(t, "report", "--turn", "1", "--file", f.result)
	if code == 0 {
		t.Fatal("a report landed after close started and was accepted")
	}
	if !strings.Contains(stderr, "closed") && !strings.Contains(stderr, "already passed") {
		t.Fatalf("report failed for an unexpected reason: %q", stderr)
	}
	select {
	case code := <-closeDone:
		if code != 0 {
			t.Fatalf("close exit code = %d", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("close did not finish")
	}

	m := f.run(t).Members["writer"]
	if m.State != "closed" {
		t.Fatalf("member state = %q, want closed", m.State)
	}
	if m.Revision != m.AcceptedRev || m.Revision != 1 {
		t.Fatalf("closed member carries an unaccepted revision: %+v", m)
	}
}

func TestConcurrentStartsShareOneOwnedWorkspace(t *testing.T) {
	f := setupRuntime(t)
	// Widen the window: without a serialized layout decision both starts would
	// create a workspace here and the last writer would win.
	t.Setenv("FAKE_HERDR_DELAY_WORKSPACE_CREATE_MS", "300")
	names := []string{"writer", "researcher"}
	roles := []string{"写作", "研究"}
	codes := make([]int, len(names))
	var wg sync.WaitGroup
	for i := range names {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = Run([]string{"start", "--name", names[i], "--role", roles[i], "--task", f.task})
		}(i)
	}
	wg.Wait()
	for i, code := range codes {
		if code != 0 {
			t.Fatalf("start %s exit code = %d", names[i], code)
		}
	}

	run := f.run(t)
	if run.TeamWorkspace == "" || !run.TeamWorkspaceOwned {
		t.Fatalf("run layout = %+v", run)
	}
	for _, name := range names {
		m, ok := run.Members[name]
		if !ok || m.PaneID == "" || m.TabID == "" {
			t.Fatalf("member %s incomplete: %+v", name, m)
		}
		if m.WorkspaceID != run.TeamWorkspace {
			t.Fatalf("member %s workspace = %q, run workspace = %q", name, m.WorkspaceID, run.TeamWorkspace)
		}
	}

	data, err := os.ReadFile(f.state)
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Workspaces map[string]any `json:"workspaces"`
	}
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Workspaces) != 1 || st.Workspaces[run.TeamWorkspace] == nil {
		t.Fatalf("owned workspaces = %v, want only %s", st.Workspaces, run.TeamWorkspace)
	}
}

func TestCommitStartDoesNotWriteRunLayout(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	if err := store.SaveRun(&store.Run{
		ID:                 "r-layout",
		LeadPane:           "w1:p1",
		TeamWorkspace:      "w2",
		TeamWorkspaceOwned: true,
		Members:            map[string]*store.Member{"writer": {Name: "writer", State: "running"}},
	}); err != nil {
		t.Fatal(err)
	}
	stale := &store.Run{ID: "r-layout", TeamWorkspace: "", TeamWorkspaceOwned: false}
	if err := commitStart(stale, &store.Member{Name: "writer", State: "running"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadRun("r-layout")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TeamWorkspace != "w2" || !loaded.TeamWorkspaceOwned {
		t.Fatalf("commitStart overwrote the run layout: %+v", loaded)
	}
}

func TestStartRejectsExplicitClosedRun(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	acceptPass(t, f, "writer", "1")
	closedID := f.run(t).ID

	if code, stderr := runtimeErrorOutput(t, "start", "--name", "second", "--role", "研究", "--task", f.task, "--run", closedID); code == 0 {
		t.Fatal("start added a member to a closed run")
	} else if !strings.Contains(stderr, "closed") {
		t.Fatalf("unexpected start error: %q", stderr)
	}
	run := f.run(t)
	if _, joined := run.Members["second"]; len(run.Members) != 1 || joined || !run.Closed {
		t.Fatalf("closed run changed: %+v", run)
	}
}

func TestAddMemberToRunRejectsClosedRun(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	path := writeRunRecord(t, &store.Run{
		ID: "r-closed", LeadPane: "w1:p1", Closed: true,
		Members: map[string]*store.Member{},
	})
	err := addMemberToRun("r-closed", "second", &store.Member{Name: "second", State: "starting"})
	if err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("addMemberToRun error = %v, want closed", err)
	}
	run, err := store.LoadRun("r-closed")
	if err != nil {
		t.Fatal(err)
	}
	if _, joined := run.Members["second"]; joined {
		t.Fatalf("closed run gained a member: %+v", run.Members)
	}
	if data, err := os.ReadFile(filepath.Join(path, "run.json")); err != nil || strings.Contains(string(data), `"second"`) {
		t.Fatalf("closed run record changed on disk: %s (%v)", data, err)
	}
}

func TestCloseRaceFailuresDetectJoinAndReplace(t *testing.T) {
	snapshot := map[string]int{"writer": 1, "checker": 1, "legacy": 1}
	members := map[string]*store.Member{
		"writer":  {Name: "writer", Turn: 2, State: "submitted"},
		"checker": {Name: "checker", Turn: 1, State: "closed"},
		"legacy":  {Name: "legacy", Turn: 1, State: "running"},
		"second":  {Name: "second", Turn: 1, State: "running"},
	}
	failures := strings.Join(closeRaceFailures(snapshot, members), "\n")
	if !strings.Contains(failures, "member writer was replaced during close") {
		t.Fatalf("replacement was not detected: %q", failures)
	}
	if !strings.Contains(failures, "member second joined during close") {
		t.Fatalf("join was not detected: %q", failures)
	}
	if strings.Contains(failures, "checker") || strings.Contains(failures, "legacy") {
		t.Fatalf("closed or pre-existing unselected member was flagged: %q", failures)
	}
	if got := len(closeRaceFailures(snapshot, members)); got != 2 {
		t.Fatalf("failures = %d, want 2: %q", got, failures)
	}
}

func TestAcquireMemberTabRejectsClosedRun(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	writeRunRecord(t, &store.Run{
		ID: "r-closed", LeadPane: "w1:p1", Closed: true,
		Members: map[string]*store.Member{"second": {Name: "second", State: "closed"}},
	})
	_, err := acquireMemberTab(&store.Run{ID: "r-closed"}, &store.Member{Name: "second"})
	if err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("acquireMemberTab error = %v, want closed", err)
	}
}

func TestCloseDetectsMemberJoinedDuringClose(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	runID := f.run(t).ID
	if err := store.UpdateRun(runID, func(run *store.Run) error {
		m := run.Members["writer"]
		m.AcceptedTurn, m.AcceptedRev, m.Verdict = 1, m.Revision, "pass"
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	ready := filepath.Join(t.TempDir(), "tab-close-ready")
	t.Setenv("FAKE_HERDR_DELAY_TAB_CLOSE_MS", "500")
	t.Setenv("FAKE_HERDR_TAB_CLOSE_READY_FILE", ready)
	closeDone := make(chan int, 1)
	go func() { closeDone <- Run([]string{"close"}) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("close never reached the tab-close step")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// close holds the run lock; this start is refused before it can join the
	// accepted, still-open member.
	startCode := Run([]string{"start", "--name", "second", "--role", "研究", "--task", f.task})
	closeCode := <-closeDone
	if startCode == 0 && closeCode == 0 {
		t.Fatal("close and start both succeeded during the same window")
	}
	if (startCode == 0) == (closeCode == 0) {
		t.Fatalf("exactly one side must fail: start=%d close=%d", startCode, closeCode)
	}

	run := f.run(t)
	if run.Closed {
		for name, m := range run.Members {
			if m.State != "closed" {
				t.Fatalf("closed run contains open member %s: %+v", name, m)
			}
		}
		if m, joined := run.Members["second"]; joined {
			t.Fatalf("closed run contains a member joined during close: %+v", m)
		}
	} else if _, joined := run.Members["second"]; !joined || closeCode == 0 {
		t.Fatalf("open run after the race is inconsistent: close=%d run=%+v", closeCode, run)
	}
}

func TestPartialCloseDoesNotPrintRunHints(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	if Run([]string{"start", "--name", "checker", "--role", "核对", "--task", f.task}) != 0 {
		t.Fatal("second start failed")
	}
	for _, name := range []string{"writer", "checker"} {
		f.asMember(t, name)
		if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
			t.Fatalf("report %s failed", name)
		}
	}
	f.asLead(t)
	code, output := runtimeOutput(t, "accept", "writer", "--turn", "1", "--result", "pass", "--file", f.result)
	if code != 0 {
		t.Fatalf("partial accept failed: %s", output)
	}
	if strings.Contains(output, "run completed") || strings.Contains(output, "run dir kept") {
		t.Fatalf("partial accept printed run lifecycle hints: %s", output)
	}
	run := f.run(t)
	if run.Closed || run.Members["writer"].State != "closed" || run.Members["checker"].State == "closed" {
		t.Fatalf("partial accept state = %+v", run)
	}
	acceptPass(t, f, "checker", "1")
	run = f.run(t)
	if !run.Closed || run.Outcome != "completed" {
		t.Fatalf("final accept did not complete the run: %+v", run)
	}
}

func TestPruneWaitsForCloseCleanup(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	run := f.run(t)
	runDir := store.RunDir(run.ID)
	workspace := run.TeamWorkspace
	if workspace == "" {
		t.Fatal("run has no owned workspace to clean")
	}

	ready := filepath.Join(t.TempDir(), "workspace-close-ready")
	t.Setenv("FAKE_HERDR_DELAY_WORKSPACE_CLOSE_MS", "500")
	t.Setenv("FAKE_HERDR_WORKSPACE_CLOSE_READY_FILE", ready)
	closeDone := make(chan int, 1)
	go func() {
		closeDone <- Run([]string{"accept", "writer", "--turn", "1", "--result", "pass", "--file", f.result})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("close never reached workspace cleanup")
		}
		time.Sleep(10 * time.Millisecond)
	}

	pruneDone := make(chan int, 1)
	go func() { pruneDone <- Run([]string{"prune"}) }()
	select {
	case <-pruneDone:
		t.Fatal("prune deleted the run while close was cleaning up")
	case <-time.After(150 * time.Millisecond):
	}
	if _, err := os.Stat(runDir); err != nil {
		t.Fatalf("close record disappeared during cleanup: %v", err)
	}
	if code := <-closeDone; code != 0 {
		t.Fatalf("close exit code = %d", code)
	}
	select {
	case code := <-pruneDone:
		if code != 0 {
			t.Fatalf("prune exit code = %d", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("prune did not finish after close")
	}
	if _, err := os.Stat(runDir); !os.IsNotExist(err) {
		t.Fatalf("run dir still exists after prune: %v", err)
	}
	if _, ok := readFakeState(t, f).Workspaces[workspace]; ok {
		t.Fatalf("owned workspace %s survived close cleanup", workspace)
	}
}

func TestCloseKeepsRunOpenWhenWorkspaceCleanupFails(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	run := f.run(t)
	workspace := run.TeamWorkspace
	if workspace == "" {
		t.Fatal("run has no owned workspace to clean")
	}

	t.Setenv("FAKE_HERDR_FAIL", "workspace close")
	code, stderr := runtimeErrorOutput(t, "accept", "writer", "--turn", "1", "--result", "pass", "--file", f.result)
	if code == 0 {
		t.Fatal("accept succeeded although workspace cleanup failed")
	}
	if !strings.Contains(stderr, "workspace cleanup failed") {
		t.Fatalf("cleanup failure is not explained: %q", stderr)
	}
	retained := f.run(t)
	if retained.Closed {
		t.Fatal("run was closed without cleaning its owned workspace")
	}
	if retained.Members["writer"].State != "closed" {
		t.Fatalf("passing member was not closed: %+v", retained.Members["writer"])
	}
	if retained.TeamWorkspace != workspace || !retained.TeamWorkspaceOwned {
		t.Fatalf("layout was lost after cleanup failure: %+v", retained)
	}

	t.Setenv("FAKE_HERDR_FAIL", "")
	if code, stderr := runtimeErrorOutput(t, "finish"); code != 0 {
		t.Fatalf("retry finish failed: %s", stderr)
	}
	final := f.run(t)
	if !final.Closed || final.Outcome != "completed" || final.TeamWorkspace != "" || final.TeamWorkspaceOwned {
		t.Fatalf("retry did not finish cleanup: %+v", final)
	}
}

func TestPruneDryRunIsReadOnly(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	closed := writeRunRecord(t, &store.Run{ID: "r-closed", LeadPane: "w1:p1", Members: map[string]*store.Member{}, Closed: true})
	if code := Run([]string{"prune", "--dry-run"}); code != 0 {
		t.Fatalf("prune --dry-run exit code = %d", code)
	}
	if _, err := os.Stat(closed); err != nil {
		t.Fatalf("dry-run removed the closed run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.Home(), "runs", ".locks")); !os.IsNotExist(err) {
		t.Fatalf("dry-run created the lock directory: %v", err)
	}
}

func TestReportDoesNotPrintSuccessWhenSaveFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions cannot inject a save failure on Windows")
	}
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	run := f.run(t)
	dir := store.RunDir(run.ID)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Skipf("chmod run dir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	code, stdout, stderr := captureOutput(t, func() int {
		return Run([]string{"report", "--turn", "1", "--file", f.result})
	})
	if code == 0 {
		t.Fatal("report reported success although run.json could not be saved")
	}
	if strings.Contains(stdout, "member:") || strings.Contains(stdout, "digest:") {
		t.Fatalf("success output leaked before the save: %q", stdout)
	}
	if !strings.Contains(stderr, "error") {
		t.Fatalf("missing error on stderr: %q", stderr)
	}
}

func TestStartFailureCleanupSerializedWithConcurrentStart(t *testing.T) {
	f := setupRuntime(t)
	ready := filepath.Join(t.TempDir(), "workspace-close-ready")
	t.Setenv("FAKE_HERDR_DELAY_WORKSPACE_CLOSE_MS", "500")
	t.Setenv("FAKE_HERDR_WORKSPACE_CLOSE_READY_FILE", ready)
	t.Setenv("FAKE_HERDR_FAIL", "agent start")

	failed := make(chan int, 1)
	go func() {
		failed <- Run([]string{"start", "--name", "writer", "--role", "写作", "--task", f.task})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("failed start never reached workspace cleanup")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Cleanup holds the run lock while the workspace close is paused. This
	// start must wait, then create a fresh workspace instead of a tab in the
	// workspace being closed.
	before := readFakeState(t, f)
	oldWorkspaces := make(map[string]bool, len(before.Workspaces))
	for id := range before.Workspaces {
		oldWorkspaces[id] = true
	}
	t.Setenv("FAKE_HERDR_FAIL", "")
	if code := Run([]string{"start", "--name", "second", "--role", "研究", "--task", f.task}); code != 0 {
		t.Fatalf("concurrent start failed: %d", code)
	}
	if code := <-failed; code == 0 {
		t.Fatal("injected start failure was hidden")
	}

	run := f.run(t)
	if run.TeamWorkspace == "" || !run.TeamWorkspaceOwned {
		t.Fatalf("surviving run has no owned workspace: %+v", run)
	}
	st := readFakeState(t, f)
	for id := range oldWorkspaces {
		if _, ok := st.Workspaces[id]; ok {
			t.Fatalf("failed start workspace %s survived cleanup", id)
		}
	}
	for name, m := range run.Members {
		if m.WorkspaceID != "" && m.WorkspaceID != run.TeamWorkspace {
			t.Fatalf("member %s workspace = %q, run workspace = %q", name, m.WorkspaceID, run.TeamWorkspace)
		}
		if m.TabID != "" {
			tab, ok := st.Tabs[m.TabID]
			if !ok {
				t.Fatalf("member %s tab %s does not exist", name, m.TabID)
			}
			if _, ok := st.Workspaces[tab.Workspace]; !ok {
				t.Fatalf("member %s tab points at missing workspace %s", name, tab.Workspace)
			}
		}
	}
	for id, tab := range st.Tabs {
		if _, ok := st.Workspaces[tab.Workspace]; !ok {
			t.Fatalf("tab %s points at missing workspace %s", id, tab.Workspace)
		}
	}
}

func TestReportClearsPendingDelivery(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	t.Setenv("FAKE_HERDR_FAIL", "agent wait")
	if Run([]string{"send", "writer", "--file", f.task}) == 0 {
		t.Fatal("unconfirmed delivery reported success")
	}
	if m := f.run(t).Members["writer"]; m.Delivery != "pending" {
		t.Fatalf("delivery before report = %q, want pending", m.Delivery)
	}
	t.Setenv("FAKE_HERDR_FAIL", "")
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "2", "--file", f.result}) != 0 {
		t.Fatal("report for the new turn failed")
	}
	m := f.run(t).Members["writer"]
	if m.State != "submitted" || m.Delivery != "" || m.LastError != "" {
		t.Fatalf("submitted report kept delivery markers: %+v", m)
	}
	f.asLead(t)
	_, output := runtimeOutput(t, "status")
	if strings.Contains(output, "delivery: pending") {
		t.Fatalf("status still shows pending delivery: %s", output)
	}
	_, output = runtimeOutput(t, "status", "--json")
	if strings.Contains(output, `"delivery": "pending"`) {
		t.Fatalf("status JSON still shows pending delivery: %s", output)
	}
}

func TestCommitStartDoesNotReviveClosedMemberPane(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	if err := store.SaveRun(&store.Run{
		ID:                 "r-closed-member",
		LeadPane:           "w1:p1",
		TeamWorkspace:      "w2",
		TeamWorkspaceOwned: true,
		Members:            map[string]*store.Member{"writer": {Name: "writer", State: "closed", Turn: 1}},
	}); err != nil {
		t.Fatal(err)
	}
	local := &store.Member{Name: "writer", State: "running", PaneID: "w2:p2", TabID: "w2:t1", WorkspaceID: "w2", Session: "s", Agent: "claude"}
	if err := commitStart(&store.Run{ID: "r-closed-member"}, local); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadRun("r-closed-member")
	if err != nil {
		t.Fatal(err)
	}
	m := loaded.Members["writer"]
	if m.State != "closed" || m.PaneID != "" || m.TabID != "" || m.WorkspaceID != "" || m.Session != "" {
		t.Fatalf("commitStart revived a closed member: %+v", m)
	}
	// Empty pane identity lets cleanup close the workspace without waiting.
	if err := cleanupOwnedWorkspace(loaded); err != nil {
		t.Fatalf("cleanup after a closed member failed: %v", err)
	}
	if loaded.TeamWorkspace != "" || loaded.TeamWorkspaceOwned {
		t.Fatalf("cleanup did not clear the workspace: %+v", loaded)
	}
}

func TestSeenWritebackRequiresSameAssignment(t *testing.T) {
	snapshot := &store.Run{Members: map[string]*store.Member{
		"replaced":     {Name: "replaced", Turn: 1, Revision: 0, State: "running", Seen: 1, SeenLive: "idle"},
		"same":         {Name: "same", Turn: 1, Revision: 2, State: "submitted", Seen: 1, SeenLive: "blocked"},
		"statechanged": {Name: "statechanged", Turn: 1, Revision: 1, State: "running", Seen: 1, SeenLive: "idle"},
	}}
	latest := &store.Run{Members: map[string]*store.Member{
		"replaced":     {Name: "replaced", Turn: 2, Revision: 0, State: "running"},
		"same":         {Name: "same", Turn: 1, Revision: 2, State: "submitted"},
		"statechanged": {Name: "statechanged", Turn: 1, Revision: 1, State: "submitted"},
	}}
	applySeenUpdates(latest, snapshot, []string{"replaced", "same", "statechanged"})
	if m := latest.Members["replaced"]; m.Seen != 0 || m.SeenLive != "" {
		t.Fatalf("replaced member inherited old Seen: %+v", m)
	}
	if m := latest.Members["statechanged"]; m.Seen != 0 || m.SeenLive != "" {
		t.Fatalf("state change inherited old Seen: %+v", m)
	}
	if m := latest.Members["same"]; m.Seen != 1 || m.SeenLive != "blocked" {
		t.Fatalf("same assignment did not copy Seen: %+v", m)
	}
}

func TestCommandSchemaVersionIsIndependent(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	forbidden := "desktop" + "." + "SchemaVersion"
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("%s still reads the desktop report schema", name)
		}
	}
}
