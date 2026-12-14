package memory

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/output"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/docker"
)

func init() {
	command.Register(&command.Definition{
		Aliases:    []string{"memory"},
		Handler:    Execute,
		Help:       "Show a container's memory from its cgroup: usage now, the kernel's peak since it started, the limit and OOM kills. --watch samples it over time; --container takes any container. Supports --json (-j)",
		Category:   "general",
		ArgsType:   new(arg_struct.ControllerGeneralMemory),
		JSONOutput: true,
		// A container named by docker name is not a project's, so the question
		// can be asked from anywhere — a test harness starts its own.
		GlobalWith: []string{"--container", "-c"},
	})
}

// Why the cgroup and not `docker stats`: docker stats has no peak at all, and
// sampling it misses what matters. An OpenSearch container was OOM-killed at a
// 4g limit by a spike shorter than two seconds that no poller saw. The kernel
// keeps memory.peak for every cgroup — the highest usage it ever charged, exact,
// not sampled — and memory.events counts the OOM kills. Both are read from inside
// the container, where /sys/fs/cgroup is the container's own cgroup.
//
// Nor the application's own figures: OpenSearch's os.mem.used inside a container
// reports the Docker VM, and its JVM heap is a part of what the cgroup charges.

const minIntervalMs = 100

// target is one container to read, with the service it serves when it belongs
// to the project ("" for a container named by --container).
type target struct {
	Service   string
	Container string
}

// Reading is one container's memory at one moment.
type Reading struct {
	Service   string `json:"service,omitempty"`
	Container string `json:"container"`
	// Current is memory.current: what the cgroup is charged now.
	Current int64 `json:"current_bytes"`
	// Peak is memory.peak: the highest Current since the container started.
	// Nil when the kernel does not keep it (older than 5.19).
	Peak *int64 `json:"peak_bytes"`
	// Limit is memory.max. Nil means no limit.
	Limit *int64 `json:"limit_bytes"`
	// OOMKills is oom_kill from memory.events: processes the kernel killed in
	// this cgroup for want of memory.
	OOMKills int64  `json:"oom_kills"`
	Error    string `json:"error,omitempty"`
}

// Sample is one --watch reading.
type Sample struct {
	At       time.Time `json:"at"`
	Current  int64     `json:"current_bytes"`
	Peak     *int64    `json:"peak_bytes"`
	OOMKills int64     `json:"oom_kills"`
}

// Watch is the result of a --watch run.
type Watch struct {
	Service    string   `json:"service,omitempty"`
	Container  string   `json:"container"`
	IntervalMs int      `json:"interval_ms"`
	Limit      *int64   `json:"limit_bytes"`
	Samples    []Sample `json:"samples"`
	Summary    Summary  `json:"summary"`
}

// Summary says what the window held.
type Summary struct {
	Samples        int    `json:"samples"`
	HighestSampled int64  `json:"highest_sampled_bytes"`
	PeakAtStart    *int64 `json:"peak_at_start_bytes"`
	PeakAtEnd      *int64 `json:"peak_at_end_bytes"`
	// NewPeak is true when the kernel's peak rose during the window: the
	// container reached PeakAtEnd at some moment between two samples or on one,
	// and that figure is exact whatever the interval was.
	NewPeak        bool  `json:"new_peak_in_window"`
	OOMKillsStart  int64 `json:"oom_kills_at_start"`
	OOMKillsEnd    int64 `json:"oom_kills_at_end"`
	OOMKillsWindow int64 `json:"oom_kills_in_window"`
}

func Execute() {
	args := attr.Parse(new(arg_struct.ControllerGeneralMemory)).(*arg_struct.ControllerGeneralMemory)

	targets, err := chooseTargets(args)
	if err != nil {
		fail(args.Json, err.Error())
	}

	if args.Watch {
		if len(targets) != 1 {
			fail(args.Json, "--watch reads one container: name a service or --container")
		}
		if args.Interval < minIntervalMs {
			fail(args.Json, fmt.Sprintf("--interval %d is below %d ms: each sample is a read inside the container, and finer than that measures the sampling", args.Interval, minIntervalMs))
		}
		if args.Duration < 1 {
			fail(args.Json, "--duration must be at least one second")
		}
		runWatch(targets[0], args)
		return
	}

	readings := make([]Reading, 0, len(targets))
	failed := false
	for _, t := range targets {
		r, err := readOnce(t)
		if err != nil {
			r = Reading{Service: t.Service, Container: t.Container, Error: err.Error()}
			failed = true
		}
		readings = append(readings, r)
	}

	if args.Json {
		_ = output.PrintJSON(map[string]any{"containers": readings})
	} else {
		printReadings(readings)
	}
	if failed {
		command.Fail()
	}
}

