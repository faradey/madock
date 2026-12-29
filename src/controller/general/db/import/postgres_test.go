//go:build !windows

package _import

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/dbtarget"
)

// importWith runs the import against a psql that prints stderr and ends with
// status, and answers what the import made of it.
func importWith(t *testing.T, force bool, stderr string, status int) (int, error) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncat > /dev/null\necho \"$@\" > '" + dir + "/asked'\ncat '" + dir + "/stderr' >&2\nexit " + strconv.Itoa(status) + "\n"
	for name, body := range map[string]string{"docker": script, "stderr": stderr, "dump.sql": "SELECT 1;\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	dump, err := os.Open(filepath.Join(dir, "dump.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer dump.Close()

	args := new(arg_struct.ControllerGeneralDbImport)
	args.Force = force
	skipped, err := importPostgresql(dbtarget.Target{Container: "db", Type: "postgresql", Database: "shop"}, args, dump, ".sql", 10)
	asked, readErr := os.ReadFile(filepath.Join(dir, "asked"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if strict := strings.Contains(string(asked), "ON_ERROR_STOP"); strict == force {
		t.Errorf("with force %v psql was run as: %s", force, asked)
	}
	return skipped, err
}

// psql without these goes on past an error and exits 0, so a half-loaded dump
// was reported as a success.
func TestThePostgresImportStopsAtTheFirstErrorUnlessForced(t *testing.T) {
	target := dbtarget.Target{User: "db", Password: "it's", Host: "db", Database: "shop"}

	strict := postgresImportCommand(target, false)
	if want := `PGPASSWORD='it'\''s' psql -v ON_ERROR_STOP=1 --single-transaction -U 'db' -h 'db' 'shop'`; strict != want {
		t.Errorf("command =\n  %s\nwant\n  %s", strict, want)
	}
	forced := postgresImportCommand(target, true)
	if want := `PGPASSWORD='it'\''s' psql -U 'db' -h 'db' 'shop'`; forced != want {
		t.Errorf("with --force =\n  %s\nwant\n  %s", forced, want)
	}
}

func TestAFailedPostgresImportSaysWhatBecameOfTheDump(t *testing.T) {
	_, err := importWith(t, false, "ERROR:  role \"shop\" does not exist\n", psqlScriptError)
	if err == nil || !strings.Contains(err.Error(), "rolled back") || !strings.Contains(err.Error(), "--force") {
		t.Errorf("err = %v, want it to say that the dump was rolled back and to name --force", err)
	}

	// Nothing was sent to a server that did not answer.
	_, err = importWith(t, false, "psql: error: connection refused\n", 2)
	if err == nil || strings.Contains(err.Error(), "rolled back") {
		t.Errorf("err = %v, want psql's own failure", err)
	}
}

func TestAForcedPostgresImportCountsWhatItWentPast(t *testing.T) {
	skipped, err := importWith(t, true, "ERROR:  type \"x\" does not exist\nLINE 1: SELECT 'ERROR:'\nNOTICE:  fine\npsql:<stdin>:4: ERROR:  no such table\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	if skipped != 2 {
		t.Errorf("skipped = %d, want 2", skipped)
	}
}
