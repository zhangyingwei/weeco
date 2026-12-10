package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"weeco/internal/config"
	"weeco/internal/desktop"
	"weeco/internal/skills"
)

// RealOptions configures the services bound to the root module's detectors.
type RealOptions struct {
	// ResourcesDir is mygo.App.Path(mygo.PathResources): the bundled CLI,
	// skill files and version.json.
	ResourcesDir string
	// AppVersion is mygo.App.Version().
	AppVersion string
	// Home overrides the home directory passed to detection, for tests.
	// Empty means the process's home, unless WEECO_HOME selects another
	// weeco directory.
	Home string
	// Runner overrides the command runner, for tests.
	Runner desktop.Runner
}

// RealServices installs the bundled weeco when needed, then binds detection,
// configuration, skill links and the updater to the root module. An install
// failure is kept and reported as a blocker finding; it never falls back to
// mock data.
func RealServices(opts RealOptions) Services {
	src, srcErr := newResourceSource(opts.ResourcesDir)
	if srcErr == nil {
		// Install once so About can show the installed versions; every
		// detection repeats the dry-run and reinstalls a missing source.
		_, _ = ensureInstall(src)
	}
	bundle := bundleVersions(src, srcErr)
	versions := Versions{
		App:    opts.AppVersion,
		CLI:    bundle.CLI,
		Skills: bundle.Skills,
	}
	if manifest, ok := readInstallManifest(); ok {
		if manifest.Version != "" {
			versions.CLI = manifest.Version
			versions.Skills = manifest.Version
		}
	}
	return Services{
		Detector:     &realDetector{opts: opts, src: src, srcErr: srcErr},
		Skills:       realSkills{},
		Integrations: realIntegrations{opts: opts},
		Config:       realConfig{},
		Models:       realModels{opts: opts},
		Updater:      realUpdater{},
		RevealPath:   revealPath,
		Info: Info{
			Versions: versions,
			Paths: Paths{
				CLIBinary: skills.CanonicalBinary(),
				SkillDir:  skills.CanonicalSkillDir(),
				ConfigDir: filepath.Dir(config.GlobalPath()),
			},
		},
	}
}

// --- install -------------------------------------------------------------

type bundleVersion struct {
	Schema        int    `json:"schema"`
	AppVersion    string `json:"appVersion"`
	CLIVersion    string `json:"cliVersion"`
	SkillsVersion string `json:"skillsVersion"`
	SkillsHash    string `json:"skillsHash"`
}

// resourceSource reads the CI-produced resource tree: version.json, the
// platform's CLI and the canonical skill files. A go run from the project
// uses the platform directory that mygo build would merge.
type resourceSource struct {
	version   string
	binary    string
	skillDir  string
	skillsVer string
}

func newResourceSource(root string) (*resourceSource, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("no bundled resources directory: build the app with mygo build")
	}
	data, err := os.ReadFile(filepath.Join(root, "version.json"))
	if err != nil {
		return nil, fmt.Errorf("read bundled version.json: %w", err)
	}
	var bv bundleVersion
	if err := json.Unmarshal(data, &bv); err != nil {
		return nil, fmt.Errorf("parse bundled version.json: %w", err)
	}
	version := firstNonEmpty(bv.CLIVersion, bv.SkillsVersion, bv.AppVersion)
	if version == "" {
		return nil, errors.New("bundled version.json has no CLI or skill version")
	}
	name := skills.BinaryName()
	platform := runtime.GOOS + "-" + runtime.GOARCH
	var binary string
	for _, candidate := range []string{
		filepath.Join(root, "cli", "weeco", name),
		filepath.Join(root, platform, "cli", "weeco", name),
	} {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			binary = candidate
			break
		}
	}
	if binary == "" {
		return nil, fmt.Errorf("bundled weeco CLI missing: want %s or %s",
			filepath.Join(root, "cli", "weeco", name),
			filepath.Join(root, platform, "cli", "weeco", name))
	}
	skillDir := filepath.Join(root, "skills", "weeco")
	if info, err := os.Stat(skillDir); err != nil || !info.IsDir() {
		alt := filepath.Join(root, platform, "skills", "weeco")
		if info, err := os.Stat(alt); err == nil && info.IsDir() {
			skillDir = alt
		} else {
			return nil, fmt.Errorf("bundled skill files missing: %s", skillDir)
		}
	}
	return &resourceSource{
		version: version, binary: binary, skillDir: skillDir,
		skillsVer: bv.SkillsVersion,
	}, nil
}

