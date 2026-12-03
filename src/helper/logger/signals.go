package logger

import (
	"log"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
)

// A command that undoes half-made work through OnFatal used to lose the undo
// whenever the process was ended by a signal rather than by Fatal. Both callers
// had been made to survive every exit madock itself takes — a helper's Fatal,
// Fatalln — and none that somebody else takes:
//
//   - SIGTERM, which a client sends over ssh when its own deadline passes, and
//     SIGINT, which is Ctrl-C;
//   - SIGHUP, when the terminal or the session goes away;
//   - SIGPIPE, which Go's runtime turns into a silent exit the moment a write
//     to stdout or stderr meets a reader that has gone — the same client,
//     closing the session after its SIGTERM.
//
// Each left what the undo exists to take away: snapshot:import a registry
// entry, a project directory and its hosts, written before zfs recv; and
// project:clone its directory, runtime and registry entry. Found by reading
// madock Pro's import while reviewing a client that ends it on a timeout.
//
// So registering an undo also catches those signals. SIGTERM, SIGINT and SIGHUP
// run the same hooks Fatal runs and end the process with 128 plus the signal's
// number, as a shell reports a process the signal killed. SIGPIPE is ignored,
// as backup:create in madock Pro already does: a write to a closed stdout
// becomes an error nobody checks, and the command carries on to its own end —
// done, or undone by its own failure.

var (
	exitMu    sync.Mutex
	exitOwner atomic.Uint64
)

// ClaimExit makes the calling goroutine the one that ends the process.
//
// Whoever ends it first holds it to the end: a goroutine that comes second
// waits here for good, and the process ends under the first. Without it the
// main goroutine, failing because a signal killed the docker or zfs it was
// waiting on, reached Fatal and ended the process half way through the undo
// the signal had started. The holder may claim again — a hook that fails into
// Fatal does.
//
// Fatal, Fatalln, FatalChild, Exit and a signal claim it. A command that undoes
// its work and exits on its own, without Fatal, claims it before the undo.
func ClaimExit() {
	id := goroutineID()
	if id != 0 && exitOwner.Load() == id {
		return
	}
	exitMu.Lock()
	exitOwner.Store(id)
}

// Exit ends the process with code once no other goroutine is ending it.
func Exit(code int) {
	ClaimExit()
	os.Exit(code)
}

// goroutineID is the number the runtime gives the calling goroutine, read from
// the first line of its stack: "goroutine 18 [running]:". 0 when it cannot be
// read. Only the exit path asks, where its cost does not matter.
func goroutineID() uint64 {
	var buf [64]byte
	fields := strings.Fields(string(buf[:runtime.Stack(buf[:], false)]))
	if len(fields) < 2 {
		return 0
	}
	id, _ := strconv.ParseUint(fields[1], 10, 64)
	return id
}

var (
	watchOnce   sync.Once
	interrupted atomic.Bool
)

// Interrupted says the hooks are running because of a signal. The command's own
// goroutine is still going then — it may be past what the undo removed — and a
// hook that can look again does (project:clone's sweep).
func Interrupted() bool { return interrupted.Load() }

// StopChildren stops the processes madock started; see stopChildren.
func StopChildren() { stopChildren() }

// undoSignals are the signals that run the undo; SIGPIPE is ignored instead.
var undoSignals = []os.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP}

// watchSignals starts catching the signals once, at the first OnFatal.
func watchSignals() {
	watchOnce.Do(func() {
		signal.Ignore(syscall.SIGPIPE)
		caught := make(chan os.Signal, 1)
		signal.Notify(caught, undoSignals...)
		go func() {
			s := <-caught
			ClaimExit()
			interrupted.Store(true)
			// What the main goroutine waits on — docker, zfs recv, tar — goes
			// first, so that it fails and stops at ClaimExit instead of building
			// more while the undo takes the rest away.
			stopChildren()
			message := "interrupted by " + signalName(s)
			debugger(message)
			runFatalHooks(message)
			log.Print(message)
			os.Exit(128 + signalNumber(s))
		}()
	})
}

func signalName(s os.Signal) string {
	switch s {
	case syscall.SIGTERM:
		return "SIGTERM"
	case syscall.SIGINT:
		return "SIGINT"
	case syscall.SIGHUP:
		return "SIGHUP"
	}
	return s.String()
}

func signalNumber(s os.Signal) int {
	if n, ok := s.(syscall.Signal); ok {
		return int(n)
	}
	return 0
}
