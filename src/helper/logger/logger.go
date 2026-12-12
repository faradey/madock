package logger

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

var (
	customWriter io.Writer
	customPath   string
)

// SetWriter overrides the debug log destination.
// When set, all debug output goes to w instead of the default file.
func SetWriter(w io.Writer) {
	customWriter = w
}

// SetLogPath overrides the debug log file path.
// By default, debug.log is written next to the executable.
func SetLogPath(path string) {
	customPath = path
}

// onFatal runs before Fatal ends the process.
var (
	onFatal   []func(message string)
	onFatalMu sync.Mutex
)

// OnFatal registers f to run when Fatal ends the process, with the message it
// is about to print, and when SIGTERM, SIGINT or SIGHUP does (see signals.go);
// from then on SIGPIPE is ignored.
//
// For a command that creates things across several steps and calls helpers
// that end the process on their own: project:clone made a project directory,
// a registry entry and a runtime before a docker failure deep in a helper
// ended it, and left all three behind for project:remove to trip over.
//
// f may run on another goroutine than the command's, while the command is
// still going: what it undoes needs a lock the command's own steps take too.
func OnFatal(f func(message string)) {
	onFatalMu.Lock()
	onFatal = append(onFatal, f)
	onFatalMu.Unlock()
	watchSignals()
}

func Fatal(v ...any) {
	debugger(v...)
	runFatalHooks(v...)
	log.Fatal(v...)
}

// runFatalHooks runs what OnFatal registered, once. Fatal and Fatalln both end
// here: Fatalln used to skip the hooks, and the shared proxy render ends with
// Fatalln on a domain two projects claim — so snapshot:import, which renders a
// new project's files last, left the project, its dataset and its registry
// entry behind (madock-pro 0.79.74).
func runFatalHooks(v ...any) {
	// The goroutine that runs the hooks is the one that ends the process: a
	// signal's undo is not cut short by the main goroutine's Fatal, nor the
	// other way round.
	ClaimExit()
	// Taken before they run, so a hook that fails into Fatal again does not
	// run itself a second time.
	onFatalMu.Lock()
	hooks := onFatal
	onFatal = nil
	onFatalMu.Unlock()
	message := strings.TrimSpace(fmt.Sprintln(v...))
	for _, f := range hooks {
		f(message)
	}
}

// FatalChild ends the command with the exit code of the program madock ran,
// rather than with 1.
//
// The code is the answer, not decoration. `madock cli bash -c "exit 137"` exited
// 1, and so did `exit 3` and a failing test suite — so a script could tell that
// something went wrong and nothing about what: 137 is the OOM killer and means
// "give it more memory", 1 from a test runner means "fix the code", and the two
// were indistinguishable. Measured while building a Shopware administration
// bundle, which Vite ends by being killed.
//
// madock had the number the whole time. `exec.Cmd.Run` returns an *exec.ExitError
// carrying it, the pass-through commands hand that straight to the logger, and
// the debug log even prints it ("exit status 137") — it just never reached the
// caller, because log.Fatal exits 1 unconditionally.
//
// Anything that is not a child's failure still exits 1: docker refusing to start,
// a container that does not exist, a path that cannot be read. Those are madock
// failing, and inventing a code for them would make the number mean two things.
func FatalChild(err error) {
	ClaimExit()
	debugger(err)
	log.Print(err)
	os.Exit(childExitCode(err))
}

// childExitCode picks the code to end with. Separated from FatalChild because
// the exit itself cannot be tested in-process, and the decision is the part
// worth pinning.
func childExitCode(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		// -1 is "killed by a signal, no exit status" — a code Unix has no room
		// for, and passing it on would exit 255 for reasons unrelated to the
		// child. 1 is the honest answer there.
		if code := exitErr.ExitCode(); code > 0 {
			return code
		}
	}

	return 1
}

func Fatalln(v ...any) {
	debugger(v...)
	runFatalHooks(v...)
	log.Fatalln(v...)
}

// Fatalf is Fatal with a format. The standard library's log.Fatalf ended the
// process at once — past the hooks, and past a signal's undo running on
// another goroutine: project:clone, interrupted by SIGTERM, went on writing
// the clone's runtime files while the undo removed them, met the missing
// directory in log.Fatalf and exited before the undo reached the clone's
// storage: 2 runs in 5 left a zfs dataset behind (an e2e run on a zfs host,
// 2026-12-12). Through here it waits for that undo.
func Fatalf(format string, v ...any) {
	msg := fmt.Sprintf(format, v...)
	debugger(msg)
	runFatalHooks(msg)
	log.Fatal(msg)
}

func Println(v ...any) {
	debugger(v...)
	log.Println(v...)
}

// Note writes a line to the debug log and nowhere else: something worth finding
// afterwards that is not an error, so no stack trace and nothing on the screen.
func Note(v ...any) {
	writeLog("\n[" + time.Now().Format("2006-01-02 15:04:05") + "] " + fmt.Sprintln(v...))
}

func debugger(v ...any) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	writeLog("\n[" + timestamp + "] " + fmt.Sprintln(v...) + string(debug.Stack()))
}

func writeLog(msg string) {
	if customWriter != nil {
		_, _ = io.WriteString(customWriter, msg)
		return
	}

	logPath := customPath
	if logPath == "" {
		logPath = defaultLogPath()
	}

	// Failing to write the debug log must never end the command. This function
	// is called on the way to reporting a real error, and dying here replaces
	// that error with a complaint about a file nobody asked for. Seen for real:
	// an installation directory with no write permission turned every failure
	// into "open debug.log: read-only file system".
	f, err := os.OpenFile(logPath, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		warnOnce(err)
		return
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	if _, err = f.WriteString(msg); err != nil {
		warnOnce(err)
	}
}

// warnOnce reports that the debug log is unusable, and does it a single time.
// Repeating it on every call would bury the error the user actually needs.
func warnOnce(err error) {
	warnOnceGuard.Do(func() {
		fmt.Fprintln(os.Stderr, "madock: the debug log could not be written ("+err.Error()+"). Continuing.")
	})
}

var warnOnceGuard sync.Once

// Path is where the debug log is being written.
//
// Exported because messages that send somebody to it have to name it. "See
// debug.log for details" was measured on a live server on 2026-08-27 to be
// unusable advice: the file is in the installation directory, the person looked
// in the project and in their home, found nothing, and had to work the failure
// out from the state of the crontab instead. The path is known here; printing
// it costs nothing.
func Path() string {
	if customPath != "" {
		return customPath
	}
	return defaultLogPath()
}

// defaultLogPath puts debug.log in the installation directory.
//
// MADOCK_EXEC_DIR is read here rather than through the paths package, which
// would be an import cycle — paths logs through this one. The duplication is
// small and the alternative is worse: without it the log lands next to the
// binary, so a madock installed somewhere read-only cannot log at all, and a
// second installation pointed at its own directory would still write into the
// first one's.
func defaultLogPath() string {
	if execDir := strings.TrimSpace(os.Getenv("MADOCK_EXEC_DIR")); execDir != "" {
		return filepath.Join(execDir, "debug.log")
	}

	ex, err := os.Executable()
	if err != nil {
		// Nowhere sensible to write, and no way to report it except the return
		// value. The caller handles an unwritable path already.
		return "debug.log"
	}
	exReal, err := filepath.EvalSymlinks(ex)
	if err != nil {
		return filepath.Join(filepath.Dir(ex), "debug.log")
	}
	return filepath.Join(filepath.Dir(exReal), "debug.log")
}