func (s *resourceSource) Version() string { return s.version }

func (s *resourceSource) Binary() ([]byte, error) {
	data, err := os.ReadFile(s.binary)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("bundled CLI is empty: %s", s.binary)
	}
	return data, nil
}

func (s *resourceSource) SkillFiles() ([]skills.SkillFile, error) {
	var files []skills.SkillFile
	err := filepath.WalkDir(s.skillDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == s.skillDir || entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("bundled skill file is not a regular file: %s", path)
		}
		rel, err := filepath.Rel(s.skillDir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files = append(files, skills.SkillFile{Name: filepath.ToSlash(rel), Data: data})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("bundled skill directory is empty: %s", s.skillDir)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files, nil
}

// ensureInstall skips when the installed binary, skill source and manifest
// already match the bundle; otherwise it installs atomically. A conflicting
// unowned path is an error, never overwritten silently.
func ensureInstall(src skills.AssetSource) (skills.InstallReport, error) {
	plan, err := skills.Install(src, skills.InstallOptions{DryRun: true})
	if err != nil {
		return plan, err
	}
	if plan.Changed {
		report, err := skills.Install(src, skills.InstallOptions{})
		if err != nil {
			return report, err
		}
		plan = report
	}
	// PATH is part of installing the App, not a warning the user has to fix
	// later. The shim's directory goes on the user PATH on Windows; on other
	// platforms RegisterUserPath is a no-op. A missing shim (for example when
	// installShim failed) keeps the manual warning instead.
	if _, err := os.Lstat(skills.PathShim()); err == nil {
		changed, err := skills.RegisterUserPath(filepath.Dir(skills.PathShim()))
		if err != nil {
			plan.Warnings = append(plan.Warnings, "PATH: "+err.Error())
		} else if changed {
			plan.PathUpdated = true
		}
	}
	return plan, nil
}

func bundleVersions(src *resourceSource, srcErr error) Versions {
	if srcErr != nil || src == nil {
		return Versions{}
	}
	return Versions{CLI: src.version, Skills: firstNonEmpty(src.skillsVer, src.version)}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func readInstallManifest() (skills.InstallManifest, bool) {
	data, err := os.ReadFile(skills.InstallManifestPath())
	if err != nil {
		return skills.InstallManifest{}, false
	}
	var manifest skills.InstallManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return skills.InstallManifest{}, false
	}
	return manifest, true
}

// --- detection -----------------------------------------------------------

type realDetector struct {
	opts   RealOptions
	src    *resourceSource
	srcErr error
}

// desktopOptions are the root detector options both detection and model
// discovery use, so they resolve binaries and the home directory the same way.
func (o RealOptions) desktopOptions() []desktop.Option {
	options := []desktop.Option{desktop.WithWeecoVersion(o.AppVersion)}
	switch {
	case o.Home != "":
		options = append(options, desktop.WithHome(o.Home))
	case os.Getenv("WEECO_HOME") == "":
		if home, err := os.UserHomeDir(); err == nil {
			options = append(options, desktop.WithHome(home))
		}
	}
	if o.Runner != nil {
		options = append(options, desktop.WithRunner(o.Runner))
	}
	return options
}

func (d *realDetector) Detect(ctx context.Context) (Report, error) {
	// A recheck reinstalls a missing or stale canonical source before it
	// detects, so the App's "重新检测会重新安装" text is true.
	var installErr error
	if d.srcErr != nil {
		installErr = d.srcErr
	} else {
		_, installErr = ensureInstall(d.src)
	}

	rep, err := desktop.Detect(ctx, d.opts.desktopOptions()...)
	if err != nil {
		return Report{}, err
	}
	out := mapReport(rep)
	switch {
	case installErr != nil:
		out.Findings = append([]Finding{installFinding(installErr)}, out.Findings...)
		out.Problems = append(out.Problems, "安装失败："+installErr.Error())
	default:
		if finding, missing := pathWarning(); missing {
			out.Findings = append([]Finding{finding}, out.Findings...)
		}
	}
	return out, nil
}

// pathWarning reports that the installed weeco is not reachable as "weeco"
// from the environment Herdr and the Agents inherit. It never edits PATH
// itself: it offers the command to copy.
func pathWarning() (Finding, bool) {
	shim := skills.PathShim()
	canonical := skills.CanonicalBinary()
	_, shimErr := os.Lstat(shim)
	found, lookErr := lookPathInPATH("weeco")
	if shimErr == nil && lookErr == nil && sameInstalledBinary(found, canonical) {
		return Finding{}, false
	}

	var evidence, detail []string
	if shimErr != nil {
		evidence = append(evidence, "入口 "+shim+"（不存在）")
	} else {
		evidence = append(evidence, "入口 "+shim)
	}
	if lookErr != nil {
		evidence = append(evidence, "PATH 中找不到 weeco")
		detail = append(detail, "PATH 中没有 weeco")
	} else {
		evidence = append(evidence, "PATH 解析到 "+found)
		detail = append(detail, "PATH 中的 weeco 指向 "+found+"，不是唯一二进制")
	}
	evidence = append(evidence, "唯一二进制 "+canonical)
	if shimErr != nil {
		detail = append(detail, "安装入口缺失："+shimErr.Error())
	}

	copyLabel, copyValue, hint := pathFix(shim)
	actions := []Action{
		{Kind: ActionCopy, Label: copyLabel, Value: copyValue, Hint: hint},
		{Kind: ActionRecheck, Label: "重新检测"},
	}
	return Finding{
		ID:       "install.path",
		Severity: SeverityWarning,
		Title:    "weeco 不在 PATH 中",
		Summary:  "Herdr 中的 Agent 调用 /weeco 会失败。",
		Detail:   strings.Join(detail, "；") + "。",
		Evidence: evidence,
		Actions:  actions,
	}, true
}

func pathFix(shim string) (label, value, hint string) {
	dir := filepath.Dir(shim)
	if runtime.GOOS == "windows" {
		return windowsPathCopy(dir)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, dir); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			dir = "$HOME"
			if rel != "" && rel != "." {
				dir += "/" + filepath.ToSlash(rel)
			}
		}
	}
	return "复制 PATH 命令",
		`export PATH="` + dir + `:$PATH"`,
		"加入 shell 配置后重新打开终端，再重新检测"
}

