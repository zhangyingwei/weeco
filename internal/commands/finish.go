package commands

import (
	"fmt"
	"sort"
	"strings"
)

func cmdFinish(args []string) int {
	fs, err := runtimeFlags(args, nil, nil, 0)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco finish [--run ID]")
		return 0
	}
	ctx, err := currentRuntime()
	if err != nil {
		return fail(err)
	}
	run, alias, err := resolveRun(ctx, fs.value("run"))
	if err != nil {
		return fail(err)
	}
	if err := requireLead(alias); err != nil {
		return fail(err)
	}

	if !run.Closed {
		var unresolved []string
		for name, m := range run.Members {
			if m.State == "closed" {
				continue
			}
			if m.State != "submitted" || !acceptancePassed(m) {
				unresolved = append(unresolved, fmt.Sprintf("%s(%s)", name, m.State))
			}
		}
		sort.Strings(unresolved)
		if len(unresolved) > 0 {
			return fail(fmt.Errorf("cannot finish; members not accepted: %s", strings.Join(unresolved, ", ")))
		}

		names := make([]string, 0, len(run.Members))
		for name, m := range run.Members {
			if m.State != "closed" {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			m := run.Members[name]
			if m == nil || m.State != "submitted" || !acceptancePassed(m) {
				return fail(fmt.Errorf("member %s changed before finish; inspect it and retry", name))
			}
			closedNow, closeErr := closeMember(run.ID, name, false, "")
			if closeErr != nil {
				return fail(fmt.Errorf("finish incomplete; close %s: %w; retry finish", name, closeErr))
			}
			if closedNow {
				fmt.Printf("closed: %s\n", name)
			}
		}
	}

	closed, outcome, pending, finalizeErr := finalizeRun(run.ID)
	if finalizeErr != nil {
		return fail(fmt.Errorf("finish incomplete: %w; retry finish", finalizeErr))
	}
	if !closed {
		return fail(fmt.Errorf("finish incomplete; open members: %s; inspect them and retry", strings.Join(pending, ", ")))
	}
	printRunResult(outcome, run.Dir)
	return 0
}
