package commands

import (
	"reflect"
	"testing"
)

func TestModelArgs(t *testing.T) {
	cases := []struct {
		kind, model, effort string
		want                []string
	}{
		{"claude", "opus", "high", []string{"--model", "opus", "--effort", "high"}},
		{"claude", "opus", "xhigh", []string{"--model", "opus", "--effort", "xhigh"}},
		{"claude", "opus", "none", []string{"--model", "opus"}},
		{"codex", "gpt-6", "medium", []string{"-m", "gpt-6", "-c", "model_reasoning_effort=medium"}},
		{"codex", "gpt-6", "ultra", []string{"-m", "gpt-6", "-c", "model_reasoning_effort=ultra"}},
		{"pi", "deepseek", "low", []string{"--model", "deepseek", "--thinking", "low"}},
		{"pi", "deepseek", "off", []string{"--model", "deepseek", "--thinking", "off"}},
		{"omp", "glm-5", "high", []string{"--model=glm-5", "--thinking=high"}},
		{"omp", "glm-5", "auto", []string{"--model=glm-5", "--thinking=auto"}},
		{"omp", "glm-5", "none", []string{"--model=glm-5"}},
		{"omp", "", "", nil},
		{"claude", "", "", nil},
	}
	for _, tc := range cases {
		got, err := modelArgs(tc.kind, tc.model, tc.effort)
		if err != nil {
			t.Fatalf("%s/%s/%s: %v", tc.kind, tc.model, tc.effort, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s/%s/%s = %#v, want %#v", tc.kind, tc.model, tc.effort, got, tc.want)
		}
	}
	for _, tc := range []struct{ kind, effort string }{
		{"claude", "ultra"},
		{"codex", "off"},
		{"pi", "auto"},
		{"omp", "ultracode"},
	} {
		if _, err := modelArgs(tc.kind, "x", tc.effort); err == nil {
			t.Errorf("%s accepted %q", tc.kind, tc.effort)
		}
	}
	if _, err := modelArgs("gemini", "x", ""); err == nil {
		t.Fatal("unsupported agent accepted")
	}
}
