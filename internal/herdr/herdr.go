// Package herdr adapts the Herdr CLI. Every member runs as a real agent in its
// own tab; transport failures are never reported as an empty list.
package herdr

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"weeco/internal/sysutil"
)

type CommandError struct {
	Code    string
	Message string
}

func (e *CommandError) Error() string { return e.Message }

func Run(args []string, timeout time.Duration) (map[string]any, error) {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	res, err := sysutil.Run(append([]string{"herdr"}, args...), "", timeout, nil)
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 || res.TimedOut {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		var parsed struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		code := ""
		if json.Unmarshal([]byte(detail), &parsed) == nil {
			if parsed.Error.Message != "" {
				detail = parsed.Error.Message
			}
			if !res.TimedOut {
				code = parsed.Error.Code
			}
		}
		return nil, &CommandError{Code: code, Message: fmt.Sprintf("herdr %s failed: %s", strings.Join(args[:min(2, len(args))], " "), detail)}
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(res.Stdout), &data); err != nil {
		return nil, fmt.Errorf("herdr returned invalid JSON: %w", err)
	}
	if value, ok := data["error"]; ok && value != nil {
		return nil, fmt.Errorf("herdr returned an error: %v", value)
	}
	return data, nil
}

func resultMap(data map[string]any) map[string]any { m, _ := data["result"].(map[string]any); return m }
func String(m map[string]any, key string) string   { s, _ := m[key].(string); return s }
func Session(m map[string]any) string {
	s, _ := m["agent_session"].(map[string]any)
	return String(s, "value")
}

func List(kind, workspace string) ([]map[string]any, error) {
	args := []string{kind, "list"}
	if kind == "pane" && workspace != "" {
		args = append(args, "--workspace", workspace)
	}
	data, err := Run(args, 0)
	if err != nil {
		return nil, err
	}
	items, ok := resultMap(data)[kind+"s"].([]any)
	if !ok {
		return nil, fmt.Errorf("herdr %s list returned no %s array", kind, kind+"s")
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok || String(m, "pane_id") == "" {
			return nil, fmt.Errorf("herdr %s list returned an invalid item", kind)
		}
		out = append(out, m)
	}
	return out, nil
}

func ByPane(items []map[string]any, id string) map[string]any {
	for _, m := range items {
		if String(m, "pane_id") == id {
			return m
		}
	}
	return nil
}

func ByTab(items []map[string]any, id string) map[string]any {
	for _, m := range items {
		if String(m, "tab_id") == id {
			return m
		}
	}
	return nil
}

func Tabs(workspace string) ([]map[string]any, error) {
	args := []string{"tab", "list"}
	if workspace != "" {
		args = append(args, "--workspace", workspace)
	}
	data, err := Run(args, 0)
	if err != nil {
		return nil, err
	}
	items, ok := resultMap(data)["tabs"].([]any)
	if !ok {
		return nil, fmt.Errorf("herdr tab list returned no tabs array")
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok || String(m, "tab_id") == "" {
			return nil, fmt.Errorf("herdr tab list returned an invalid item")
		}
		out = append(out, m)
	}
	return out, nil
}

func WorkspaceCreate(cwd, label string) (workspaceID, tabID, paneID string, err error) {
	args := []string{"workspace", "create", "--cwd", cwd, "--no-focus"}
	if label != "" {
		args = append(args, "--label", label)
	}
	data, err := Run(args, 0)
	if err != nil {
		return "", "", "", err
	}
	result := resultMap(data)
	workspace, _ := result["workspace"].(map[string]any)
	tab, _ := result["tab"].(map[string]any)
	pane, _ := result["root_pane"].(map[string]any)
	workspaceID, tabID, paneID = String(workspace, "workspace_id"), String(tab, "tab_id"), String(pane, "pane_id")
	if workspaceID == "" || tabID == "" || paneID == "" {
		return "", "", "", fmt.Errorf("herdr workspace create returned an incomplete workspace")
	}
	return workspaceID, tabID, paneID, nil
}

