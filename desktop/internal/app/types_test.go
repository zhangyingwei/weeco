package app

import (
	"slices"
	"testing"
)

func TestDefaultConfigIsValid(t *testing.T) {
	cfg := DefaultConfig()
	if problems := Validate(cfg); len(problems) != 0 {
		t.Fatalf("defaults invalid: %+v", problems)
	}
	for _, level := range LevelNames {
		if got := cfg.Levels[level]; len(got) != 1 || got[0].Agent != "claude" || got[0].Effort != DefaultEfforts[level] {
			t.Errorf("%s = %+v", level, got)
		}
	}
	if got := cfg.Artist; got != (Candidate{Agent: "codex", Model: "", Effort: "none"}) {
		t.Errorf("artist = %+v", got)
	}
}

func TestValidateReportsTheFieldAndRow(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Levels["mid"] = []Candidate{
		{Agent: "claude", Model: "", Effort: "medium"},
		{Agent: "claude", Model: "", Effort: "high"},
	}
	problems := Validate(cfg)
	if len(problems) != 1 {
		t.Fatalf("problems = %+v, want one duplicate", problems)
	}
	p := problems[0]
	if p.Level != "mid" || p.Candidate != 1 || p.Field != "model" {
		t.Errorf("problem = %+v, want mid candidate 1 model", p)
	}
	if ProblemFor(problems, "mid", 0, "model") != "" {
		t.Errorf("first candidate flagged")
	}
	if ProblemFor(problems, "mid", 1, "model") == "" {
		t.Errorf("second candidate not flagged")
	}
	if LevelProblems(problems, "mid") != 1 {
		t.Errorf("level count = %d", LevelProblems(problems, "mid"))
	}
}

func TestValidateRejectsUnknownAgentEffortAndEmptyLevel(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Levels["senior"] = []Candidate{{Agent: "gpt", Model: "x", Effort: "max"}}
	cfg.Levels["temp"] = nil
	got := map[string]bool{}
	for _, p := range Validate(cfg) {
		got[p.Level+"/"+p.Field] = true
	}
	for _, want := range []string{"senior/agent", "senior/effort", "temp/"} {
		if !got[want] {
			t.Errorf("no problem %q in %v", want, got)
		}
	}
}

func TestConfigNormalizeAndEqual(t *testing.T) {
	cfg := Config{
		Levels: map[string][]Candidate{
			"mid": {{Agent: "", Model: "  m  ", Effort: ""}},
		},
		Artist: Candidate{Agent: "", Model: "  a  ", Effort: ""},
	}
	norm := cfg.Normalize()
	if got := norm.Levels["mid"][0]; got != (Candidate{Agent: "claude", Model: "m", Effort: "medium"}) {
		t.Errorf("normalized = %+v", got)
	}
	if got := norm.Artist; got != (Candidate{Agent: "codex", Model: "a", Effort: "none"}) {
		t.Errorf("normalized artist = %+v", got)
	}
	if !norm.Equal(norm.Clone()) {
		t.Errorf("clone differs")
	}
	if norm.Equal(cfg) {
		t.Errorf("un-normalized config compares equal")
	}
	if got := (Report{}).Clone(); len(got.Agents) != 0 || len(got.Findings) != 0 {
		t.Errorf("zero report clone = %+v", got)
	}
}

func TestValidateArtist(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Artist.Agent = "gemini"
	cfg.Artist.Effort = "max"
	problems := Validate(cfg)
	got := map[string]bool{}
	for _, p := range problems {
		got[p.Level+"/"+p.Field] = true
	}
	for _, want := range []string{"artist/agent", "artist/effort"} {
		if !got[want] {
			t.Errorf("no problem %q in %v", want, got)
		}
	}
	if ArtistProblem(problems) == "" {
		t.Errorf("artist problem not exposed")
	}
}

func TestMockExercisesEverySkillState(t *testing.T) {
	m := NewMock()
	rep, err := m.Detect(nil)
	if err != nil {
		t.Fatal(err)
	}
	states := map[SkillState]bool{}
	for _, a := range rep.Agents {
		states[a.Skill.State] = true
	}
	for _, want := range []SkillState{SkillLinked, SkillConflict, SkillUnlinked} {
		if !states[want] {
			t.Errorf("mock has no %s skill; states %v", want, states)
		}
	}
	if !slices.ContainsFunc(rep.Findings, func(f Finding) bool { return f.Severity == SeverityWarning && hasCopy(f) }) {
		t.Errorf("mock has no warning with an L1 copy action")
	}
	if rep.Agents[3].Installed {
		t.Errorf("mock has no uninstalled Agent")
	}
}

func hasCopy(f Finding) bool {
	for _, a := range f.Actions {
		if a.Kind == ActionCopy && a.Value != "" {
			return true
		}
	}
	return false
}

func TestMockSaveAndLink(t *testing.T) {
	m := NewMock()
	cfg, path, err := m.Load()
	if err != nil || path == "" {
		t.Fatalf("load: %v %q", err, path)
	}
	cfg.Levels["mid"][0].Effort = "high"
	if err := m.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if m.Saves() != 1 || m.Config().Levels["mid"][0].Effort != "high" {
		t.Errorf("save not recorded")
	}
	if err := m.Save(Config{Levels: map[string][]Candidate{"nope": nil}}); err == nil {
		t.Errorf("invalid config saved")
	}

	st, err := m.Link("pi")
	if err != nil || st.State != SkillLinked {
		t.Fatalf("link: %+v %v", st, err)
	}
	st, err = m.Unlink("pi")
	if err != nil || st.State != SkillUnlinked {
		t.Fatalf("unlink: %+v %v", st, err)
	}
	st, err = m.ReplaceConflict("codex")
	if err != nil || st.State != SkillLinked || len(st.Backups) == 0 {
		t.Fatalf("replace: %+v %v", st, err)
	}
}

func TestDisplayPath(t *testing.T) {
	t.Setenv("HOME", "/Users/example")
	cases := map[string]string{
		"/Users/example/.claude/skills/weeco": "~/.claude/skills/weeco",
		"/Users/example":                      "~",
		"/opt/weeco/skills/weeco":             "/opt/weeco/skills/weeco",
		"":                                    "",
	}
	for in, want := range cases {
		if got := DisplayPath(in); got != want {
			t.Errorf("DisplayPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPathFixLine(t *testing.T) {
	t.Setenv("HOME", "/Users/example")
	label, value, hint := pathFix("/Users/example/.local/bin/weeco")
	if label != "复制 PATH 命令" {
		t.Errorf("label = %q", label)
	}
	if value != `export PATH="$HOME/.local/bin:$PATH"` {
		t.Errorf("value = %q", value)
	}
	if hint == "" {
		t.Errorf("no hint")
	}
}
