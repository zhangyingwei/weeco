package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"weeco/internal/skills"
)

// fakeShell ignores -l and executes the command with the PATH inherited from
// the test, so fake Agent scripts are found without touching real profiles.
func fakeShell(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "login-shell")
	script := "#!/bin/sh\nwhile [ $# -gt 1 ]; do\n  case \"$1\" in\n    -c) shift; break ;;\n    *) shift ;;\n  esac\ndone\ncommand=\"$1\"; shift\nexec /bin/sh -c \"$command\" \"$@\"\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func fakeAgent(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestDetectAgentsFakeScripts(t *testing.T) {
	shell := fakeShell(t)
	bin := t.TempDir()
	fakeAgent(t, bin, "claude", `echo "9.9.9 (Claude Code)"`)
	fakeAgent(t, bin, "codex", `echo "codex-cli 0.1.2"`)
	fakeAgent(t, bin, "pi", `echo "1.2.3"; exit 3`)
	t.Setenv("PATH", bin+":/usr/bin:/bin")

	agents := DetectAgents(context.Background(), WithShell(shell))
	byID := map[string]AgentReport{}
	for _, agent := range agents {
		byID[agent.ID] = agent
	}

	if got := byID["claude"]; !got.Installed || got.Version != "9.9.9" || got.Binary != filepath.Join(bin, "claude") {
		t.Fatalf("claude = %+v", got)
	}
	if got := byID["codex"]; !got.Installed || got.Version != "0.1.2" {
		t.Fatalf("codex = %+v", got)
	}
	if got := byID["pi"]; !got.Installed || got.Version != "1.2.3" {
		t.Fatalf("pi with failing version command = %+v", got)
	}
	if got := byID["omp"]; got.Installed {
		t.Fatalf("missing omp reported installed: %+v", got)
	}
	for _, agent := range agents {
		if agent.Login != "unknown" {
			t.Fatalf("%s login guessed as %q", agent.ID, agent.Login)
		}
		if !agent.Supported {
			t.Fatalf("%s not supported", agent.ID)
		}
	}
	if got := byID["omp"].Findings; len(got) == 0 || got[0].ID != "agent.omp.missing" {
		t.Fatalf("omp findings = %+v", got)
	}
	if got := byID["pi"].Findings; len(got) == 0 || got[0].ID != "agent.pi.probe_failed" {
		t.Fatalf("pi findings = %+v", got)
	}
}

func TestDetectAgentsParseFailureIsWarning(t *testing.T) {
	shell := fakeShell(t)
	bin := t.TempDir()
	fakeAgent(t, bin, "claude", `echo "no version here"`)
	t.Setenv("PATH", bin+":/usr/bin:/bin")

	agents := DetectAgents(context.Background(), WithShell(shell))
	claude := agents[0]
	if !claude.Installed {
		t.Fatalf("claude not detected: %+v", claude)
	}
	if claude.Version != "" {
		t.Fatalf("version invented: %q", claude.Version)
	}
	if findingByID(claude.Findings, "agent.claude.version_unverified") == nil {
		t.Fatalf("unparsed version not warned: %+v", claude.Findings)
	}
}

func TestLastPathLine(t *testing.T) {
	if got := lastPathLine("banner text\n/usr/bin/claude\n"); got != "/usr/bin/claude" {
		t.Fatalf("lastPathLine = %q", got)
	}
	if got := lastPathLine("/first/tool\nsome warning\n/second/tool\n"); got != "/second/tool" {
		t.Fatalf("lastPathLine must take the last path line, got %q", got)
	}
	if got := lastPathLine("codex-cli 0.169.0\n"); got != "" {
		t.Fatalf("version text treated as a path: %q", got)
	}
}

func TestDetectAgentSetAttachesSkillStatus(t *testing.T) {
	shell := fakeShell(t)
	bin := t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")

	set := DetectAgentSet(context.Background(),
		WithShell(shell),
		WithSkills(func() ([]skills.Status, error) {
			return []skills.Status{{Agent: skills.AgentClaude, State: skills.StateLinked, Path: "/tmp/weeco"}}, nil
		}))
	if len(set.Agents) != 4 || len(set.Skills) != 1 {
		t.Fatalf("agents/skills = %d/%d", len(set.Agents), len(set.Skills))
	}
	if set.Agents[0].Skill.State != skills.StateLinked {
		t.Fatalf("claude skill = %+v", set.Agents[0].Skill)
	}
	if set.Agents[1].Skill.State != "unknown" {
		t.Fatalf("codex skill = %+v", set.Agents[1].Skill)
	}
}

func TestDetectAgentsReadsInteractiveShellConfig(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("zsh interactive config test is Unix-only")
	}
	if _, err := os.Stat("/bin/zsh"); err != nil {
		t.Skip("/bin/zsh not available")
	}
	home := t.TempDir()
	bin := t.TempDir()
	fakeAgent(t, bin, "codex", `echo "codex-cli 7.7.7"`)
	zshrc := "export PATH=\"" + bin + ":$PATH\"\n"
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte(zshrc), 0o600); err != nil {
		t.Fatal(err)
	}
	// The fake bin is only added by ~/.zshrc, so a non-interactive shell cannot
	// find codex.
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/zsh")
	t.Setenv("PATH", "/usr/bin:/bin")

	agents := DetectAgents(context.Background())
	var codex AgentReport
	for _, agent := range agents {
		if agent.ID == "codex" {
			codex = agent
		}
	}
	if !codex.Installed || codex.Version != "7.7.7" {
		t.Fatalf("codex from ~/.zshrc = %+v", codex)
	}
}

