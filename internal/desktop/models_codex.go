package desktop

import (
	"context"
	"encoding/json"
	"strings"
)

// --- Codex ---------------------------------------------------------------

func discoverCodexModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "codex", Source: "codex debug models"}
	res, err := runModelCLI(ctx, o, "codex", []string{"debug", "models"})
	if failure := cliFailure("codex", res, err); failure != "" {
		cat.Error = failure
		return cat
	}
	var doc struct {
		Models []struct {
			Slug        string `json:"slug"`
			DisplayName string `json:"display_name"`
			Visibility  string `json:"visibility"`
			Supported   []struct {
				Effort string `json:"effort"`
			} `json:"supported_reasoning_levels"`
		} `json:"models"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		cat.Error = "无法解析 codex debug models 的 JSON：" + err.Error()
		return cat
	}
	seen := map[string]bool{}
	for _, model := range doc.Models {
		if model.Slug == "" || seen[model.Slug] {
			continue
		}
		if model.Visibility != "" && model.Visibility != "list" {
			continue
		}
		seen[model.Slug] = true
		var efforts []string
		known := model.Supported != nil
		for _, level := range model.Supported {
			efforts = append(efforts, level.Effort)
		}
		label := strings.TrimSpace(model.DisplayName)
		if label == "" {
			label = model.Slug
		}
		cat.Models = append(cat.Models, ModelOption{
			Value:        model.Slug,
			Label:        label,
			Efforts:      normalizeModelEfforts(efforts),
			EffortsKnown: known,
		})
	}
	if len(cat.Models) == 0 {
		cat.Error = "codex debug models 没有列出可选择的模型"
		return cat
	}
	if model := codexDefaultModel(modelHome(o)); model != "" {
		setCatalogDefault(&cat, model)
	}
	return cat
}
