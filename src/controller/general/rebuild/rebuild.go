package rebuild

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/controller/general/proxy"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/configs/aruntime/project"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/embedded"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/matrixcheck"
	"github.com/faradey/madock/v4/src/helper/paths"
)

func init() {
	command.Register(&command.Definition{
		Aliases:  []string{"rebuild"},
		Handler:  Execute,
		Help:     "Rebuild containers",
		Category: "general",
		ArgsType: new(arg_struct.ControllerGeneralRebuild),
	})
}

func Execute() {
	args := attr.Parse(new(arg_struct.ControllerGeneralRebuild)).(*arg_struct.ControllerGeneralRebuild)

	if configs.IsHasConfig("") {
		projectName := configs.GetProjectName()

		// Before anything is stopped. This command destroys the containers and
		// generates the build context afterwards, so a template whose includes no
		// longer resolve used to end the run with the environment down.
		if project.ReportBrokenIncludes(projectName) {
			os.Exit(1)
		}

		// The one command that cannot wait for the renderer to say it: rebuild
		// takes the containers down and generates the build context afterwards,
		// so a warning from MakeConf would arrive with the environment already
		// gone — which is the failure the check exists for.
		embedded.ReportOnce()

		reportReconciliation(projectName)

		projectConf := configs.GetProjectConfig(projectName)
		matrixcheck.Warn(projectConf, projectConf["path"])

		// --changed compares what the containers were created from, and a
		// fresh build of an unchanged definition looks to it like nothing to
		// do: the new image would be built and left unused.
		if args.NoCache && args.Changed {
			fmtc.ErrorLn("--no-cache and --changed cannot be combined: a rebuilt image from an unchanged definition counts as no change")
			os.Exit(1)
		}

		if err := prepare(projectName, args.NoCache); err != nil {
			fmtc.ErrorLn(err.Error())
			os.Exit(1)
		}

		// A rebuild brings the project up: a reboot brings it up again
		// (paths.DownFile).
		if err := paths.ClearDown(projectName); err != nil {
			fmtc.WarningIconLn("Could not record that \"" + projectName + "\" is meant to run, so a server reboot will leave it down: " + err.Error())
		}

		if args.Changed && rebuildChanged(projectName, args.WithChown) {
			return
		}

		startTime := time.Now()

		// Clear config cache with spinner
		spinner := fmtc.NewSpinner("Preparing environment...")
		spinner.Start()
		if err := docker.ForgetProxyCache(); err != nil {
			spinner.StopWithError("Failed to clear cache")
			logger.Fatal(err)
		}
		spinner.StopWithSuccess("Environment prepared")

		// Stop containers
		fmt.Println("")
		fmtc.TitleLn("Stopping containers...")
		if args.Force {
			docker.Kill(projectName)
		} else {
			docker.Down(projectName, false)
		}
		if len(paths.GetActiveProjects()) == 0 {
			proxy.Execute("stop")
		}

		// Start containers
		fmt.Println("")
		fmtc.TitleLn("Starting containers...")
		docker.UpWithBuild(projectName, args.WithChown)

		// Done
		elapsed := time.Since(startTime).Round(time.Second)
		fmt.Println("")
		// Same honesty as `start`: creating containers is not the same as having
		// them run, and a rebuild is the moment a newly enabled service shows
		// whether it can. Seen with an image built for another architecture —
		// the container was created, started, died on exec, and the rebuild
		// reported success with nothing to suggest looking further.
		// A moment to settle first. A container that cannot exec its entrypoint
		// is reported as "Started" and is gone a breath later, so asking
		// immediately after `up` sees it running and reports success — which is
		// exactly the answer this check exists to stop giving. Two seconds
		// against a rebuild that takes tens of them.
		time.Sleep(2 * time.Second)

		proxyDown := docker.ReportProxyDown(projectConf)

		dead := docker.NotRunning(projectName)
		if len(dead) > 0 {
			fmtc.WarningIconLn(fmt.Sprintf("Rebuild completed in %s, but some services are not running:", elapsed))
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

		fmtc.SuccessIconLn(fmt.Sprintf("Rebuild completed in %s", elapsed))
	} else {
		fmtc.WarningIconLn("Set up the project")
		fmtc.ToDoLn("Run madock setup")
	}
}

// reportReconciliation brings the installed configuration in line with the
// project's and says what that cost.
//
// A rebuild is where this belongs: it is the command that already means "make
// the environment match the configuration", and it is the one people run after
// pulling a change. Doing it on every read would move settings under a command
// that was only asked to print something.
//
// Nothing here is silent. A setting removed from a machine without a word is the
// same class of failure as one that refuses to leave — which is the defect being
// fixed, and it would be a poor trade to swap one for the other.
func reportReconciliation(projectName string) {
	result, err := configs.ReconcileRemovedProjectKeys(projectName)
	if err != nil {
		// Not fatal, and not hidden. The rebuild that follows is still the one
		// that was asked for; what could not be done is named.
		fmtc.WarningLn("Could not compare the installed configuration with the project's: " + err.Error())
		return
	}

	if result.Baseline {
		fmtc.WarningLn("Recorded the project's configuration as the starting point. " +
			"Settings deleted from it will be removed from this installation from the next rebuild on.")
		return
	}

	for _, key := range result.Removed {
		fmtc.WarningLn("Removed " + key + " — it is no longer in the project's configuration")
	}
	for _, key := range result.Kept {
		fmtc.WarningLn("Kept " + key + " — the project removed it, but this machine holds a different value")
	}
	if len(result.Kept) > 0 {
		fmtc.ToDoLn("madock config:unset <key> to drop one of those as well")
	}
}

// rebuildChanged applies only what changed and reports true when that was
// enough. False hands the run back to the full rebuild, which is right when
// the change is global, when a service was removed, or when the question
// could not be answered at all.
//
// This is what a deploy calls. The deployer used to run a full rebuild
// whenever the release's .madock/ tree differed from the last one, and the
// tree differing says nothing about how much: on 2026-09-21 a production
// store paid a database and search restart — five connection refusals in the
// application log and a 500 to a visitor — for a release whose only change was
// the nginx vhost.
//
// Nothing is stopped before the stack is rendered, which is the other half of
// the point: the full rebuild takes the containers down first and generates
// afterwards, so a template that fails to render leaves the environment gone.
func rebuildChanged(projectName string, withChown bool) bool {
	// Render from the current configuration; this is what the diff compares.
	if err := docker.UpNginx(projectName); err != nil {
		fmtc.WarningIconLn(err.Error())
		command.Fail()
	}

	diff := project.DiffStack(projectName)
	switch {
	case !diff.Known:
		// No record of what the containers were created from — the first run
		// after this arrived, or a cleared cache. One full rebuild writes it.
		fmtc.WarningLn("No record of what these containers were created from — rebuilding the whole stack once")
		return false
	case diff.Empty() && project.NeedsRecreate(projectName):
		// The per-service record sees no difference docker would act on, but
		// the whole-stack fingerprint says a generated file changed. Either a
		// file nothing mounts or builds from moved — harmless — or the record
		// missed something it should have seen. The two cannot be told apart
		// here, and only one of them is safe to skip, so neither is.
		fmtc.WarningLn("A generated file changed that no service is recorded as using — rebuilding the whole stack")
		return false
	case diff.Empty():
		fmtc.SuccessIconLn("Nothing changed since these containers were created — nothing to rebuild")
		return true
	case !diff.Narrow():
		fmtc.WarningLn("The change is not one service's own — rebuilding the whole stack")
		return false
	}

	startTime := time.Now()
	fmtc.TitleLn("Applying the change to " + strings.Join(append(append([]string{}, diff.Recreate...), diff.Restart...), ", ") + "...")
	if err := docker.ApplyStackDiff(projectName, diff, withChown); err != nil {
		fmtc.WarningIconLn(err.Error())
		os.Exit(1)
	}
	fmtc.SuccessIconLn(fmt.Sprintf("Applied in %s; every other container was left running", time.Since(startTime).Round(time.Second)))
	return true
}

// The steps prepare runs, as variables so a test can record their order.
var (
	renderStack       = docker.RenderProject
	buildWithoutCache = docker.BuildWithoutCache
	buildImages       = docker.BuildImages
	carryToPersisted  = func(projectName string) error {
		return docker.CarryToPersisted(projectName, configs.GetProjectConfig(projectName))
	}
)

// prepare does what has to happen before anything is taken down: the
// configuration is rendered, the images are built — with the cache, or without
// it for --no-cache — and then a newly persisted Redis, Valkey or RabbitMQ is
// carried into its named volume.
//
// The build is here for every rebuild, not only --no-cache. Left to the
// `up --build` after the containers are down, it was the length of the outage:
// on 2026-11-17 a live Laravel project did not answer for about eleven minutes
// while its php image was rebuilt. Built here, `up --build` finds every layer
// done and the outage is the recreate.
//
// The render is first and is not optional. The full rebuild takes the
// containers down and only then generates the build context, so a value the
// templates cannot assemble used to fail there, with the stack already stopped
// — `docker compose down` had run and the nginx render failed after it. Here
// it fails while everything is still up.
//
// The order is the point. The carry stops the old service to copy its data,
// and a --no-cache build takes minutes; carried first, the service stayed down
// for the whole build — found reading the steps on 2026-10-22 before turning
// persist on for a production queue. Built first, a failed build leaves the
// service untouched as well as the containers.
func prepare(projectName string, noCache bool) error {
	renderStack(projectName)

	if noCache {
		fmtc.TitleLn("Building images without cache...")
		if err := buildWithoutCache(projectName); err != nil {
			return fmt.Errorf("Build failed, nothing was stopped: %w", err)
		}
	} else {
		fmtc.TitleLn("Building images...")
		if err := buildImages(projectName); err != nil {
			return fmt.Errorf("Build failed, nothing was stopped: %w", err)
		}
	}

	// Before anything is taken down: the old container is the only thing that
	// still points at the anonymous volume a newly persisted Redis or Valkey
	// kept its data in.
	return carryToPersisted(projectName)
}
