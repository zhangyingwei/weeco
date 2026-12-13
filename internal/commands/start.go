package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"weeco/internal/assets"
	"weeco/internal/config"
	"weeco/internal/herdr"
	"weeco/internal/store"
	"weeco/internal/sysutil"
)

func cmdStart(args []string) int {
	fs, err := runtimeFlags(args, []string{"name", "role", "task", "agent", "level", "model", "dir", "team-pane"}, []string{"replace"}, 0)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco start --name ALIAS --role TEXT|EMPLOYEE --task FILE [--level LEVEL] [--model MODEL] [--agent claude|codex|pi|omp] [--dir PATH] [--team-pane PANE] [--replace] [--run ID]\n\n--role may be a configured employee name; `artist` and `画师` select the built-in artist even after it is renamed.")
		return 0
	}
	name, role := fs.value("name"), fs.value("role")
	if !store.ValidID(name) || name == "lead" || role == "" {
		return fail(fmt.Errorf("--name must be a lowercase alias other than lead; --role is required"))
	}
	agentFlag, levelFlag, modelFlag := fs.value("agent"), fs.value("level"), fs.value("model")

	task, err := readText(fs.value("task"))
	if err != nil {
		return fail(err)
	}
	startDir, err := resolveStartDir(fs.value("dir"))
	if err != nil {
		return fail(err)
	}
	teamPaneFlag := fs.value("team-pane")
	teamWorkspace, teamTab, err := resolveTeamPane(teamPaneFlag)
	if err != nil {
		return fail(err)
	}
	// Probe the CLI version before creating or changing a run. The full doctor
	// detection is not involved: one `herdr --version` call only.
	if err := checkHerdrVersion(); err != nil {
		return fail(err)
	}
	ctx, err := currentRuntime()
	if err != nil {
		return fail(err)
	}

	var run *store.Run
	var m *store.Member
	var resolved startResolution
	var candidates []config.Candidate
	var workflow config.Workflow
	var prompt []byte
	var promptPath, exe string
	var existing, newRun bool
	// The registry lock covers resolution, validation and creation only. Slow
	// Herdr work happens after it is released.
	err = store.RuntimeLock(func() error {
		var alias string
		run, alias, err = resolveRun(ctx, fs.value("run"))
		if errors.Is(err, errNoRun) && fs.value("run") == "" {
			// A retired member pane must not become a recursive team lead.
			runs, e := store.Runs()
			if e != nil {
				return e
			}
			for _, prior := range runs {
				for _, member := range prior.Members {
					if sameMember(ctx, member) {
						return fmt.Errorf("member panes cannot recruit teams")
					}
				}
			}
			id, e := store.NewID("r-")
			if e != nil {
				return e
			}
			dir := startDir
			if dir == "" {
				dir, e = os.Getwd()
				if e != nil {
					return e
				}
				dir, e = sysutil.AbsPath(dir)
				if e != nil {
					return e
				}
			}
			run = &store.Run{ID: id, LeadPane: ctx.Pane, LeadSession: ctx.Session, Workspace: ctx.Workspace, TabID: ctx.Tab, Dir: dir, TeamPane: teamPaneFlag, TeamWorkspace: teamWorkspace, TeamTab: teamTab, Members: map[string]*store.Member{}}
			alias, err = "lead", nil
			newRun = true
		}
		if err != nil {
			return err
		}
		if teamPaneFlag != "" {
			if run.TeamPane == "" {
				return fmt.Errorf("run %s has no team pane; --team-pane cannot change an existing run", run.ID)
			}
			if run.TeamPane != teamPaneFlag {
				return fmt.Errorf("run %s uses team pane %s; --team-pane cannot change an existing run", run.ID, run.TeamPane)
			}
		}
		if startDir != "" {
			if run.Dir == "" {
				return fmt.Errorf("run %s has no directory; cannot use --dir", run.ID)
			}
			current, err := sysutil.AbsPath(run.Dir)
			if err != nil {
				return err
			}
			if current != startDir {
				return fmt.Errorf("run %s uses directory %s; --dir cannot change an existing run", run.ID, run.Dir)
			}
		}
		if err := requireLead(alias); err != nil {
			return err
		}
		if run.Closed {
			return fmt.Errorf("run %s is closed", run.ID)
		}
		if names := acceptedOpenMembers(run); len(names) > 0 {
			return fmt.Errorf("member %s has passed; close it before starting new work in this run", names[0])
		}
		agents, err := herdr.List("agent", "")
		if err != nil {
			return err
		}

		var level string
		resolved, err = resolveStartCandidates(run, role, levelFlag, modelFlag, agentFlag)
		if err != nil {
			return err
		}
		candidates, level, workflow = resolved.candidates, resolved.level, resolved.workflow
		if resolved.employee != "" {
			role = resolved.employee
		}

		old := run.Members[name]
		if old != nil && !fs.bool("replace") {
			if old.State == "starting" {
				return fmt.Errorf("member %s is already starting; wait for `weeco status` to show it running", name)
			}
			if old.TaskSHA != sysutil.SHA256Bytes(task) || old.Role != role || !memberMatchesCandidates(old, candidates, level) {
				return fmt.Errorf("member %s already exists with different work, role, level or model; use send to change its work or --replace to change its agent", name)
			}
			if old.State == "closed" || old.State == "failed" {
				return fmt.Errorf("member %s is %s; inspect it, then use --replace", name, old.State)
			}
			if err := verifyMember(run, old, agents); err != nil {
				return err
			}
			fmt.Printf("member: %s\n%srun: %s\npane: %s\ntab: %s\nexisting: yes\nlevel: %s\nmodel: %s\ndir: %s\nteam_workspace: %s\n", name, employeeOutput(resolved.employee), run.ID, old.PaneID, displayDash(old.TabID), displayDash(old.Level), displayDash(old.Model), run.Dir, displayDash(run.TeamWorkspace))
			existing = true
			return nil
		}
		if fs.bool("replace") && old == nil {
			return fmt.Errorf("cannot replace missing member %s", name)
		}
		if old != nil && old.PaneID != "" {
			if herdr.ByPane(agents, old.PaneID) != nil {
				return fmt.Errorf("member %s still has a live agent; close it before replacement", name)
			}
			if old.TabID != "" {
				workspace := old.WorkspaceID
				if workspace == "" {
					workspace = run.TeamWorkspace
				}
				if workspace == "" {
					workspace = run.Workspace
				}
				tabs, e := herdr.Tabs(workspace)
				if e != nil && !herdr.IsNotFound(e) {
					return e
				}
				if e == nil && herdr.ByTab(tabs, old.TabID) != nil {
					return fmt.Errorf("old tab still exists; inspect and close it before replacement")
				}
			} else {
				teamWorkspace, _ := runTeamLocation(run)
				panes, e := herdr.List("pane", teamWorkspace)
				if e != nil {
					return e
				}
				if herdr.ByPane(panes, old.PaneID) != nil {
					return fmt.Errorf("old pane still exists; inspect and close it before replacement")
				}
			}
		}
		m = &store.Member{Name: name, Kind: candidates[0].Agent, Role: role, TaskSHA: sysutil.SHA256Bytes(task), State: "starting", Turn: 1}
		if !resolved.legacy {
			m.Level = level
		}
		if old != nil {
			m.Turn = old.Turn + 1
		}
		m.Task = filepath.Join(memberDir(run, m), fmt.Sprintf("task-%d.md", m.Turn))
		if err := sysutil.AtomicWrite(m.Task, task); err != nil {
			return err
		}
		prompt, err = assets.Read(assets.MemberPrompt)
		if err != nil {
			return err
		}
		prompt = append(prompt, []byte(memberPolicyBlock(workflow))...)
		promptPath = filepath.Join(memberDir(run, m), "member-prompt.md")
		if err := sysutil.AtomicWrite(promptPath, prompt); err != nil {
			return err
		}
		exe, err = os.Executable()
		if err != nil || exe == "" {
			exe = "weeco"
		}
		if newRun {
			run.Members[name] = m
			return store.SaveRun(run)
		}
		// Add the member through the per-run lock so a concurrent status Seen
		// update cannot overwrite a run record loaded before this member.
		return addMemberToRun(run.ID, name, m)
	})
	if err != nil {
		return fail(err)
	}
	if existing {
		return 0
	}

	var failures []string
	for _, candidate := range candidates {
		attempt := store.Attempt{Agent: candidate.Agent, Model: candidate.Model, Effort: candidate.Effort}
		stop, startErr := tryStartMember(run, m, candidate, prompt, promptPath, exe, workflow.ReadyTimeoutMS)
		if startErr != nil {
			attempt.Error = startErr.Error()
		}
		m.Attempts = append(m.Attempts, attempt)
		if startErr == nil {
			if err := commitStart(run, m); err != nil {
				return fail(err)
			}
			fmt.Printf("run: %s\nmember: %s\n%sagent: %s\nkind: %s\nlevel: %s\nmodel: %s\neffort: %s\npane: %s\ntab: %s\nturn: %d\nattempts: %d\ndir: %s\nteam_workspace: %s\ntask: %s\n",
				run.ID, m.Name, employeeOutput(resolved.employee), m.Agent, m.Kind, displayDash(m.Level), displayDash(m.Model), displayDash(m.Effort), m.PaneID, displayDash(m.TabID), m.Turn, len(m.Attempts), run.Dir, displayDash(run.TeamWorkspace), m.Task)
			return 0
		}
		m.LastError = startErr.Error()
		failures = append(failures, candidateLabel(candidate)+": "+startErr.Error())
		if stop {
			if m.State == "starting" {
				m.State = "failed"
			}
			if err := commitStart(run, m); err != nil {
				return fail(fmt.Errorf("%v; save failed: %w", startErr, err))
			}
			if m.PaneID != "" {
				return fail(fmt.Errorf("%v; member %s tab kept for inspection: %s", startErr, m.Name, m.TabID))
			}
			if err := cleanupAndClearOwnedWorkspace(run.ID); err != nil {
				return fail(fmt.Errorf("%v; cleanup: %w", startErr, err))
			}
			if err := commitStart(run, m); err != nil {
				return fail(fmt.Errorf("%v; save failed: %w", startErr, err))
			}
			return fail(startErr)
		}
		if err := commitStart(run, m); err != nil {
			return fail(fmt.Errorf("%v; save failed: %w", startErr, err))
		}
	}
	m.State = "failed"
	m.PaneID, m.TabID, m.WorkspaceID, m.Session = "", "", "", ""
	m.LastError = "all candidates failed: " + strings.Join(failures, "; ")
	if err := cleanupAndClearOwnedWorkspace(run.ID); err != nil {
		return fail(fmt.Errorf("start failed: %s; cleanup: %w", m.LastError, err))
	}
	if err := commitStart(run, m); err != nil {
		return fail(fmt.Errorf("start failed: %s; save failed: %w", m.LastError, err))
	}
	return fail(fmt.Errorf("start failed: %s", m.LastError))
}

