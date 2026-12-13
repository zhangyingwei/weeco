package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeEmployeeStartsSingleCandidate(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"levels":{"mid":[{"model":"level-model"}]},"employees":[
		{"builtin":"artist","name":"画师","agent":"codex"},
		{"name":"小明","description":"需要排查 Go 并发问题时使用","agent":"claude","model":"employee-model","effort":"high"}
	]}`)
	code, stdout, stderr := captureOutput(t, func() int {
		return Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task})
	})
	if code != 0 {
		t.Fatalf("employee start failed: %s", stderr)
	}
	m := f.run(t).Members["writer"]
	if m.Role != "小明" || m.Level != "" || m.Kind != "claude" || m.Model != "employee-model" || m.Effort != "high" {
		t.Fatalf("employee member = %+v", m)
	}
	if len(m.Attempts) != 1 || m.Attempts[0].Error != "" {
		t.Fatalf("attempts = %+v", m.Attempts)
	}
	args := agentNativeArgs(t, f, m.Agent)
	if !strings.Contains(args, "--model employee-model") || !strings.Contains(args, "--effort high") {
		t.Fatalf("employee native args = %q", args)
	}
	if !strings.Contains(stdout, "employee: 小明") || !strings.Contains(stdout, "level: -\n") {
		t.Fatalf("start output missing the employee identity:\n%s", stdout)
	}
}

func TestRuntimeEmployeeRejectsFlags(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	configPath := filepath.Join(f.home, "config.json")
	for _, args := range [][]string{
		{"start", "--name", "writer", "--role", "小明", "--agent", "codex", "--task", f.task},
		{"start", "--name", "writer", "--role", "小明", "--level", "senior", "--task", f.task},
		{"start", "--name", "writer", "--role", "小明", "--model", "other", "--task", f.task},
	} {
		code, stderr := runtimeErrorOutput(t, args...)
		if code == 0 {
			t.Fatalf("employee start accepted %v", args)
		}
		if !strings.Contains(stderr, "do not apply to employee") || !strings.Contains(stderr, configPath) {
			t.Fatalf("error does not point at the employee config: %q", stderr)
		}
	}
}

func TestRuntimeEmployeeFailureDoesNotFallBackToLevel(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"levels":{"mid":[{"model":"level-model"}]},"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"codex","model":"bad-model","effort":"none"}
	]}`)
	t.Setenv("FAKE_HERDR_START_FAIL_MODEL", "bad-model")
	if code := Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task}); code == 0 {
		t.Fatal("employee start with a failing model succeeded")
	}
	m := f.run(t).Members["writer"]
	if m.State != "failed" || m.Level != "" || m.Model != "bad-model" {
		t.Fatalf("member = %+v", m)
	}
	if len(m.Attempts) != 1 {
		t.Fatalf("employee fell back to another candidate: %+v", m.Attempts)
	}
	if strings.Contains(m.LastError, "level-model") {
		t.Fatalf("employee failure mentions a level fallback: %q", m.LastError)
	}
}

