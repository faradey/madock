package logger

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// fatalHelperEnv makes the test binary, run again by
// TestEveryFatalRunsTheHooks, register a hook and end through one Fatal.
const fatalHelperEnv = "MADOCK_LOGGER_FATAL_HELPER"

// helpers are the other ways the test binary runs itself, by the same variable;
// the signal tests add theirs where signals exist.
var helpers = map[string]func(out string){}

func TestMain(m *testing.M) {
	if kind := os.Getenv(fatalHelperEnv); kind != "" {
		SetWriter(io.Discard)
		out := os.Getenv(fatalHelperEnv + "_OUT")
		if helper, ok := helpers[kind]; ok {
			helper(out)
			os.Exit(3)
		}
		OnFatal(func(message string) { _ = os.WriteFile(out, []byte(message), 0o644) })
		switch kind {
		case "Fatal":
			Fatal("ended by", kind)
		case "Fatalf":
			Fatalf("ended by %s", kind)
		case "Fatalln":
			Fatalln("ended by", kind)
		}
		os.Exit(3)
	}
	os.Exit(m.Run())
}

// The bug: Fatalln ended the process without running OnFatal's hooks. A
// command that undoes its half-made work through a hook — project:clone,
// madock-pro's snapshot:import — left that work behind whenever a helper it
// called ended with Fatalln, as the shared proxy render does on a domain two
// projects claim.
//
// The exit cannot happen in-process, so the test binary runs itself.
func TestEveryFatalRunsTheHooks(t *testing.T) {
	for _, kind := range []string{"Fatal", "Fatalf", "Fatalln"} {
		out := filepath.Join(t.TempDir(), "hook")
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), fatalHelperEnv+"="+kind, fatalHelperEnv+"_OUT="+out)
		err := cmd.Run()
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 1 {
			t.Errorf("%s: ended with %v, want exit status 1", kind, err)
		}
		got, readErr := os.ReadFile(out)
		if readErr != nil {
			t.Errorf("%s: the hook did not run", kind)
			continue
		}
		if string(got) != "ended by "+kind {
			t.Errorf("%s: the hook got %q", kind, got)
		}
	}
}
