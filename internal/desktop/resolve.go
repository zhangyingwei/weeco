package desktop

import (
	"context"
	"os"
	"path/filepath"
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
// an interactive login shell on Unix, or a PATH search on Windows. GUI
// processes routinely have a PATH without the user's shell additions, so this
// is the only trustworthy source. The Windows search deliberately does not
// run `where`: npm's extensionless shim is a POSIX script, `where` lists it
// before its .cmd counterpart, and the console code page can mangle paths.
//
// An empty path with a nil error means every shell ran and none found the
// command. A non-nil error means no shell could be executed at all.
func resolveCommandPath(ctx context.Context, o *Options, bin string, timeout time.Duration) (path string, shell string, res Result, err error) {
	if runtime.GOOS == "windows" {
		// Do not parse `where` output: npm's extensionless `codex` shim is a
		// POSIX script, `where` lists it before `codex.cmd`, and the console
		// code page mangles non-ASCII user paths. Searching PATH here picks
		// the runnable Windows entry and keeps Unicode intact.
		return findWindowsExecutable(bin, os.Getenv("PATH"), os.Getenv("PATHEXT")), "", Result{}, nil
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

// windowsExecutableExtensions are the Windows program extensions the App can
// start directly or through cmd.exe.
var windowsExecutableExtensions = []string{".exe", ".cmd", ".bat", ".com"}

// findWindowsExecutable searches PATH for a program Windows can start. PATH
// order wins, as in CreateProcess; inside one directory a Windows entry
// (.exe/.cmd/.bat/.com) wins over an extensionless one. npm ships both:
// `codex` is a POSIX shell script for Git Bash and `codex.cmd` is the Windows
// shim. `where` lists the script first, and exec cannot start it.
//
// PATHEXT is honoured after the common entries. The bare name is the last
// resort, since a native binary without an extension is rare.
func findWindowsExecutable(bin, pathEnv, pathExt string) string {
	bin = strings.TrimSpace(bin)
	if bin == "" {
		return ""
	}
	if strings.ContainsAny(bin, `\/`) || filepath.VolumeName(bin) != "" {
		if info, err := os.Stat(bin); err == nil && !info.IsDir() {
			return bin
		}
		return ""
	}
	var names []string
	explicitExt := filepath.Ext(bin) != ""
	if explicitExt {
		names = []string{bin}
	} else {
		seen := map[string]bool{}
		add := func(ext string) {
			ext = strings.ToLower(strings.TrimSpace(ext))
			if ext == "" {
				return
			}
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			if seen[ext] {
				return
			}
			seen[ext] = true
			names = append(names, bin+ext)
		}
		for _, ext := range windowsExecutableExtensions {
			add(ext)
		}
		for _, ext := range strings.Split(pathExt, ";") {
			add(ext)
		}
	}
	dirs := strings.Split(pathEnv, ";")
	for _, dir := range dirs {
		dir = strings.TrimSpace(strings.Trim(dir, `"`))
		if dir == "" {
			continue
		}
		for _, name := range names {
			path := filepath.Join(dir, name)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path
			}
		}
	}
	if explicitExt {
		return ""
	}
	// Only after every directory failed to provide a Windows entry, accept a
	// bare name. For npm that would be the POSIX script, not a runnable shim.
	for _, dir := range dirs {
		dir = strings.TrimSpace(strings.Trim(dir, `"`))
		if dir == "" {
			continue
		}
		path := filepath.Join(dir, bin)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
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
