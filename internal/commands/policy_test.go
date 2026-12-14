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
		payload.Policy.CodeGC != "major" || payload.Policy.DocEvolve != "auto" || payload.Policy.DefaultLevel != "mid" ||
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
	body := `{"workflow":{"execution_ceiling":"P2","prototype":"never","workspace":"worktree","independent_check":"always","code_gc":"ask","doc_evolve":"ask","default_level":"senior","language":"en","stop_before":["生产发布"],"wait_timeout_s":60}}`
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
		"doc_evolve: ask",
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
	workflow.DocEvolve = "ask"
	workflow.StopBefore = []string{"生产发布", "数据库\n迁移"}
	workflow.Language = "en"
	block := memberPolicyBlock(workflow)
	for _, want := range []string{
		"执行上限：P1",
		"生产发布；数据库 迁移",
		"语言：en",
		"流程门禁由实际改动、影响和风险决定，不由成员身份或任务类型决定",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("block missing %q:\n%s", want, block)
		}
	}
	if strings.Contains(block, "code_gc") || strings.Contains(block, "doc_evolve") {
		t.Errorf("lead-only code_gc/doc_evolve must not be injected into regular member block:\n%s", block)
	}
	for _, forbidden := range []string{"画师", "不适用", "豁免"} {
		if strings.Contains(block, forbidden) {
			t.Errorf("member block still carries an identity exemption %q:\n%s", forbidden, block)
		}
	}

	workflow.ExecutionCeiling = "ask"
	block = memberPolicyBlock(workflow)
	if !strings.Contains(block, "执行上限：策略未预设") {
		t.Fatalf("ask block:\n%s", block)
	}
}

func TestResolveStartCandidatesLegacyAgentKeepsWorkflow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("WEECO_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"workflow":{
		"execution_ceiling":"P1",
		"stop_before":["生产发布"],
		"language":"en"
	}}`
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	resolved, err := resolveStartCandidates(&store.Run{Dir: t.TempDir()}, "写作", "", "", "claude")
	if err != nil {
		t.Fatal(err)
	}
	if !resolved.legacy || resolved.employee != "" || len(resolved.candidates) != 1 || resolved.candidates[0].Agent != "claude" {
		t.Fatalf("resolution = %+v", resolved)
	}
	if resolved.workflow.ExecutionCeiling != "P1" || resolved.workflow.Language != "en" ||
		strings.Join(resolved.workflow.StopBefore, ",") != "生产发布" {
		t.Fatalf("legacy agent lost the configured workflow: %+v", resolved.workflow)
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
	resolved, err := resolveStartCandidates(&store.Run{Dir: t.TempDir()}, "写作", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.level != "senior" || len(resolved.candidates) != 1 || resolved.candidates[0].Model != "s" {
		t.Fatalf("resolution = %+v", resolved)
	}
	if resolved.workflow.DefaultLevel != "senior" {
		t.Fatalf("workflow = %+v", resolved.workflow)
	}
	if resolved.employee != "" {
		t.Fatalf("level member matched employee %q", resolved.employee)
	}
}
