package desktop

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"

	"weeco/internal/skills"
)

// Result is the captured result of one external command.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	TimedOut bool
}

// Runner runs an external command. Tests inject a fake to avoid calling the
// real Herdr or Agent CLIs.
type Runner interface {
	Run(ctx context.Context, name string, args []string, timeout time.Duration) (Result, error)
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args []string, timeout time.Duration) (Result, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if err == nil {
		return result, nil
	}
	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}
	return result, err
}

// Options tune detection. Zero values use the real environment.
type Options struct {
	Runner       Runner
	Home         string   // overrides ~ for the global config path
	Shell        string   // explicit interactive login shell
	Shells       []string // fallback shells, mainly for tests
	WeecoVersion string
	Now          func() time.Time
	// Skills overrides the skills detector. Nil uses internal/skills.DetectAll.
	Skills func() ([]skills.Status, error)
}

// Option mutates Options.
type Option func(*Options)

// WithRunner injects a command runner (tests).
func WithRunner(r Runner) Option { return func(o *Options) { o.Runner = r } }

// WithHome overrides the home directory used to locate the global config.
func WithHome(home string) Option { return func(o *Options) { o.Home = home } }

// WithShell forces one interactive login shell for Agent and Herdr probing.
func WithShell(shell string) Option { return func(o *Options) { o.Shell = shell } }

// WithShells overrides the fallback shell list used when $SHELL is unset.
func WithShells(shells []string) Option { return func(o *Options) { o.Shells = shells } }

// WithWeecoVersion records the running CLI version in the report.
func WithWeecoVersion(version string) Option { return func(o *Options) { o.WeecoVersion = version } }

// WithSkills overrides the skills detector owned by internal/skills.
func WithSkills(f func() ([]skills.Status, error)) Option { return func(o *Options) { o.Skills = f } }

func resolveOptions(opts []Option) *Options {
	o := &Options{Now: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
	if o.Runner == nil {
		o.Runner = execRunner{}
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return o
}
