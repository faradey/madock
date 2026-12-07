package proxy

import (
	"fmt"
	"os"
	"strings"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/output"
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
		Aliases:    []string{"proxy:reload"},
		Handler:    ExecuteReload,
		Help:       "Regenerate the proxy config and reload it in place, without downtime. Supports --json (-j): data.reloaded, and on failure data.reason (no_project_running, proxy_disabled, proxy_not_running, reload_refused)",
		Category:   "proxy",
		ArgsType:   new(arg_struct.ControllerGeneralProxy),
		JSONOutput: true,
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
//
// With --json stdout carries one document (output.Writer's contract): on
// success data.reloaded is true; on failure data.reason says which failure it
// was, so a program never has to read the sentence meant for a person.
func ExecuteReload() {
	args := attr.Parse(new(arg_struct.ControllerGeneralProxy)).(*arg_struct.ControllerGeneralProxy)
	var w *output.Writer
	if args.Json {
		w = output.Begin()
	}

	res := reload(reloadDeps{
		project: func() (string, bool) {
			if !configs2.IsHasConfig("") {
				return "", true
			}
			return configs2.GetProjectName(), configs2.GetCurrentProjectConfig()["proxy/enabled"] == "true"
		},
		active:       paths.GetActiveProjects,
		rerender:     docker.RerenderProxy,
		proxyRunning: docker.IsProxyRunning,
	})

	if res.Reason == "" {
		if w != nil {
			w.Print(ReloadJSON{Reloaded: true, Project: res.Project})
			return
		}
		fmtc.SuccessLn("Done")
		return
	}
	if w != nil {
		w.FailWith(ReloadJSON{Reason: res.Reason, Project: res.Project}, "%s", res.Message)
		return
	}
	fmtc.ErrorLn(res.Message)
	fmtc.ToDoLn(res.ToDo)
	os.Exit(1)
}

// The values of data.reason in proxy:reload --json. They are an interface: a
// program branches on them (a server tool that runs the reload before any
// project has started treats no_project_running as "nothing to apply yet").
// They are never renamed; a new failure gets a new value. The sentences beside
// them are for people and may be reworded freely.
const (
	ReasonNoProjectRunning = "no_project_running"
	ReasonProxyDisabled    = "proxy_disabled"
	ReasonProxyNotRunning  = "proxy_not_running"
	ReasonReloadRefused    = "reload_refused"
)

// ReloadJSON is the data of proxy:reload --json, on success and on failure.
type ReloadJSON struct {
	Reloaded bool   `json:"reloaded"`
	Reason   string `json:"reason,omitempty"`
	Project  string `json:"project,omitempty"` // whose behalf the render ran on
}

// reloadDeps is what the reload asks the machine, replaceable in tests.
type reloadDeps struct {
	// project is the project the command runs in ("" outside one) and whether
	// the proxy is enabled for it.
	project      func() (name string, proxyEnabled bool)
	active       func() []string
	rerender     func(project string) error
	proxyRunning func() bool
}

// reloadResult is what happened: Reason is empty on success.
type reloadResult struct {
	Reason  string
	Message string
	ToDo    string
	Project string
}

// reload decides and does the reload; ExecuteReload only says the outcome.
func reload(d reloadDeps) reloadResult {
	current, enabled := d.project()
	if current != "" && !enabled {
		// It used to warn and exit 0: a reload that did not happen read as one
		// that did, to a script and to the exit status alike.
		return reloadResult{Reason: ReasonProxyDisabled, Project: current,
			Message: "Proxy service is disabled for this project, so nothing was reloaded",
			ToDo:    "Run madock service:enable proxy to enable it"}
	}
	name, ok := reloadTarget(current, d.active)
	if !ok {
		return reloadResult{Reason: ReasonNoProjectRunning,
			Message: "No project is running, so the proxy has nothing to serve and was not reloaded",
			ToDo:    "Run madock start in a project, or madock proxy:reload inside one"}
	}

	// The reload cannot create what it needs: it execs inside a container that
	// has to be running already. When it fails, the configuration on disk is
	// written but not applied, and "Done" would report the intent instead of
	// what happened — the caller (a script, or a person who has just changed a
	// host) would carry on believing the proxy serves the new config.
	if err := d.rerender(name); err != nil {
		running := d.proxyRunning()
		message, todo := reloadRefusal(running)
		reason := ReasonReloadRefused
		if !running {
			reason = ReasonProxyNotRunning
		}
		return reloadResult{Reason: reason, Message: message, ToDo: todo, Project: name}
	}
	return reloadResult{Project: name}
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