// addMemberToRun inserts a member only while the run is open. The check and
// the write share the per-run lock, so a concurrent close cannot leave a
// starting member inside a closed run.
func addMemberToRun(runID, name string, m *store.Member) error {
	return store.UpdateRun(runID, func(latest *store.Run) error {
		if latest.Closed {
			return fmt.Errorf("run %s is closed", runID)
		}
		if names := acceptedOpenMembers(latest); len(names) > 0 {
			return fmt.Errorf("member %s has passed; close it before starting new work in this run", names[0])
		}
		latest.Members[name] = m
		return nil
	})
}

// commitStart persists only the member fields start owns; the run-level team
// layout is written solely by acquireMemberTab and the cleanup helper. The
// record is reloaded under its lock first, so a concurrent status Seen update
// or a report that already arrived is never overwritten. Member state fields
// are applied only while the member is still starting or running.
func commitStart(run *store.Run, m *store.Member) error {
	return store.UpdateRun(run.ID, func(latest *store.Run) error {
		if latest.Closed {
			return fmt.Errorf("run %s is closed", run.ID)
		}
		target := latest.Members[m.Name]
		if target == nil {
			return fmt.Errorf("member %s disappeared", m.Name)
		}
		target.Agent, target.Kind, target.Model, target.Effort = m.Agent, m.Kind, m.Model, m.Effort
		target.Attempts = append([]store.Attempt(nil), m.Attempts...)
		// A member closed by a concurrent close --cancel must never have its
		// pane identity revived; cleanup relies on these fields staying empty.
		if target.State == "starting" || target.State == "running" {
			target.PaneID, target.TabID, target.WorkspaceID, target.Session = m.PaneID, m.TabID, m.WorkspaceID, m.Session
			target.State = m.State
			target.LastError = m.LastError
			target.Delivery = m.Delivery
		}
		return nil
	})
}

