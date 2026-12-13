package desktop

import (
	"encoding/json"
	"strings"
	"testing"

	"weeco/internal/config"
)

func TestConfigReportOfIncludesEmployeesAndArtistMirror(t *testing.T) {
	cfg := config.Builtin()
	cfg.Employees = append(cfg.Employees, config.Employee{
		Name: "小明", Description: "并发排查", Agent: "claude", Model: "m", Effort: "high",
	})
	report := ConfigReportOf(cfg, "/tmp/config.json")
	if !report.Valid {
		t.Fatal("builtin config reported invalid")
	}
	if len(report.Employees) != 2 || report.Employees[0].Builtin != config.BuiltinArtist || report.Employees[1].Name != "小明" {
		t.Fatalf("employees = %+v", report.Employees)
	}
	want := config.Candidate{Agent: "codex", Model: "", Effort: "none"}
	if report.Artist != want {
		t.Fatalf("artist mirror = %+v, want %+v", report.Artist, want)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"employees"`, `"artist"`, `"builtin":"artist"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("JSON missing %s: %s", want, data)
		}
	}
}

func TestConfigReportArtistMirrorFollowsRenamedBuiltin(t *testing.T) {
	cfg := config.Builtin()
	cfg.Employees = []config.Employee{{
		Builtin: config.BuiltinArtist, Name: "插图师", Description: "视觉素材",
		Agent: "claude", Model: "art-model", Effort: "high",
	}}
	report := ConfigReportOf(cfg, "/tmp/config.json")
	want := config.Candidate{Agent: "claude", Model: "art-model", Effort: "high"}
	if report.Artist != want {
		t.Fatalf("artist mirror = %+v, want %+v", report.Artist, want)
	}
}
