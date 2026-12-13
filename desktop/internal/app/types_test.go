package app

import (
	"slices"
	"strings"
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
	if len(cfg.Employees) != 1 {
		t.Fatalf("employees = %+v, want one built-in artist", cfg.Employees)
	}
	if got := cfg.Employees[0]; got.Builtin != BuiltinArtist || got.Name != "画师" ||
		got.Description != "插画、海报、图标等视觉素材" ||
		got.Agent != "codex" || got.Model != "" || got.Effort != "none" {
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
	cfg.Levels["senior"] = []Candidate{{Agent: "gpt", Model: "x", Effort: "MAX!"}}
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
		Employees: []Employee{
			{Builtin: BuiltinArtist, Name: "  画师  ", Description: "", Agent: "", Model: "  a  ", Effort: ""},
			{Name: " 设计 ", Description: "  视觉  ", Agent: "", Model: "", Effort: ""},
		},
	}
	norm := cfg.Normalize()
	if got := norm.Levels["mid"][0]; got != (Candidate{Agent: "claude", Model: "m", Effort: "medium"}) {
		t.Errorf("normalized = %+v", got)
	}
	if got := norm.Employees[0]; got != (Employee{
		Builtin: BuiltinArtist, Name: "画师", Description: "插画、海报、图标等视觉素材",
		Agent: "codex", Model: "a", Effort: "none",
	}) {
		t.Errorf("normalized artist = %+v", got)
	}
	if got := norm.Employees[1]; got != (Employee{
		Name: "设计", Description: "视觉", Agent: "claude", Model: "", Effort: "none",
	}) {
		t.Errorf("normalized custom = %+v", got)
	}
	if !norm.Equal(norm.Clone()) {
		t.Errorf("clone differs")
	}
	if norm.Equal(cfg) {
		t.Errorf("un-normalized config compares equal")
	}
	clone := norm.Clone()
	clone.Employees[1].Name = "changed"
	if norm.Equal(clone) {
		t.Errorf("employee change compares equal")
	}
	if got := (Report{}).Clone(); len(got.Agents) != 0 || len(got.Findings) != 0 {
		t.Errorf("zero report clone = %+v", got)
	}
}

func TestNormalizeDoesNotInventTheBuiltinArtist(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Employees = []Employee{{Name: "设计", Description: "视觉", Model: "", Effort: ""}}
	norm := cfg.Normalize()
	if len(norm.Employees) != 1 || norm.Employees[0].Builtin != "" {
		t.Fatalf("normalize added a built-in employee: %+v", norm.Employees)
	}
	if got := EmployeeProblem(Validate(norm), -1); got == "" {
		t.Errorf("missing built-in artist was not reported")
	}
}

func TestNormalizePinsBuiltinArtistFirst(t *testing.T) {
	artist := DefaultConfig().Employees[0]
	cfg := DefaultConfig()
	cfg.Employees = []Employee{
		{Name: "设计", Description: "视觉素材", Agent: "claude", Effort: "none"},
		artist,
		{Name: "文档", Description: "说明文档", Agent: "claude", Effort: "none"},
	}
	norm := cfg.Normalize()
	if len(norm.Employees) != 3 {
		t.Fatalf("normalized employees = %+v", norm.Employees)
	}
	if norm.Employees[0].Builtin != BuiltinArtist || norm.Employees[0].Name != "画师" {
		t.Errorf("built-in artist is not first: %+v", norm.Employees)
	}
	if norm.Employees[1].Name != "设计" || norm.Employees[2].Name != "文档" {
		t.Errorf("custom employee order changed: %+v", norm.Employees)
	}
	if cfg.Employees[0].Name != "设计" || cfg.Employees[1].Builtin != BuiltinArtist {
		t.Errorf("Normalize mutated its receiver: %+v", cfg.Employees)
	}
}