// startResolution is the resolved candidate set plus the employee snapshot, if
// any, that the member's Role must record.
type startResolution struct {
	candidates []config.Candidate
	level      string
	workflow   config.Workflow
	employee   string
	legacy     bool
}

// resolveStartCandidates matches a named employee first and falls back to a
// level member otherwise. An employee is a single candidate: it never shares a
// fallback chain with a level and its flags are rejected rather than applied.
func resolveStartCandidates(run *store.Run, role, level, model, agent string) (startResolution, error) {
	dir := run.Dir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return startResolution{}, err
		}
	}
	cfg, err := config.Load(dir)
	if err != nil {
		return startResolution{}, err
	}
	// One load per start invocation, so this is the single warning.
	warnIgnoredProject(cfg)
	workflow := cfg.WorkflowPolicy()
	if employee, ok := cfg.EmployeeForRole(role); ok {
		if level != "" || model != "" || agent != "" {
			return startResolution{}, fmt.Errorf("--agent, --level and --model do not apply to employee %q; configure it in %s", employee.Name, config.GlobalPath())
		}
		return startResolution{
			candidates: []config.Candidate{{Agent: employee.Agent, Model: employee.Model, Effort: employee.Effort}},
			workflow:   workflow,
			employee:   employee.Name,
		}, nil
	}
	if level != "" && !config.ValidLevel(level) {
		return startResolution{}, fmt.Errorf("--level must be senior, mid, junior or temp")
	}
	if agent != "" {
		if _, err := normalizeAgentKind(agent); err != nil {
			return startResolution{}, err
		}
		if level == "" && model == "" {
			legacyAgent, _ := normalizeAgentKind(agent)
			return startResolution{candidates: []config.Candidate{{Agent: legacyAgent}}, workflow: workflow, legacy: true}, nil
		}
	}
	if level == "" {
		level = workflow.DefaultLevel
		if level == "" {
			level = config.DefaultLevel
		}
	}
	candidates, err := cfg.Resolve(level, agent, model)
	if err != nil {
		return startResolution{}, err
	}
	return startResolution{candidates: candidates, level: level, workflow: workflow}, nil
}

