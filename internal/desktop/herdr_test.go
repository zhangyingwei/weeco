package desktop

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

type fakeRunner func(name string, args []string) (Result, error)

func (f fakeRunner) Run(_ context.Context, name string, args []string, _ time.Duration) (Result, error) {
	return f(name, args)
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// herdrRunner answers the four Herdr probes from fixture text.
func herdrRunner(t *testing.T, status, integration, snapshot string) Runner {
	t.Helper()
	return fakeRunner(func(name string, args []string) (Result, error) {
		if name != "herdr" {
			return Result{}, errors.New("unexpected command: " + name)
		}
		switch strings.Join(args, " ") {
		case "--version":
			return Result{Stdout: "herdr 0.9.3\n"}, nil
		case "status --json":
			return Result{Stdout: status}, nil
		case "integration status":
			return Result{Stdout: integration}, nil
		case "api snapshot":
			return Result{Stdout: snapshot}, nil
		}
		return Result{Stderr: "unknown args", ExitCode: 2}, nil
	})
}

func findingByID(findings []Finding, id string) *Finding {
	for i := range findings {
		if findings[i].ID == id {
			return &findings[i]
		}
	}
	return nil
}

func hasSeverity(findings []Finding, severity Severity) bool {
	for _, finding := range findings {
		if finding.Severity == severity {
			return true
		}
	}
	return false
}

func TestDetectHerdrRunning(t *testing.T) {
	runner := herdrRunner(t,
		fixture(t, "herdr_status_running.json"),
		fixture(t, "herdr_integration_status.txt"),
		fixture(t, "herdr_snapshot_one.json"))
	report := DetectHerdr(context.Background(), WithRunner(runner))

	if !report.Installed || !report.ServerRunning || !report.Compatible {
		t.Fatalf("healthy status parsed wrong: %+v", report)
	}
	if report.Version != "0.9.3" || report.ServerVersion != "0.9.3" || report.Protocol != 22 {
		t.Fatalf("versions/protocol = %q / %q / %d", report.Version, report.ServerVersion, report.Protocol)
	}
	if report.Binary != "/Users/me/.local/bin/herdr" || report.Channel != "stable" {
		t.Fatalf("binary/channel = %q / %q", report.Binary, report.Channel)
	}
	if !report.SessionAvailable {
		t.Fatal("session with one agent not detected")
	}
	if got := report.Integrations["claude"].State; got != "current" {
		t.Fatalf("claude integration = %q", got)
	}
	if hasSeverity(report.Findings, SeverityBlocker) {
		t.Fatalf("healthy environment has a blocker: %+v", report.Findings)
	}
}

func TestDetectHerdrServerStopped(t *testing.T) {
	runner := herdrRunner(t,
		fixture(t, "herdr_status_stopped.json"),
		"claude: current (v10) (/tmp/hook.sh)\n",
		fixture(t, "herdr_snapshot_empty.json"))
	report := DetectHerdr(context.Background(), WithRunner(runner))

	if report.ServerRunning {
		t.Fatal("stopped server reported as running")
	}
	if report.Compatible {
		t.Fatal("stopped server reported as compatible")
	}
	if findingByID(report.Findings, "herdr.server.stopped") == nil {
		t.Fatalf("missing stopped finding: %+v", report.Findings)
	}
	if findingByID(report.Findings, "herdr.session.none") == nil {
		t.Fatalf("missing no-session info: %+v", report.Findings)
	}
}

func TestDetectHerdrProtocolIncompatible(t *testing.T) {
	runner := herdrRunner(t,
		fixture(t, "herdr_status_incompatible.json"),
		"claude: current (v10) (/tmp/hook.sh)\n",
		fixture(t, "herdr_snapshot_one.json"))
	report := DetectHerdr(context.Background(), WithRunner(runner))

	if report.Compatible {
		t.Fatal("incompatible server reported compatible")
	}
	if findingByID(report.Findings, "herdr.protocol.incompatible") == nil {
		t.Fatalf("missing protocol finding: %+v", report.Findings)
	}
	if findingByID(report.Findings, "herdr.restart_needed") == nil {
		t.Fatalf("missing restart finding: %+v", report.Findings)
	}
}

func TestDetectHerdrInvalidStatusIsWarningNotOK(t *testing.T) {
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		switch strings.Join(args, " ") {
		case "--version":
			return Result{Stdout: "herdr 0.9.3\n"}, nil
		case "status --json":
			return Result{Stdout: "{not json"}, nil
		case "integration status":
			return Result{Stdout: "claude: current (v10) (/tmp/hook.sh)\n"}, nil
		case "api snapshot":
			return Result{Stdout: fixture(t, "herdr_snapshot_one.json")}, nil
		}
		return Result{}, nil
	})
	report := DetectHerdr(context.Background(), WithRunner(runner))
	if report.ServerRunning || report.Compatible {
		t.Fatalf("unparsed status must stay unknown: %+v", report)
	}
	if findingByID(report.Findings, "herdr.status.invalid") == nil {
		t.Fatalf("missing invalid-status warning: %+v", report.Findings)
	}
	if !hasSeverity(report.Findings, SeverityWarning) {
		t.Fatal("parse failure produced no warning")
	}
}

