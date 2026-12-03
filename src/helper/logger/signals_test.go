//go:build !windows

package logger

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func init() {
	helpers["signal"] = signalHelper
	helpers["sigpipe"] = sigpipeHelper
}

// signalHelper is a command half way through: an undo registered, a child it
// waits on, and a main goroutine that ends with Fatal when that child dies —
// as clone's does when the docker it waits on is killed.
//
// The hook takes its time, so a Fatal that does not wait for it ends the
// process before the hook has written anything.
func signalHelper(out string) {
	OnFatal(func(message string) {
		time.Sleep(300 * time.Millisecond)
		_ = os.WriteFile(filepath.Join(out, "hook"), []byte(message), 0o644)
	})
	child := exec.Command("sleep", "30")
	if err := child.Start(); err != nil {
		Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(out, "child"), []byte(strconv.Itoa(child.Process.Pid)), 0o644)
	_ = os.WriteFile(filepath.Join(out, "ready"), nil, 0o644)
	_ = child.Wait()
	Fatal("the child died")
}

// sigpipeHelper writes to a stdout nobody reads any more, then says it got to
// its end.
func sigpipeHelper(out string) {
	OnFatal(func(string) {})
	line := strings.Repeat("x", 1023) + "\n"
	for i := 0; i < 1024; i++ {
		_, _ = os.Stdout.WriteString(line)
	}
	_ = os.WriteFile(filepath.Join(out, "finished"), nil, 0o644)
	os.Exit(0)
}

// A SIGTERM — what a client sends over ssh when its deadline passes — runs the
// undo a command registered, stops what the command was waiting on, and ends
// with 143. The command's own Fatal, reached because its child was killed,
// waits for the undo instead of cutting it short.
//
// Before: the process died of the signal and the undo never ran, so
// snapshot:import left its project and project:clone its directory, runtime
// and registry entry.
func TestASignalRunsTheUndoAndEndsWithItsCode(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("no sleep here")
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), fatalHelperEnv+"=signal", fatalHelperEnv+"_OUT="+dir)
	// Its own process group, as madock has when it is an ssh session's command
	// or a shell's job.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, filepath.Join(dir, "ready"))
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}

	err := cmd.Wait()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 143 {
		t.Errorf("ended with %v, want exit status 143", err)
	}
	got, readErr := os.ReadFile(filepath.Join(dir, "hook"))
	if readErr != nil {
		t.Error("the undo did not run, or did not finish")
	} else if string(got) != "interrupted by SIGTERM" {
		t.Errorf("the undo got %q", got)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "child"))
	pid, _ := strconv.Atoi(string(raw))
	if pid > 0 && syscall.Kill(pid, 0) == nil {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Error("the child the command waited on is still running")
	}
}

// A stdout whose reader has gone — the client closing the session — is no
// longer a silent death: the command carries on to its own end.
func TestAClosedStdoutDoesNotEndACommandWithAnUndo(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), fatalHelperEnv+"=sigpipe", fatalHelperEnv+"_OUT="+dir)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = stdout.(io.Closer).Close()

	err = cmd.Wait()
	if _, statErr := os.Stat(filepath.Join(dir, "finished")); statErr != nil {
		t.Errorf("the command did not reach its end (%v)", err)
	}
	if err != nil {
		t.Errorf("ended with %v, want exit status 0", err)
	}
}

func waitFor(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s never appeared", path)
}
