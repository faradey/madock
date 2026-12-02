package attr

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexflint/go-arg"
)

// quietStand puts quiet mode on and points the failure files and the report
// line at the test's own places.
func quietStand(t *testing.T) (dir string, report *bytes.Buffer) {
	t.Helper()
	dir = t.TempDir()
	report = &bytes.Buffer{}

	origQuiet, origDir, origReport := IsQuiet, OutputDir, reportTo
	t.Cleanup(func() { IsQuiet, OutputDir, reportTo = origQuiet, origDir, origReport })
	IsQuiet = true
	OutputDir = func() string { return dir }
	reportTo = report
	return dir, report
}

// A large failure: the bulk goes to a file, the error stays on the screen. The
// error is what the agent needs nearly every time; making it read a file for it
// costs one more tool call, which resends the whole conversation.
func TestALargeFailureShowsTheErrorAndKeepsTheBulkInAFile(t *testing.T) {
	dir, report := quietStand(t)

	// The shape of a BuildKit failure: progress, the real cause somewhere in
	// the middle, then a closing block of several lines.
	script := `echo "#1 load build definition"
echo "E: Unable to locate package foo" >&2
i=1; while [ $i -le 200 ]; do echo "progress $i"; i=$((i+1)); done
echo "------"
echo "Dockerfile:12"
echo "  12 | >>> RUN apt-get install -y foo"
echo "ERROR: failed to solve: exit code: 100" >&2
exit 3`
	if err := Run(exec.Command("sh", "-c", script)); err == nil {
		t.Fatal("the step failed and Run said nothing")
	}
	said := report.String()

	for _, want := range []string{
		"E: Unable to locate package foo", // the first error, far above the end
		"Dockerfile:12",                   // the closing block, whole
		"  12 | >>> RUN apt-get install -y foo",
		"ERROR: failed to solve: exit code: 100",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the report lacks %q:\n%s", want, said)
		}
	}
	if strings.Contains(said, "progress 2\n") || strings.Contains(said, "progress 100\n") {
		t.Errorf("the bulk reached the screen:\n%s", said)
	}
	if n := strings.Count(said, "\n"); n > tailLines+5 {
		t.Errorf("the report is %d lines", n)
	}

	files, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	if len(files) != 1 {
		t.Fatalf("want one file with the output, found %v", files)
	}
	if !strings.HasSuffix(strings.TrimRight(said, "\n"), files[0]) {
		t.Errorf("the report does not end with the file's path %s:\n%s", files[0], said)
	}
	kept, _ := os.ReadFile(files[0])
	for _, want := range []string{"$ sh -c", "progress 1\n", "progress 200\n", "ERROR: failed to solve"} {
		if !strings.Contains(string(kept), want) {
			t.Errorf("the file lacks %q", want)
		}
	}
}

// A small failure is printed whole and kept nowhere: a file would only cost
// the agent a call to read what fits on the screen.
func TestASmallFailureIsPrintedWholeWithoutAFile(t *testing.T) {
	dir, report := quietStand(t)

	_ = Run(exec.Command("sh", "-c", `echo "Container x Starting"; echo; echo "   "; echo "Error response from daemon: port is already allocated" >&2; exit 1`))

	said := report.String()
	if strings.Contains(said, "\n\n") || strings.Contains(said, "\n   \n") {
		t.Errorf("blank lines reached the screen:\n%q", said)
	}
	for _, want := range []string{"Container x Starting", "Error response from daemon: port is already allocated", "(exit status 1)"} {
		if !strings.Contains(said, want) {
			t.Errorf("the report lacks %q:\n%s", want, said)
		}
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*")); len(files) != 0 {
		t.Errorf("a failure that fits on the screen left %v", files)
	}
	if strings.Contains(said, "Full output") {
		t.Errorf("a failure printed whole points at a file:\n%s", said)
	}
}

// The end shown is bounded in bytes as well as lines: twenty long lines are
// not an error message.
func TestTheEndShownIsBoundedInBytes(t *testing.T) {
	_, report := quietStand(t)

	_ = Run(exec.Command("sh", "-c", `i=1; while [ $i -le 40 ]; do printf 'line %03d %0400d\n' $i 0; i=$((i+1)); done; exit 1`))
	if n := len(report.String()); n > tailBytes+lineMax+300 {
		t.Errorf("the report is %d bytes", n)
	}
	if !strings.Contains(report.String(), "line 040") {
		t.Errorf("the last line is not shown:\n%s", report.String())
	}
}

