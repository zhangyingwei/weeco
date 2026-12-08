package desktop

import (
	"context"
	"os"
	"runtime"
	"strings"
	"time"
)

// shellCandidates returns the shells used to read the user's interactive PATH.
// An explicit Shell wins; otherwise $SHELL, then common platform shells. Tests
// can override the fallback list with WithShells.
func (o *Options) shellCandidates() []string {
	if runtime.GOOS == "windows" {
		return nil
	}
	if o.Shell != "" {
		return []string{o.Shell}
	}
	if len(o.Shells) > 0 {
		return append([]string(nil), o.Shells...)
	}
	var shells []string
	if shell := os.Getenv("SHELL"); shell != "" {
		shells = append(shells, shell)
	}
	for _, candidate := range []string{"/bin/zsh", "/bin/bash", "/bin/sh"} {
		if !containsString(shells, candidate) {
			shells = append(shells, candidate)
		}
	}
	return shells
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// resolveCommandPath locates an executable the way a terminal would: through
// an interactive login shell on Unix, or `where` on Windows. GUI processes
// routinely have a PATH without the user's shell additions, so this is the
// only trustworthy source.
//
// An empty path with a nil error means every shell ran and none found the
// command. A non-nil error means no shell could be executed at all.
func resolveCommandPath(ctx context.Context, o *Options, bin string, timeout time.Duration) (path string, shell string, res Result, err error) {
	if runtime.GOOS == "windows" {
		which, err := o.Runner.Run(ctx, "cmd", []string{"/c", "where", bin}, timeout)
		if err != nil {
			return "", "", which, err
		}
		if which.TimedOut || which.ExitCode != 0 {
			return "", "", which, nil
		}
		return firstPathLine(stripControlSequences(which.Stdout)), "", which, nil
	}
	var last Result
	var lastErr error
	tried := false
	for _, shell := range o.shellCandidates() {
		res, err := o.Runner.Run(ctx, shell, []string{"-l", "-i", "-c", "command -v " + bin}, timeout)
		if err != nil {
			last, lastErr = res, err
			continue
		}
		tried = true
		last = res
		if res.TimedOut {
			continue
		}
		if res.ExitCode == 0 {
			if path := lastPathLine(stripControlSequences(res.Stdout)); path != "" {
				return path, shell, res, nil
			}
		}
	}
	if !tried && lastErr != nil {
		return "", "", last, lastErr
	}
	return "", "", last, nil
}

// stripControlSequences removes ANSI/OSC control sequences. Interactive zsh
// with shell integration prepends OSC 1337 (RemoteHost/CurrentDir) to stdout,
// which otherwise glues escape bytes onto the resolved path.
func stripControlSequences(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != 0x1b {
			b.WriteByte(s[i])
			i++
			continue
		}
		if i+1 >= len(s) {
			break
		}
		switch s[i+1] {
		case ']': // OSC ... BEL or ST
			j := i + 2
			for j < len(s) {
				if s[j] == 0x07 {
					j++
					break
				}
				if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
					j += 2
					break
				}
				j++
			}
			i = j
		case '[': // CSI ... final byte 0x40-0x7e
			j := i + 2
			for j < len(s) {
				if s[j] >= 0x40 && s[j] <= 0x7e {
					j++
					break
				}
				j++
			}
			i = j
		default: // two-byte escape
			i += 2
		}
	}
	return b.String()
}

// lastPathLine returns the last non-empty line that looks like an executable
// path. Interactive shells may print banners, aliases or prompts first.
func lastPathLine(stdout string) string {
	lines := strings.Split(stdout, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if looksLikePath(line) {
			return line
		}
	}
	return ""
}

func firstPathLine(stdout string) string {
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if looksLikePath(line) {
			return line
		}
	}
	return ""
}

// windowsCommand runs .cmd/.bat through cmd.exe; exec.Command cannot execute
// batch files directly.
func windowsCommand(path string, args ...string) (string, []string) {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".cmd") || strings.HasSuffix(lower, ".bat") {
		return "cmd", append([]string{"/c", path}, args...)
	}
	return path, args
}
