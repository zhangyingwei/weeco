package desktop

import (
	"context"
	"encoding/json"
	"strings"
)

// --- OMP -----------------------------------------------------------------

func discoverOMPModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "omp", Source: "omp models --json"}
	res, err := runModelCLI(ctx, o, "omp", []string{"models", "--json"})
	if failure := cliFailure("omp", res, err); failure != "" {
		cat.Error = failure
		return cat
	}
	var doc struct {
		Models []struct {
			Provider  string   `json:"provider"`
			ID        string   `json:"id"`
			Selector  string   `json:"selector"`
			Name      string   `json:"name"`
			Kind      string   `json:"kind"`
			Reasoning bool     `json:"reasoning"`
			Thinking  []string `json:"thinking"`
		} `json:"models"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		cat.Error = "无法解析 omp models --json 的 JSON：" + err.Error()
		return cat
	}
	seen := map[string]bool{}
	for _, model := range doc.Models {
		if model.Kind != "" && model.Kind != "chat" {
			continue
		}
		value := strings.TrimSpace(model.Selector)
		if value == "" && model.Provider != "" && model.ID != "" {
			value = model.Provider + "/" + model.ID
		}
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		known := !model.Reasoning || model.Thinking != nil
		label := strings.TrimSpace(model.Name)
		if label == "" {
			label = value
		}
		cat.Models = append(cat.Models, ModelOption{
			Value:        value,
			Label:        label,
			Efforts:      normalizeModelEfforts(model.Thinking),
			EffortsKnown: known,
		})
	}
	if len(cat.Models) == 0 {
		cat.Error = "omp models --json 没有列出可选择的模型"
		return cat
	}
	if model := ompDefaultModel(modelHome(o)); model != "" {
		setCatalogDefault(&cat, model)
	}
	return cat
}
