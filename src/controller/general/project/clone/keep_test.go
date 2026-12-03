package clone

import (
	"os"
	"path/filepath"
	"testing"
)

// A signal runs the undo on a goroutine of its own. When it gets there first,
// Execute must not report the clone made: it has been taken away.
func TestACloneTheUndoTookIsNotKept(t *testing.T) {
	// An empty name: run marks the undo done and removes nothing.
	undone := &rollback{}
	undone.run()
	if undone.keep() {
		t.Error("a clone the undo took back was kept")
	}

	kept := &rollback{}
	if !kept.keep() {
		t.Fatal("a clone nothing undid was not kept")
	}
	if kept.keep() {
		t.Error("a clone was kept twice")
	}
}

// Execute goes on while a signal's undo runs, and may write the clone's
// registry entry again after the undo removed it. The sweep takes that too —
// and never touches a clone that was made.
func TestTheSweepTakesWhatWasWrittenDuringTheUndo(t *testing.T) {
	execDir := t.TempDir()
	t.Setenv("MADOCK_EXEC_DIR", execDir)
	orig := discard
	t.Cleanup(func() { discard = orig })
	discard = func(string) {}

	entry := filepath.Join(execDir, "projects", "half", "config.xml")
	write := func() {
		if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(entry, []byte("<config/>"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	r := &rollback{name: "half"}
	write()
	r.run()
	write() // what Execute wrote while the undo ran
	r.sweep()
	if _, err := os.Stat(entry); err == nil {
		t.Error("the registry entry written during the undo is left")
	}

	made := &rollback{name: "half"}
	write()
	made.keep()
	made.sweep()
	if _, err := os.Stat(entry); err != nil {
		t.Error("the sweep removed a clone that was made")
	}
}
