//go:build !windows

package paths

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// The umask is taken away, so a private mode is what the code asked for.
func TestCreatePrivateClosesNewAndExistingFiles(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	dir := t.TempDir()
	fresh, existing := filepath.Join(dir, "new"), filepath.Join(dir, "existing")
	if err := os.WriteFile(existing, []byte("old, longer content"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{fresh, existing} {
		f, err := CreatePrivate(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString("dump"); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s is %o, want 600", filepath.Base(path), info.Mode().Perm())
		}
		if b, _ := os.ReadFile(path); string(b) != "dump" {
			t.Errorf("%s holds %q", filepath.Base(path), b)
		}
	}
}

// Closing the directory is what protects the dumps earlier versions left in it.
func TestMakePrivateDirClosesNewAndExistingDirectories(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	root := t.TempDir()
	existing := filepath.Join(root, "existing")
	if err := os.Mkdir(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(root, "shop", "backup", "db") + "/", existing} {
		if got := MakePrivateDir(dir); got != dir {
			t.Errorf("returned %q, want %q", got, dir)
		}
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("%s is %o, want 700", dir, info.Mode().Perm())
		}
	}
}
