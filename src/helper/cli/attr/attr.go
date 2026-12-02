package attr

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexflint/go-arg"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/version"
)

var IsParseArgs = true
var IsQuiet = false

// QuietDefault answers whether a command with a quiet mode is quiet when
// neither --quiet nor --verbose was given: `output/quiet` in config.xml. The
// app sets it before the handler runs — reading the configuration from here
// would import configs into the package every command's arguments live in.
// Nil means false, which is the shipped default: everything is printed.
var QuietDefault func() bool

// HelpRenderer prints the detailed help of one command. The help package sets it
// in its init — it cannot be called directly from here because help imports this
// package. Nil until then, and Parse falls back to go-arg's own usage block.
var HelpRenderer func(command string)

type Arguments struct {
	Json bool `arg:"--json,-j" help:"Output in JSON format"`
}

// Output is embedded by the commands that have a quiet mode: the ones that
// build, pull, or take containers or the proxy up and down, where Docker has
// output of its own to hide.
//
// It used to be part of Arguments, so every command took -q and most of them
// did nothing with it while their help promised otherwise. A command without
// Output still accepts -q and --quiet — scripts and the MCP server pass them
// to anything — and drops them before parsing; its help no longer lists them.
type Output struct {
	Quiet   bool `arg:"--quiet,-q" help:"Hide Docker's own output; a failed step prints its last line and the path of a file holding the rest. output/quiet in config.xml makes this the default"`
	Verbose bool `arg:"--verbose" help:"Show Docker's own output, also when output/quiet in config.xml is true"`
}

func (o *Output) outputFlags() (quiet, verbose bool) {
	return o.Quiet, o.Verbose
}

type hasOutput interface {
	outputFlags() (quiet, verbose bool)
}

// resolveQuiet decides quiet mode from the flags and the configured default.
// A flag given on the command line wins over the configuration; both at once
// is a contradiction and is refused rather than settled by a rule nobody reads.
func resolveQuiet(quiet, verbose bool) (bool, error) {
	if quiet && verbose {
		return false, errors.New("--quiet and --verbose cannot be combined")
	}
	if quiet {
		return true, nil
	}
	if verbose {
		return false, nil
	}
	return QuietDefault != nil && QuietDefault(), nil
}

// dropQuietFlags removes -q and --quiet from the arguments of a command that has
// no quiet mode, up to a `--`, after which the arguments are somebody else's.
func dropQuietFlags(args []string) []string {
	out := make([]string, 0, len(args))
	for i, a := range args {
		if a == "--" {
			return append(out, args[i:]...)
		}
		if a == "-q" || a == "--quiet" || strings.HasPrefix(a, "--quiet=") {
			continue
		}
		out = append(out, a)
	}
	return out
}