func TestDetectHerdrNotInstalled(t *testing.T) {
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		return Result{}, errors.New("command not found: herdr")
	})
	report := DetectHerdr(context.Background(), WithRunner(runner))
	if report.Installed {
		t.Fatal("missing herdr reported installed")
	}
	finding := findingByID(report.Findings, "herdr.not_installed")
	if finding == nil || finding.Severity != SeverityBlocker {
		t.Fatalf("missing blocker: %+v", report.Findings)
	}
	if len(finding.Actions) == 0 || finding.Actions[0].Kind != "copy" {
		t.Fatalf("install finding has no copy action: %+v", finding.Actions)
	}
	if !strings.Contains(finding.Detail, "GUI PATH 与登录 shell 均未找到") {
		t.Fatalf("detail does not name both probes: %q", finding.Detail)
	}
	if len(finding.Evidence) == 0 || !strings.Contains(finding.Evidence[0], "GUI PATH") {
		t.Fatalf("evidence lacks the GUI probe: %+v", finding.Evidence)
	}
}

func TestDetectHerdrUsesLoginShellAbsolutePath(t *testing.T) {
	const abs = "/Users/x/.local/bin/herdr"
	var calls []string
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		key := name + " " + strings.Join(args, " ")
		calls = append(calls, key)
		switch {
		case name == "/fake/zsh" && strings.Join(args, " ") == "-l -i -c command -v herdr":
			// The GUI PATH only has /usr/bin:/bin; the login shell knows the
			// user's install, after some profile noise.
			return Result{Stdout: "profile noise\n" + abs + "\n"}, nil
		case name == abs:
			switch strings.Join(args, " ") {
			case "--version":
				return Result{Stdout: "herdr 0.9.3\n"}, nil
			case "status --json":
				return Result{Stdout: fixture(t, "herdr_status_running.json")}, nil
			case "integration status":
				return Result{Stdout: "claude: current (v10) (/tmp/h)\n"}, nil
			case "api snapshot":
				return Result{Stdout: fixture(t, "herdr_snapshot_one.json")}, nil
			}
		case name == "herdr":
			return Result{}, errors.New("command not found: herdr")
		}
		return Result{}, errors.New("unexpected command: " + key)
	})

	report := DetectHerdr(context.Background(), WithRunner(runner), WithShell("/fake/zsh"))
	if !report.Installed || report.Binary != abs {
		t.Fatalf("login-shell install not detected: %+v", report)
	}
	if report.Version != "0.9.3" || !report.ServerRunning {
		t.Fatalf("probes did not run through the absolute path: %+v", report)
	}
	usedAbs := 0
	for _, call := range calls {
		if strings.HasPrefix(call, abs+" ") {
			usedAbs++
		}
		if strings.HasPrefix(call, "herdr ") {
			t.Fatalf("GUI PATH herdr used after resolution: %s", call)
		}
	}
	if usedAbs != 4 {
		t.Fatalf("absolute path used %d times, want 4: %v", usedAbs, calls)
	}
}

func TestDetectHerdrIntegrationParseFailure(t *testing.T) {
	runner := herdrRunner(t,
		fixture(t, "herdr_status_running.json"),
		"this line has no colon\n",
		fixture(t, "herdr_snapshot_one.json"))
	report := DetectHerdr(context.Background(), WithRunner(runner))
	finding := findingByID(report.Findings, "herdr.integration.unparsed")
	if finding == nil || finding.Severity != SeverityWarning {
		t.Fatalf("parse failure not reported: %+v", report.Findings)
	}
	if got := report.Integrations["claude"].State; got != "" {
		t.Fatalf("unparsed integration invented state %q", got)
	}
}