// windowsPathCopy returns a PowerShell command that appends dir to the user's
// Path. It changes only the current user's value and leaves the system Path
// alone; the App itself never writes the registry.
func windowsPathCopy(dir string) (label, value, hint string) {
	quoted := strings.ReplaceAll(dir, "'", "''")
	return "复制 PATH 命令",
		`$d = '` + quoted + `'; [string]$p = [Environment]::GetEnvironmentVariable('Path','User'); if (($p -split ';') -notcontains $d) { [Environment]::SetEnvironmentVariable('Path', (($p.TrimEnd(';') + ';' + $d).TrimStart(';')), 'User') }`,
		"在 PowerShell 中运行；只改当前用户的 Path，重开 Weeco 和终端后重新检测"
}

// lookPathInPATH searches PATH only. On Windows, exec.LookPath first checks the
// current directory, where the App's own Weeco.exe matches "weeco" and returns
// exec.ErrDot even when the shim is reachable through PATH. Herdr and the
// Agents only inherit PATH, so the current directory must not count here.
func lookPathInPATH(file string) (string, error) {
	exts := []string{""}
	if runtime.GOOS == "windows" {
		exts = pathExtensions()
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		for _, ext := range exts {
			candidate := filepath.Join(dir, file+ext)
			info, err := os.Stat(candidate)
			if err != nil || info.IsDir() {
				continue
			}
			if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
				continue
			}
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

func pathExtensions() []string {
	raw := os.Getenv("PATHEXT")
	if raw == "" {
		raw = ".COM;.EXE;.BAT;.CMD"
	}
	var exts []string
	for _, ext := range strings.Split(raw, ";") {
		ext = strings.TrimSpace(ext)
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		exts = append(exts, ext)
	}
	return exts
}

// sameInstalledBinary reports whether the PATH entry runs the canonical weeco.
// os.SameFile compares the file identity behind hardlinks and symlinks; the
// content fallback covers the Windows copy shim used when linking is not
// possible across volumes.
func sameInstalledBinary(a, b string) bool {
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	if errA != nil || errB != nil {
		return false
	}
	if os.SameFile(ia, ib) {
		return true
	}
	if ia.Size() != ib.Size() || ia.Size() == 0 {
		return false
	}
	da, errA := os.ReadFile(a)
	db, errB := os.ReadFile(b)
	return errA == nil && errB == nil && bytes.Equal(da, db)
}

func mapReport(rep desktop.Report) Report {
	out := Report{
		GeneratedAt: rep.GeneratedAt,
		Herdr: HerdrReport{
			Installed:         rep.Herdr.Installed,
			Binary:            rep.Herdr.Binary,
			Version:           rep.Herdr.Version,
			Channel:           rep.Herdr.Channel,
			ServerRunning:     rep.Herdr.ServerRunning,
			ServerVersion:     rep.Herdr.ServerVersion,
			Compatible:        rep.Herdr.Compatible,
			Protocol:          rep.Herdr.Protocol,
			Socket:            rep.Herdr.Socket,
			RestartNeeded:     rep.Herdr.RestartNeeded,
			ServerBinaryStale: rep.Herdr.ServerBinaryStale,
			SessionAvailable:  rep.Herdr.SessionAvailable,
			Integrations:      mapIntegrations(rep.Herdr.Integrations),
			Findings:          mapFindings(rep.Herdr.Findings),
		},
		Config: ConfigReport{
			Path:   rep.Config.Path,
			Legacy: append([]string(nil), rep.Config.Legacy...),
		},
		Findings: mapFindings(rep.Findings),
		Versions: Versions{App: rep.Versions.Weeco},
	}
	for _, agent := range rep.Agents {
		out.Agents = append(out.Agents, AgentReport{
			ID:               agent.ID,
			Name:             agent.Name,
			Installed:        agent.Installed,
			Version:          agent.Version,
			Binary:           agent.Binary,
			Login:            agent.Login,
			Supported:        agent.Supported,
			HerdrIntegration: IntegrationStatus(agent.HerdrIntegration),
			Skill:            mapSkillStatus(agent.Skill),
			Findings:         mapFindings(agent.Findings),
		})
	}
	for _, status := range rep.Skills {
		out.Skills = append(out.Skills, mapSkillStatus(status))
	}
	enrichFindings(&out)
	if manifest, ok := readInstallManifest(); ok {
		if manifest.Version != "" {
			out.Versions.CLI = manifest.Version
			out.Versions.Skills = manifest.Version
		}
	}
	return out
}

func mapFindings(in []desktop.Finding) []Finding {
	out := make([]Finding, 0, len(in))
	for _, f := range in {
		finding := Finding{
			ID:       f.ID,
			Title:    f.Title,
			Severity: Severity(f.Severity),
			Summary:  f.Summary,
			Detail:   f.Detail,
			Evidence: append([]string(nil), f.Evidence...),
		}
		for _, action := range f.Actions {
			finding.Actions = append(finding.Actions, Action{
				Kind: action.Kind, Label: action.Label, Value: action.Value, Hint: action.Hint,
			})
		}
		out = append(out, finding)
	}
	return out
}

func mapIntegrations(in map[string]desktop.IntegrationStatus) map[string]IntegrationStatus {
	if in == nil {
		return nil
	}
	out := make(map[string]IntegrationStatus, len(in))
	for id, status := range in {
		out[id] = IntegrationStatus(status)
	}
	return out
}

// enrichFindings turns the core's terse skill and integration findings into
// rows the overview can act on: display names instead of internal ids, a
// Chinese title, a summary that is never blank, and a way to the Agent page.
// Detection still decides the state; this only binds it.
func enrichFindings(rep *Report) {
	byAgent := make(map[string]AgentReport, len(rep.Agents))
	for _, agent := range rep.Agents {
		byAgent[agent.ID] = agent
	}
	for i := range rep.Findings {
		f := &rep.Findings[i]
		if !strings.HasPrefix(f.ID, "skill.") {
			continue
		}
		agentID, stateText, ok := strings.Cut(strings.TrimPrefix(f.ID, "skill."), ".")
		if !ok {
			continue
		}
		agent, known := byAgent[agentID]
		if !known {
			continue
		}
		state := SkillState(stateText)
		f.Title = agent.Name + " 的 weeco 技能" + skillStateWord(state)
		if detail := strings.TrimSpace(f.Summary); detail != "" {
			f.Evidence = append(f.Evidence, detail)
		}
		f.Summary = skillStateSummary(state, agent.Skill.Path)
		if len(f.Actions) == 0 {
			f.Actions = []Action{
				{Kind: ActionNavigate, Label: "前往 Agent 集成", Value: "agents"},
				{Kind: ActionRecheck, Label: "重新检测"},
			}
		}
	}

	for i := range rep.Findings {
		f := &rep.Findings[i]
		if !strings.HasPrefix(f.ID, "herdr.integration.") {
			continue
		}
		id := strings.TrimPrefix(f.ID, "herdr.integration.")
		if !KnownAgent(id) {
			continue
		}
		name := AgentLabel(id)
		status := rep.Herdr.Integrations[id]
		switch status.State {
		case "not_installed":
			f.Title = name + " 的 Herdr integration 未安装"
			f.Summary = name + " 尚未向 Herdr 上报 Agent 状态；安装后重新检测。"
		case "outdated":
			f.Title = name + " 的 Herdr integration 需要更新"
			if status.Version != "" {
				f.Summary = "已安装 " + status.Version + "，请更新到与 Herdr 匹配的版本。"
			} else {
				f.Summary = "已安装版本与 Herdr 不匹配，请更新后重新检测。"
			}
		case "unknown", "":
			f.Title = name + " 的 Herdr integration 状态未知"
			f.Summary = "Herdr 没有读到 " + name + " 的 integration 状态；重新检测可确认。"
		default:
			continue
		}
	}
}

func skillStateWord(state SkillState) string {
	switch state {
	case SkillConflict:
		return "冲突"
	case SkillCopy:
		return "是副本"
	case SkillForeign:
		return "是外部链接"
	case SkillBroken:
		return "链接失效"
	case SkillUnlinked:
		return "尚未链接"
	case SkillSourceMissing:
		return "缺少技能源"
	case SkillSourceStale:
		return "技能源过期"
	}
	return "未就绪"
}

func skillStateSummary(state SkillState, path string) string {
	switch state {
	case SkillConflict:
		return "该路径是真实目录；替换前会先备份。"
	case SkillCopy:
		return "该路径是技能副本，不是指向唯一技能源的链接；可替换为链接。"
	case SkillForeign:
		return "该链接指向其他来源；替换前会先备份。"
	case SkillBroken:
		return "链接目标已不存在，重新链接即可修复。"
	case SkillUnlinked:
		return "尚未链接；在 Agent 集成页打开开关即可。"
	case SkillSourceMissing:
		return "唯一技能源缺失；重新检测会重新安装。"
	case SkillSourceStale:
		return "技能源与安装记录不一致；重新检测会重新安装。"
	}
	if path != "" {
		return "路径：" + DisplayPath(path)
	}
	return "状态未知；重新检测可确认。"
}

func mapSkillStatus(status skills.Status) SkillStatus {
	out := SkillStatus{
		Agent:      string(status.Agent),
		State:      SkillState(status.State),
		Path:       status.Path,
		Target:     status.Target,
		Detail:     status.Detail,
		BackupRoot: skills.BackupRoot(),
	}
	if i := strings.Index(status.Detail, "backed up to "); i >= 0 {
		backup := strings.TrimSpace(status.Detail[i+len("backed up to "):])
		if j := strings.Index(backup, ";"); j >= 0 {
			backup = backup[:j]
		}
		if backup != "" {
			out.Backups = []string{backup}
		}
	}
	return out
}

func installFinding(err error) Finding {
	return Finding{
		ID:       "install.failed",
		Severity: SeverityBlocker,
		Title:    "无法安装内置的 weeco CLI 与技能源",
		Summary:  err.Error(),
		Detail:   "App 没有回退到示例数据。请确认 ~/.weeco 可写、磁盘空间足够，然后重新检测；详细原因见下方。",
		Actions: []Action{
			{Kind: ActionCopy, Label: "复制检查命令", Value: "weeco doctor --json", Hint: "查看 CLI 的诊断输出"},
			{Kind: ActionRecheck, Label: "重新检测"},
		},
	}
}

// --- model catalogs ------------------------------------------------------

type realModels struct{ opts RealOptions }

// Catalogs runs each Agent's own model command through the same login shell
// detection uses. A per-Agent failure is carried in the catalog, not returned
// as a service error, so one broken CLI does not hide the others.
func (m realModels) Catalogs(ctx context.Context) (ModelCatalog, error) {
	catalogs := desktop.DetectModelCatalogs(ctx, m.opts.desktopOptions()...)
	return fromRootModelCatalogs(catalogs), nil
}

func fromRootModelCatalogs(catalogs []desktop.AgentModelCatalog) ModelCatalog {
	out := ModelCatalog{Agents: make(map[string]AgentModelCatalog, len(catalogs))}
	for _, cat := range catalogs {
		models := make([]ModelOption, 0, len(cat.Models))
		for _, model := range cat.Models {
			models = append(models, ModelOption{
				Value:        model.Value,
				Label:        model.Label,
				Efforts:      append([]string(nil), model.Efforts...),
				EffortsKnown: model.EffortsKnown,
			})
		}
		out.Agents[cat.Agent] = AgentModelCatalog{
			Agent: cat.Agent, Source: cat.Source, Models: models,
			DefaultModel:        cat.DefaultModel,
			DefaultEfforts:      append([]string(nil), cat.DefaultEfforts...),
			DefaultEffortsKnown: cat.DefaultEffortsKnown,
			Error:               cat.Error, Warning: cat.Warning,
		}
	}
	return out
}

// --- configuration -------------------------------------------------------

type realConfig struct{}

func (realConfig) Load() (Config, string, error) {
	cfg, err := config.LoadGlobal()
	path := config.GlobalPath()
	if err != nil {
		return Config{}, path, err
	}
	return fromRootConfig(cfg), path, nil
}

func (realConfig) Save(cfg Config) error {
	cfg = cfg.Normalize()
	out := &config.Config{
		Levels: make(map[string][]config.Candidate, len(cfg.Levels)),
		Artist: config.Candidate{
			Agent: cfg.Artist.Agent, Model: cfg.Artist.Model, Effort: cfg.Artist.Effort,
		},
	}
	for level, candidates := range cfg.Levels {
		out.Levels[level] = make([]config.Candidate, 0, len(candidates))
		for _, c := range candidates {
			out.Levels[level] = append(out.Levels[level], config.Candidate{
				Agent: c.Agent, Model: c.Model, Effort: c.Effort,
			})
		}
	}
	return config.SaveGlobal(out)
}

func (realConfig) Defaults() Config { return fromRootConfig(config.Builtin()) }

func (realConfig) Validate(cfg Config) []Problem { return Validate(cfg) }

func fromRootConfig(cfg *config.Config) Config {
	out := Config{Levels: make(map[string][]Candidate, len(config.LevelNames))}
	if cfg == nil {
		return out
	}
	for _, level := range config.LevelNames {
		for _, c := range cfg.Levels[level] {
			out.Levels[level] = append(out.Levels[level], Candidate{
				Agent: c.Agent, Model: c.Model, Effort: c.Effort,
			})
		}
	}
	out.Artist = Candidate{
		Agent: cfg.Artist.Agent, Model: cfg.Artist.Model, Effort: cfg.Artist.Effort,
	}
	return out
}

// --- skill links ---------------------------------------------------------

type realSkills struct{}

// realIntegrations runs `herdr integration install` through the login shell
// when the Agent switch is turned on. The App never uninstalls one.
type realIntegrations struct{ opts RealOptions }

func (r realIntegrations) Install(ctx context.Context, agent string) error {
	return desktop.RunHerdrIntegration(ctx, "install", agent, r.opts.desktopOptions()...)
}

func (realSkills) Detect(agent string) (SkillStatus, error) {
	id, err := skills.ParseAgent(agent)
	if err != nil {
		return SkillStatus{}, err
	}
	status, err := skills.Detect(id)
	return mapSkillStatus(status), err
}

// Link never replaces an existing real directory or foreign link. The UI
// opens the conflict dialog and calls ReplaceConflict after the user agrees.
func (realSkills) Link(agent string) (SkillStatus, error) {
	id, err := skills.ParseAgent(agent)
	if err != nil {
		return SkillStatus{}, err
	}
	status, err := skills.LinkWithOptions(id, skills.LinkOptions{})
	return mapSkillStatus(status), err
}

func (realSkills) Unlink(agent string) (SkillStatus, error) {
	id, err := skills.ParseAgent(agent)
	if err != nil {
		return SkillStatus{}, err
	}
	status, err := skills.Unlink(id)
	return mapSkillStatus(status), err
}

func (realSkills) ReplaceConflict(agent string) (SkillStatus, error) {
	id, err := skills.ParseAgent(agent)
	if err != nil {
		return SkillStatus{}, err
	}
	status, err := skills.LinkWithOptions(id, skills.LinkOptions{Backup: true})
	return mapSkillStatus(status), err
}

func (realSkills) Reveal(agent string) error {
	id, err := skills.ParseAgent(agent)
	if err != nil {
		return err
	}
	return revealPath(skills.AgentSkillDir(id))
}

// Diff compares the files under the Agent's skill path with the canonical
// source. It reads the real directory a conflict or copy occupies; a link is
// resolved first. An unreadable tree is an error, not an empty diff.
func (realSkills) Diff(agent string) (SkillDiff, error) {
	id, err := skills.ParseAgent(agent)
	if err != nil {
		return SkillDiff{}, err
	}
	status, err := skills.Detect(id)
	if err != nil {
		return SkillDiff{}, err
	}
	local := status.Path
	if info, err := os.Lstat(local); err != nil {
		return SkillDiff{}, fmt.Errorf("读取 %s: %w", local, err)
	} else if info.Mode()&os.ModeSymlink != 0 {
		resolved, err := filepath.EvalSymlinks(local)
		if err != nil {
			return SkillDiff{}, fmt.Errorf("解析链接 %s: %w", local, err)
		}
		local = resolved
	}
	localFiles, err := readSkillFiles(local)
	if err != nil {
		return SkillDiff{}, fmt.Errorf("读取 %s: %w", local, err)
	}
	sourceFiles, err := readSkillFiles(skills.CanonicalSkillDir())
	if err != nil {
		return SkillDiff{}, fmt.Errorf("读取唯一技能源: %w", err)
	}
	names := make(map[string]bool, len(localFiles)+len(sourceFiles))
	for name := range localFiles {
		names[name] = true
	}
	for name := range sourceFiles {
		names[name] = true
	}
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)
	diff := SkillDiff{Entries: make([]SkillDiffEntry, 0, len(sorted))}
	for _, name := range sorted {
		localData, inLocal := localFiles[name]
		sourceData, inSource := sourceFiles[name]
		switch {
		case inLocal && inSource && bytes.Equal(localData, sourceData):
			diff.Entries = append(diff.Entries, SkillDiffEntry{Name: name, State: DiffSame})
		case inLocal && inSource:
			diff.Entries = append(diff.Entries, SkillDiffEntry{Name: name, State: DiffDifferent})
		case inLocal:
			diff.Entries = append(diff.Entries, SkillDiffEntry{Name: name, State: DiffOnlyLocal})
		default:
			diff.Entries = append(diff.Entries, SkillDiffEntry{Name: name, State: DiffOnlySource})
		}
	}
	return diff, nil
}

// readSkillFiles reads every regular file under dir, keyed by slash path.
func readSkillFiles(dir string) (map[string][]byte, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("不是目录: %s", dir)
	}
	files := map[string][]byte{}
	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == dir || entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}

// revealPath shows a path in the system's file manager, opening its parent
// when the path itself does not exist.
func revealPath(path string) error {
	if _, err := os.Stat(path); err != nil {
		path = filepath.Dir(path)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-R", path)
	case "windows":
		cmd = exec.Command("explorer", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	return nil
}