// AttachOutput connects cmd stdout/stderr to os.Stdout/os.Stderr unless quiet
// mode is active. In quiet mode the output is discarded: use it only where a
// failure is expected and says nothing worth reading, and Run everywhere else.
func AttachOutput(cmd *exec.Cmd) {
	if !IsQuiet {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
}

// reportTo is where Run says that a step failed in quiet mode; a seam for the
// tests.
var reportTo io.Writer = os.Stderr

// OutputDir is where quiet mode keeps the output of steps that failed:
// aruntime/output beside debug.log, in the installation directory. A variable
// so the tests can point it elsewhere.
var OutputDir = func() string {
	return filepath.Join(filepath.Dir(logger.Path()), "aruntime", "output")
}

// keptOutputs is how many failure files OutputDir holds; older ones go.
const keptOutputs = 20

// lastLineMax bounds the one line Run prints from a failed step.
const lastLineMax = 300

// Run runs cmd with its output on the terminal, or, in quiet mode, held back.
//
// In quiet mode nothing is printed while the step succeeds. When it fails, the
// whole output goes to a file in OutputDir and one line goes to stderr: the
// step's last line — where Docker says what went wrong — and the file's path.
// A build log can be thousands of lines, and quiet mode exists for an agent
// reading the output, which pays for every line of it; the path lets it read
// as much of the file as it needs, and no more.
//
// Quiet mode used to discard the output outright, so a build that failed under
// -q ended with "exit status 1" and no word from Docker about why.
func Run(cmd *exec.Cmd) error {
	if !IsQuiet {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	var held bytes.Buffer
	cmd.Stdout = &held
	cmd.Stderr = &held
	err := cmd.Run()
	if err != nil {
		reportFailure(cmd, err, held.Bytes())
	}
	return err
}

// reportFailure prints Failure's line.
func reportFailure(cmd *exec.Cmd, err error, output []byte) {
	fmt.Fprintln(reportTo, "madock: "+Failure(cmd, err, output))
}

// Failure keeps a failed step's output in a file in OutputDir and returns one
// line that names the step, its last line and the file. A file that cannot be
// written is said too, with the last line still given: the reason must not be
// lost to a full disk. For a caller that builds its own error from the output
// in quiet mode instead of printing it.
func Failure(cmd *exec.Cmd, err error, output []byte) string {
	step := filepath.Base(cmd.Path)
	if len(cmd.Args) > 1 {
		step = strings.Join(append([]string{filepath.Base(cmd.Args[0])}, firstWords(cmd.Args[1:], 4)...), " ")
	}

	line := step + " failed (" + err.Error() + ")"
	if last := lastLine(output); last != "" {
		line += ": " + last
	}

	if len(output) == 0 {
		return line + ". It printed nothing."
	}

	path, werr := keepOutput(cmd, output)
	if werr != nil {
		return line + ". Its output could not be kept (" + werr.Error() + "); run the command again with --verbose to see it."
	}
	return line + ". Full output, " + fmt.Sprint(bytes.Count(output, []byte("\n"))) + " lines: " + path
}

// FailureError is Failure as an error that still unwraps to err, so a caller
// asking for the exit code finds it.
func FailureError(cmd *exec.Cmd, err error, output []byte) error {
	return &failure{msg: Failure(cmd, err, output), err: err}
}

type failure struct {
	msg string
	err error
}

func (f *failure) Error() string { return f.msg }
func (f *failure) Unwrap() error { return f.err }

// firstWords is the start of a command line, enough to say which step it was
// without the compose file paths that make up most of it.
func firstWords(args []string, n int) []string {
	var out []string
	for i := 0; i < len(args) && len(out) < n; i++ {
		if args[i] == "-f" && i+1 < len(args) {
			i++
			continue
		}
		w := args[i]
		if len(w) > 40 {
			w = w[:40] + "…"
		}
		out = append(out, w)
	}
	return out
}

// lastLine is the last non-empty line of output, cut to lastLineMax.
func lastLine(output []byte) string {
	lines := strings.Split(strings.TrimRight(string(output), "\r\n\t "), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if l == "" {
			continue
		}
		if len(l) > lastLineMax {
			l = l[:lastLineMax] + "…"
		}
		return l
	}
	return ""
}

// keepOutput writes a failed step's output to a new file in OutputDir and
// removes all but the newest keptOutputs files there.
func keepOutput(cmd *exec.Cmd, output []byte) (string, error) {
	dir := OutputDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, time.Now().Format("20060102-150405")+"-*.log")
	if err != nil {
		return "", err
	}
	header := "$ " + strings.Join(cmd.Args, " ") + "\n\n"
	_, werr := f.Write(append([]byte(header), output...))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return "", werr
	}

	if entries, err := os.ReadDir(dir); err == nil && len(entries) > keptOutputs {
		// Names start with the time, so the order of the names is their age.
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".log") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, name := range names[:max(0, len(names)-keptOutputs)] {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
	return f.Name(), nil
}

type ArgumentsWithArgs struct {
	Arguments
	Args []string `arg:"positional"`
}

func Parse(dest any) any {
	if IsParseArgs && len(os.Args) > 1 {
		argsOrigin := os.Args[2:]
		output, quietMode := dest.(hasOutput)
		if !quietMode {
			argsOrigin = dropQuietFlags(argsOrigin)
		}

		p, err := arg.NewParser(arg.Config{
			IgnoreEnv: true,
		}, dest)

		if err != nil {
			logger.Fatal(err)
		}

		err = p.Parse(argsOrigin)

		// go-arg answers -h/--help and --version with sentinel errors instead of
		// printing anything. Passing them to logger.Fatal turned every
		// "madock <command> --help" into a bare "help requested by user" line.
		if errors.Is(err, arg.ErrHelp) {
			if HelpRenderer != nil {
				HelpRenderer(os.Args[1])
			} else {
				p.WriteHelp(os.Stdout)
			}
			os.Exit(0)
		}
		if errors.Is(err, arg.ErrVersion) {
			fmt.Println("madock " + version.Version)
			os.Exit(0)
		}

		if err != nil {
			logger.Fatal(err)
		}

		if quietMode {
			IsQuiet, err = resolveQuiet(output.outputFlags())
			if err != nil {
				logger.Fatal(err)
			}
		}
	}

	IsParseArgs = false
	return dest
}