func TestAStepThatSucceedsInQuietModePrintsAndKeepsNothing(t *testing.T) {
	dir, report := quietStand(t)

	if err := Run(exec.Command("sh", "-c", "echo progress; echo more >&2")); err != nil {
		t.Fatal(err)
	}
	if report.Len() != 0 {
		t.Errorf("a step that succeeded said %q", report.String())
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*")); len(files) != 0 {
		t.Errorf("a step that succeeded left %v", files)
	}
}

func TestAVeryLongLineIsCut(t *testing.T) {
	_, report := quietStand(t)

	_ = Run(exec.Command("sh", "-c", "printf '%05000d\\n' 7; exit 1"))
	if n := len(report.String()); n > lineMax+300 {
		t.Errorf("the report is %d bytes; one long line must not carry all of itself", n)
	}
}

func TestOnlyTheNewestOutputsAreKept(t *testing.T) {
	dir, _ := quietStand(t)
	for i := 0; i < keptOutputs+5; i++ {
		old := filepath.Join(dir, fmt.Sprintf("20000101-0000%02d-x.log", i))
		if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Large enough to be kept in a file.
	_ = Run(exec.Command("sh", "-c", `i=1; while [ $i -le 50 ]; do echo "line $i"; i=$((i+1)); done; exit 1`))

	files, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	if len(files) != keptOutputs {
		t.Fatalf("%d files kept, want %d", len(files), keptOutputs)
	}
	if _, err := os.Stat(filepath.Join(dir, "20000101-000000-x.log")); !os.IsNotExist(err) {
		t.Error("the oldest file was kept and a newer one removed")
	}
}

func TestQuietComesFromTheFlagsThenTheConfiguration(t *testing.T) {
	orig := QuietDefault
	t.Cleanup(func() { QuietDefault = orig })

	for _, c := range []struct {
		name            string
		configured      *bool
		quiet, verbose  bool
		want, wantError bool
	}{
		{name: "nothing configured, no flag: everything is printed"},
		{name: "configured false", configured: ptr(false)},
		{name: "configured true", configured: ptr(true), want: true},
		{name: "-q", quiet: true, want: true},
		{name: "--verbose over configured true", configured: ptr(true), verbose: true},
		{name: "-q over configured false", configured: ptr(false), quiet: true, want: true},
		{name: "both flags", quiet: true, verbose: true, wantError: true},
	} {
		QuietDefault = nil
		if c.configured != nil {
			v := *c.configured
			QuietDefault = func() bool { return v }
		}
		got, err := resolveQuiet(c.quiet, c.verbose)
		if (err != nil) != c.wantError {
			t.Errorf("%s: error %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: quiet = %v, want %v", c.name, got, c.want)
		}
	}
}

func ptr(b bool) *bool { return &b }

// A command without a quiet mode takes -q and drops it: scripts and madock's
// own MCP server pass it to anything. After `--` the arguments are not ours.
func TestACommandWithoutQuietModeDropsTheFlag(t *testing.T) {
	got := dropQuietFlags([]string{"-q", "--name", "x", "--quiet", "--quiet=true", "--", "-q", "--quiet"})
	want := []string{"--name", "x", "--", "-q", "--quiet"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("got %v, want %v", got, want)
	}

	type noQuiet struct {
		Arguments
		Name string `arg:"--name"`
	}
	origArgs, origParse, origQuiet := os.Args, IsParseArgs, IsQuiet
	t.Cleanup(func() { os.Args, IsParseArgs, IsQuiet = origArgs, origParse, origQuiet })
	os.Args = []string{"madock", "status", "-q", "--name", "x"}
	IsParseArgs, IsQuiet = true, false

	dest := Parse(&noQuiet{}).(*noQuiet)
	if dest.Name != "x" {
		t.Errorf("--name after -q read as %q", dest.Name)
	}
	if IsQuiet {
		t.Error("a command without a quiet mode turned quiet mode on")
	}
}

// --help lists -q only where it does something.
func TestHelpListsQuietOnlyWhereItWorks(t *testing.T) {
	type withQuiet struct {
		Arguments
		Output
	}
	type withoutQuiet struct {
		Arguments
	}
	help := func(dest any) string {
		p, err := arg.NewParser(arg.Config{Program: "madock x"}, dest)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		p.WriteHelp(&b)
		return b.String()
	}
	if h := help(&withQuiet{}); !strings.Contains(h, "--quiet") || !strings.Contains(h, "--verbose") {
		t.Errorf("a command with a quiet mode does not list it:\n%s", h)
	}
	if h := help(&withoutQuiet{}); strings.Contains(h, "--quiet") {
		t.Errorf("a command without a quiet mode lists --quiet:\n%s", h)
	}
}
