package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRunRoundTripAndLockedUpdates(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	id, err := NewID("r-")
	if err != nil {
		t.Fatal(err)
	}
	run := &Run{ID: id, LeadPane: "w1:p1", Members: map[string]*Member{"writer": {Name: "writer", Turn: 1}}}
	if err := SaveRun(run); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := RuntimeLock(func() error {
				r, e := LoadRun(id)
				if e != nil {
					return e
				}
				r.Members["writer"].Revision++
				return SaveRun(r)
			}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, err := LoadRun(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Members["writer"].Revision != 12 {
		t.Fatalf("lost update: %+v", got)
	}
	for _, invalid := range []string{"../other", "/tmp/run", "", "a/b"} {
		if _, err := LoadRun(invalid); err == nil {
			t.Fatalf("unsafe id accepted: %q", invalid)
		}
	}
}

func TestCorruptRunStopsContextResolution(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	path := filepath.Join(RunDir("r-corrupt"), "run.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"id":"r-other","lead_pane":"p","members":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Runs(); err == nil {
		t.Fatal("corrupt identity silently ignored")
	}
	if err := os.WriteFile(path, []byte(fmt.Sprintf(`{"id":%q,"lead_pane":"p","members":{"a":null}}`, "r-corrupt")), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRun("r-corrupt"); err == nil {
		t.Fatal("null member accepted")
	}
}

func TestRunRecordSchemaVersion(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	run := &Run{ID: "r-schema", LeadPane: "w1:p1", Members: map[string]*Member{}}
	if err := SaveRun(run); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(RunDir("r-schema"), "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["schema_version"] != float64(RunSchemaVersion) {
		t.Fatalf("schema_version = %v, want %d", payload["schema_version"], RunSchemaVersion)
	}

	legacy := filepath.Join(RunDir("r-legacy"), "run.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{"id":"r-legacy","lead_pane":"w1:p1","members":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadRun("r-legacy")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.SchemaVersion != 0 {
		t.Fatalf("legacy schema_version = %d, want 0", loaded.SchemaVersion)
	}
}

func TestAttemptHasNoWriteOnlyTimestamp(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	run := &Run{ID: "r-attempt", LeadPane: "w1:p1", Members: map[string]*Member{
		"writer": {Name: "writer", Attempts: []Attempt{{Agent: "claude", Model: "m", Error: "x"}}},
	}}
	if err := SaveRun(run); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(RunDir("r-attempt"), "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"at"`) {
		t.Fatalf("run record still carries Attempt.At: %s", data)
	}
}

func TestRunLocksArePerRun(t *testing.T) {
	t.Setenv("WEECO_HOME", t.TempDir())
	for _, id := range []string{"r-one", "r-two"} {
		if err := SaveRun(&Run{ID: id, LeadPane: "w1:p1", Members: map[string]*Member{}}); err != nil {
			t.Fatal(err)
		}
	}
	acquired := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- RunLock("r-one", func() error {
			close(acquired)
			<-release
			return nil
		})
	}()
	<-acquired
	start := time.Now()
	if err := RunLock("r-two", func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("unrelated run lock waited %s", elapsed)
	}

	blocked := make(chan struct{})
	go func() {
		_ = RunLock("r-one", func() error {
			close(blocked)
			return nil
		})
	}()
	select {
	case <-blocked:
		t.Fatal("same-run lock was not exclusive")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case <-blocked:
	case <-time.After(2 * time.Second):
		t.Fatal("same-run lock never released")
	}
}
