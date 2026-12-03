//go:build !windows

package logger

import (
	"os"
	"syscall"
)

// stopChildren sends SIGTERM to the processes madock started, when madock leads
// its own process group: run from a shell with job control, or as the command
// of an ssh session. Inside somebody else's group — a pipeline in a script —
// the group is not madock's to signal, and its children end when their pipes
// to madock close. madock receives the signal too and ignores it: the undo has
// begun.
func stopChildren() {
	pid := os.Getpid()
	if pgid, err := syscall.Getpgid(pid); err != nil || pgid != pid {
		return
	}
	_ = syscall.Kill(-pid, syscall.SIGTERM)
}
