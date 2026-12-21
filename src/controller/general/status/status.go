package status

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/output"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/helper/statustools"
)

func init() {
	command.Register(&command.Definition{
		Aliases:    []string{"status"},
		JSONOutput: true,
		Handler:    Execute,
		Help:       "Show container status. --all lists stopped services too. Supports --json (-j) output",
		Category:   "general",
		ArgsType:   new(arg_struct.ControllerGeneralStatus),
	})
}

type InfoStruct struct {
	Name     string `json:"Name"`
	Project  string `json:"Project"`
	Service  string `json:"Service"`
	State    string `json:"State"`
	ExitCode int    `json:"ExitCode"`
}

type StatusOutput struct {
	Services []ServiceStatus `json:"services"`
	Proxy    []ServiceStatus `json:"proxy"`
	Tools    ToolsStatus     `json:"tools"`
}

type ServiceStatus struct {
	Name    string `json:"name"`
	Service string `json:"service"`
	State   string `json:"state"`
	Running bool   `json:"running"`
	// Orphan marks a container that belongs to this compose project but is not
	// among the services its files declare — left behind by an earlier version
	// of the configuration. Absent for the ordinary case, so a script reading
	// this can treat its presence as the exception it is.
	Orphan bool `json:"orphan,omitempty"`
	// ExitCode is how a stopped service ended, present only for one that is
	// not running. A worker that refused to start used to be missing from the
	// list altogether — absent rather than failed — because `compose ps`
	// shows only running containers; worker-<name> services are now listed
	// stopped too, with this.
	ExitCode *int `json:"exit_code,omitempty"`
}

type ToolsStatus struct {
	CronEnabled bool `json:"cron_enabled"`
	CronRunning bool `json:"cron_running"`
	// CronJobs is how many jobs the container's crontab actually holds, and
	// CronJobsKnown whether that could be established. A running daemon with an
	// empty crontab reads as healthy and runs nothing; -1 means the question
	// could not be asked, which is never rounded down to none.
	CronJobs        int  `json:"cron_jobs"`
	CronJobsKnown   bool `json:"cron_jobs_known"`
	DebuggerEnabled bool `json:"debugger_enabled"`
	// Extra are the tools another edition registered (statustools), each
	// written into the same object as <key>_enabled and <key>_running.
	Extra []extraTool `json:"-"`
}

type extraTool struct {
	key   string
	label string
	state statustools.State
}