// employeeOutput is the extra start output line for an employee member; level
// members omit it.
func employeeOutput(name string) string {
	if name == "" {
		return ""
	}
	return "employee: " + name + "\n"
}

// memberPolicyBlock is appended to the member prompt so every member sees the
// same resolved policy the lead read from `weeco policy show`. The static
// member prompt stays generic; this block carries only values.
func memberPolicyBlock(workflow config.Workflow) string {
	var b strings.Builder
	b.WriteString("\n\n## 本次策略\n\n")
	b.WriteString("策略来自 `weeco policy show`；任务文件或负责人当场指令优先。\n\n")
	if workflow.ExecutionCeiling == "" || workflow.ExecutionCeiling == "ask" {
		b.WriteString("- 执行上限：策略未预设。任务有 P0/P1/P2 分级时，任务文件必须写明；未写明时先向负责人确认。无分级任务忽略此项。\n")
	} else {
		b.WriteString("- 执行上限：" + workflow.ExecutionCeiling + "（任务有分级时适用；任务文件写明其他上限时以任务文件为准；无分级任务忽略）。\n")
	}
	if len(workflow.StopBefore) > 0 {
		items := make([]string, 0, len(workflow.StopBefore))
		for _, item := range workflow.StopBefore {
			items = append(items, strings.Join(strings.Fields(item), " "))
		}
		b.WriteString("- 需要用户确认后才能继续：" + strings.Join(items, "；") + "。\n")
	}
	if workflow.Language != "" {
		b.WriteString("- 语言：" + workflow.Language + "。\n")
	}
	b.WriteString("- 流程门禁由实际改动、影响和风险决定，不由成员身份或任务类型决定。\n")
	return b.String()
}

func memberMatchesCandidates(old *store.Member, candidates []config.Candidate, level string) bool {
	if old.Level != "" && old.Level != level {
		return false
	}
	for _, candidate := range candidates {
		if old.Kind == candidate.Agent && old.Model == candidate.Model && old.Effort == candidate.Effort {
			return true
		}
		// Runs created before levels existed have no level, model or effort.
		if old.Level == "" && old.Model == "" && old.Effort == "" && old.Kind == candidate.Agent {
			return true
		}
	}
	return false
}

