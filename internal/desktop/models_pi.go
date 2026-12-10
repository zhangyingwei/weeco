package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// --- Pi ------------------------------------------------------------------

type piModel struct {
	ID               string             `json:"id"`
	Name             string             `json:"name"`
	Reasoning        bool               `json:"reasoning"`
	ThinkingLevelMap map[string]*string `json:"thinkingLevelMap"`
}

type piModelDetail struct {
	Name         string
	Efforts      []string
	EffortsKnown bool
}

func discoverPiModels(ctx context.Context, o *Options) AgentModelCatalog {
	cat := AgentModelCatalog{Agent: "pi", Source: "pi --offline --list-models"}
	res, err := runModelCLI(ctx, o, "pi", []string{"--offline", "--list-models"})
	if failure := cliFailure("pi", res, err); failure != "" {
		cat.Error = failure
		return cat
	}
	models, ok := parsePiModelTable(res.Stdout)
	if !ok {
		cat.Error = "无法从 pi --list-models 解析模型列表"
		return cat
	}
	details, warning := loadPiModelDetails(modelHome(o))
	cat.Warning = warning
	for i := range models {
		detail, found := details[models[i].Value]
		if !found {
			continue
		}
		if detail.Name != "" {
			models[i].Label = detail.Name + " · " + models[i].Provider()
		}
		models[i].Efforts = detail.Efforts
		models[i].EffortsKnown = detail.EffortsKnown
	}
	cat.Models = models
	if model := piDefaultModel(cat, modelHome(o)); model != "" {
		setCatalogDefault(&cat, model)
	}
	return cat
}

// Provider is the provider half of a Pi selector, for labels.
func (m ModelOption) Provider() string {
	if i := strings.Index(m.Value, "/"); i > 0 {
		return m.Value[:i]
	}
	return ""
}

func parsePiModelTable(out string) ([]ModelOption, bool) {
	var models []ModelOption
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "provider ") || strings.HasPrefix(line, "provider\t") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		provider, model := fields[0], fields[1]
		thinking := strings.ToLower(fields[4])
		value := provider + "/" + model
		if seen[value] {
			continue
		}
		seen[value] = true
		option := ModelOption{Value: value, Label: value}
		if thinking == "no" {
			option.EffortsKnown = true
		}
		models = append(models, option)
	}
	return models, len(models) > 0
}

// loadPiModelDetails merges Pi's configured models over its cached catalog.
// Pi's --list-models table only says whether a model thinks; the per-model
// levels live in these two files.
func loadPiModelDetails(home string) (map[string]piModelDetail, string) {
	details := map[string]piModelDetail{}
	if home == "" {
		return details, "无法确定用户目录；Pi 的思考强度未知"
	}
	dir := filepath.Join(home, ".pi", "agent")
	paths := []string{
		filepath.Join(dir, "models-store.json"),
		filepath.Join(dir, "models.json"),
	}
	var missing []string
	var parseErr string
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				missing = append(missing, path)
				continue
			}
			parseErr = "读取 " + path + " 失败：" + err.Error()
			continue
		}
		models, err := parsePiModelsJSON(data)
		if err != nil {
			parseErr = "解析 " + path + " 失败：" + err.Error()
			continue
		}
		for key, model := range models {
			detail := piModelDetail{
				Name:    strings.TrimSpace(model.Name),
				Efforts: piEfforts(model),
			}
			detail.EffortsKnown = !model.Reasoning || model.ThinkingLevelMap != nil
			details[key] = detail
		}
	}
	switch {
	case parseErr != "":
		return details, parseErr + "；思考强度可能不完整"
	case len(details) == 0 && len(missing) == len(paths):
		return details, "未找到 Pi 的模型配置（~/.pi/agent/models.json 与 models-store.json）；思考强度未知"
	}
	return details, ""
}

func parsePiModelsJSON(data []byte) (map[string]piModel, error) {
	var withProviders struct {
		Providers map[string]struct {
			Models []piModel `json:"models"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(data, &withProviders); err == nil && len(withProviders.Providers) > 0 {
		out := map[string]piModel{}
		for provider, entry := range withProviders.Providers {
			for _, model := range entry.Models {
				if model.ID != "" {
					out[provider+"/"+model.ID] = model
				}
			}
		}
		return out, nil
	}
	var store map[string]struct {
		Models []piModel `json:"models"`
	}
	if err := json.Unmarshal(data, &store); err == nil && len(store) > 0 {
		out := map[string]piModel{}
		for provider, entry := range store {
			for _, model := range entry.Models {
				if model.ID != "" {
					out[provider+"/"+model.ID] = model
				}
			}
		}
		return out, nil
	}
	return nil, errors.New("unrecognized model catalog shape")
}

func piEfforts(model piModel) []string {
	if !model.Reasoning {
		return nil
	}
	var efforts []string
	for level, mapped := range model.ThinkingLevelMap {
		if mapped == nil || strings.TrimSpace(*mapped) == "" {
			continue
		}
		efforts = append(efforts, level)
	}
	return normalizeModelEfforts(efforts)
}
