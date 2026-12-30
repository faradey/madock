//go:build e2e

package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestDumpRoundTrip exports the database to a file and imports it back.
//
// The dump is the thing people hand to each other and to us: it travels between
// a server and a laptop, and it is what a support conversation starts with. So
// two failures matter here and they are different. An export that produces
// nothing while exiting zero is the quieter one — the file is noticed to be
// empty weeks later, by which time the database it came from has moved on.
func TestDumpRoundTrip(t *testing.T) {
	p := newProject(t, "e2edump")

	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2edump.test",
	)
	p.run(20*time.Minute, "start")

	p.freshTable("probe", "(note VARCHAR(32))")
	p.query("INSERT INTO probe VALUES ('before-dump')")

	// --json exists so a script does not have to guess the name: the file
	// carries a timestamp the caller never chose.
	out := p.run(10*time.Minute, "db:export", "-n", "probe", "--json")

	// Every JSON answer madock gives is wrapped in {success, data}; the payload
	// is inside. A test that reads the payload directly would pass on a command
	// that reported failure.
	var exported struct {
		Success bool `json:"success"`
		Data    struct {
			File string `json:"file"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(jsonPart(out)), &exported); err != nil {
		t.Fatalf("db:export --json did not print usable JSON: %v\n%s", err, out)
	}
	if !exported.Success {
		t.Fatalf("db:export --json reported failure:\n%s", out)
	}
	if exported.Data.File == "" {
		t.Fatalf("db:export --json reported no file:\n%s", out)
	}

	info, err := os.Stat(exported.Data.File)
	if err != nil {
		t.Fatalf("the dump db:export reported does not exist: %v", err)
	}
	// A gzip stream of nothing is still about twenty bytes, so "not empty" is
	// not enough of a bar to be worth stating loosely.
	if info.Size() < 100 {
		t.Errorf("the dump is %d bytes, which is too small to contain a database", info.Size())
	}

	requirePrivate(t, exported.Data.File)

	p.query("INSERT INTO probe VALUES ('after-dump')")

	p.run(10*time.Minute, "db:import", "--force", exported.Data.File)

	restored := p.query("SELECT note FROM probe")
	requireContains(t, restored, "before-dump", "the row the dump contained")
	if strings.Contains(restored, "after-dump") {
		t.Errorf("the row written after the dump survived the import:\n%s", restored)
	}
}

// TestDumpKeepsRowsAndStoredObjects is the round trip of everything a dump
// carries besides plain tables, through a database emptied in between.
//
// Until 4.8.5 two things went missing without a word. A DEFINER filter that
// ran over the data lines deleted rows: mysqldump writes all the rows of an
// INSERT on one line, and the filter cut from "DEFINER =" in one value to the
// next "*" in a later one, so row 3 below vanished, with exit status 0. And no
// dump had stored procedures, functions or events at all. The same filter also
// turned an INVOKER view into a DEFINER one.
func TestDumpKeepsRowsAndStoredObjects(t *testing.T) {
	p := newProject(t, "e2edumpobj")
	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2edumpobj.test",
	)
	p.run(20*time.Minute, "start")
	requireDumpKeepsRowsAndStoredObjects(t, p)
}

// The same on MySQL, whose dump tool writes the rows of an INSERT on one line
// where MariaDB's writes one per line: the row loss was worse there.
func TestDumpKeepsRowsAndStoredObjectsOnMySQL(t *testing.T) {
	p := newProject(t, "e2edumpmy")
	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2edumpmy.test",
	)
	p.run(time.Minute, "config:set", "--name", "db/repository", "--value", "mysql")
	p.run(time.Minute, "config:set", "--name", "db/version", "--value", "8.4")
	// config:set does nothing, successfully, for a name it does not know.
	config := p.run(time.Minute, "config:list")
	requireContains(t, config, "mysql", "db/repository after config:set")
	requireContains(t, config, "8.4", "db/version after config:set")
	p.run(20*time.Minute, "start")
	requireDumpKeepsRowsAndStoredObjects(t, p)
}

func requireDumpKeepsRowsAndStoredObjects(t *testing.T, p *project) {
	t.Helper()
	drop := func() {
		for _, sql := range []string{
			"DROP VIEW IF EXISTS dumpobj_v", "DROP VIEW IF EXISTS dumpobj_vi",
			"DROP PROCEDURE IF EXISTS dumpobj_p", "DROP FUNCTION IF EXISTS dumpobj_f",
			"DROP EVENT IF EXISTS dumpobj_ev", "DROP TABLE IF EXISTS dumpobj",
		} {
			p.query(sql)
		}
	}
	drop()
	p.query("CREATE TABLE dumpobj (id INT PRIMARY KEY, note VARCHAR(100))")
	p.query("INSERT INTO dumpobj VALUES (1,'plain'),(2,'DEFINER = kept text'),(3,'second row * star'),(4,'CREATE DEFINER=`a`@`b` in data')")
	p.query("CREATE TRIGGER dumpobj_bi BEFORE INSERT ON dumpobj FOR EACH ROW SET NEW.note = NEW.note")
	p.query("CREATE PROCEDURE dumpobj_p() SELECT COUNT(*) FROM dumpobj")
	p.query("CREATE FUNCTION dumpobj_f() RETURNS INT READS SQL DATA RETURN (SELECT COUNT(*) FROM dumpobj)")
	p.query("CREATE EVENT dumpobj_ev ON SCHEDULE EVERY 1 DAY DO DELETE FROM dumpobj WHERE id = 99")
	p.query("CREATE SQL SECURITY DEFINER VIEW dumpobj_v AS SELECT COUNT(*) AS n FROM dumpobj")
	p.query("CREATE SQL SECURITY INVOKER VIEW dumpobj_vi AS SELECT id FROM dumpobj")

	out := p.run(10*time.Minute, "db:export", "-n", "dumpobj", "--json")
	var exported struct {
		Data struct {
			File string `json:"file"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(jsonPart(out)), &exported); err != nil || exported.Data.File == "" {
		t.Fatalf("db:export --json named no file: %v\n%s", err, out)
	}

	// Emptied, so that whatever is there afterwards came from the dump.
	drop()
	if left := p.query("SELECT ROUTINE_NAME FROM information_schema.ROUTINES WHERE ROUTINE_NAME LIKE 'dumpobj%'"); strings.Contains(left, "dumpobj_") {
		t.Fatalf("the routines are still there before the import:\n%s", left)
	}

	p.run(10*time.Minute, "db:import", "--force", exported.Data.File)

	rows := p.query("SELECT id, note FROM dumpobj ORDER BY id")
	for _, want := range []string{"plain", "DEFINER = kept text", "second row * star", "CREATE DEFINER=`a`@`b` in data"} {
		requireContains(t, rows, want, "a row after the round trip")
	}
	routines := p.query("SELECT ROUTINE_NAME FROM information_schema.ROUTINES WHERE ROUTINE_NAME LIKE 'dumpobj%'")
	requireContains(t, routines, "dumpobj_p", "the procedure after the round trip")
	requireContains(t, routines, "dumpobj_f", "the function after the round trip")
	requireContains(t, p.query("SELECT EVENT_NAME FROM information_schema.EVENTS WHERE EVENT_NAME = 'dumpobj_ev'"), "dumpobj_ev", "the event after the round trip")
	requireContains(t, p.query("SELECT TRIGGER_NAME FROM information_schema.TRIGGERS WHERE TRIGGER_NAME = 'dumpobj_bi'"), "dumpobj_bi", "the trigger after the round trip")
	requireContains(t, p.query("SELECT SECURITY_TYPE FROM information_schema.VIEWS WHERE TABLE_NAME = 'dumpobj_vi'"), "INVOKER", "the INVOKER view's security type")
	requireContains(t, p.query("SELECT SECURITY_TYPE FROM information_schema.VIEWS WHERE TABLE_NAME = 'dumpobj_v'"), "DEFINER", "the DEFINER view's security type")
	requireContains(t, p.query("SELECT dumpobj_f() AS f"), "4", "the function's answer")
}

// requirePrivate checks that no other account of the machine can read a file or
// enter its directory. Until 4.8.3 a dump was 0644 in a 0755 directory: the whole
// database, for anybody with a login.
func requirePrivate(t *testing.T, file string) {
	t.Helper()
	for _, path := range []string{file, filepath.Dir(file)} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is %o: other accounts can read it", path, info.Mode().Perm())
		}
	}
}

// jsonPart returns the JSON object in a command's output.
//
// --json is a flag on a human-facing command, not a separate mode: progress
// lines can be printed before the payload, and a parser that assumes otherwise
// fails on a machine that happened to pull an image.
func jsonPart(out string) string {
	start := strings.Index(out, "{")
	end := strings.LastIndex(out, "}")
	if start < 0 || end < start {
		return out
	}
	return out[start : end+1]
}
