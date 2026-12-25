//go:build !windows

package create

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Every archive of a snapshot and of a clone goes through archive.
func TestASnapshotArchiveIsReadableByItsOwnerOnly(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\necho data\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	path := filepath.Join(t.TempDir(), "db.tar.gz")
	if err := archive("db", "/var/lib/mysql", path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 || info.Mode().Perm() != 0o600 {
		t.Errorf("the archive has %d bytes and mode %o, want some and 600", info.Size(), info.Mode().Perm())
	}
}
