package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAgentBadgesCoverEveryAgent(t *testing.T) {
	for _, name := range agentOptions {
		if got := agentBadge(name); got == nil {
			t.Errorf("agentBadge(%q) is nil", name)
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
		{"gpt-5.2", codexBadge},
		{"omp-default", ompBadge},
		{"my-custom-model", customBadge},
	} {
		if got := modelBadge(tc.model); got != tc.want {
			t.Errorf("modelBadge(%q) = %p, want %p", tc.model, got, tc.want)
		}
	}
	// A model added to any Agent's list needs a provider badge, not the
	// neutral box: the menu should never lose its icon for a known model.
	for agent, models := range modelsByAgent {
		for _, model := range models {
			if got := modelBadge(model); got == customBadge {
				t.Errorf("%s model %q has no provider badge", agent, model)
			}
		}
	}
}