func TestRuntimeEmployeeAgentNotOnPATH(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"levels":{"mid":[{"model":"level-model"}]},"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"codex","model":"employee-model","effort":"none"}
	]}`)
	// Keep herdr reachable but remove every non-herdr binary: the employee's
	// Agent must fail without trying a level candidate.
	if err := os.Remove(filepath.Join(f.bin, "codex")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", f.bin)
	if code := Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task}); code == 0 {
		t.Fatal("employee start succeeded without its Agent on PATH")
	}
	m := f.run(t).Members["writer"]
	if m.State != "failed" || m.Level != "" || m.Model != "employee-model" {
		t.Fatalf("member = %+v", m)
	}
	if len(m.Attempts) != 1 {
		t.Fatalf("employee tried another candidate: %+v", m.Attempts)
	}
	if !strings.Contains(m.Attempts[0].Error, "not on PATH") {
		t.Fatalf("attempt error = %q", m.Attempts[0].Error)
	}
	if strings.Contains(m.LastError, "level-model") {
		t.Fatalf("employee failure mentions a level fallback: %q", m.LastError)
	}
}

func TestRuntimeEmployeeReplaceAfterTabClosed(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	if code := Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task}); code != 0 {
		t.Fatal("employee start failed")
	}
	before := f.run(t).Members["writer"]
	f.mutate(t, func(st map[string]any) {
		delete(st["agents"].(map[string]any), before.Agent)
		delete(st["tabs"].(map[string]any), before.TabID)
		delete(st["panes"].(map[string]any), before.PaneID)
	})
	if code := Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task, "--replace"}); code != 0 {
		t.Fatal("employee replace failed after the member tab was closed")
	}
	after := f.run(t).Members["writer"]
	if after.Turn != before.Turn+1 || after.Role != "小明" || after.Level != "" ||
		after.Model != "m" || after.Effort != "high" || after.TabID == before.TabID {
		t.Fatalf("employee replacement: before=%+v after=%+v", before, after)
	}
}

func TestRuntimeEmployeeRoleSnapshotSurvivesRename(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	if code := Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task}); code != 0 {
		t.Fatal("employee start failed")
	}
	// Rename the employee: the running member keeps the snapshot it started
	// with, and a new start records the new name.
	writeGlobalConfig(t, `{"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小红","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	if got := f.run(t).Members["writer"].Role; got != "小明" {
		t.Fatalf("running member role changed to %q", got)
	}
	if code := Run([]string{"start", "--name", "writer2", "--role", "小红", "--task", f.task}); code != 0 {
		t.Fatal("renamed employee start failed")
	}
	if got := f.run(t).Members["writer2"].Role; got != "小红" {
		t.Fatalf("renamed member role = %q", got)
	}
	code, stderr := runtimeErrorOutput(t, "start", "--name", "writer", "--role", "小红", "--task", f.task)
	if code == 0 || !strings.Contains(stderr, "different work, role") {
		t.Fatalf("same alias with a different role snapshot was accepted: %d %q", code, stderr)
	}
}

func TestRuntimeEmployeeRestartIsIdempotentByRoleSnapshot(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	if code := Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task}); code != 0 {
		t.Fatal("employee start failed")
	}
	code, stdout, stderr := captureOutput(t, func() int {
		return Run([]string{"start", "--name", "writer", "--role", "小明", "--task", f.task})
	})
	if code != 0 {
		t.Fatalf("idempotent employee start failed: %s", stderr)
	}
	if !strings.Contains(stdout, "existing: yes") || !strings.Contains(stdout, "employee: 小明") {
		t.Fatalf("existing output = %s", stdout)
	}
	run := f.run(t)
	if len(run.Members) != 1 || run.Members["writer"].Turn != 1 {
		t.Fatalf("restart created work: %+v", run.Members)
	}
}

func TestRuntimeArtistAliasSelectsRenamedBuiltin(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"employees":[
		{"builtin":"artist","name":"插图师","description":"视觉素材","agent":"codex","model":"art-model","effort":"none"}
	]}`)
	for i, selector := range []string{"artist", "画师"} {
		name := "illustrator-" + string(rune('a'+i))
		if code := Run([]string{"start", "--name", name, "--role", selector, "--task", f.task}); code != 0 {
			t.Fatalf("builtin artist selector %q failed", selector)
		}
		m := f.run(t).Members[name]
		if m.Role != "插图师" || m.Level != "" || m.Model != "art-model" || m.Kind != "codex" {
			t.Fatalf("selector %q member = %+v", selector, m)
		}
	}
}

func TestRuntimeUnknownRoleFallsBackToLevelMember(t *testing.T) {
	f := setupRuntime(t)
	writeGlobalConfig(t, `{"levels":{"mid":[{"model":"level-model"}]},"employees":[
		{"builtin":"artist","name":"画师"},
		{"name":"小明","description":"并发排查","agent":"claude","model":"m","effort":"high"}
	]}`)
	code, stdout, stderr := captureOutput(t, func() int {
		return Run([]string{"start", "--name", "writer", "--role", "实现后端", "--task", f.task})
	})
	if code != 0 {
		t.Fatalf("level start failed: %s", stderr)
	}
	m := f.run(t).Members["writer"]
	if m.Role != "实现后端" || m.Level != "mid" || m.Model != "level-model" || m.Kind != "claude" {
		t.Fatalf("level member = %+v", m)
	}
	if strings.Contains(stdout, "employee:") {
		t.Fatalf("level start printed an employee line:\n%s", stdout)
	}
}
