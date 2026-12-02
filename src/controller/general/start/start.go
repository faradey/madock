package start

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/controller/platform"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	configs2 "github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/matrixcheck"
	"github.com/faradey/madock/v4/src/helper/paths"
)

func init() {
	command.Register(&command.Definition{
		Aliases:  []string{"start"},
		Handler:  Execute,
		Help:     "Start containers",
		Category: "general",
		ArgsType: new(arg_struct.ControllerGeneralStart),
	})
}

func Execute() {
	ExecuteWith(attr.Parse(new(arg_struct.ControllerGeneralStart)).(*arg_struct.ControllerGeneralStart))
}

// ExecuteWith starts the containers from arguments somebody else has already
// parsed.
//
// It exists for `restart`, which has to read the command line *before* it stops
// anything, and cannot then let this function parse again: attr.Parse answers
// only the first call in a process — every later one returns the zero struct —
// so a second parse here would silently drop --with-chown.
func ExecuteWith(args *arg_struct.ControllerGeneralStart) {
	if configs2.IsHasConfig("") {
		projectName := configs2.GetProjectName()
		projectConf := configs2.GetProjectConfig(projectName)
		platformName := projectConf["platform"]
		startTime := time.Now()

		// Before compose recreates anything: see docker.CarryToPersisted.
		if err := docker.CarryToPersisted(projectName, projectConf); err != nil {
			fmtc.ErrorLn(err.Error())
			os.Exit(1)
		}

		matrixcheck.Warn(projectConf, projectConf["path"])

		// A committed setting nothing reads looks like a choice the project made.
		for _, r := range configs2.RetiredKeysInProject(projectConf["path"]) {
			fmtc.WarningIconLn("\"" + r.Key + "\" in .madock/config.xml (scope " + r.Scope + ") is no longer read and changes nothing. Set " + r.Instead + " instead.")
		}

		fmtc.TitleLn("Starting containers...")

		// Meant to run from now on, also when the start below fails: a reboot
		// brings it up again (paths.DownFile).
		if err := paths.ClearDown(projectName); err != nil {
			fmtc.WarningIconLn("Could not record that \"" + projectName + "\" is meant to run, so a server reboot will leave it down: " + err.Error())
		}

		handler := platform.GetOrDefault(platformName)
		handler.Start(projectName, args.WithChown, projectConf)

		elapsed := time.Since(startTime).Round(time.Second)
		fmt.Println("")

		// "up" returning zero only says the containers were created. Report a
		// service whose main process is already gone instead of claiming
		// success and leaving the reason in a log nobody has been told to read.
		dead, orphans := docker.NotRunningAndOrphans(projectName)

		// A leftover is not a failure and must not be reported as one. It is a
		// container from a service the stack no longer declares — switching
		// `nginx/enabled` off leaves one behind — and it keeps the compose
		// project label, so `ps -a` goes on listing it after the service is
		// gone. Said as "nginx — exited" it accuses a service that this project
		// does not have, on every start, while `status` does not list it at all.
		if len(orphans) > 0 {
			names := make([]string, 0, len(orphans))
			for _, service := range orphans {
				names = append(names, service.Service)
			}
			fmtc.WarningIconLn("Left over from a service this project no longer has: " + strings.Join(names, ", "))
			fmtc.ToDoLn("madock rebuild   # recreates the stack and clears them")
		}

		proxyDown := docker.ReportProxyDown(projectConf)

		if len(dead) > 0 {
			fmtc.WarningIconLn(fmt.Sprintf("Containers started in %s, but some are not running:", elapsed))
			for _, service := range dead {
				line := "  " + service.Service + " — " + service.State
				if service.ExitCode != 0 {
					line += fmt.Sprintf(" (exit %d)", service.ExitCode)
				}
				fmtc.WarningLn(line)
			}
			fmtc.ToDoLn("madock logs -s <service>")
		}

		if docker.StartFailed(dead, proxyDown) {
			command.Fail()
		}

		if len(dead) > 0 || proxyDown {
			return
		}

		fmtc.SuccessIconLn(fmt.Sprintf("Containers started in %s", elapsed))
	} else {
		fmtc.WarningIconLn("Set up the project")
		fmtc.ToDoLn("Run madock setup")
	}
}