// chooseTargets settles which containers to read: the one --container names,
// one service of the project, or every running service of it.
func chooseTargets(args *arg_struct.ControllerGeneralMemory) ([]target, error) {
	if args.Container != "" {
		if args.Name != "" || args.Service != "" {
			return nil, errors.New("--container names a container; a service name with it would be a second answer to the same question. Name one")
		}
		return []target{{Container: args.Container}}, nil
	}

	if args.Name != "" && args.Service != "" && args.Name != args.Service {
		return nil, fmt.Errorf("two services asked for at once: %q and --service %q. Name one", args.Name, args.Service)
	}
	service := args.Service
	if service == "" {
		service = args.Name
	}

	states, err := docker.ServiceStates(configs.GetProjectName())
	if err != nil {
		return nil, fmt.Errorf("cannot list the project's containers: %v", err)
	}
	return pickTargets(states, service)
}

// pickTargets is chooseTargets' decision without docker.
func pickTargets(states []docker.ServiceState, service string) ([]target, error) {
	var running []target
	var names []string
	for _, s := range states {
		names = append(names, s.Service)
		if service != "" && s.Service != service {
			continue
		}
		if s.State != "running" {
			if service != "" {
				return nil, fmt.Errorf("service %q is %s, not running: a stopped container has no cgroup to read", service, s.State)
			}
			continue
		}
		running = append(running, target{Service: s.Service, Container: s.Name})
	}

	if service != "" && len(running) == 0 {
		sort.Strings(names)
		if len(names) == 0 {
			return nil, fmt.Errorf("no service %q: the project has no containers — run `madock start` first", service)
		}
		return nil, fmt.Errorf("no service %q in this project. Its services: %s", service, strings.Join(names, ", "))
	}
	if len(running) == 0 {
		return nil, errors.New("no running containers in this project — run `madock start` first")
	}

	sort.Slice(running, func(i, j int) bool { return running[i].Service < running[j].Service })
	return running, nil
}

// probeScript prints the limit once, then `count` samples `interval` apart:
//
//	max <memory.max>
//	s <memory.current> <memory.peak or -> <oom_kill>
//
// Shell builtins only, apart from sleep: images differ in what they ship, and
// every one madock runs has a shell.
//
// It first says its own pid, because killing the client does not stop it:
// docker keeps the exec running after `docker exec` is gone — measured, the
// loop went on in the container after the client took SIGINT. So an
// interrupted watch kills it by that pid, and the count bounds it in case
// that kill never arrives (a dropped ssh session).
func probeScript(count int, interval time.Duration) string {
	return fmt.Sprintf(`echo "pid $$"
d=/sys/fs/cgroup
[ -r $d/memory.current ] || { echo nocgroup2; exit 3; }
read m < $d/memory.max; echo "max $m"
i=0
while :; do
  read c < $d/memory.current
  p=-; [ -r $d/memory.peak ] && read p < $d/memory.peak
  k=0; while read a b; do [ "$a" = oom_kill ] && k=$b; done < $d/memory.events
  echo "s $c $p $k"
  i=$((i+1)); [ $i -ge %d ] && break
  sleep %s
done`, count, strconv.FormatFloat(interval.Seconds(), 'f', 3, 64))
}

// errNoCgroup2 is a container whose kernel keeps the memory controller the old
// way. Said, not guessed around: v1 has no memory.peak equivalent per container
// that survives the same reading.
var errNoCgroup2 = errors.New("this container has no cgroup v2 memory files (/sys/fs/cgroup/memory.current); cgroup v1 is not read")

func readOnce(t target) (Reading, error) {
	probe := []string{"sh", "-c", probeScript(1, 0)}
	cmd, err := docker.PrepareContainerExec(t.Container, "", false, probe...)
	if err != nil {
		return Reading{}, err
	}
	out, runErr := cmd.Output()
	docker.NotifyExecDone(t.Container, probe, runErr)

	// docker's own refusal — "No such container", a stopped one — comes first:
	// with it there is no output, and "answered nothing" would hide the reason.
	r, parseErr := parseReading(string(out))
	if errors.Is(parseErr, errNoCgroup2) {
		return Reading{}, parseErr
	}
	if runErr != nil {
		return Reading{}, execError(t.Container, runErr)
	}
	if parseErr != nil {
		return Reading{}, parseErr
	}
	r.Service, r.Container = t.Service, t.Container
	return r, nil
}

// parseReading reads the one-sample output of probeScript.
func parseReading(out string) (Reading, error) {
	var r Reading
	var seenMax, seenSample bool
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "nocgroup2":
			return Reading{}, errNoCgroup2
		case "max":
			limit, err := parseLimit(fields)
			if err != nil {
				return Reading{}, err
			}
			r.Limit, seenMax = limit, true
		case "s":
			s, err := parseSample(fields)
			if err != nil {
				return Reading{}, err
			}
			r.Current, r.Peak, r.OOMKills, seenSample = s.Current, s.Peak, s.OOMKills, true
		}
	}
	if !seenMax || !seenSample {
		return Reading{}, fmt.Errorf("could not tell: the container answered %q", strings.TrimSpace(out))
	}
	return r, nil
}

