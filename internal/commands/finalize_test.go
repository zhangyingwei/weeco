package commands

import (
	"strings"
	"testing"
)

func acceptWithCloseFailure(t *testing.T, f runtimeFixture) {
	t.Helper()
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	t.Setenv("FAKE_HERDR_FAIL", "tab close")
	code, stderr := runtimeErrorOutput(t, "accept", "writer", "--turn", "1", "--result", "pass", "--file", f.result)
	if code == 0 || !strings.Contains(stderr, "close failed") {
		t.Fatalf("accept close failure = %d %s", code, stderr)
	}
	t.Setenv("FAKE_HERDR_FAIL", "")
}

func TestFinishClosesAcceptedMemberAfterCloseFailure(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	acceptWithCloseFailure(t, f)
	run := f.run(t)
	if run.Closed || run.Members["writer"].State != "submitted" || run.Members["writer"].Verdict != "pass" {
		t.Fatalf("failed close did not leave an accepted-open member: %+v", run)
	}
	code, output := runtimeOutput(t, "finish")
	if code != 0 {
		t.Fatalf("finish failed: %s", output)
	}
	run = f.run(t)
	if !run.Closed || run.Outcome != "completed" || run.Members["writer"].State != "closed" {
		t.Fatalf("finish did not complete the run: %+v", run)
	}
}

func TestFinishRefusesRunningMember(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	if Run([]string{"start", "--name", "checker", "--role", "核对", "--task", f.task}) != 0 {
		t.Fatal("second start failed")
	}
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	acceptPass(t, f, "writer", "1")
	code, stderr := runtimeErrorOutput(t, "finish")
	if code == 0 || !strings.Contains(stderr, "checker(running)") {
		t.Fatalf("finish accepted a running member: %d %s", code, stderr)
	}
	run := f.run(t)
	if run.Closed || run.Members["checker"].State != "running" {
		t.Fatalf("finish changed an unfinished run: %+v", run)
	}
}

func TestCancelMarksRunCanceled(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	f.asMember(t, "writer")
	if Run([]string{"report", "--turn", "1", "--file", f.result}) != 0 {
		t.Fatal("report failed")
	}
	f.asLead(t)
	if code := Run([]string{"close", "--cancel", "--reason", "用户取消"}); code != 0 {
		t.Fatal("cancel failed")
	}
	run := f.run(t)
	if !run.Closed || run.Outcome != "canceled" {
		t.Fatalf("cancel outcome = %+v", run)
	}
	if !run.Members["writer"].Canceled {
		t.Fatalf("cancel marker missing: %+v", run.Members["writer"])
	}
}

func TestStartRejectsAcceptedOpenMember(t *testing.T) {
	f := setupRuntime(t)
	startWriter(t, f)
	acceptWithCloseFailure(t, f)
	code, stderr := runtimeErrorOutput(t, "start", "--name", "second", "--role", "研究", "--task", f.task)
	if code == 0 || !strings.Contains(stderr, "has passed; close it") {
		t.Fatalf("start reused an accepted member: %d %s", code, stderr)
	}
}
