package commands

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"weeco/internal/store"
)

func cmdPrune(args []string) int {
	fs, err := parseFlags(args, nil)
	if err != nil {
		return fail(err)
	}
	if helpRequested(fs) {
		fmt.Println("usage: weeco prune [--dry-run]")
		return 0
	}
	if len(fs.positionals) > 0 {
		return fail(fmt.Errorf("prune takes no arguments"))
	}
	for name := range fs.bools {
		if name != "dry-run" && name != "help" {
			return fail(fmt.Errorf("unknown flag --%s", name))
		}
	}
	dryRun := fs.bool("dry-run")

	root := filepath.Join(store.Home(), "runs")
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("no run records")
			return 0
		}
		return fail(err)
	}

	var pruned, kept, skipped int
	var freed int64
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		if !store.ValidID(id) {
			// The runs directory also holds .locks for per-run locks.
			continue
		}
		// Load, Closed check and RemoveAll all happen under the run lock, so
		// close/status cannot change the record between the check and the
		// delete.
		state, size, removeErr := pruneRun(id, dryRun)
		switch state {
		case pruneUnreadable:
			skipped++
			fmt.Fprintf(os.Stderr, "weeco: skip %s: unreadable run record\n", id)
			continue
		case pruneOpen:
			kept++
			continue
		case pruneWould:
			fmt.Printf("would prune %s (%s)\n", id, humanSize(size))
		case pruneFailed:
			skipped++
			fmt.Fprintf(os.Stderr, "weeco: skip %s: %v\n", id, removeErr)
			continue
		case pruneDeleted:
			fmt.Printf("pruned %s (%s)\n", id, humanSize(size))
		}
		pruned++
		freed += size
	}

	verb := "pruned"
	if dryRun {
		verb = "would prune"
	}
	fmt.Printf("%s %s, %s; kept %s", verb, count(pruned, "run", "runs"), humanSize(freed), count(kept, "open run", "open runs"))
	if skipped > 0 {
		fmt.Printf("; skipped %d", skipped)
	}
	fmt.Println()
	return 0
}

type pruneState int

const (
	pruneUnreadable pruneState = iota
	pruneOpen
	pruneWould
	pruneDeleted
	pruneFailed
)

// pruneRun verifies the record and deletes it inside the per-run lock. A
// dry run only reads: it intentionally takes no lock, so it creates no
// runs/.locks entry and cannot change anything.
func pruneRun(id string, dryRun bool) (pruneState, int64, error) {
	if dryRun {
		run, err := store.LoadRun(id)
		if err != nil {
			return pruneUnreadable, 0, nil
		}
		if !run.Closed {
			return pruneOpen, 0, nil
		}
		return pruneWould, dirSize(store.RunDir(id)), nil
	}
	state := pruneUnreadable
	var size int64
	var removeErr error
	err := store.RunLock(id, func() error {
		run, err := store.LoadRun(id)
		if err != nil {
			state = pruneUnreadable
			return nil
		}
		if !run.Closed {
			state = pruneOpen
			return nil
		}
		size = dirSize(store.RunDir(id))
		if err := os.RemoveAll(store.RunDir(id)); err != nil {
			state, removeErr = pruneFailed, err
			return nil
		}
		state = pruneDeleted
		return nil
	})
	if err != nil {
		return pruneFailed, 0, err
	}
	if state == pruneDeleted {
		_ = store.RemoveRunLock(id)
	}
	return state, size, removeErr
}

func count(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

func dirSize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit && exp < 4 {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}
