package sqldump

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// filter runs DefinerFilter the way a dump runs it: through a shell, as a pipe
// stage. Whatever sed the machine has is the one used; madock's containers and
// the CI runner have GNU sed, a Mac has BSD sed, and the program must mean the
// same to both.
func filter(t *testing.T, dump string) string {
	t.Helper()
	cmd := exec.Command("sh", "-c", DefinerFilter)
	cmd.Stdin = strings.NewReader(dump)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v\n%s", DefinerFilter, err, stderr.String())
	}
	return out.String()
}

func readDump(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The two dumps hold the same database: four rows whose values look like the
// clause and like the end of a comment, a trigger, a procedure, a function, an
// event, a DEFINER view and an INVOKER view. One comes from mysqldump 8.4, which
// writes every row of an INSERT on one line, the other from mariadb-dump 11.4,
// which writes a row per line.
var engineDumps = []string{"mysql-8.4.sql", "mariadb-11.4.sql"}

func TestEveryDefinerIsRemoved(t *testing.T) {
	for _, name := range engineDumps {
		t.Run(name, func(t *testing.T) {
			got := filter(t, readDump(t, name))

			for _, line := range strings.Split(got, "\n") {
				if strings.Contains(line, "DEFINER=`root`") {
					t.Errorf("a definer survived: %s", line)
				}
			}
		})
	}
}

// The loss this filter caused until 4.8.5: on mysqldump's single line the old
// expression ran from "DEFINER =" in row 2 to the "*" in row 3 and took both
// with it, row 3 entirely.
func TestDataIsNotTouched(t *testing.T) {
	rows := []string{
		"(1,'plain')",
		"(2,'DEFINER = kept text')",
		"(3,'second row * star')",
		"(4,'CREATE DEFINER=`a`@`b` in data')",
	}
	for _, name := range engineDumps {
		t.Run(name, func(t *testing.T) {
			got := filter(t, readDump(t, name))

			for _, row := range rows {
				if !strings.Contains(got, row) {
					t.Errorf("row %s did not come through", row)
				}
			}
		})
	}
}

func TestOnlyDefinersChange(t *testing.T) {
	for _, name := range engineDumps {
		t.Run(name, func(t *testing.T) {
			before := strings.Split(readDump(t, name), "\n")
			after := strings.Split(filter(t, readDump(t, name)), "\n")
			if len(before) != len(after) {
				t.Fatalf("%d lines went in, %d came out", len(before), len(after))
			}
			changed := 0
			for i := range before {
				if before[i] == after[i] {
					continue
				}
				changed++
				if !strings.Contains(before[i], "DEFINER=`root`@`%`") ||
					strings.Replace(before[i], " DEFINER=`root`@`%`", "", 1) != after[i] {
					t.Errorf("line %d changed by more than its definer:\n- %s\n+ %s", i+1, before[i], after[i])
				}
			}
			// trigger, event, function, procedure, two views
			if changed != 6 {
				t.Errorf("%d lines changed, want 6", changed)
			}
		})
	}
}

// The old filter ate everything up to the next "*", and in a view header that
// is the security type: an INVOKER view came back as a DEFINER one.
func TestAViewKeepsItsSecurityType(t *testing.T) {
	for _, name := range engineDumps {
		t.Run(name, func(t *testing.T) {
			got := filter(t, readDump(t, name))

			for _, want := range []string{"/*!50013 SQL SECURITY INVOKER */", "/*!50013 SQL SECURITY DEFINER */"} {
				if !strings.Contains(got, want) {
					t.Errorf("%q is not in the filtered dump", want)
				}
			}
		})
	}
}

// Forms the two dumps above do not show: a MariaDB role has no @host, a name
// may hold a backtick (doubled by the dump), and a mysqldump older than 5.1
// wrapped a routine's definer in a 50020 comment.
func TestOtherDefinerForms(t *testing.T) {
	cases := map[string]string{
		"/*!50013 DEFINER=`app_role` SQL SECURITY DEFINER */":                        "/*!50013 SQL SECURITY DEFINER */",
		"CREATE DEFINER=`we``ird`@`local``host` PROCEDURE `p`()":                     "CREATE PROCEDURE `p`()",
		"/*!50003 CREATE*/ /*!50020 DEFINER=`root`@`localhost`*/ /*!50003 PROCEDURE": "/*!50003 CREATE*/ /*!50020*/ /*!50003 PROCEDURE",
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`%`*/ /*!50003 TRIGGER t":         "/*!50003 CREATE*/ /*!50017*/ /*!50003 TRIGGER t",
	}
	for in, want := range cases {
		if got := strings.TrimSuffix(filter(t, in+"\n"), "\n"); got != want {
			t.Errorf("\n in:   %s\n got:  %s\n want: %s", in, got, want)
		}
	}
}

// Lines that only look like a header: not at the start of the line, or a
// definer in a statement a dump does not write that way.
func TestLookalikesAreLeftAlone(t *testing.T) {
	for _, line := range []string{
		"INSERT INTO `t` VALUES (1,'CREATE DEFINER=`a`@`b` x'),(2,'y * z');",
		" CREATE DEFINER=`a`@`b` PROCEDURE p()",
		"-- CREATE DEFINER=`a`@`b`",
		"('/*!50013 DEFINER=`a`@`b` SQL SECURITY INVOKER */'),",
	} {
		if got := strings.TrimSuffix(filter(t, line+"\n"), "\n"); got != line {
			t.Errorf("changed:\n- %s\n+ %s", line, got)
		}
	}
}
