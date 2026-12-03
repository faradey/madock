//go:build e2e

package e2e

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// TestASignalTakesAHalfMadeCloneBack — a project:clone ended by SIGTERM half
// way takes the clone back out, as a clone a docker failure ended does, and
// exits 143.
//
// A client running madock over ssh sends SIGTERM when its own deadline passes,
// then closes the session. The clone's undo ran only from Fatal, and a signal
// is not Fatal: the clone's registry entry, runtime and directory stayed, and
// the next clone of that name was refused as existing.
//
// The clone runs in a process group of its own, as the command of an ssh
// session does, so madock may stop the docker it was waiting on.
func TestASignalTakesAHalfMadeCloneBack(t *testing.T) {
	install := newInstallation(t)
	source := install.project("e2esigsrc")
	clone := install.project("e2esigcopy")

	source.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2esigsrc.test",
	)

	cmd := exec.Command(binary(), "project:clone", "-n", clone.name, "-s=-copy")
	cmd.Dir = source.runDir
	cmd.Env = append(os.Environ(),
		"MADOCK_EXEC_DIR="+source.execDir,
		"MADOCK_RUN_DIR="+source.runDir,
	)
	out := &lockedBuffer{}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	// The registry entry is the first thing the clone makes; everything after
	// it — copying the source, building and starting the clone — takes far
	// longer than this wait.
	registry := filepath.Join(source.execDir, "projects", clone.name)
	deadline := time.Now().Add(2 * time.Minute)
	for {
		if _, err := os.Stat(registry); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			t.Fatalf("the clone made no registry entry in two minutes:\n%s", out.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-time.After(5 * time.Minute):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		t.Fatalf("the clone did not end within five minutes of SIGTERM:\n%s", out.String())
	}
	t.Logf("project:clone said:\n%s", out.String())

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 143 {
		t.Errorf("project:clone ended with %v, want exit status 143", err)
	}
	for _, left := range []struct{ path, what string }{
		{registry, "the clone's registry entry"},
		{filepath.Join(source.execDir, "aruntime", "projects", clone.name), "the clone's runtime"},
	} {
		if _, statErr := os.Stat(left.path); statErr == nil {
			t.Errorf("%s is left: %s", left.what, left.path)
		}
	}
	if names := containersOf(t, clone.name); len(names) > 0 {
		t.Errorf("the clone's containers are left: %v", names)
	}

	// The name is free again.
	source.run(30*time.Minute, "project:clone", "-n", clone.name, "-s=-copy", "--no-start")
}

// lockedBuffer collects a running command's output, readable while it runs.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