func parseLimit(fields []string) (*int64, error) {
	if len(fields) != 2 {
		return nil, fmt.Errorf("could not read memory.max from %q", strings.Join(fields, " "))
	}
	if fields[1] == "max" {
		return nil, nil
	}
	v, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("could not read memory.max from %q", fields[1])
	}
	return &v, nil
}

func parseSample(fields []string) (Sample, error) {
	if len(fields) != 4 {
		return Sample{}, fmt.Errorf("could not read a sample from %q", strings.Join(fields, " "))
	}
	current, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return Sample{}, fmt.Errorf("could not read memory.current from %q", fields[1])
	}
	var peak *int64
	if fields[2] != "-" {
		v, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return Sample{}, fmt.Errorf("could not read memory.peak from %q", fields[2])
		}
		peak = &v
	}
	kills, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return Sample{}, fmt.Errorf("could not read oom_kill from %q", fields[3])
	}
	return Sample{Current: current, Peak: peak, OOMKills: kills}, nil
}

// execError keeps docker's own words: "No such container: x" is the answer, and
// an ExitError printed alone reads "exit status 1".
func execError(container string, err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if msg := strings.TrimSpace(string(exitErr.Stderr)); msg != "" {
			return fmt.Errorf("cannot read %s: %s", container, msg)
		}
	}
	return fmt.Errorf("cannot read %s: %v", container, err)
}

// runWatch samples one container inside a single exec, so the interval is the
// container's own sleep rather than docker's start-up time per sample.
func runWatch(t target, args *arg_struct.ControllerGeneralMemory) {
	interval := time.Duration(args.Interval) * time.Millisecond
	count := int(time.Duration(args.Duration)*time.Second/interval) + 1

	probe := []string{"sh", "-c", probeScript(count, interval)}
	cmd, err := docker.PrepareContainerExec(t.Container, "", false, probe...)
	if err != nil {
		fail(args.Json, err.Error())
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fail(args.Json, err.Error())
	}
	if err := cmd.Start(); err != nil {
		fail(args.Json, execError(t.Container, err).Error())
	}

	// Ctrl+C ends the window, not the command: the samples so far are the
	// answer, and the summary is printed over them. The sampler inside is
	// killed by its pid first — the client going does not stop it — and the
	// client after it.
	var samplerPid atomic.Int64
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(interrupted)
	go func() {
		<-interrupted
		if pid := samplerPid.Load(); pid > 0 {
			stopSampler(t.Container, pid)
		}
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()

	w := Watch{Service: t.Service, Container: t.Container, IntervalMs: args.Interval}
	if !args.Json {
		label := t.Container
		if t.Service != "" {
			label = t.Service + " (" + t.Container + ")"
		}
		fmtc.TitleLn(fmt.Sprintf("Memory of %s every %d ms for up to %ds — Ctrl+C ends it with the summary", label, args.Interval, args.Duration))
	}

	var parseErr error
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "pid":
			if len(fields) == 2 {
				if pid, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
					samplerPid.Store(pid)
				}
			}
		case "nocgroup2":
			parseErr = errNoCgroup2
		case "max":
			if w.Limit, err = parseLimit(fields); err != nil {
				parseErr = err
			} else if !args.Json {
				fmt.Printf("  limit %s\n", limitText(w.Limit))
			}
		case "s":
			s, err := parseSample(fields)
			if err != nil {
				parseErr = err
				continue
			}
			s.At = time.Now()
			w.Samples = append(w.Samples, s)
			if !args.Json {
				fmt.Printf("  %s  current %10s   peak %10s   oom kills %d\n",
					s.At.Format("15:04:05.000"), formatBytes(s.Current), peakText(s.Peak), s.OOMKills)
			}
		}
	}
	runErr := cmd.Wait()
	docker.NotifyExecDone(t.Container, probe, runErr)

	if parseErr != nil {
		fail(args.Json, parseErr.Error())
	}
	if len(w.Samples) == 0 {
		msg := "no samples read"
		if s := strings.TrimSpace(stderr.String()); s != "" {
			msg = "cannot read " + t.Container + ": " + s
		} else if runErr != nil {
			msg = execError(t.Container, runErr).Error()
		}
		fail(args.Json, msg)
	}

	w.Summary = summarize(w.Samples)
	if args.Json {
		_ = output.PrintJSON(w)
		return
	}
	printSummary(w)
}

