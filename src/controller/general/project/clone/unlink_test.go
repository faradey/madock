package clone

import (
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/faradey/madock/v4/src/helper/snapshotengine"
)

// linkedClone makes the state linkCode leaves: the clone's directory replaced by
// a link to the code in the engine's storage, which the undo has removed.
func linkedClone(t *testing.T, r *rollback, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := r.linkCode(dir, filepath.Join(t.TempDir(), "gone", "code")); err != nil {
		t.Fatal(err)
	}
}

// parked replaces the end of the process with the end of the goroutine that
// asked for it, and counts those.
func parked(t *testing.T) *atomic.Int32 {
	t.Helper()
	var count atomic.Int32
	orig := park
	t.Cleanup(func() { park = orig })
	park = func() {
		count.Add(1)
		runtime.Goexit()
	}
	return &count
}

// Execute, waiting to link the code while a signal's undo and sweep run, comes
// through when both are done. It must not make the link then: nothing takes it
// away any more, and the next clone of the name is refused over it.
func TestNoLinkIsMadeOnceTheUndoHasRun(t *testing.T) {
	undoWithoutDocker(t)
	count := parked(t)
	dir := filepath.Join(t.TempDir(), "shop-copy")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := &rollback{name: "half", path: dir, ownsPath: true}

	// The undo is inside, holding the lock, when Execute arrives at the link.
	undoing, goOn := make(chan struct{}), make(chan struct{})
	first := true
	discard = func(string) {
		if first {
			first = false
			close(undoing)
			<-goOn
		}
	}
	signalled := make(chan struct{})
	go func() {
		defer close(signalled)
		r.run()
		r.sweep()
	}()
	<-undoing
	executed := make(chan struct{})
	go func() {
		defer close(executed)
		_ = r.linkCode(dir, filepath.Join(t.TempDir(), "gone", "code"))
	}()
	close(goOn)
	<-signalled
	<-executed

	if info, err := os.Lstat(dir); err == nil {
		t.Errorf("the clone's directory is left as %v after the undo", info.Mode())
	}
	if count.Load() != 1 {
		t.Errorf("Execute stopped %d times, want once", count.Load())
	}
}

// Nor may the engine start giving the clone storage: a dataset made after the
// undo is left, and the next clone of the name is refused over it.
func TestTheEngineDoesNotStartOnceTheUndoHasRun(t *testing.T) {
	undoWithoutDocker(t)
	count := parked(t)
	r := &rollback{name: "half"}
	r.run()

	started := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.armStorage(&fakeDiscarder{}, snapshotengine.Project{Name: "half"})
		started = true // where Execute calls the engine
	}()
	<-done
	if started || count.Load() != 1 {
		t.Errorf("Execute went on to the engine after the undo (stopped %d times)", count.Load())
	}
}

// The sweep still gets the lock after Execute has stopped at a step.
func TestAStoppedStepDoesNotHoldUpTheSweep(t *testing.T) {
	undoWithoutDocker(t)
	orig := park
	release := make(chan struct{})
	stopped := make(chan struct{})
	t.Cleanup(func() { close(release); park = orig })
	park = func() { close(stopped); <-release }
	r := &rollback{name: "half"}
	r.run()
	go func() { _ = r.step(func() error { return nil }) }()
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("a step after the undo did not stop")
	}

	swept := make(chan struct{})
	go func() { r.sweep(); close(swept) }()
	select {
	case <-swept:
	case <-time.After(10 * time.Second):
		t.Fatal("the sweep waits for a step that has stopped for good")
	}
}

// A clone directory that was there before the clone is put back empty, with
// its mode, instead of being left as a link into storage that is gone. The next
// clone of that name was refused with "is a symlink to …, which does not exist".
func TestTheUndoPutsBackADirectoryThatWasThereBefore(t *testing.T) {
	undoWithoutDocker(t)
	dir := filepath.Join(t.TempDir(), "shop-copy")
	r := &rollback{name: "half"}
	linkedClone(t, r, dir)
	r.run()

	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatalf("the clone's directory is gone: %v", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Fatal("the clone's directory is still a link")
	}
	if !info.IsDir() || info.Mode().Perm() != 0o750 {
		t.Errorf("put back as %v, want a directory with 0750", info.Mode())
	}
}

// A clone directory this run created goes, link and all.
func TestTheUndoRemovesALinkInADirectoryItCreated(t *testing.T) {
	undoWithoutDocker(t)
	top := filepath.Join(t.TempDir(), "made")
	dir := filepath.Join(top, "shop-copy")
	r := &rollback{name: "half", path: top, ownsPath: true}
	linkedClone(t, r, dir)
	r.run()
	if _, err := os.Lstat(top); !os.IsNotExist(err) {
		t.Errorf("the directory the run created is left: %v", err)
	}
}
