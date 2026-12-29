//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestPostgresImportStopsAtTheFirstError asks a real psql, whose own way is to
// go on past an error and exit 0.
func TestPostgresImportStopsAtTheFirstError(t *testing.T) {
	p := newProject(t, "e2epgimport")
	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--db-type=postgresql",
		"--hosts=e2epgimport.test",
	)
	p.run(20*time.Minute, "start")
	// The name the wrapper around the query uses itself: a column called t was
	// taken for the row.
	p.query("SELECT 1")
	requireContains(t, p.run(time.Minute, "db:execute", "--json", "SELECT 41 + 1 AS t"), `"t":42`, "a column called t")

	dump := func(name, body string) string {
		t.Helper()
		path := filepath.Join(p.runDir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	tables := func() string {
		return p.query("SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY 1")
	}

	broken := dump("broken.sql", "CREATE TABLE before_it (id int);\nCREATE TABLE broken (id no_such_type);\nCREATE TABLE after_it (id int);\n")
	out, err := p.tryRun(5*time.Minute, "db:import", broken)
	if err == nil {
		t.Errorf("a dump with an error exited 0:\n%s", out)
	}
	requireContains(t, out, "--force", "the refusal names the flag")
	if strings.Contains(out, "completed successfully") {
		t.Errorf("a dump with an error reported success:\n%s", out)
	}
	if left := tables(); strings.Contains(left, "before_it") || strings.Contains(left, "after_it") {
		t.Errorf("the failed import was not rolled back: %s", left)
	}

	out = p.run(5*time.Minute, "db:import", "--force", broken)
	requireContains(t, out, "1 error(s)", "a forced import counts what it went past")
	if strings.Contains(out, "completed successfully") {
		t.Errorf("a forced import with an error reported success:\n%s", out)
	}
	left := tables()
	requireContains(t, left, "before_it", "tables after --force")
	requireContains(t, left, "after_it", "tables after --force")

	whole := dump("whole.sql", "CREATE TABLE whole (id int);\nINSERT INTO whole VALUES (7);\n")
	requireContains(t, p.run(5*time.Minute, "db:import", whole), "completed successfully", "a whole dump")
	requireContains(t, p.query("SELECT id FROM whole"), "7", "the row of a whole dump")
}