// MarshalJSON writes the registered tools as flat fields beside cron's, so a
// program reads supervisor_running the way it reads cron_running.
func (t ToolsStatus) MarshalJSON() ([]byte, error) {
	type plain ToolsStatus
	base, err := json.Marshal(plain(t))
	if err != nil || len(t.Extra) == 0 {
		return base, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(base, &fields); err != nil {
		return nil, err
	}
	for _, e := range t.Extra {
		fields[e.key+"_enabled"], _ = json.Marshal(e.state.Enabled)
		fields[e.key+"_running"], _ = json.Marshal(e.state.Running)
	}
	return json.Marshal(fields)
}

// extraTools asks every registered tool about this project.
func extraTools(projectName string, conf map[string]string) []extraTool {
	var out []extraTool
	for _, t := range statustools.Registered() {
		out = append(out, extraTool{key: t.Key, label: t.Label, state: t.Check(projectName, conf)})
	}
	return out
}

func Execute() {
	args := attr.Parse(new(arg_struct.ControllerGeneralStatus)).(*arg_struct.ControllerGeneralStatus)

	projectName := configs.GetProjectName()
	pp := paths.NewProjectPaths(projectName)

	// Get services status
	servicesData := getContainerStatus(pp.DockerCompose(), true, args.Json)
	if !args.All {
		servicesData = withStoppedWorkers(servicesData)
	}
	knownServices, servicesKnown := definedServices(pp.DockerCompose(), pp.DockerComposeOverride())
	servicesData = markOrphans(servicesData, knownServices, servicesKnown)

	// Get proxy status
	proxyData := getContainerStatus(paths.ProxyDockerCompose(), args.All, args.Json)
	// The proxy has the same problem and a documented instance of it: disabling
	// mailpit leaves its container behind, and it went on being listed as one of
	// the proxy's services.
	knownProxy, proxyKnown := definedServices(paths.ProxyDockerCompose(), "")
	proxyData = markOrphans(proxyData, knownProxy, proxyKnown)

	// Get tools status
	projectConf := configs.GetCurrentProjectConfig()
	toolsStatus := ToolsStatus{
		// Two different questions, and they can disagree. cron_enabled is what
		// the configuration asks for; cron_running is what the container has.
		// Starting cron is a command that can fail, and reporting the setting as
		// if it were the outcome is how a project ends up with nothing on a
		// schedule and a status that says otherwise.
		CronEnabled:     strings.ToLower(projectConf["cron/enabled"]) == "true",
		CronRunning:     docker.CronRunning(projectName),
		DebuggerEnabled: strings.ToLower(projectConf["php/xdebug/enabled"]) == "true",
	}
	if toolsStatus.CronRunning {
		toolsStatus.CronJobs, toolsStatus.CronJobsKnown = docker.CronJobCount(projectName)
	}
	if !toolsStatus.CronJobsKnown {
		toolsStatus.CronJobs = -1
	}
	toolsStatus.Extra = extraTools(projectName, projectConf)

	if args.Json {
		statusOutput := StatusOutput{
			Services: servicesData,
			Proxy:    proxyData,
			Tools:    toolsStatus,
		}
		output.PrintJSON(statusOutput)
		return
	}

	// Text output
	fmtc.TitleLn("Services:")
	if len(servicesData) > 0 {
		for _, val := range servicesData {
			printServiceRow(val, "")
		}
	} else {
		fmtc.WarningLn("No services found")
	}

	fmtc.TitleLn("Proxy:")
	if len(proxyData) > 0 {
		for _, val := range proxyData {
			printServiceRow(val, " ")
		}
	} else {
		fmtc.WarningLn("No services found")
	}

	fmtc.TitleLn("Tools:")
	if toolsStatus.CronRunning {
		// "Cron is running" answers a question nobody asks. What an operator
		// wants to know is whether anything is scheduled, and the daemon can be
		// up with an empty crontab — which is exactly the state a live project
		// sat in, looking healthy, running nothing.
		switch {
		case !toolsStatus.CronJobsKnown:
			fmtc.SuccessLn(" Cron is running (installed jobs: unknown)")
		case toolsStatus.CronJobs == 0:
			fmtc.WarningLn(" Cron is running but no jobs are installed — nothing runs on a schedule")
		case toolsStatus.CronJobs == 1:
			fmtc.SuccessLn(" Cron is running (1 job)")
		default:
			fmtc.SuccessLn(fmt.Sprintf(" Cron is running (%d jobs)", toolsStatus.CronJobs))
		}
	} else if toolsStatus.CronEnabled {
		fmtc.WarningLn(" Cron is enabled but not running")
	} else {
		fmtc.WarningLn(" Cron is not running")
	}

	if toolsStatus.DebuggerEnabled {
		fmtc.SuccessLn(" Debugger is enabled")
	} else {
		fmtc.WarningLn(" Debugger is disabled")
	}

	for _, e := range toolsStatus.Extra {
		text, warning, show := statustools.Line(e.label, e.state)
		switch {
		case !show:
		case warning:
			fmtc.WarningLn(text)
		default:
			fmtc.SuccessLn(text)
		}
	}
}

// printServiceRow writes one line of the human output.
//
// An orphan is printed as a warning whatever its state, and said in words rather
// than left to be inferred from a name the reader is not expecting: a container
// running here is not the project working, it is the previous configuration
// still running, and those two look identical in a list.
func printServiceRow(val ServiceStatus, indent string) {
	row := fmt.Sprintf("%s%s %s", indent, val.Service, val.State)
	if val.ExitCode != nil {
		row += fmt.Sprintf(" (exit %d)", *val.ExitCode)
	}
	if val.Orphan {
		fmtc.WarningLn(row + " — orphan: not in this project's configuration any more")
		return
	}
	if val.Running {
		fmtc.SuccessLn(row)
	} else {
		fmtc.WarningLn(row)
	}
}

// withStoppedWorkers keeps every running service and, of the stopped ones,
// the worker-<name> services: a worker is meant to be up whenever the project
// is, so one that is not is a failure to report. Other stopped containers stay
// out as before — a stopped project would otherwise list every service as
// exited, and one-shot helpers end by design. A service that is restarting is not
// stopped: left out, a crash loop was a service missing from the list.
func withStoppedWorkers(all []ServiceStatus) []ServiceStatus {
	var out []ServiceStatus
	for _, s := range all {
		if s.Running || s.State == "restarting" || strings.HasPrefix(s.Service, "worker-") {
			out = append(out, s)
		}
	}
	return out
}

// getContainerStatus lists the containers of a compose file. strict is for
// --json: a status it cannot read fails the command. The human output warns
// and goes on, since a person reads the warning; a program reads only the
// document, where an empty list says nothing runs.
func getContainerStatus(composePath string, all, strict bool) []ServiceStatus {
	psArgs := []string{"compose", "-f", composePath, "ps", "--format", "json"}
	if all {
		psArgs = append(psArgs, "-a")
	}
	cmd := exec.Command("docker", psArgs...)

	// Separate streams, not CombinedOutput.
	//
	// The error message below needs docker's own words, and CombinedOutput was
	// how it got them — but it also folded docker's warnings into the JSON.
	// Compose writes those to stderr and the data to stdout, so a compose file
	// still carrying the obsolete top-level `version` key put
	// "the attribute `version` is obsolete, it will be ignored" in front of the
	// first object, and every single `madock status` on that project printed
	// "Could not read the container status: invalid character 'i' in literal
	// true (expecting 'r')" — a JSON parser complaining about English.
	//
	// Keeping stderr in its own buffer answers both: the parser sees only data,
	// and the failure message still quotes docker.
	var stderr strings.Builder
	cmd.Stderr = &stderr
	result, err := cmd.Output()
	if err != nil {
		// The output, not just the exit code. `logger.Fatal(err)` printed
		// "exit status 1" and threw away the only sentence that said why —
		// docker's own error, which is in the combined output. On a server
		// where every project answered that way, the message was equally
		// consistent with a missing compose file, a daemon that is not running
		// and a compose file docker refuses to parse, and there was no way to
		// tell from madock at all.
		logger.Fatal(fmt.Errorf("docker compose ps failed for %s: %w\n%s%s", composePath, err, string(result), stderr.String()))
	}

	statusData, err := readStatus(result)
	if err != nil {
		// Reported rather than swallowed. This returned an empty list in
		// silence, which reads as "nothing is running" — the one answer a
		// status command must never give when it does not know. Under --json
		// the warning goes to stderr and the document still said it, so there
		// it fails instead.
		if strict {
			logger.Fatal(fmt.Errorf("could not read the container status of %s: %w", composePath, err))
		}
		fmtc.WarningLn("Could not read the container status: " + err.Error())
		logger.Println(err, string(result))
	}
	return statusData
}

// readStatus reads what `docker compose ps --format json` printed.
func readStatus(result []byte) ([]ServiceStatus, error) {
	var statusData []ServiceStatus
	if len(result) > 0 {
		result = parseJson(result)
		var rawData []InfoStruct
		if err := json.Unmarshal(result, &rawData); err != nil {
			return nil, err
		}
		for _, val := range rawData {
			st := ServiceStatus{
				Name:    val.Name,
				Service: val.Service,
				State:   val.State,
				Running: val.State == "running",
			}
			if !st.Running {
				code := val.ExitCode
				st.ExitCode = &code
			}
			statusData = append(statusData, st)
		}
	}
	return statusData, nil
}

// parseJson turns what `docker compose ps --format json` prints into a JSON
// array.
//
// Compose emits one object per line rather than an array, so the count decides
// the shape: two services look like `{…}\n{…}` and one looks like `{…}`. This
// used to wrap only when it found a `}{` boundary, so a stack with exactly one
// service was handed to the array decoder as a bare object, failed to decode,
// and — because the error was swallowed — was reported as no services at all.
//
// Seen in the field: disabling mailpit left the proxy with nginx alone, and
// `status` began answering "Proxy: No services found" while every site it was
// serving stayed up.
func parseJson(data []byte) []byte {
	str := strings.TrimSpace(string(data))
	if str == "" {
		return []byte("[]")
	}

	// Some versions print a real array already.
	if strings.HasPrefix(str, "[") {
		return []byte(str)
	}

	var objects []string
	for _, line := range strings.Split(str, "\n") {
		line = strings.TrimSpace(line)
		// Only objects. Every line compose prints here is one, so anything else
		// is docker talking rather than answering — a deprecation warning, a
		// credential-helper notice, an update banner. The caller now reads
		// stdout alone, which keeps those on stderr where they belong, but a
		// warning has reached stdout before and the cost of ignoring one is a
		// line of prose, while the cost of parsing one is the whole status.
		if strings.HasPrefix(line, "{") {
			objects = append(objects, line)
		}
	}

	return []byte("[" + strings.Join(objects, ",") + "]")
}