func TabCreate(workspace, cwd, label string) (tabID, paneID string, err error) {
	args := []string{"tab", "create", "--workspace", workspace, "--cwd", cwd, "--no-focus"}
	if label != "" {
		args = append(args, "--label", label)
	}
	data, err := Run(args, 0)
	if err != nil {
		return "", "", err
	}
	result := resultMap(data)
	tab, _ := result["tab"].(map[string]any)
	pane, _ := result["root_pane"].(map[string]any)
	tabID, paneID = String(tab, "tab_id"), String(pane, "pane_id")
	if tabID == "" || paneID == "" {
		return "", "", fmt.Errorf("herdr tab create returned an incomplete tab")
	}
	return tabID, paneID, nil
}

func TabClose(id string) error { _, err := Run([]string{"tab", "close", id}, 0); return err }

func TabRename(id, label string) error {
	_, err := Run([]string{"tab", "rename", id, label}, 0)
	return err
}

func WorkspaceClose(id string) error {
	_, err := Run([]string{"workspace", "close", id}, 0)
	return err
}

// IsNotFound reports whether Herdr says the target tab, pane or workspace is
// already gone. Callers treat that as an idempotent cleanup success.
func IsNotFound(err error) bool {
	var commandErr *CommandError
	if !errors.As(err, &commandErr) {
		return false
	}
	switch commandErr.Code {
	case "workspace_not_found", "tab_not_found", "pane_not_found":
		return true
	}
	return false
}

func AgentStart(name, paneID, kind string, timeoutMS int, nativeArgs []string) error {
	args := []string{"agent", "start", name, "--kind", kind, "--pane", paneID, "--timeout", strconv.Itoa(timeoutMS)}
	if len(nativeArgs) > 0 {
		args = append(args, "--")
		args = append(args, nativeArgs...)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		_, err := Run(args, time.Duration(timeoutMS)*time.Millisecond+15*time.Second)
		if err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "agent_not_ready") || strings.Contains(err.Error(), "blocked during startup") {
			hint := "inspect the agent pane for a startup prompt and retry"
			switch kind {
			case "claude":
				hint = "weeco accepts workspace trust for the run directory before starting; if Claude still shows a trust or responsibility prompt, inspect the pane and confirm it once"
			case "codex":
				hint = "inspect the Codex pane for an update, trust or login prompt, then retry"
			case "pi":
				hint = "inspect the PI pane for a trust or login prompt, then retry"
			case "omp":
				hint = "inspect the OMP pane for a trust, login or update prompt, then retry"
			}
			return fmt.Errorf("%w; %s", err, hint)
		}
		if time.Now().After(deadline) || (!strings.Contains(err.Error(), "agent_pane_busy") && !strings.Contains(err.Error(), "not an available shell")) {
			return err
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func AgentPrompt(target, text string, wait bool, timeoutS float64) error {
	args := []string{"agent", "prompt", target, text}
	timeout := 15 * time.Second
	if wait {
		args = append(args, "--wait")
		if timeoutS > 0 {
			args = append(args, "--timeout", strconv.Itoa(int(timeoutS*1000)))
			timeout = time.Duration(timeoutS)*time.Second + 15*time.Second
		}
	}
	_, err := Run(args, timeout)
	return err
}

// AgentWait confirms that a delivered prompt actually started the agent.
// Herdr reports success for panes sitting on a modal prompt, so callers need
// this check before trusting that a message was received.
func AgentWait(target string, until []string, timeout time.Duration) error {
	args := []string{"agent", "wait", target, "--timeout", strconv.Itoa(int(timeout / time.Millisecond))}
	for _, status := range until {
		args = append(args, "--until", status)
	}
	_, err := Run(args, timeout+5*time.Second)
	return err
}

func PaneClose(id string) error { _, err := Run([]string{"pane", "close", id}, 0); return err }
func PaneRename(id, label string) error {
	_, err := Run([]string{"pane", "rename", id, label}, 0)
	return err
}