func TestDetectAgentsWithoutShellUsesFallbackCandidates(t *testing.T) {
	shell := fakeShell(t)
	bin := t.TempDir()
	fakeAgent(t, bin, "claude", `echo "8.8.8 (Claude Code)"`)
	t.Setenv("SHELL", "")
	t.Setenv("PATH", bin+":/usr/bin:/bin")

	agents := DetectAgents(context.Background(), WithShells([]string{shell}))
	if claude := agents[0]; !claude.Installed || claude.Version != "8.8.8" {
		t.Fatalf("claude without $SHELL = %+v", claude)
	}
}

func TestShellCandidatesFallbackOrder(t *testing.T) {
	t.Setenv("SHELL", "")
	got := (&Options{}).shellCandidates()
	want := []string{"/bin/zsh", "/bin/bash", "/bin/sh"}
	if !slicesEqual(got, want) {
		t.Fatalf("fallback shells = %v, want %v", got, want)
	}
	got = (&Options{Shell: "/custom/zsh"}).shellCandidates()
	if !slicesEqual(got, []string{"/custom/zsh"}) {
		t.Fatalf("explicit shell = %v", got)
	}
}

func TestWindowsCommand(t *testing.T) {
	cases := []struct {
		path string
		name string
		args []string
	}{
		{`C:\tools\codex.cmd`, "cmd", []string{"/c", `C:\tools\codex.cmd`, "--version"}},
		{`C:\tools\pi.BAT`, "cmd", []string{"/c", `C:\tools\pi.BAT`, "--version"}},
		{`C:\tools\herdr.exe`, `C:\tools\herdr.exe`, []string{"--version"}},
	}
	for _, tc := range cases {
		name, args := windowsCommand(tc.path, "--version")
		if name != tc.name || !slicesEqual(args, tc.args) {
			t.Fatalf("windowsCommand(%q) = %q %v, want %q %v", tc.path, name, args, tc.name, tc.args)
		}
	}
}

func slicesEqual(a, b []string) bool {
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

func TestStripControlSequences(t *testing.T) {
	cases := []struct{ in, want string }{
		{"\x1b]1337;RemoteHost=@192.168.2.154\x07/usr/bin/codex", "/usr/bin/codex"},
		{"\x1b]1337;CurrentDir=/Users/x\x1b\\/usr/bin/pi", "/usr/bin/pi"},
		{"\x1b[32m/usr/bin/omp\x1b[0m", "/usr/bin/omp"},
		{"plain /usr/bin/claude", "plain /usr/bin/claude"},
	}
	for _, tc := range cases {
		if got := stripControlSequences(tc.in); got != tc.want {
			t.Fatalf("stripControlSequences(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDetectAgentsParsesOSCPrefixedPaths(t *testing.T) {
	// Real zsh shell integration prints OSC 1337 before command -v output,
	// with no newline between the sequence and the path.
	const osc = "\x1b]1337;RemoteHost=@192.168.2.154\x07\x1b]1337;CurrentDir=/Users/x\x07"
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		if name == "/fake/zsh" {
			if strings.HasPrefix(args[3], "command -v ") {
				bin := strings.TrimPrefix(args[3], "command -v ")
				return Result{Stdout: osc + "/opt/tools/" + bin + "\n"}, nil
			}
			return Result{Stdout: osc + "0.1.0\n"}, nil
		}
		if strings.HasPrefix(name, "/opt/tools/") {
			return Result{Stdout: "0.1.0\n"}, nil
		}
		return Result{}, errors.New("unexpected command: " + name)
	})
	agents := DetectAgents(context.Background(), WithRunner(runner), WithShell("/fake/zsh"))
	for _, agent := range agents {
		if !agent.Installed || agent.Binary != "/opt/tools/"+agent.ID || agent.Version != "0.1.0" {
			t.Fatalf("%s with OSC-prefixed output = %+v", agent.ID, agent)
		}
	}
}

func TestResolveCommandPathFromOSCOutput(t *testing.T) {
	const raw = "\x1b]1337;RemoteHost=@h\x07\x1b]1337;CurrentDir=/Users/x\x07/Users/x/.nvm/versions/node/v24.3.0/bin/codex\n"
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		if name == "/fake/zsh" {
			return Result{Stdout: raw}, nil
		}
		return Result{}, errors.New("unexpected")
	})
	o := resolveOptions([]Option{WithRunner(runner), WithShell("/fake/zsh")})
	path, _, _, err := resolveCommandPath(context.Background(), o, "codex", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if path != "/Users/x/.nvm/versions/node/v24.3.0/bin/codex" {
		t.Fatalf("path = %q", path)
	}
}
