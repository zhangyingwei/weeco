package appui

import (
	"fmt"
	"reflect"
	"strings"

	"weeco/desktop/internal/app"
)

// modelChoice is one row of the model combo box: the value written to the
// configuration, and the text the menu shows for it. The empty model is the
// CLI's own default, which weeco selects by omitting --model.
type modelChoice struct {
	value string
	label string
}

// modelMenuKey is what the combo box's options depend on: the Agent whose
// models to list, what was typed to filter them, and a revision so a catalog
// landing while the menu is open rebuilds it.
type modelMenuKey struct {
	agent    string
	filter   string
	revision int
}

// modelChoices lists the selected Agent's models exactly as its CLI reported
// them. "默认" is not a model: it is the CLI's own default, selected by
// leaving the field empty.
func (a *App) modelChoices(agent, filter string) []modelChoice {
	all := []modelChoice{{value: "", label: "默认"}}
	if cat, ok := a.models.Peek().Agent(app.AgentID(agent)); ok {
		for _, model := range cat.Models {
			if strings.TrimSpace(model.Value) == "" {
				continue
			}
			label := strings.TrimSpace(model.Label)
			if label == "" {
				label = model.Value
			}
			all = append(all, modelChoice{value: model.Value, label: label})
		}
	}
	all = uniqueModelChoices(all)
	if filter == "" {
		return all
	}
	query := strings.ToLower(filter)
	out := make([]modelChoice, 0, len(all))
	for _, choice := range all {
		if strings.Contains(strings.ToLower(choice.label), query) ||
			strings.Contains(strings.ToLower(choice.value), query) {
			out = append(out, choice)
		}
	}
	return out
}

func uniqueModelChoices(in []modelChoice) []modelChoice {
	seen := make(map[string]bool, len(in))
	out := make([]modelChoice, 0, len(in))
	for _, choice := range in {
		if seen[choice.value] {
			continue
		}
		seen[choice.value] = true
		out = append(out, choice)
	}
	return out
}

// modelKnownFor reports whether model belongs to the Agent's current CLI
// list. While the catalog is loading or failed, an existing value is left
// alone rather than cleared on a guess.
func (a *App) modelKnownFor(agent, model string) bool {
	model = strings.TrimSpace(model)
	if model == "" || !a.modelsLoaded.Peek() {
		return true
	}
	cat, ok := a.models.Peek().Agent(app.AgentID(agent))
	if !ok || cat.Error != "" || a.models.Peek().Error != "" {
		return true
	}
	_, found := a.models.Peek().Model(app.AgentID(agent), model)
	return found
}

// effortLabel is the Chinese name of a CLI reasoning level. Unknown values
// are shown as the CLI spelled them rather than guessed at.
var effortLabelNames = map[string]string{
	"none":    "无",
	"off":     "关闭",
	"minimal": "极低",
	"low":     "低",
	"medium":  "中",
	"high":    "高",
	"xhigh":   "极高",
	"max":     "最高",
	"ultra":   "极限",
	"auto":    "自动",
}

func effortLabel(value string) string {
	if label, ok := effortLabelNames[value]; ok {
		return label
	}
	return value
}

// baseEfforts is the smallest honest effort control before a catalog lands:
// no explicit level, plus whatever the saved configuration already chose. It
// never invents the other CLI levels.
func baseEfforts(current string) []string {
	choices := []string{"none"}
	if current = strings.TrimSpace(current); current != "" && current != "none" {
		choices = append(choices, current)
	}
	return choices
}

func effortIndex(choices []string, current string) int {
	for i, value := range choices {
		if value == current {
			return i
		}
	}
	return 0
}

// currentEffortReactive is currentEffort for a binding: it follows the
// choices and the chosen index.
func currentEffortReactive(c *candidateState) string {
	if c == nil {
		return "none"
	}
	choices := c.efforts.Get()
	if len(choices) == 0 {
		return "none"
	}
	index := c.effort.Get()
	if index < 0 || index >= len(choices) {
		return choices[0]
	}
	return choices[index]
}

func currentEffort(c *candidateState) string {
	if c == nil {
		return "none"
	}
	choices := c.efforts.Peek()
	if len(choices) == 0 {
		return "none"
	}
	index := c.effort.Peek()
	if index < 0 || index >= len(choices) {
		return choices[0]
	}
	return choices[index]
}

func containsChoice(choices []string, want string) bool {
	for _, choice := range choices {
		if choice == want {
			return true
		}
	}
	return false
}

func sameChoices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func modelCatalogEqual(a, b app.ModelCatalog) bool { return reflect.DeepEqual(a, b) }

