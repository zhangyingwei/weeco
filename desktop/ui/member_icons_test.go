package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAgentBadgesCoverEveryAgent(t *testing.T) {
	for _, name := range agentOptions {
		got := agentBadge(name)
		if got == nil {
			t.Errorf("agentBadge(%q) is nil", name)
			continue
		}
		if unsupported := got.Unsupported(); len(unsupported) != 0 {
			t.Errorf("agentBadge(%q) has unsupported SVG: %v", name, unsupported)
		}
	}
	if got := agentBadge("unknown"); got != customBadge {
		t.Errorf("unknown agent badge = %p, want the neutral badge %p", got, customBadge)
	}
}

func TestModelBadgesFollowKnownProviders(t *testing.T) {
	if got := modelBadge(""); got != autoBadge {
		t.Errorf("default model badge = %p, want the automatic badge %p", got, autoBadge)
	}
	for _, tc := range []struct {
		model string
		want  *ui.SVG
	}{
		{"claude-sonnet-4-5", claudeBadge},
		{"sonnet", claudeBadge},
		{"opus[1m]", claudeBadge},
		{"opusplan", claudeBadge},
		{"gpt-5.2", openAIBadge},
		{"gpt-6.2-astra", openAIBadge},
		{"codex/gpt-6-luna", openAIBadge},
		{"auto/gpt-6-luna", openAIBadge},
		{"auto/gpt-5.6-luna", openAIBadge},
		{"deepseek/deepseek-flash[1m]", deepseekBadge},
		{"magpie/deepseek/deepseek-flash", deepseekBadge},
		{"minimax-cn/MiniMax-M4[1m]", minimaxBadge},
		{"auto/gemini-3.8-flash[1m]", geminiBadge},
		{"openrouter/google/gemini-3.8-flash[1m]", geminiBadge},
		{"agy-cli/gemini-4-neon[1m]", geminiBadge},
		{"zcode/GLM-5.4", glmBadge},
		{"group/smart-split[1m]", routingBadge},
		{"omp-default", ompBadge},
		{"my-custom-model", customBadge},
	} {
		if got := modelBadge(tc.model); got != tc.want {
			t.Errorf("modelBadge(%q) = %p, want %p", tc.model, got, tc.want)
		}
	}
}

func TestKnownModelsHaveProviderBadges(t *testing.T) {
	for agent, models := range knownModelsForIcons() {
		for _, model := range models {
			got := modelBadge(model)
			if got == customBadge {
				t.Errorf("%s model %q has no provider badge", agent, model)
			}
			if unsupported := got.Unsupported(); len(unsupported) != 0 {
				t.Errorf("%s model %q badge has unsupported SVG: %v", agent, model, unsupported)
			}
		}
	}
}

// knownModelsForIcons is the subset of Agent models whose vendors have a mark
// of their own, kept local so the icon test does not import the app package.
func knownModelsForIcons() map[string][]string {
	return map[string][]string{
		"Claude": {
			"sonnet", "opus", "haiku", "fable", "sonnet[1m]", "opusplan",
			"group/smart-split[1m]", "auto/gemini-3.8-flash[1m]", "auto/gpt-6-luna",
			"deepseek/deepseek-flash[1m]", "deepseek/deepseek-v4-pro[1m]",
			"openrouter/google/gemini-3.8-flash[1m]",
			"minimax-cn/MiniMax-M4[1m]", "minimax-cn/MiniMax-M3.1-Flash[1m]",
			"codex/gpt-6-luna", "zcode/GLM-5.4", "zcode/GLM-5-Turbo",
			"agy-cli/gemini-4-neon[1m]",
		},
		"Codex": {"gpt-6.2-astra", "gpt-6.2-sol", "gpt-6-astra"},
		"OMP":   {"omp-default"},
	}
}