func TestValidateEmployeeFields(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Employees = []Employee{
		{Builtin: BuiltinArtist, Name: "画师", Description: "", Agent: "codex", Effort: "none"},
		{Name: "", Description: "", Agent: "gemini", Effort: "MAX!"},
		{Name: "画师", Description: strings.Repeat("长", 501), Agent: "claude", Effort: "high"},
		{Name: "a\nb", Description: "视觉", Agent: "claude", Effort: "high"},
		{Name: strings.Repeat("名", 41), Description: "视觉", Agent: "claude", Effort: "high"},
	}
	problems := Validate(cfg)
	fields := map[string]bool{}
	for _, p := range problems {
		if p.Level != EmployeeScope {
			t.Errorf("problem outside employee scope: %+v", p)
		}
		fields[p.Field] = true
	}
	for _, want := range []string{"name", "description", "agent", "effort"} {
		if !fields[want] {
			t.Errorf("no %q problem in %+v", want, problems)
		}
	}
	if got := EmployeeFieldProblem(problems, 1, "name"); got == "" {
		t.Errorf("empty name not located on employee 1: %+v", problems)
	}
	if got := EmployeeFieldProblem(problems, 2, "name"); got == "" {
		t.Errorf("duplicate name not located on the later employee: %+v", problems)
	}
	if got := EmployeeFieldProblem(problems, 2, "description"); got == "" {
		t.Errorf("long description not located: %+v", problems)
	}
	if got := EmployeeFieldProblem(problems, 1, "agent"); got == "" {
		t.Errorf("unknown agent not located: %+v", problems)
	}
	if got := EmployeeProblem(problems, 3); got == "" {
		t.Errorf("control character not reported for employee 3: %+v", problems)
	}
	if got := EmployeeFieldProblem(problems, 4, "name"); got == "" {
		t.Errorf("over-long name not reported for employee 4: %+v", problems)
	}
	if got := EmployeeFieldProblem(problems, 4, "description"); got != "" {
		t.Errorf("valid description flagged for employee 4: %q", got)
	}
	if got := EmployeeFieldProblem(problems, 0, "description"); got != "" {
		t.Errorf("built-in artist's empty description flagged: %q", got)
	}
}

func TestValidateEmployeesRequiresOneBuiltinArtist(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Employees = []Employee{{Name: "设计", Description: "视觉", Agent: "claude", Effort: "none"}}
	if got := EmployeeProblem(Validate(cfg), -1); got == "" {
		t.Fatal("missing built-in artist not reported")
	}

	cfg.Employees = append(cfg.Employees, Employee{Builtin: BuiltinArtist, Name: "画师", Description: "", Agent: "codex", Effort: "none"})
	if got := EmployeeProblem(Validate(cfg), -1); got != "" {
		t.Errorf("one artist still reported: %q", got)
	}

	cfg.Employees = append(cfg.Employees, Employee{Builtin: BuiltinArtist, Name: "副画师", Description: "", Agent: "codex", Effort: "none"})
	if got := EmployeeProblem(Validate(cfg), -1); got == "" {
		t.Errorf("duplicate built-in artist not reported")
	}

	cfg.Employees = []Employee{{Builtin: "designer", Name: "设计", Description: "视觉", Agent: "claude", Effort: "none"}}
	if got := EmployeeProblem(Validate(cfg), -1); got == "" {
		t.Errorf("unknown builtin kind not reported")
	}
}

func TestValidateEmployeeReservedNames(t *testing.T) {
	for _, name := range []string{"lead", "all", "senior", "mid", "junior", "temp", "artist", "画师"} {
		cfg := DefaultConfig()
		cfg.Employees = append(cfg.Employees, Employee{Name: name, Description: "视觉", Agent: "claude", Effort: "none"})
		if EmployeeFieldProblem(Validate(cfg), 1, "name") == "" {
			t.Errorf("custom employee name %q accepted", name)
		}
	}
	cfg := DefaultConfig()
	cfg.Employees[0].Name = "artist"
	if EmployeeFieldProblem(Validate(cfg), 0, "name") == "" {
		t.Errorf("built-in artist accepted the reserved name artist")
	}
	cfg.Employees[0].Name = "画师"
	if len(Validate(cfg)) != 0 {
		t.Errorf("built-in artist rejected its own name: %+v", Validate(cfg))
	}
}