func uniqueEfforts(values []string) []string {
	seen := map[string]bool{"none": true, "": true}
	var out []string
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

// effortChoices returns the levels to offer for the selected Agent and model,
// plus the first reason the catalog could not answer. "none" is always
// present: it means start passes no effort flag, not that the model thinks.
func (a *App) effortChoices(agentLabel, model string) ([]string, string) {
	choices := []string{"none"}
	catalog := a.models.Peek()
	if catalog.Error != "" {
		return choices, catalog.Error
	}
	agent := app.AgentID(agentLabel)
	cat, ok := catalog.Agent(agent)
	if !ok {
		if !a.modelsLoaded.Peek() {
			return choices, ""
		}
		return choices, "没有读取到 " + app.AgentLabel(agent) + " 的模型列表"
	}
	if cat.Error != "" {
		return choices, cat.Error
	}
	model = strings.TrimSpace(model)
	var efforts []string
	known := false
	notice := cat.Warning
	if model == "" {
		if cat.DefaultEffortsKnown {
			known = true
			efforts = cat.DefaultEfforts
		} else if notice == "" {
			notice = "CLI 默认模型没有列出思考强度"
		}
	} else {
		option, found := catalog.Model(agent, model)
		if !found {
			return choices, fmt.Sprintf("模型 %q 不在 %s 的 CLI 列表中", model, app.AgentLabel(agent))
		}
		if option.EffortsKnown {
			known = true
			efforts = option.Efforts
		} else if notice == "" {
			notice = "该模型没有列出思考强度"
		}
	}
	if known {
		choices = append(choices, uniqueEfforts(efforts)...)
	}
	return choices, notice
}

// syncEfforts rebuilds one candidate's segmented choices from the catalog,
// keeping its current value visible even when the new model does not list it.
// The value is never changed silently; catalogNotice explains the mismatch.
func (a *App) syncEfforts(c *candidateState) {
	if c == nil {
		return
	}
	current := currentEffort(c)
	choices, _ := a.effortChoices(c.agent.Peek(), c.model.Peek())
	if current != "" && !containsChoice(choices, current) {
		choices = append(choices, current)
	}
	if len(choices) == 0 {
		choices = []string{"none"}
	}
	if !sameChoices(choices, c.efforts.Peek()) {
		c.efforts.Set(choices)
	}
	index := effortIndex(choices, current)
	if index != c.effort.Peek() {
		c.effort.Set(index)
	}
}

// reconcileEfforts applies a freshly landed catalog to every mounted draft
// row and the artist.
func (a *App) reconcileEfforts() {
	for _, level := range a.levels {
		for _, row := range level.rows.Peek() {
			a.syncEfforts(row)
		}
	}
	a.syncEfforts(a.artist)
}

// catalogCanRefresh reports whether a candidate's per-Agent catalog notice is
// caused by a failed or partial CLI read, where asking again can help.
func (a *App) catalogCanRefresh(c *candidateState) bool {
	if c == nil || a.svc.Models == nil {
		return false
	}
	// Read tracked: the refresh link appears when a retry becomes possible.
	_ = a.models.Get()
	_ = a.modelsLoaded.Get()
	_ = a.modelsBusy.Get()
	agent := c.agent.Get()
	if !a.modelsLoaded.Peek() || a.modelsBusy.Peek() {
		return false
	}
	cat, ok := a.models.Peek().Agent(app.AgentID(agent))
	return !ok || cat.Error != "" || cat.Warning != ""
}

// modelsLoading reports whether the first catalog is still arriving or a
// reload is in flight, for the toolbar's status line.
func (a *App) modelsLoading() bool {
	_ = a.modelsLoaded.Get()
	_ = a.modelsBusy.Get()
	return !a.modelsLoaded.Peek() || a.modelsBusy.Peek()
}

// modelsStatusNotice is the toolbar's one line for a catalog that is loading
// or failed as a whole. Per-Agent failures stay under their editor group.
func (a *App) modelsStatusNotice() string {
	if a.svc.Models == nil {
		return "模型目录服务不可用；模型只能手工输入"
	}
	_ = a.models.Get()
	if catalog := a.models.Peek(); catalog.Error != "" {
		return catalog.Error
	}
	if a.modelsLoading() {
		return "正在读取本机 Agent 的模型与思考强度…"
	}
	return ""
}

func (a *App) modelsCanRefresh() bool {
	if a.svc.Models == nil {
		return false
	}
	_ = a.models.Get()
	_ = a.modelsLoaded.Get()
	_ = a.modelsBusy.Get()
	if !a.modelsLoaded.Peek() || a.modelsBusy.Peek() {
		return false
	}
	return a.models.Peek().Error != ""
}

// catalogNotice is the one line under a candidate group that explains a
// missing or partial per-Agent model catalog. It never repeats a validation
// problem for the same row unless the catalog itself is the cause.
func (a *App) catalogNotice(c *candidateState) string {
	if c == nil || a.svc.Models == nil {
		return ""
	}
	// Track everything the line depends on: the catalog, whether it has
	// landed, and the row's Agent, model and effort.
	_ = a.models.Get()
	_ = a.modelsLoaded.Get()
	_ = a.modelsBusy.Get()
	agent := c.agent.Get()
	model := c.model.Get()
	_ = c.efforts.Get()
	_ = c.effort.Get()
	if !a.modelsLoaded.Peek() || a.modelsBusy.Peek() {
		return ""
	}
	cat, ok := a.models.Peek().Agent(app.AgentID(agent))
	if !ok {
		return "没有读取到 " + agent + " 的模型列表"
	}
	if cat.Error != "" {
		return cat.Error
	}
	if cat.Warning != "" {
		return cat.Warning
	}
	choices, notice := a.effortChoices(agent, model)
	if notice != "" {
		return notice
	}
	current := currentEffort(c)
	if current != "" && current != "none" && !containsChoice(choices, current) {
		return fmt.Sprintf("当前思考强度 %q 不在该模型的支持列表中", current)
	}
	return ""
}
