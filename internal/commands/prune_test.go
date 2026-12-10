package commands

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"weeco/internal/store"
)

func writeRunRecord(t *testing.T, run *store.Run) string {
	t.Helper()
	if err := store.SaveRun(run); err != nil {
		t.Fatalf("save run %s: %v", run.ID, err)
	}
	dir := store.RunDir(run.ID)
	if err := os.MkdirAll(filepath.Join(dir, "members", "coder"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "members", "coder", "report.md"), []byte("done"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestPruneDeletesOnlyClosedRuns(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	closed := writeRunRecord(t, &store.Run{ID: "r-closed", LeadPane: "w1:p1", Members: map[string]*store.Member{}, Closed: true})
	open := writeRunRecord(t, &store.Run{ID: "r-open", LeadPane: "w1:p1", Members: map[string]*store.Member{}, Closed: false})
	broken := filepath.Join(store.Home(), "runs", "r-broken")
	if err := os.MkdirAll(broken, 0o700); err != nil {
		t.Fatal(err)
	}

	if code := Run([]string{"prune", "--dry-run"}); code != 0 {
		t.Fatalf("prune --dry-run exit code = %d", code)
	}
	if _, err := os.Stat(closed); err != nil {
		t.Fatalf("dry-run must keep closed run: %v", err)
	}

	if code := Run([]string{"prune"}); code != 0 {
		t.Fatalf("prune exit code = %d", code)
	}
	if _, err := os.Stat(closed); !os.IsNotExist(err) {
		t.Fatalf("closed run was not removed: %v", err)
	}
	for _, dir := range []string{open, broken} {
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("prune removed %s: %v", dir, err)
		}
	}
}

func TestPruneRejectsUnknownFlags(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	closed := writeRunRecord(t, &store.Run{ID: "r-closed", LeadPane: "w1:p1", Members: map[string]*store.Member{}, Closed: true})

	if code := Run([]string{"prune", "--dryrun"}); code == 0 {
		t.Fatal("prune accepted unknown flag --dryrun")
	}
	if _, err := os.Stat(closed); err != nil {
		t.Fatalf("prune deleted a run after rejecting its flags: %v", err)
	}
}

func TestPruneWithoutRuns(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	if code := Run([]string{"prune"}); code != 0 {
		t.Fatalf("prune on empty home exit code = %d", code)
	}
}

func TestPruneWaitsForRunLock(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	closed := writeRunRecord(t, &store.Run{ID: "r-closed", LeadPane: "w1:p1", Members: map[string]*store.Member{}, Closed: true})
	acquired := make(chan struct{})
	release := make(chan struct{})
	go func() {
		_ = store.RunLock("r-closed", func() error {
			close(acquired)
			<-release
			return nil
		})
	}()
	<-acquired

	done := make(chan int, 1)
	go func() { done <- Run([]string{"prune"}) }()
	select {
	case <-done:
		t.Fatal("prune deleted a run whose lock was held")
	case <-time.After(150 * time.Millisecond):
	}
	close(release)
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("prune exit code = %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("prune did not finish after the lock was released")
	}
	if _, err := os.Stat(closed); !os.IsNotExist(err) {
		t.Fatalf("closed run was not removed after the lock was released: %v", err)
	}
}