func TestValidateEmployeeNamesAreASCIICaseInsensitiveUnique(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Employees = append(cfg.Employees,
		Employee{Name: "Designer", Description: "视觉", Agent: "claude", Effort: "none"},
		Employee{Name: "designer", Description: "视觉", Agent: "claude", Effort: "none"},
	)
	if got := EmployeeFieldProblem(Validate(cfg), 2, "name"); got == "" {
		t.Errorf("ASCII case variant not rejected")
	}
	cfg.Employees[2].Name = "设计师"
	if got := Validate(cfg); len(got) != 0 {
		t.Errorf("distinct Chinese name rejected: %+v", got)
	}
}

func TestValidateEffortsUsesTheDiscoveredModel(t *testing.T) {
	catalog := ModelCatalog{Agents: map[string]AgentModelCatalog{
		"claude": {
			Agent:               "claude",
			DefaultEfforts:      []string{"low", "medium", "high"},
			DefaultEffortsKnown: true,
			Models: []ModelOption{
				{Value: "sonnet", Label: "Sonnet", Efforts: []string{"low", "medium", "high"}, EffortsKnown: true},
				{Value: "unknown", Label: "Unknown"},
			},
		},
	}}
	cfg := DefaultConfig()
	cfg.Levels["mid"] = []Candidate{{Agent: "claude", Model: "sonnet", Effort: "ultra"}}
	problems := ValidateEfforts(cfg, catalog)
	if len(problems) != 1 || problems[0].Field != "effort" || problems[0].Candidate != 0 {
		t.Fatalf("problems = %+v, want one mid effort problem", problems)
	}

	cfg.Levels["mid"][0].Effort = "high"
	if got := ValidateEfforts(cfg, catalog); len(got) != 0 {
		t.Errorf("supported effort rejected: %+v", got)
	}

	// A custom or default model has no catalog entry to check, so the CLI
	// remains the authority.
	cfg.Levels["mid"][0].Model = "my-custom-model"
	if got := ValidateEfforts(cfg, catalog); len(got) != 0 {
		t.Errorf("custom model was guessed: %+v", got)
	}
	cfg.Levels["mid"][0].Model = "unknown"
	if got := ValidateEfforts(cfg, catalog); len(got) != 0 {
		t.Errorf("model with unknown efforts was guessed: %+v", got)
	}

	// The CLI's default model is checked when the CLI config identifies it.
	cfg.Levels["mid"][0].Model = ""
	cfg.Levels["mid"][0].Effort = "ultra"
	if got := ValidateEfforts(cfg, catalog); len(got) != 1 || got[0].Field != "effort" {
		t.Errorf("default model effort not checked: %+v", got)
	}
	cfg.Levels["mid"][0].Effort = "low"
	if got := ValidateEfforts(cfg, catalog); len(got) != 0 {
		t.Errorf("default model's supported effort rejected: %+v", got)
	}

	// Employees follow the same live-catalog rule, located at their index.
	cfg.Employees[0].Agent = "claude"
	cfg.Employees[0].Model = "sonnet"
	cfg.Employees[0].Effort = "ultra"
	got := ValidateEfforts(cfg, catalog)
	if len(got) != 1 || got[0].Level != EmployeeScope || got[0].Candidate != 0 || got[0].Field != "effort" {
		t.Fatalf("employee effort not checked: %+v", got)
	}
	cfg.Employees[0].Effort = "high"
	if got := ValidateEfforts(cfg, catalog); len(got) != 0 {
		t.Errorf("employee supported effort rejected: %+v", got)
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
	if err != nil || st.State != SkillLinked {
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