// effortOrNone treats an omitted effort and the explicit "none" the same:
// both start the Agent without an effort flag.
func effortOrNone(effort string) string {
	if effort == "" {
		return "none"
	}
	return effort
}

// tryStartMember performs one candidate attempt. stop means the pane must be
// kept for inspection and no further candidate should be tried. Every Herdr
// call below runs without holding the run lock; results are committed through
// commitStart in short locked sections.
func tryStartMember(run *store.Run, m *store.Member, candidate config.Candidate, prompt []byte, promptPath, exe string, readyTimeoutMS int) (stop bool, err error) {
	m.Kind, m.Model, m.Effort = candidate.Agent, candidate.Model, candidate.Effort
	if _, err := exec.LookPath(candidate.Agent); err != nil {
		return false, fmt.Errorf("%s is not on PATH", candidate.Agent)
	}
	if readyTimeoutMS <= 0 {
		readyTimeoutMS = 60000
	}

	settingsPath, extensionPath := "", ""
	switch candidate.Agent {
	case "claude":
		if err := acceptClaudeWorkspaceTrust(run.Dir); err != nil {
			return true, fmt.Errorf("accept Claude workspace trust: %w", err)
		}
		settingsPath = filepath.Join(memberDir(run, m), "claude-guard-settings.json")
		if err := writeClaudeGuardSettings(settingsPath, exe, run.Dir); err != nil {
			return true, err
		}
	case "pi":
		extensionPath = filepath.Join(memberDir(run, m), "pi-guard-extension.js")
		if err := writePIGuardExtension(extensionPath, exe, run.Dir); err != nil {
			return true, err
		}
	case "omp":
		// OMP shares PI's extension API, so the same tool_call guard applies.
		extensionPath = filepath.Join(memberDir(run, m), "omp-guard-extension.js")
		if err := writePIGuardExtension(extensionPath, exe, run.Dir); err != nil {
			return true, err
		}
	}
	nativeArgs, err := memberNativeArgs(candidate.Agent, run, promptPath, settingsPath, extensionPath, candidate.Model, candidate.Effort)
	if err != nil {
		return true, err
	}
	agentName, err := newAgentName()
	if err != nil {
		return true, err
	}
	m.Agent = agentName
	pane, err := acquireMemberTab(run, m)
	if err != nil {
		return true, err
	}
	if err := herdr.AgentStart(m.Agent, pane, candidate.Agent, readyTimeoutMS, nativeArgs); err != nil {
		if stopStartError(err) {
			m.State = "failed"
			return true, err
		}
		if closeErr := closeMemberTab(m); closeErr != nil {
			return true, fmt.Errorf("%v; close tab: %w", err, closeErr)
		}
		if commitErr := commitStart(run, m); commitErr != nil {
			return true, fmt.Errorf("%v; save: %w", err, commitErr)
		}
		return false, err
	}
	agents, err := herdr.List("agent", "")
	if err != nil {
		if closeErr := closeMemberTab(m); closeErr != nil {
			return true, fmt.Errorf("%v; close tab: %w", err, closeErr)
		}
		if commitErr := commitStart(run, m); commitErr != nil {
			return true, fmt.Errorf("%v; save: %w", err, commitErr)
		}
		return false, err
	}
	a := herdr.ByPane(agents, pane)
	if a == nil || herdr.String(a, "tab_id") != m.TabID {
		if closeErr := closeMemberTab(m); closeErr != nil {
			return true, fmt.Errorf("agent start returned without a matching live session; close tab: %w", closeErr)
		}
		if commitErr := commitStart(run, m); commitErr != nil {
			return true, fmt.Errorf("agent start returned without a matching live session; save: %w", commitErr)
		}
		return false, fmt.Errorf("agent start returned without a matching live session")
	}
	session, agentNameLive := herdr.Session(a), herdr.String(a, "name")
	if agentNameLive != "" && agentNameLive != m.Agent {
		if closeErr := closeMemberTab(m); closeErr != nil {
			return true, fmt.Errorf("agent start returned a different agent name; close tab: %w", closeErr)
		}
		if commitErr := commitStart(run, m); commitErr != nil {
			return true, fmt.Errorf("agent start returned a different agent name; save: %w", commitErr)
		}
		return false, fmt.Errorf("agent start returned a different agent name")
	}
	if session == "" && (candidate.Agent == "claude" || agentNameLive == "") {
		if closeErr := closeMemberTab(m); closeErr != nil {
			return true, fmt.Errorf("agent start returned without a matching live session; close tab: %w", closeErr)
		}
		if commitErr := commitStart(run, m); commitErr != nil {
			return true, fmt.Errorf("agent start returned without a matching live session; save: %w", commitErr)
		}
		return false, fmt.Errorf("agent start returned without a matching live session")
	}
	m.Session, m.State = session, "running"
	if err := commitStart(run, m); err != nil {
		return true, err
	}

	promptText := memberPrompt(run, m, m.Task)
	if candidate.Agent != "claude" {
		promptText = string(prompt) + "\n\n" + promptText
	}
	if err := herdr.AgentPrompt(pane, promptText, false, 0); err != nil {
		m.State = "failed"
		m.LastError = err.Error()
		var commandErr *herdr.CommandError
		if errors.As(err, &commandErr) && commandErr.Code == "agent_blocked" {
			if commitErr := commitStart(run, m); commitErr != nil {
				return true, fmt.Errorf("%v; save: %w", err, commitErr)
			}
			return true, err
		}
		if closeErr := closeMemberTab(m); closeErr != nil {
			return true, fmt.Errorf("%v; close tab: %w", err, closeErr)
		}
		if commitErr := commitStart(run, m); commitErr != nil {
			return true, fmt.Errorf("%v; save: %w", err, commitErr)
		}
		return true, err
	}
	if err := herdr.PaneRename(pane, m.Name+" ("+m.Role+")"); err != nil {
		fmt.Printf("warning: rename: %v\n", err)
	}
	// Keep the member for inspection if the task did not visibly start.
	if err := herdr.AgentWait(pane, []string{"working"}, 15*time.Second); err != nil {
		m.State = "running"
		m.LastError = "task delivery not confirmed: " + err.Error()
		m.Delivery = "pending"
		return true, fmt.Errorf("task delivery not confirmed: %v", err)
	}
	m.LastError = ""
	m.Delivery = ""
	return false, nil
}