// stopSampler kills the in-container loop of an interrupted watch. Best effort:
// should it fail, the loop still ends on its own count.
func stopSampler(container string, pid int64) {
	kill := []string{"kill", strconv.FormatInt(pid, 10)}
	cmd, err := docker.PrepareContainerExec(container, "", false, kill...)
	if err != nil {
		return
	}
	runErr := cmd.Run()
	docker.NotifyExecDone(container, kill, runErr)
}

// summarize says what a window of samples held.
func summarize(samples []Sample) Summary {
	var s Summary
	s.Samples = len(samples)
	if len(samples) == 0 {
		return s
	}
	first, last := samples[0], samples[len(samples)-1]
	for _, x := range samples {
		if x.Current > s.HighestSampled {
			s.HighestSampled = x.Current
		}
	}
	s.PeakAtStart, s.PeakAtEnd = first.Peak, last.Peak
	s.NewPeak = first.Peak != nil && last.Peak != nil && *last.Peak > *first.Peak
	s.OOMKillsStart, s.OOMKillsEnd = first.OOMKills, last.OOMKills
	s.OOMKillsWindow = last.OOMKills - first.OOMKills
	return s
}

func printSummary(w Watch) {
	s := w.Summary
	fmt.Println()
	fmtc.TitleLn("Summary")
	span := w.Samples[len(w.Samples)-1].At.Sub(w.Samples[0].At).Round(time.Millisecond)
	fmt.Printf("  samples            %d over %s, every %d ms\n", s.Samples, span, w.IntervalMs)
	fmt.Printf("  highest sampled    %s\n", formatBytes(s.HighestSampled))
	fmt.Printf("  kernel peak        %s at start, %s at end\n", peakText(s.PeakAtStart), peakText(s.PeakAtEnd))
	switch {
	case s.PeakAtEnd == nil:
		fmtc.WarningLn("  this kernel keeps no memory.peak: the highest sample is all there is, and a spike between samples is not in it")
	case s.NewPeak:
		fmt.Printf("  new peak in window %s — exact, from the kernel, whatever fell between samples\n", formatBytes(*s.PeakAtEnd))
	default:
		fmt.Printf("  new peak in window none: the container's highest since start (%s) was before this window\n", formatBytes(*s.PeakAtEnd))
	}
	fmt.Printf("  limit              %s\n", limitText(w.Limit))
	if s.OOMKillsWindow > 0 {
		fmtc.ErrorLn(fmt.Sprintf("  oom kills          %d in this window (%d since start)", s.OOMKillsWindow, s.OOMKillsEnd))
	} else {
		fmt.Printf("  oom kills          none in this window (%d since start)\n", s.OOMKillsEnd)
	}
}

func printReadings(readings []Reading) {
	sw, cw := len("SERVICE"), len("CONTAINER")
	for _, r := range readings {
		sw, cw = max(sw, len(r.Service)), max(cw, len(r.Container))
	}
	row := fmt.Sprintf("%%-%ds  %%-%ds", sw, cw)

	fmt.Printf(row+"  %10s  %10s  %10s  %9s\n", "SERVICE", "CONTAINER", "CURRENT", "PEAK", "LIMIT", "OOM KILLS")
	for _, r := range readings {
		service := r.Service
		if service == "" {
			service = "-"
		}
		if r.Error != "" {
			fmt.Printf(row+"  ", service, r.Container)
			fmtc.ErrorLn(r.Error)
			continue
		}
		fmt.Printf(row+"  %10s  %10s  %10s  %9d\n", service, r.Container,
			formatBytes(r.Current), peakText(r.Peak), limitText(r.Limit), r.OOMKills)
	}
	fmt.Println()
	fmt.Println("PEAK is the kernel's highest charge since the container started (memory.peak): exact, not sampled.")
}

// formatBytes prints binary units: limits are set as 4g and heaps as 2g, and a
// decimal 4.29 GB next to them reads as a different number.
func formatBytes(b int64) string {
	const unit = 1024
	switch {
	case b >= unit*unit*unit:
		return fmt.Sprintf("%.2f GiB", float64(b)/(unit*unit*unit))
	case b >= unit*unit:
		return fmt.Sprintf("%.1f MiB", float64(b)/(unit*unit))
	case b >= unit:
		return fmt.Sprintf("%.1f KiB", float64(b)/unit)
	}
	return fmt.Sprintf("%d B", b)
}

func peakText(p *int64) string {
	if p == nil {
		return "unknown"
	}
	return formatBytes(*p)
}

func limitText(l *int64) string {
	if l == nil {
		return "none"
	}
	return formatBytes(*l)
}

func fail(asJSON bool, msg string) {
	if asJSON {
		_ = output.PrintJSONError(msg)
	} else {
		fmtc.ErrorLn(msg)
	}
	os.Exit(1)
}
