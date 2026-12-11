package clone

import (
	"testing"

	"github.com/faradey/madock/v4/src/helper/snapshotengine"
)

// fakeDiscarder stands for a snapshot engine that gives a clone storage of its
// own: a zfs dataset, a btrfs subvolume, a reflinked directory.
type fakeDiscarder struct {
	held      bool
	discarded []string
}

func (f *fakeDiscarder) HasStorage(snapshotengine.Project) (bool, error) { return f.held, nil }

func (f *fakeDiscarder) DiscardClone(p snapshotengine.Project) error {
	f.discarded = append(f.discarded, p.Name)
	return nil
}

func undoWithoutDocker(t *testing.T) {
	t.Helper()
	t.Setenv("MADOCK_EXEC_DIR", t.TempDir())
	orig := discard
	t.Cleanup(func() { discard = orig })
	discard = func(string) {}
}

// The undo takes back the storage the engine gave the clone. It used to leave
// it, and the next clone of the same name was refused as already existing.
func TestTheUndoTakesBackTheClonesStorage(t *testing.T) {
	undoWithoutDocker(t)
	engine := &fakeDiscarder{}
	r := &rollback{name: "half"}
	r.armStorage(engine, snapshotengine.Project{Name: "half"})
	r.run()
	if len(engine.discarded) != 1 || engine.discarded[0] != "half" {
		t.Errorf("discarded %v, want [half]", engine.discarded)
	}
}

// Storage that was there before the clone began is not this run's to remove.
func TestTheUndoLeavesStorageThatWasThereBefore(t *testing.T) {
	undoWithoutDocker(t)
	engine := &fakeDiscarder{held: true}
	r := &rollback{name: "half"}
	r.armStorage(engine, snapshotengine.Project{Name: "half"})
	r.run()
	if len(engine.discarded) != 0 {
		t.Errorf("discarded %v, want nothing", engine.discarded)
	}
}

// A clone that was made keeps its storage.
func TestAKeptCloneKeepsItsStorage(t *testing.T) {
	undoWithoutDocker(t)
	engine := &fakeDiscarder{}
	r := &rollback{name: "half"}
	r.armStorage(engine, snapshotengine.Project{Name: "half"})
	r.keep()
	r.run()
	r.sweep()
	if len(engine.discarded) != 0 {
		t.Errorf("discarded %v, want nothing", engine.discarded)
	}
}
