package app

import (
	"log"
	"os"
	"sort"
	"strings"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/controller/general/help"
	"github.com/faradey/madock/v4/src/controller/general/isnotdefine"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/output"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/embedded"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/migration"
)

// Run is the main entry point for the madock application.
// It applies migrations, parses the command from os.Args, and dispatches
// to the appropriate registered handler.
func Run(appVersion string) {
	log.SetFlags(log.LstdFlags | log.Lshortfile | log.Lmicroseconds)

	// Everything madock says before the command itself runs — templates
	// unpacked, a migration applied, a refusal to register a nested project,
	// an unmet version requirement — goes to stderr when JSON was asked for.
	// Those are printed with fmt and end in os.Exit, so a caller parsing stdout
	// got a page of coloured text where one document was promised. Now it gets
	// an empty stdout and a non-zero exit, which the contract already defines
	// as a failure. Stdout is handed back to the command just before it runs.
	restoreStdout := func() {}
	if len(os.Args) > 2 && wantsJSON(os.Args[2:]) {
		restoreStdout = divertStdout()
	}

	embedded.ExtractIfNeeded(appVersion)
	migration.Apply(appVersion)

	if len(os.Args) <= 1 {
		help.Execute()
		return
	}

	cmdName := strings.ToLower(os.Args[1])

	if def, ok := command.Get(cmdName); ok {
		// Before the project check, and before the handler. Asking what a command
		// does is not itself a use of a project, so it answers outside one too.
		if !def.PassThrough && wantsHelp(os.Args[2:]) {
			restoreStdout()
			help.ShowCommand(cmdName)
			return
		}

		// Before the project check, because the answer does not depend on where
		// the command was run, and a person who asked for JSON should learn it is
		// not on offer rather than learn about the directory first.
		if !def.PassThrough && !def.JSONOutput && wantsJSON(os.Args[2:]) {
			refuseJSON(cmdName)
			return
		}

		if !command.IsGlobalFor(def, os.Args[2:]) && !configs.IsHasConfig("") {
			refuseOutsideProject(cmdName)
			return
		}
		// A project that says it needs a newer madock is refused before the
		// handler reads anything it might misread. Global commands still run:
		// they are how a person finds out what is installed, and the way out.
		//
		// A project whose config.xml does not parse cannot declare a requirement
		// this could read, and reading it here would Fatalln before any handler —
		// so `stop`, the one command you reach for when a config is broken, could
		// not run. The requirement check is skipped for such a project and the
		// handler decides: `stop` takes the containers down, the rest report the
		// parse error themselves.
		if !command.IsGlobal(def) && configs.ProjectConfigParses(configs.GetProjectName()) == nil {
			if unmet := configs.UnmetVersionRequirements(configs.GetCurrentProjectConfig()); len(unmet) > 0 {
				for _, line := range unmet {
					fmtc.ErrorLn(line)
				}
				fmtc.ToDoLn("Update madock, or ask whoever set the requirement in .madock/config.xml whether it is still needed.")
				os.Exit(1)
			}
		}
		attr.QuietDefault = quietByDefault
		restoreStdout()
		def.Handler()
		if command.Failed() {
			os.Exit(1)
		}
	} else {
		restoreStdout()
		isnotdefine.Execute(cmdName)
	}
}

// quietByDefault is `output/quiet` as this command sees it: the project's
// configuration where there is a project whose config.xml parses, the
// installation's otherwise. Asked only by a command that has a quiet mode and
// was given neither --quiet nor --verbose. A config.xml that does not parse is
// not read here — `stop` is the command for that case, and it must not end on
// the parse error before it has stopped anything.
func quietByDefault() bool {
	if configs.IsHasConfig("") && configs.ProjectConfigParses(configs.GetProjectName()) == nil {
		return configs.GetCurrentProjectConfig()["output/quiet"] == "true"
	}
	return configs.GetGeneralConfig()["output/quiet"] == "true"
}

// wantsHelp reports whether the arguments ask for the command's help.
//
// `--help` only, never `-h`. The short form is a real flag with a real value
// elsewhere — `setup:env -h <host>` — and a dispatcher cannot tell the two apart
// without knowing the command's own flags. Where a command has an argument
// struct, go-arg still answers -h from inside it; where it has none there is
// nothing for -h to collide with, and nothing for it to mean either.
//
// A `--` ends it, because everything after that belongs to whatever the command
// passes it to.
func wantsHelp(argv []string) bool {
	for _, arg := range argv {
		if arg == "--" {
			return false
		}
		if arg == "--help" {
			return true
		}
	}

	return false
}

// wantsJSON reports whether the arguments ask for JSON output.
//
// Exact tokens only, and everything after a `--` belongs to whatever the command
// passes it to — the same rule wantsHelp follows, for the same reason.
func wantsJSON(argv []string) bool {
	return output.Requested(argv)
}

// refuseJSON explains that this command has no JSON output, instead of running
// and printing something else.
//
// The flag is declared once for every command, so until now every command took
// it and almost none of them did anything with it. `db:execute --json` was the
// expensive case: it answered with the mysql client's TSV, and the result was
// archived as a `.json` file holding the carrier accounts — the one set of
// credentials here that nobody can reissue — with a value already corrupted in
// it. Nothing about the command's behaviour could have told anyone.
func refuseJSON(cmdName string) {
	fmtc.ErrorLn(cmdName + " has no JSON output, and --json would have been ignored")

	supported := make([]string, 0)
	for _, def := range command.GetAll() {
		if def.JSONOutput && len(def.Aliases) > 0 {
			supported = append(supported, def.Aliases[0])
		}
	}
	sort.Strings(supported)

	if len(supported) > 0 {
		fmtc.ToDoLn("Commands that do answer in JSON: " + strings.Join(supported, ", "))
	}

	os.Exit(1)
}

// refuseOutsideProject explains why a project command will not run here.
//
// The project name comes from the name of the current directory, so without this
// a command in a directory that is not a project quietly adopted any generated
// files sitting under that name. In the madock source tree itself — a directory
// called "madock", next to runtime leftovers from an older version — `restart`
// therefore ran docker compose against a file from months earlier and failed on an
// empty host name, blaming a service in a project that does not exist.
func refuseOutsideProject(cmdName string) {
	name := configs.GetProjectName()

	fmtc.ErrorLn("This directory is not a madock project, so " + cmdName + " has nothing to act on")

	// A runtime directory without a configuration is the leftover case, and worth
	// naming: it is what made the old behaviour look like a working project.
	//
	// Deliberately not pointing at project:remove. That command derives the
	// project from the current directory and finishes with RemoveAll on it, so on
	// a leftover whose configuration is gone it would delete the directory the
	// person is standing in — and one such leftover is the madock installation
	// itself, whose runtime `src` is a symlink to the source tree.
	leftover := paths.GetExecDirPath() + "/aruntime/projects/" + name
	if paths.IsFileExist(leftover) {
		fmtc.WarningLn("There are leftover generated files for the name '" + name + "' from an earlier project:")
		fmtc.WarningLn("  " + leftover)
		fmtc.ToDoLn("Delete that directory, or run madock setup to make this directory a project")
		os.Exit(1)
	}

	fmtc.ToDoLn("Run madock setup")
	os.Exit(1)
}

// divertStdout points os.Stdout at stderr and returns the function that puts
// it back. Whatever prints with fmt in between — and every subprocess started
// with os.Stdout — writes to stderr.
func divertStdout() func() {
	real := os.Stdout
	os.Stdout = os.Stderr
	return func() { os.Stdout = real }
}
