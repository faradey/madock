package proxy

import (
	"fmt"
	"os"
	"strings"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	configs2 "github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/paths"
)

func init() {
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:start"},
		Handler:  func() { Execute("start") },
		Help:     "Start proxy",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxy),
	})
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:stop"},
		Handler:  func() { Execute("stop") },
		Help:     "Stop proxy",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxy),
	})
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:restart"},
		Handler:  func() { Execute("restart") },
		Help:     "Restart proxy",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxy),
	})
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:rebuild"},
		Handler:  func() { Execute("rebuild") },
		Help:     "Rebuild proxy",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxy),
	})
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:reload"},
		Handler:  ExecuteReload,
		Help:     "Regenerate the proxy config and reload it in place, without downtime",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxy),
		// Global: the configuration it regenerates is the machine's, not the
		// project's — one proxy for every project, and general settings such
		// as the rate limits or the realip addresses change outside any of them.
		Global: true,
	})
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:prune"},
		Handler:  func() { Execute("prune") },
		Help:     "Prune proxy",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxy),
	})
	command.Register(&command.Definition{
		Aliases:  []string{"proxy:logs"},
		Handler:  ExecuteLogs,
		Help:     "Show proxy logs",
		Category: "proxy",
		ArgsType: new(arg_struct.ControllerGeneralProxyLogs),
		// Global: one proxy serves every project, and "why is it answering 502" is
		// asked from wherever the person is standing. start, stop, restart,
		// rebuild and prune stay project-scoped: they act on the project's own
		// proxy setting.
		Global: true,
	})
}

// ExecuteLogs shows the proxy's own logs. Deliberately not gated on being inside
// a project the way the verbs above are: the proxy is one shared container for
// every project, and the question "why is it answering 502" is usually asked from
// wherever the person happens to be standing.
func ExecuteLogs() {
	args := attr.Parse(new(arg_struct.ControllerGeneralProxyLogs)).(*arg_struct.ControllerGeneralProxyLogs)

	service := args.Service
	if service == "" {
		service = "nginx"
	}
	tail := args.Tail
	if tail == "" {
		tail = "200"
	}

	if args.Follow && !docker.IsProxyRunning() {
		fmtc.ErrorLn("The proxy is not running, so there is nothing to follow")
		fmtc.ToDoLn("Run madock proxy:start")
		os.Exit(1)
	}

	out, err := docker.ProxyLogs(service, args.Follow, tail)
	if args.Follow {
		if err != nil {
			fmtc.ErrorLn(err.Error())
			os.Exit(1)
		}
		return
	}

	if err != nil {
		fmtc.ErrorLn("Could not read the proxy logs: " + err.Error())
		if out != "" {
			fmt.Print(out)
		}
		os.Exit(1)
	}

	if strings.TrimSpace(out) == "" {
		// An empty log and a healthy proxy look identical on screen, so say which
		// one this is rather than printing nothing.
		if docker.IsProxyRunning() {
			fmtc.WarningLn("The " + service + " container has logged nothing yet")
		} else {
			fmtc.WarningLn("The proxy is not running and its " + service + " container has no logs")
			fmtc.ToDoLn("Run madock proxy:start")
		}
		return
	}

	fmt.Print(out)
}

func Execute(flag string) {
	args := attr.Parse(new(arg_struct.ControllerGeneralProxy)).(*arg_struct.ControllerGeneralProxy)

	if configs2.IsHasConfig("") {
		projectName := configs2.GetProjectName()
		projectConf := configs2.GetCurrentProjectConfig()
		if projectConf["proxy/enabled"] == "true" {
			var upErr error
			if flag == "prune" {
				docker.DownNginx(args.Force)
			} else if flag == "stop" {
				docker.StopNginx(args.Force)
			} else if flag == "restart" {
				docker.StopNginx(args.Force)
				upErr = docker.UpNginx(projectName)
			} else if flag == "start" {
				upErr = docker.UpNginx(projectName)
			} else if flag == "rebuild" {
				docker.DownNginx(args.Force)
				upErr = docker.UpNginxWithBuild(projectName, true)
			}
			// docker has already printed why; what is left to say is that
			// the proxy is down, and to say it with the exit status.
			if upErr != nil {
				fmtc.ErrorLn(upErr.Error())
				// A rebuild takes a running proxy down first, and one that has
				// just refused this configuration would not come back.
				if docker.IsProxyRunning() {
					_, todo := reloadRefusal(true)
					fmtc.ToDoLn(todo)
				} else {
					fmtc.ToDoLn("Run madock proxy:rebuild")
				}
				os.Exit(1)
			}
			fmtc.SuccessLn("Done")
		} else {
			fmtc.WarningLn("Proxy service is disabled. Run 'madock service:enable proxy' to enable it")
		}
	} else {
		fmtc.WarningLn("Set up the project")
		fmtc.ToDoLn("Run madock setup")
	}
}

// ExecuteReload regenerates the shared proxy's configuration and reloads nginx
// in place. No container is stopped, so no project goes offline.
//
// It used to reload only: `nginx -s reload` over whatever proxy.conf was on disk,
// and from inside a project only. A general setting — the rate or connection
// limits, the realip addresses madock Pro writes — reached that file only when a
// project started, or through proxy:rebuild, which takes the proxy down and every
// project with it.
//
// Run inside a project it renders on that project's behalf; anywhere else on
// behalf of a running one, since the render needs a project that exists.
func ExecuteReload() {
	attr.Parse(new(arg_struct.ControllerGeneralProxy))

	inProject := configs2.IsHasConfig("")
	current := ""
	if inProject {
		current = configs2.GetProjectName()
		if configs2.GetCurrentProjectConfig()["proxy/enabled"] != "true" {
			fmtc.WarningLn("Proxy service is disabled. Run 'madock service:enable proxy' to enable it")
			return
		}
	}
	name, ok := reloadTarget(current, func() []string { return paths.GetActiveProjects() })
	if !ok {
		fmtc.ErrorLn("No project is running, so the proxy has nothing to serve and was not reloaded")
		fmtc.ToDoLn("Run madock start in a project, or madock proxy:reload inside one")
		os.Exit(1)
	}

	// The reload cannot create what it needs: it execs inside a container that
	// has to be running already. When it fails, the configuration on disk is
	// written but not applied, and "Done" would report the intent instead of
	// what happened — the caller (a script, or a person who has just changed a
	// host) would carry on believing the proxy serves the new config.
	if err := docker.RerenderProxy(name); err != nil {
		message, todo := reloadRefusal(docker.IsProxyRunning())
		fmtc.ErrorLn(message)
		fmtc.ToDoLn(todo)
		os.Exit(1)
	}
	fmtc.SuccessLn("Done")
}

// reloadTarget is whose behalf proxy:reload renders on: the project it runs in,
// else the first project with containers running, else none.
func reloadTarget(current string, active func() []string) (string, bool) {
	if current != "" {
		return current, true
	}
	if running := active(); len(running) > 0 {
		return running[0], true
	}
	return "", false
}

// reloadRefusal says why a reload failed. A running proxy that fails one has
// refused the configuration and goes on serving the old one, with nginx's own
// line printed above this.
func reloadRefusal(running bool) (message, todo string) {
	if !running {
		return "The proxy configuration was not reloaded: the proxy is not running", "Run madock proxy:start"
	}
	return "The proxy refused the configuration and keeps serving the previous one", "Fix what nginx names above, then run madock proxy:reload"
}
