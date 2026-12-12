package clone

import (
	"os"
	"path/filepath"
	"testing"
)

// linkedClone makes the state linkCode leaves: the clone's directory replaced by
// a link to the code in the engine's storage, which the undo has removed.
func linkedClone(t *testing.T, r *rollback, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	r.noteLink(dir)
	if err := linkCode(dir, filepath.Join(t.TempDir(), "gone", "code")); err != nil {
		t.Fatal(err)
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
