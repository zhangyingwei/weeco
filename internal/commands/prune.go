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
		run, err := store.LoadRun(id)
		if err != nil {
			skipped++
			fmt.Fprintf(os.Stderr, "weeco: skip %s: unreadable run record\n", id)
			continue
		}
		if !run.Closed {
			kept++
			continue
		}
		size := dirSize(store.RunDir(id))
		if dryRun {
			fmt.Printf("would prune %s (%s)\n", id, humanSize(size))
		} else if err := os.RemoveAll(store.RunDir(id)); err != nil {
			skipped++
			fmt.Fprintf(os.Stderr, "weeco: skip %s: %v\n", id, err)
			continue
		} else {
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
