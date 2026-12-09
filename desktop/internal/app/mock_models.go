package app

// mockModelCatalog mirrors the shapes the real CLIs return: Claude aliases,
// Codex slugs with per-model levels, Pi provider/model selectors and OMP
// catalog names. UI tests use it to exercise real menu and effort behavior.
func mockModelCatalog() ModelCatalog {
	claudeEfforts := []string{"low", "medium", "high", "xhigh", "max"}
	codexEfforts := []string{"low", "medium", "high", "xhigh", "max", "ultra"}
	return ModelCatalog{Agents: map[string]AgentModelCatalog{
		"claude": {
			Agent:               "claude",
			Source:              `claude -p "/model"`,
			DefaultEfforts:      claudeEfforts,
			DefaultEffortsKnown: true,
			Models: []ModelOption{
				{Value: "", Label: "默认", Efforts: claudeEfforts, EffortsKnown: true},
				{Value: "sonnet", Label: "Sonnet", Efforts: claudeEfforts, EffortsKnown: true},
				{Value: "opus", Label: "Opus", Efforts: claudeEfforts, EffortsKnown: true},
				{Value: "haiku", Label: "Haiku", Efforts: []string{"low", "medium", "high"}, EffortsKnown: true},
				{Value: "fable", Label: "Fable", Efforts: claudeEfforts, EffortsKnown: true},
				{Value: "sonnet[1m]", Label: "Sonnet[1m]", Efforts: claudeEfforts, EffortsKnown: true},
				{Value: "opusplan", Label: "Opus Plan · 自动选择", Efforts: claudeEfforts, EffortsKnown: true},
			},
		},
		"codex": {
			Agent:               "codex",
			Source:              "codex debug models",
			DefaultModel:        "gpt-6.2-astra",
			DefaultEfforts:      codexEfforts,
			DefaultEffortsKnown: true,
			Models: []ModelOption{
				{Value: "gpt-6.2-astra", Label: "GPT-6.2-Astra", Efforts: codexEfforts, EffortsKnown: true},
				{Value: "gpt-6.2-sol", Label: "GPT-6.2-Sol", Efforts: codexEfforts, EffortsKnown: true},
				{Value: "gpt-6-astra", Label: "GPT-6-Astra", Efforts: codexEfforts, EffortsKnown: true},
			},
		},
		"pi": {
			Agent:               "pi",
			Source:              "pi --offline --list-models",
			DefaultModel:        "gateway/deepseek/deepseek-flash",
			DefaultEfforts:      []string{"off", "low", "high", "max"},
			DefaultEffortsKnown: true,
			Models: []ModelOption{
				{Value: "gateway/deepseek/deepseek-flash", Label: "DeepSeek-V4.1-Flash · gateway", Efforts: []string{"off", "low", "high", "max"}, EffortsKnown: true},
				{Value: "anthropic/claude-sonnet-4-5", Label: "Claude Sonnet 4.5 · anthropic", Efforts: []string{"off", "low", "medium", "high", "xhigh", "max"}, EffortsKnown: true},
				{Value: "gateway/auto/gpt-6-luna", Label: "GPT-6 Luna · gateway", Efforts: []string{"off", "low", "medium", "high", "xhigh", "max"}, EffortsKnown: true},
			},
		},
		"omp": {
			Agent:               "omp",
			Source:              "omp models --json",
			DefaultModel:        "gateway/deepseek/deepseek-flash",
			DefaultEfforts:      []string{"low", "high", "max"},
			DefaultEffortsKnown: true,
			Models: []ModelOption{
				{Value: "gateway/deepseek/deepseek-flash", Label: "DeepSeek-V4.1-Flash · DeepSeek", Efforts: []string{"low", "high", "max"}, EffortsKnown: true},
				{Value: "gateway/auto/gpt-6-luna", Label: "GPT-6 Luna · routing group", Efforts: []string{"low", "medium", "high", "xhigh", "max"}, EffortsKnown: true},
				{Value: "zcode/GLM-5-Turbo", Label: "GLM-5-Turbo · ZCode", Efforts: []string{"high"}, EffortsKnown: true},
			},
		},
	}}
}
