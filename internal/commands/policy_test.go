package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"weeco/internal/config"
	"weeco/internal/store"
)

func TestPolicyShowDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)

	code, stdout, stderr := captureOutput(t, func() int {
		return cmdPolicy([]string{"show", "--json"})
	})
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr)
	}
	var payload struct {
		SchemaVersion int             `json:"schema_version"`
		Source        []string        `json:"source"`
		Policy        config.Workflow `json:"policy"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout, err)
	}
	if payload.SchemaVersion != 1 || len(payload.Source) != 1 || payload.Source[0] != "built-in" {
		t.Fatalf("payload = %s", stdout)
	}
	if payload.Policy.ExecutionCeiling != "ask" || payload.Policy.Prototype != "ask" ||
		payload.Policy.Workspace != "ask" || payload.Policy.IndependentCheck != "risky" ||
		payload.Policy.CodeGC != "major" || payload.Policy.DefaultLevel != "mid" ||
		payload.Policy.Language != "zh-CN" || payload.Policy.WaitTimeoutS != 120 ||
		payload.Policy.ReadyTimeoutMS != 60000 {
		t.Fatalf("policy = %+v", payload.Policy)
	}
	if payload.Policy.StopBefore == nil {
		t.Fatalf("stop_before must be an empty array, not null")
	}
}

func TestPolicyShowReadsWorkflow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"workflow":{"execution_ceiling":"P2","prototype":"never","workspace":"worktree","independent_check":"always","code_gc":"ask","default_level":"senior","language":"en","stop_before":["生产发布"],"wait_timeout_s":60}}`
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := captureOutput(t, func() int {
		return cmdPolicy([]string{"show"})
	})
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr)
	}
	for _, want := range []string{
		"source: " + filepath.Join(home, "config.json"),
		"execution_ceiling: P2",
		"prototype: never",
		"workspace: worktree",
		"independent_check: always",
		"code_gc: ask",
		"default_level: senior",
		"language: en",
		"wait_timeout_s: 60",
		"stop_before: 生产发布",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("output missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "max_members") {
		t.Errorf("output must not contain removed max_members:\n%s", stdout)
	}
}

func TestPolicyShowRejectsInvalidWorkflow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"workflow":{"prototype":"sometimes"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := captureOutput(t, func() int {
		return cmdPolicy([]string{"show", "--json"})
	})
	if code == 0 || !strings.Contains(stdout, "prototype") {
		t.Fatalf("exit = %d, stdout = %q", code, stdout)
	}
}

func TestMemberPolicyBlock(t *testing.T) {
	workflow := config.DefaultWorkflow()
	workflow.ExecutionCeiling = "P1"
	workflow.CodeGC = "always"
	workflow.StopBefore = []string{"生产发布", "数据库\n迁移"}
	workflow.Language = "en"
	block := memberPolicyBlock(workflow, false)
	for _, want := range []string{
		"执行上限：P1",
		"生产发布；数据库 迁移",
		"语言：en",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("block missing %q:\n%s", want, block)
		}
	}
	if strings.Contains(block, "code_gc") {
		t.Errorf("lead-only code_gc must not be injected into regular member block:\n%s", block)
	}

	workflow.ExecutionCeiling = "ask"
	block = memberPolicyBlock(workflow, false)
	if !strings.Contains(block, "执行上限：策略未预设") {
		t.Fatalf("ask block:\n%s", block)
	}

	artist := memberPolicyBlock(workflow, true)
	if strings.Contains(artist, "执行上限：") || strings.Contains(artist, "代码清理（code_gc）：") || !strings.Contains(artist, "画师任务按任务文件验收") {
		t.Fatalf("artist block:\n%s", artist)
	}
}

func TestResolveStartCandidatesUsesWorkflowDefaultLevel(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{
		"levels": {
			"senior": [{"agent": "codex", "model": "s", "effort": "high"}],
			"mid": [{"agent": "claude", "model": "m", "effort": "medium"}]
		},
		"workflow": {"default_level": "senior"}
	}`
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	candidates, level, workflow, err := resolveStartCandidates(&store.Run{Dir: t.TempDir()}, false, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if level != "senior" || len(candidates) != 1 || candidates[0].Model != "s" {
		t.Fatalf("candidates = %+v level=%s", candidates, level)
	}
	if workflow.DefaultLevel != "senior" {
		t.Fatalf("workflow = %+v", workflow)
	}
}
