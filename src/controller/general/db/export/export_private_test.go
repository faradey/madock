//go:build !windows

package export

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/dbtarget"
)

// A dump is the whole database. Each engine has its own function that writes
// one, so each is asked.
func TestADumpIsReadableByItsOwnerOnly(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\necho dump\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	for engine, export := range map[string]func(dbtarget.Target, *arg_struct.ControllerGeneralDbExport, string, string) string{
		"mysql":      exportMysql,
		"postgresql": exportPostgresql,
		"mongodb":    exportMongodb,
	} {
		file := export(dbtarget.Target{Container: "db", Type: engine, Database: "shop"},
			new(arg_struct.ControllerGeneralDbExport), "", t.TempDir()+"/")
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() == 0 {
			t.Errorf("%s: the dump is empty", engine)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s: the dump is %o, want 600", engine, info.Mode().Perm())
		}
	}
}