func TestDetectHerdrIntegrationOutdatedAndMissing(t *testing.T) {
	runner := herdrRunner(t,
		fixture(t, "herdr_status_running.json"),
		fixture(t, "herdr_integration_status.txt"),
		fixture(t, "herdr_snapshot_one.json"))
	report := DetectHerdr(context.Background(), WithRunner(runner))

	codex := findingByID(report.Findings, "herdr.integration.codex")
	if codex == nil || codex.Severity != SeverityWarning {
		t.Fatalf("outdated codex integration not warned: %+v", report.Findings)
	}
	if codex.Actions[0].Value != "herdr integration install codex" {
		t.Fatalf("wrong repair command: %+v", codex.Actions)
	}
	pi := findingByID(report.Findings, "herdr.integration.pi")
	if pi == nil || pi.Actions[0].Value != "herdr integration install pi" {
		t.Fatalf("not_installed pi integration not reported: %+v", report.Findings)
	}
	if got := report.Integrations["omp"].State; got != "unknown" {
		t.Fatalf("unrecognized integration state = %q, want unknown", got)
	}
}

func TestParseIntegrationStatusFixture(t *testing.T) {
	statuses, err := ParseIntegrationStatus(fixture(t, "herdr_integration_status.txt"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, state, version, path string
	}{
		{"claude", "current", "10", "/Users/me/.claude/hooks/herdr-agent-state.sh"},
		{"codex", "outdated", "7", "/Users/me/.codex/herdr-agent-state.sh"},
		{"pi", "not_installed", "", "/Users/me/.pi/agent/extensions/herdr-agent-state.ts"},
		{"omp", "unknown", "", "/Users/me/.omp/agent/extensions/herdr-omp-agent-state.ts"},
		{"letta (experimental)", "current", "1", "/Users/me/.letta/hooks/herdr-agent-session.sh"},
	}
	for _, tc := range cases {
		got, ok := statuses[tc.name]
		if !ok {
			t.Fatalf("%s not parsed: %+v", tc.name, statuses)
		}
		if got.State != tc.state || got.Version != tc.version || got.Path != tc.path {
			t.Fatalf("%s = %+v, want %+v", tc.name, got, tc)
		}
	}
}

func TestParseIntegrationStatusRejectsGarbageButKeepsValidLines(t *testing.T) {
	statuses, err := ParseIntegrationStatus("claude: current (v10) (/tmp/h)\nnoise\n")
	if err == nil || !strings.Contains(err.Error(), "unrecognized") {
		t.Fatalf("expected partial-parse error, got %v", err)
	}
	if statuses["claude"].State != "current" {
		t.Fatalf("valid line dropped: %+v", statuses)
	}
	if _, err := ParseIntegrationStatus("noise\nmore noise\n"); err == nil {
		t.Fatal("fully unparsed output accepted")
	}
}

func TestDetectHerdrSnapshotFailureIsWarning(t *testing.T) {
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		switch strings.Join(args, " ") {
		case "--version":
			return Result{Stdout: "herdr 0.9.3\n"}, nil
		case "status --json":
			return Result{Stdout: fixture(t, "herdr_status_running.json")}, nil
		case "integration status":
			return Result{Stdout: "claude: current (v10) (/tmp/h)\n"}, nil
		case "api snapshot":
			return Result{Stdout: `{"result":{}}`}, nil
		}
		return Result{}, nil
	})
	report := DetectHerdr(context.Background(), WithRunner(runner))
	if report.SessionAvailable {
		t.Fatal("malformed snapshot claimed sessions")
	}
	if findingByID(report.Findings, "herdr.snapshot.invalid") == nil {
		t.Fatalf("missing snapshot warning: %+v", report.Findings)
	}
}

func TestCountSnapshotAgents(t *testing.T) {
	count, err := CountSnapshotAgents(fixture(t, "herdr_snapshot_one.json"))
	if err != nil || count != 1 {
		t.Fatalf("count = %d, %v", count, err)
	}
	if _, err := CountSnapshotAgents(`{"result":{"snapshot":{"agents":[]}}}`); err != nil {
		t.Fatalf("empty snapshot is valid: %v", err)
	}
	if _, err := CountSnapshotAgents(`{"error":{"message":"boom"}}`); err == nil {
		t.Fatal("error payload accepted")
	}
}