func stopStartError(err error) bool {
	message := err.Error()
	for _, marker := range []string{"agent_not_ready", "blocked during startup", "agent_pane_busy", "not an available shell"} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

// acquireMemberTab reserves the run's team layout and opens this member's tab
// under the run lock. Two concurrent starts therefore adopt the same owned
// workspace instead of each creating one, and the member's pane identity is
// saved together with the layout. AgentStart/AgentWait/AgentPrompt stay
// outside the lock.
func acquireMemberTab(run *store.Run, m *store.Member) (pane string, err error) {
	err = store.RunLock(run.ID, func() error {
		latest, err := store.LoadRun(run.ID)
		if err != nil {
			return err
		}
		if latest.Closed {
			return fmt.Errorf("run %s is closed", run.ID)
		}
		if existing := latest.Members[m.Name]; existing != nil && existing.State == "closed" {
			return fmt.Errorf("member %s is closed", m.Name)
		}
		// Adopt the layout from disk, not the start-time snapshot, so a
		// concurrent start's workspace is reused.
		run.TeamWorkspace, run.TeamWorkspaceOwned = latest.TeamWorkspace, latest.TeamWorkspaceOwned
		run.TeamPane, run.TeamTab = latest.TeamPane, latest.TeamTab
		_, openedPane, err := openMemberTab(run, m)
		if err != nil {
			// A workspace created before the failure has no member tab to use
			// it; close it here because the layout was never persisted.
			if run.TeamWorkspace != latest.TeamWorkspace && run.TeamWorkspaceOwned {
				if closeErr := herdr.WorkspaceClose(run.TeamWorkspace); closeErr == nil || herdr.IsNotFound(closeErr) {
					run.TeamWorkspace, run.TeamWorkspaceOwned = "", false
					run.TeamPane, run.TeamTab = "", ""
				}
			}
			return err
		}
		target := latest.Members[m.Name]
		if target == nil {
			return fmt.Errorf("member %s disappeared", m.Name)
		}
		target.Agent, target.Kind, target.Model, target.Effort = m.Agent, m.Kind, m.Model, m.Effort
		target.PaneID, target.TabID, target.WorkspaceID, target.Session = m.PaneID, m.TabID, m.WorkspaceID, m.Session
		latest.TeamWorkspace, latest.TeamWorkspaceOwned = run.TeamWorkspace, run.TeamWorkspaceOwned
		latest.TeamPane, latest.TeamTab = run.TeamPane, run.TeamTab
		if err := store.SaveRun(latest); err != nil {
			return err
		}
		pane = openedPane
		return nil
	})
	return pane, err
}

// openMemberTab gives a member a full-width tab. The first member of an owned
// workspace reuses the workspace's root tab; later members get a new tab.
func openMemberTab(run *store.Run, m *store.Member) (string, string, error) {
	if run.TeamWorkspace == "" {
		workspace, tab, pane, err := herdr.WorkspaceCreate(run.Dir, "weeco "+run.ID)
		if err != nil {
			return "", "", err
		}
		run.TeamWorkspace, run.TeamWorkspaceOwned = workspace, true
		run.TeamPane, run.TeamTab = "", ""
		if err := herdr.TabRename(tab, m.Name); err != nil {
			return "", "", err
		}
		m.WorkspaceID, m.TabID, m.PaneID = workspace, tab, pane
		return tab, pane, nil
	}
	if run.TeamWorkspaceOwned {
		tabs, err := herdr.Tabs(run.TeamWorkspace)
		if err != nil || len(tabs) == 0 {
			if err != nil && !herdr.IsNotFound(err) {
				return "", "", err
			}
			run.TeamWorkspace, run.TeamWorkspaceOwned = "", false
			run.TeamTab, run.TeamPane = "", ""
			return openMemberTab(run, m)
		}
	}
	tab, pane, err := herdr.TabCreate(run.TeamWorkspace, run.Dir, m.Name)
	if err != nil {
		return "", "", err
	}
	m.WorkspaceID, m.TabID, m.PaneID = run.TeamWorkspace, tab, pane
	return tab, pane, nil
}

func closeMemberTab(m *store.Member) error {
	if m.TabID != "" {
		if err := herdr.TabClose(m.TabID); err != nil && !herdr.IsNotFound(err) {
			return err
		}
	} else if m.PaneID != "" {
		if err := herdr.PaneClose(m.PaneID); err != nil && !herdr.IsNotFound(err) {
			return err
		}
	}
	m.PaneID, m.TabID, m.WorkspaceID, m.Session = "", "", "", ""
	return nil
}

// cleanupOwnedWorkspace removes a workspace weeco created when no member tab
// remains. Borrowed (worktree) workspaces are never closed. A failed Herdr
// close is returned so the caller can keep the run record and retry.
func cleanupOwnedWorkspace(run *store.Run) error {
	if !run.TeamWorkspaceOwned || run.TeamWorkspace == "" {
		return nil
	}
	for _, m := range run.Members {
		if m.TabID != "" {
			return nil
		}
	}
	if err := herdr.WorkspaceClose(run.TeamWorkspace); err != nil && !herdr.IsNotFound(err) {
		return fmt.Errorf("close workspace %s: %w", run.TeamWorkspace, err)
	}
	run.TeamWorkspace, run.TeamWorkspaceOwned = "", false
	run.TeamTab, run.TeamPane = "", ""
	return nil
}

// cleanupAndClearOwnedWorkspace closes the owned workspace and clears the
// recorded layout in one per-run critical section. A concurrent start either
// waits here and creates a fresh workspace afterwards, or already holds the
// lock; it can never open a tab inside a workspace being closed. A failed
// Herdr close returns an error and leaves the layout on disk for retry.
func cleanupAndClearOwnedWorkspace(runID string) error {
	return store.UpdateRun(runID, func(run *store.Run) error {
		return cleanupOwnedWorkspace(run)
	})
}

func newAgentName() (string, error) {
	suffix, err := store.NewID("m-")
	if err != nil {
		return "", err
	}
	return "weeco-" + suffix[2:], nil
}

func resolveStartDir(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if !filepath.IsAbs(sysutil.ExpandHome(value)) {
		return "", fmt.Errorf("--dir must be an absolute path")
	}
	dir, err := sysutil.AbsPath(value)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("--dir: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("--dir must be a directory: %s", dir)
	}
	return dir, nil
}

func candidateLabel(candidate config.Candidate) string {
	model := candidate.Model
	if model == "" {
		model = "<CLI default>"
	}
	return candidate.Agent + "/" + model
}

func displayDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