func TestVersionComparison(t *testing.T) {
	cases := []struct {
		a, b string
		less bool
		ok   bool
	}{
		{"0.9.0", "0.9.0", false, true},
		{"0.9.3", "0.9.0", false, true},
		{"0.8.9", "0.9.0", true, true},
		{"1.0", "0.9.0", false, true},
		{"dev", "0.9.0", false, false},
	}
	for _, tc := range cases {
		less, ok := versionLess(tc.a, tc.b)
		if less != tc.less || ok != tc.ok {
			t.Fatalf("versionLess(%q,%q) = %v,%v want %v,%v", tc.a, tc.b, less, ok, tc.less, tc.ok)
		}
	}
}

func TestDetectHerdrOldVersionBlocksEvenWhenStatusFails(t *testing.T) {
	runner := fakeRunner(func(name string, args []string) (Result, error) {
		switch strings.Join(args, " ") {
		case "--version":
			return Result{Stdout: "herdr 0.8.1\n"}, nil
		case "status --json":
			return Result{Stderr: "connection refused", ExitCode: 1}, nil
		case "integration status":
			return Result{Stdout: "claude: current (v10) (/tmp/h)\n"}, nil
		case "api snapshot":
			return Result{Stdout: fixture(t, "herdr_snapshot_empty.json")}, nil
		}
		return Result{}, nil
	})
	report := DetectHerdr(context.Background(), WithRunner(runner))
	finding := findingByID(report.Findings, "herdr.version.unsupported")
	if finding == nil || finding.Severity != SeverityBlocker {
		t.Fatalf("old version not blocked when status failed: %+v", report.Findings)
	}
}

func TestDetectHerdrMinimumVersion(t *testing.T) {
	runnerFor := func(version string) Runner {
		return fakeRunner(func(name string, args []string) (Result, error) {
			switch strings.Join(args, " ") {
			case "--version":
				return Result{Stdout: "herdr " + version + "\n"}, nil
			case "status --json":
				return Result{Stdout: fixture(t, "herdr_status_running.json")}, nil
			case "integration status":
				return Result{Stdout: "claude: current (v10) (/tmp/h)\n"}, nil
			case "api snapshot":
				return Result{Stdout: fixture(t, "herdr_snapshot_one.json")}, nil
			}
			return Result{}, nil
		})
	}
	if MinHerdrVersion != "0.9.3" {
		t.Fatalf("MinHerdrVersion = %q, want the verified 0.9.3", MinHerdrVersion)
	}

	below := DetectHerdr(context.Background(), WithRunner(runnerFor("0.9.2")))
	finding := findingByID(below.Findings, "herdr.version.unsupported")
	if finding == nil || finding.Severity != SeverityBlocker {
		t.Fatalf("0.9.2 not blocked: %+v", below.Findings)
	}

	at := DetectHerdr(context.Background(), WithRunner(runnerFor("0.9.3")))
	if findingByID(at.Findings, "herdr.version.unsupported") != nil || findingByID(at.Findings, "herdr.version.unverified") != nil {
		t.Fatalf("0.9.3 produced a version finding: %+v", at.Findings)
	}
}

func TestEvidenceTruncatesUTF8ByRunes(t *testing.T) {
	// 200 CJK runes = 600 bytes (>400 bytes, <=400 runes): must not truncate.
	shortCJK := strings.Repeat("中", 200)
	if got := evidence("cmd", shortCJK, ""); got != "cmd: "+shortCJK || !utf8.ValidString(got) {
		t.Fatalf("short CJK evidence unexpectedly altered or invalid: len=%d valid=%v", len(got), utf8.ValidString(got))
	}

	// 450 CJK runes: must truncate to 400 runes + ellipsis without splitting UTF-8.
	longCJK := strings.Repeat("中", 450)
	got := evidence("cmd", longCJK, "")
	if !utf8.ValidString(got) {
		t.Fatalf("truncated CJK evidence produced invalid UTF-8: %q", got)
	}
	want := "cmd: " + strings.Repeat("中", 400) + "…"
	if got != want {
		t.Fatalf("truncated CJK evidence runes = %d, want %d", utf8.RuneCountInString(got), utf8.RuneCountInString(want))
	}
}
