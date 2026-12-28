package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	configs2 "github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/configs/aruntime/project"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
)

// ComposeProjectName returns the compose project name madock uses when
// generating docker-compose.yml. Containers/volumes/networks created by
// `docker compose up` are labelled with this exact string under
// com.docker.compose.project, which lets us find them later without the
// compose file (e.g. after the project directory was already removed,
// or when a different madock binary handles the cleanup).
//
// Normalised the way Compose normalises it: the label of project ShopU is
// madock_shopu. Without that the removal by label found nothing for any name
// with a capital letter, and project:purge reported such a project completely
// removed with its containers and volumes still there.
func ComposeProjectName(projectName string) string {
	return configs2.NormalizeComposeName("madock_" + projectName)
}

// forceRemoveByLabel cleans up containers (and optionally volumes,
// networks, and images) that carry the compose project label for
// `projectName`. Used as a fallback in Down/Kill when the compose file
// is gone — `docker compose down` cannot operate without it, but the
// docker resources themselves still exist and need to be removed.
// It is also safe to call after a successful `compose down`: compose
// has already removed everything it owned, so the queries below come
// back empty and the cleanup is a no-op.
func forceRemoveByLabel(projectName string, withVolumes bool) {
	labelFilter := "label=com.docker.compose.project=" + ComposeProjectName(projectName)

	// Containers first — they hold references to the network they sit on.
	if ids := dockerQuery("ps", "-aq", "--filter", labelFilter); len(ids) > 0 {
		dockerRun("rm", append([]string{"-f"}, ids...)...)
	}

	if withVolumes {
		if vols := dockerQuery("volume", "ls", "-q", "--filter", labelFilter); len(vols) > 0 {
			dockerRun("volume", append([]string{"rm", "-f"}, vols...)...)
		}
		// -a, or an image an earlier build left untagged is not listed: changing
		// db/version builds the db image anew under the same tag, `compose down
		// --rmi all` takes only the tagged one, and `docker images` leaves
		// <none>:<none> out (Docker 29.8.2). project:remove left the old
		// database image behind on every version change; project:orphans,
		// which asks with -a, then listed it as a project with no entry.
		if imgs := dockerQuery("image", "ls", "-a", "-q", "--filter", labelFilter); len(imgs) > 0 {
			dockerRun("rmi", append([]string{"-f"}, imgs...)...)
		}
	}

	if nets := dockerQuery("network", "ls", "-q", "--filter", labelFilter); len(nets) > 0 {
		dockerRun("network", append([]string{"rm"}, nets...)...)
	}
}

// Discard removes every container, volume, image and network that carries the
// project's compose label, compose file or not. For undoing a project that was
// never finished — a clone that failed half way — and nothing else: everything
// it finds is the project's own, and its volumes go with it.
func Discard(projectName string) {
	forceRemoveByLabel(projectName, true)
}

// dockerQuery runs `docker <subject> <args…>` and returns whitespace-
// separated tokens from stdout. Returns nil on any error so callers can
// just check `len(...) > 0` before acting.
func dockerQuery(subject string, args ...string) []string {
	out, err := exec.Command("docker", append([]string{subject}, args...)...).Output()
	if err != nil {
		return nil
	}
	return strings.Fields(strings.TrimSpace(string(out)))
}

// dockerRun runs `docker <subject> <args…>` and swallows errors. The
// cleanup helpers are best-effort — surfacing failures (e.g. a network
// that's still attached to something else) adds noise without giving
// the user anything actionable.
func dockerRun(subject string, args ...string) {
	_ = exec.Command("docker", append([]string{subject}, args...)...).Run()
}

// UpWithBuild starts both nginx proxy and project containers with build
func UpWithBuild(projectName string, withChown bool) {
	if err := UpNginxWithBuild(projectName, true); err != nil {
		fmtc.WarningIconLn(err.Error())
		command.Fail()
	}
	UpProjectWithBuildRefresh(projectName, withChown)
}

// Down stops project containers. When the compose file is present it
// goes through `docker compose down`; when it isn't (e.g. the project
// dir was already removed, or another madock binary owns the compose
// files), it falls back to scanning docker by the compose project
// label so orphan containers/volumes/networks/images still get cleaned.
func Down(projectName string, withVolumes bool) {
	WaitForDatabaseInit(projectName)

	pp := paths.NewProjectPaths(projectName)
	composeFile := pp.DockerCompose()
	composeFileOS := pp.DockerComposeOverride()
	if paths.IsFileExist(composeFile) {
		profilesOn := []string{
			"compose",
			"-f",
			composeFile,
			"-f",
			composeFileOS,
		}

		profilesOn = append(profilesOn, "down")

		if withVolumes {
			profilesOn = append(profilesOn, "-v")
			profilesOn = append(profilesOn, "--rmi")
			profilesOn = append(profilesOn, "all")
		}

		cmd := exec.Command("docker", profilesOn...)
		err := attr.Run(cmd)
		if err != nil {
			fmt.Println(err)
		}
	}

	// Label-based sweep — handles the no-compose-file case and also
	// catches any leftovers that compose missed.
	forceRemoveByLabel(projectName, withVolumes)
}

// ServiceState is one row of `docker compose ps -a` for a project.
type ServiceState struct {
	Service  string `json:"Service"`
	Name     string `json:"Name"`
	State    string `json:"State"`
	ExitCode int    `json:"ExitCode"`
}

// HasContainers reports whether the project has any containers at all, running
// or stopped.
//
// `docker compose start` wakes existing containers and succeeds with nothing to
// do when there are none — exit zero, no output, a fraction of a second. The
// start command took that for success, so a project whose containers had been
// removed reported as started and was not. It is how a fresh clone behaved:
// clone removes the containers to load the copied data, and the configuration
// fingerprint still matched, so nothing suggested recreating them.
//
// An unanswerable docker returns true: that is not evidence of an empty
// project, and creating containers on a false negative is the more expensive
// mistake.
func HasContainers(projectName string) bool {
	pp := paths.NewProjectPaths(projectName)
	composeFile := pp.DockerCompose()
	if !paths.IsFileExist(composeFile) {
		return false
	}

	out, err := exec.Command("docker", "compose", "-f", composeFile, "-f", pp.DockerComposeOverride(),
		"ps", "-a", "--format", "json").Output()
	if err != nil {
		return true
	}

	// The snapshot helper does not count. It belongs to the same compose project
	// but is not a service of the project proper — it exists to read volumes
	// while the real containers are down, and project:clone leaves it behind
	// stopped. Counting it made a freshly cloned project look populated, so
	// `start` woke the helper and reported success while the project had no
	// database at all.
	for _, entry := range parseComposePS(out) {
		if entry.Service != "snapshot" {
			return true
		}
	}
	return false
}

// MissingServices returns the services the stack declares that have no
// container at all, running or stopped, or nil when docker cannot be asked.
//
// `docker compose start` wakes the containers that exist and says nothing
// about the ones that do not, so a stack that is partly there starts partly.
// A narrowed recreate leaves the same gap: it creates the services whose
// definition changed and trusts the record about the rest.
func MissingServices(projectName string) []string {
	declared := DeclaredServices(projectName)
	if declared == nil {
		return nil
	}
	entries, err := ServiceStates(projectName)
	if err != nil {
		return nil
	}
	return missingFrom(declared, entries)
}

// missingFrom is the decision on its own, testable without a daemon.
func missingFrom(declared map[string]bool, entries []ServiceState) []string {
	present := make(map[string]bool, len(entries))
	for _, entry := range entries {
		present[entry.Service] = true
	}
	var missing []string
	for service := range declared {
		if !present[service] {
			missing = append(missing, service)
		}
	}
	sort.Strings(missing)
	return missing
}

// NotRunning returns the project's services that are not running.
//
// It exists because "started successfully" was being printed on the strength
// of `docker compose up` returning zero, which only says the containers were
// created. A container whose main process is not a daemon — a Node service
// running a command that exits, say — is gone seconds later, and until
// somebody read the log there was nothing to go on: start said success and
// status, asked in between, honestly said running.
func NotRunning(projectName string) []ServiceState {
	dead, _ := NotRunningAndOrphans(projectName)
	return dead
}

// NotRunningAndOrphans splits what `docker compose ps -a` returns into the two
// things it mixes: services of this stack that are not running, and containers
// left over from services the stack no longer declares.
//
// `ps -a` lists containers by compose project label, and a label outlives the
// service. Turn a service off — `nginx/enabled=false` on a project with no web
// surface, say — and its container stays behind, exited, wearing the label for
// ever. Reported as "nginx — exited" it reads as a service that failed to
// start, on every single start, while `status` (which reads the compose file)
// does not list nginx at all. Two commands then disagree about a service that
// does not exist, and the one raising the alarm is the one that is wrong.
//
// Found on a project with `nginx/enabled=false` and no web surface at all, so
// the warning could never be anything but noise there.
//
// The classification needs to know what the stack declares. When that cannot be
// established, everything is reported as before — a check that cannot tell must
// not invent a new category, and the old behaviour is the safe one.
func NotRunningAndOrphans(projectName string) (dead []ServiceState, orphans []ServiceState) {
	entries, err := settledStates(projectName)
	if err != nil {
		// Nothing to report rather than a false alarm: a docker that cannot be
		// asked is not evidence that a service died.
		return nil, nil
	}
	return classifyStates(entries, DeclaredServices(projectName))
}

// serviceStatesNow, restartCountsNow and restartGrace are replaceable in tests.
var (
	serviceStatesNow = ServiceStates
	restartCountsNow = RestartCounts
	restartGrace     = 30 * time.Second
	restartPoll      = time.Second
)

// RestartCounts returns docker's RestartCount for each named container, keyed by
// the name as `compose ps` gives it, or an error when docker cannot be asked.
//
// `compose ps` has no such column, and the state it does have cannot see a crash
// loop: docker restarts a dead container after 100 ms, so a service that lives
// under a second between deaths is `running` in almost every sample.
func RestartCounts(names []string) (map[string]int, error) {
	if len(names) == 0 {
		return map[string]int{}, nil
	}
	args := append([]string{"inspect", "--format", "{{.Name}} {{.RestartCount}}"}, names...)
	out, err := exec.Command("docker", args...).Output()
	if err != nil {
		return nil, composeError(err)
	}
	return parseRestartCounts(out), nil
}

// parseRestartCounts reads lines of "/name count". A line it cannot read is left
// out, which makes that container unknown rather than calm or looping.
func parseRestartCounts(out []byte) map[string]int {
	counts := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		var n int
		if _, err := fmt.Sscanf(fields[1], "%d", &n); err != nil {
			continue
		}
		counts[strings.TrimPrefix(fields[0], "/")] = n
	}
	return counts
}

// countsOf asks for the restart counts of the containers in entries. nil means
// they could not be had, and the caller decides by state alone, as before.
func countsOf(entries []ServiceState) map[string]int {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Name != "" && (entry.State == "running" || entry.State == "restarting") {
			names = append(names, entry.Name)
		}
	}
	counts, err := restartCountsNow(names)
	if err != nil {
		return nil
	}
	return counts
}

// restartedBetween names the services whose container docker restarted between
// two samples of counts. Either sample unknown means nobody is named.
func restartedBetween(entries []ServiceState, before, after map[string]int) map[string]bool {
	grew := map[string]bool{}
	if before == nil || after == nil {
		return grew
	}
	for _, entry := range entries {
		b, okB := before[entry.Name]
		a, okA := after[entry.Name]
		if okB && okA && a > b {
			grew[entry.Service] = true
		}
	}
	return grew
}

// settledStates is ServiceStates, given time when a service is restarting or has
// not yet proved it can stay up.
//
// With a restart policy a service that keeps dying is never "exited": start said
// "Containers started" and exited 0 over an nginx in `Restarting (1)`, and the page
// answered 502. But restarting right after `up` can also be a service waiting for a
// database, so it gets a chance. Measured on a VM with a process that exits at once:
// docker's restarts came at about 7, 13 and 26 s, each pause double the last, so 30 s
// lets through whatever is ready by the third, and only a project that has a service
// restarting waits at all. restart_policy=no, the default, never does.
//
// State alone cannot see the commonest crash loop. docker restarts a dead
// container after 100 ms, doubling the pause each time, so a service that dies
// within a second of starting — an nginx that rejects a vhost, restart_policy
// keeping it — is `running` in nearly every sample for its first seconds. Measured
// on a 2-CPU VM with such an nginx living 0.7 s: start exited 0 in 8 runs of 9, and
// so did a second sample taken a second later. What does tell is docker's
// RestartCount, which no sample can land between: it grows each time the container
// dies and is brought back. So a service is restarting when its state says so or
// when its count grew since the last sample, and calm only after two samples in a
// row with neither. A start where nothing is restarting takes one extra sample a
// restartPoll later to see whether a count moves; that is what it costs. A service
// still not calm when the grace runs out is reported as `restarting`, whatever its
// last sample said. When the counts cannot be read the decision falls back to
// state alone, the behaviour before.
//
// A database can live longer than both samples and still be in a loop: one whose
// InnoDB recovery fails dies only when it gets to that, and start exited 0 over it
// (reported from a server, 2026-12-16). So one that has just started is watched
// until its log says it takes connections, see databaseProven. One that is merely
// slow is not a failure: it is called restarting only if it did restart.
func settledStates(projectName string) ([]ServiceState, error) {
	entries, err := serviceStatesNow(projectName)
	if err != nil {
		return nil, err
	}
	counts := countsOf(entries)

	time.Sleep(restartPoll)
	next, err := serviceStatesNow(projectName)
	if err != nil {
		return nil, err
	}
	nextCounts := countsOf(next)
	grew := restartedBetween(next, counts, nextCounts)
	restarting := anyRestarting(entries) || anyRestarting(next) || len(grew) > 0
	entries, counts = next, nextCounts
	waiting := unprovenDatabases(entries)
	if !restarting && len(waiting) == 0 {
		return entries, nil
	}

	// calmFor counts each service's samples in a row with no sign of a restart.
	calmFor := map[string]int{}
	restarted := map[string]bool{}
	note := func(entries []ServiceState, grew map[string]bool) {
		for _, entry := range entries {
			if entry.State == "restarting" || grew[entry.Service] {
				calmFor[entry.Service] = 0
				restarted[entry.Service] = true
			} else {
				calmFor[entry.Service]++
			}
		}
	}
	settled := func(entries []ServiceState) bool {
		for _, entry := range entries {
			if calmFor[entry.Service] < 2 {
				return false
			}
		}
		return len(unprovenDatabases(entries)) == 0
	}
	note(entries, grew)

	if restarting {
		fmtc.WarningErrLn("A service is restarting, giving it up to " + restartGrace.String() + " to come up")
	}
	for deadline := time.Now().Add(restartGrace); time.Now().Before(deadline); {
		time.Sleep(restartPoll)
		next, err := serviceStatesNow(projectName)
		if err != nil {
			return nil, err
		}
		nextCounts := countsOf(next)
		grew := restartedBetween(next, counts, nextCounts)
		entries, counts = next, nextCounts
		note(entries, grew)
		if settled(entries) {
			return entries, nil
		}
	}
	for service := range unprovenDatabases(entries) {
		if restarted[service] {
			calmFor[service] = 0
		} else {
			calmFor[service] = 2
			fmtc.WarningErrLn(service + " is running and does not take connections yet; madock logs -s " + service + " shows what it is doing")
		}
	}
	return markUnsettled(entries, calmFor), nil
}

// markUnsettled reports as `restarting` every service the grace did not see calm,
// so a loop whose last sample happened to catch it alive is not called up.
func markUnsettled(entries []ServiceState, calmFor map[string]int) []ServiceState {
	out := make([]ServiceState, len(entries))
	for i, entry := range entries {
		out[i] = entry
		if calmFor[entry.Service] < 2 && entry.State == "running" {
			out[i].State = "restarting"
		}
	}
	return out
}

func anyRestarting(entries []ServiceState) bool {
	for _, entry := range entries {
		if entry.State == "restarting" {
			return true
		}
	}
	return false
}

// classifyStates is the decision on its own: which stopped containers belong to
// the stack and which are left over from a service it no longer has.
//
// declared == nil means "could not be established", and then nothing is called
// an orphan.
func classifyStates(entries []ServiceState, declared map[string]bool) (dead []ServiceState, orphans []ServiceState) {
	for _, entry := range entries {
		if entry.State == "running" {
			continue
		}
		if declared != nil && !declared[entry.Service] {
			orphans = append(orphans, entry)
			continue
		}
		dead = append(dead, entry)
	}
	return dead, orphans
}

// StartFailed is the exit status of `start` and `rebuild`: whether what they
// report means the project is not up. A service that ended by itself with
// status 0 has done its job, as a one-shot in an override does, and is only
// reported.
func StartFailed(dead []ServiceState, proxyDown bool) bool {
	if proxyDown {
		return true
	}
	for _, service := range dead {
		if service.State != "exited" || service.ExitCode != 0 {
			return true
		}
	}
	return false
}

// DeclaredServices returns the services this project's compose files define, or
// nil when docker cannot be asked.
//
// It asks compose rather than reading the YAML: an override file may add a
// service, and a service present only there would otherwise be mistaken for a
// leftover — the exact error this function exists to prevent, made by the code
// meant to catch it.
func DeclaredServices(projectName string) map[string]bool {
	pp := paths.NewProjectPaths(projectName)
	composeFile := pp.DockerCompose()
	if !paths.IsFileExist(composeFile) {
		return nil
	}
	out, err := exec.Command("docker", "compose", "-f", composeFile, "-f", pp.DockerComposeOverride(),
		"config", "--services").Output()
	if err != nil {
		return nil
	}
	declared := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		if name := strings.TrimSpace(line); name != "" {
			declared[name] = true
		}
	}
	if len(declared) == 0 {
		return nil
	}
	return declared
}

// parseComposePS reads `docker compose ps --format json` in both shapes it
// comes in: NDJSON from newer compose, a single JSON array from older.
func parseComposePS(psOutput []byte) []ServiceState {
	var entries []ServiceState
	for _, line := range strings.Split(string(psOutput), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			var batch []ServiceState
			if err := json.Unmarshal([]byte(line), &batch); err == nil {
				entries = append(entries, batch...)
			}
			continue
		}
		var one ServiceState
		if err := json.Unmarshal([]byte(line), &one); err == nil && one.Service != "" {
			entries = append(entries, one)
		}
	}
	return entries
}

// Stop stops the project's containers without removing them. Unlike Down it
// leaves the containers in place, so a later Start brings the project back
// without recreating or rebuilding anything — which is what a snapshot needs:
// the data directory has to be quiet, not gone.
func Stop(projectName string) error {
	WaitForDatabaseInit(projectName)

	pp := paths.NewProjectPaths(projectName)
	composeFile := pp.DockerCompose()
	if !paths.IsFileExist(composeFile) {
		return nil
	}
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-f", pp.DockerComposeOverride(), "stop")
	return attr.Run(cmd)
}

// UpService brings one service of the project up on its own, without the
// services it depends on — for work that needs that one container running and
// nothing else, such as clearing a cloned broker before the application that
// would consume from it exists. StopService puts it down again.
func UpService(projectName, service string) error {
	pp := paths.NewProjectPaths(projectName)
	cmd := exec.Command("docker", "compose", "-f", pp.DockerCompose(), "-f", pp.DockerComposeOverride(), "up", "-d", "--no-deps", service)
	return attr.Run(cmd)
}

// StopService stops one service of the project.
func StopService(projectName, service string) error {
	pp := paths.NewProjectPaths(projectName)
	cmd := exec.Command("docker", "compose", "-f", pp.DockerCompose(), "-f", pp.DockerComposeOverride(), "stop", service)
	return attr.Run(cmd)
}

// RemoveService stops one service of the project and removes its container,
// keeping its volumes. A service that was never created is not an error.
func RemoveService(projectName, service string) error {
	pp := paths.NewProjectPaths(projectName)
	cmd := exec.Command("docker", "compose", "-f", pp.DockerCompose(), "-f", pp.DockerComposeOverride(), "rm", "--stop", "--force", service)
	return attr.Run(cmd)
}

// Start starts containers that already exist. It does not create or rebuild
// anything — see UpProjectWithBuild for that.
func Start(projectName string) error {
	pp := paths.NewProjectPaths(projectName)
	composeFile := pp.DockerCompose()
	if !paths.IsFileExist(composeFile) {
		return nil
	}
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-f", pp.DockerComposeOverride(), "start")
	return attr.Run(cmd)
}

// Kill forcefully stops project containers. Falls back to a
// label-based `docker kill` if the compose file is missing.
func Kill(projectName string) {
	pp := paths.NewProjectPaths(projectName)
	composeFile := pp.DockerCompose()
	composeFileOS := pp.DockerComposeOverride()
	if paths.IsFileExist(composeFile) {
		profilesOn := []string{
			"compose",
			"-f",
			composeFile,
			"-f",
			composeFileOS,
		}

		profilesOn = append(profilesOn, "kill")

		cmd := exec.Command("docker", profilesOn...)
		err := attr.Run(cmd)
		if err != nil {
			fmt.Println(err)
		}
		return
	}

	// No compose file — kill running containers by compose project label.
	labelFilter := "label=com.docker.compose.project=" + ComposeProjectName(projectName)
	if ids := dockerQuery("ps", "-q", "--filter", labelFilter); len(ids) > 0 {
		dockerRun("kill", ids...)
	}
}

// ensureBindMountSources creates the host directories the generated stack binds
// into containers, before docker gets the chance to.
//
// Docker creates a missing bind-mount source itself, and the daemon runs as
// root — so a directory the project needs appears owned by root, inside the
// user's own project. Two things then break, both quietly: Medusa's download
// step saw a project directory that was no longer empty and skipped cloning the
// starter, and `project:remove` could not delete what it had not created.
//
// Creating them here means they belong to whoever ran madock, which is the
// answer to both. Only paths under the project's own `src` mount are touched,
// and only when missing.
func ensureBindMountSources(composeFile string) {
	data, err := os.ReadFile(composeFile)
	if err != nil {
		return
	}

	runDir := paths.GetRunDirPath()
	// `- ./src/<relative path>:<container path>` is how the templates bind a
	// piece of the project. Named volumes and absolute paths are not ours to
	// create.
	pattern := regexp.MustCompile(`(?m)^\s*-\s*\./src/([^:\s]+):`)
	for _, match := range pattern.FindAllStringSubmatch(string(data), -1) {
		relative := strings.TrimSuffix(match[1], "/")
		if relative == "" || strings.Contains(relative, "..") {
			continue
		}
		target := filepath.Join(runDir, relative)
		if paths.IsFileExist(target) {
			continue
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			logger.Println("could not create the bind-mount directory "+target+":", err)
		}
	}
}

// ReclaimProjectFiles hands the project directory back to whoever runs madock.
//
// Containers run as root unless something says otherwise, so anything they
// write during a build or a dev server belongs to root on the host too —
// Medusa's `.medusa/client/` is the one that showed up first. The user cannot
// delete it, which is how `project:remove`, a command whose whole promise is to
// leave nothing behind, ended with "permission denied" and a directory still
// there.
//
// Best effort by design: it runs before the containers are taken down so the
// project's own image is available, and a failure is reported rather than
// fatal. Removal has to continue either way — stopping at this point would
// leave the user with both the files and the containers.
// ChownWorkdirSkippingMadock returns a shell command that chowns dir to uid:gid
// but leaves a read-only `.madock` mounted inside it alone. Every container that
// mounts the project code mounts `.madock` read-only over it — so a process in
// the container cannot plant a compose override the host's next start would run —
// and a plain `chown -R` of the workdir then stops on "Read-only file system".
// The control plane is host configuration and is not the container's to own.
func ChownWorkdirSkippingMadock(uid, gid, dir string) string {
	return "find " + dir + " -name .madock -prune -o -exec chown " + uid + ":" + gid + " {} +"
}

func ReclaimProjectFiles(projectName string) {
	usr, err := user.Current()
	if err != nil {
		logger.Println("could not tell who is running madock:", err)
		return
	}

	projectConf := configs2.GetProjectConfig(projectName)
	workdir := projectConf["workdir"]
	if workdir == "" {
		workdir = "/var/www/html"
	}
	service := configs2.ResolveMainService(projectConf, "php")
	container := GetContainerName(projectConf, projectName, service)

	own := ChownWorkdirSkippingMadock(usr.Uid, usr.Gid, workdir)
	runDir := paths.GetRunDirPath()
	viaContainer := func() ([]byte, error) {
		return exec.Command("docker", "exec", "-u", "root", container, "sh", "-c", own).CombinedOutput()
	}
	// The container may already be gone — a project that was stopped, or one
	// whose stack failed to come up. A throwaway container mounting the same
	// directory does the same job and needs nothing of the project.
	viaThrowaway := func() ([]byte, error) {
		return exec.Command("docker", "run", "--rm",
			"-v", runDir+":/madock-target",
			"--entrypoint", "sh", "alpine:3",
			"-c", "chown -R "+usr.Uid+":"+usr.Gid+" /madock-target").CombinedOutput()
	}
	for _, line := range reclaim(viaContainer, viaThrowaway, workdir+" through "+container, runDir) {
		logger.Println(line)
	}
}

// reclaim tries the project's container, then a throwaway one, and returns what
// is worth telling. A stopped project is the case the throwaway exists for, so
// the first attempt failing says nothing on its own: it was printed on every
// removal of a stopped project, as an error, ahead of a removal that worked.
// It is reported only when the second attempt fails too, with both reasons.
func reclaim(viaContainer, viaThrowaway func() ([]byte, error), first, second string) []string {
	out, err := viaContainer()
	if err == nil {
		return nil
	}
	firstLine := fmt.Sprintf("could not reclaim %s: %v %s", first, err, strings.TrimSpace(string(out)))
	out, err = viaThrowaway()
	if err == nil {
		return nil
	}
	return []string{firstLine, fmt.Sprintf("could not reclaim %s: %v %s", second, err, strings.TrimSpace(string(out)))}
}

// prepareHomeDirs makes sure the host directories a project links into exist,
// and returns the home directory holding them.
//
// A project's `composer` and `ssh` entries under aruntime are symlinks to
// ~/.composer and ~/.ssh, and every application container bind-mounts
// ~/.ssh/known_hosts. A machine that has never used ssh — a fresh server, a CI
// runner, a container — has none of that, and the symlink then dangles: Docker
// finds something at the path, cannot make a directory of it, and the stack
// dies with "mkdir .../ssh: file exists", which says nothing about ssh. So
// create them, the way ~/.composer already was.
func prepareHomeDirs() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	if !paths.IsFileExist(home + "/.composer") {
		paths.MakeDirsByPath(home + "/.composer")
	}

	if !paths.IsFileExist(home + "/.ssh") {
		if err = os.Chmod(paths.MakeDirsByPath(home+"/.ssh"), 0700); err != nil {
			return "", err
		}
	}

	// The mount is the file, not the directory. Left absent, Docker creates a
	// *directory* named known_hosts inside the container's .ssh, and ssh then
	// fails on every host key with an error about a directory.
	if !paths.IsFileExist(home + "/.ssh/known_hosts") {
		file, createErr := os.OpenFile(home+"/.ssh/known_hosts", os.O_CREATE|os.O_WRONLY, 0600)
		if createErr != nil {
			return "", createErr
		}
		if err = file.Close(); err != nil {
			return "", err
		}
	}

	return home, nil
}

// UpProjectWithBuild starts project containers with build, fetching only the
// images this machine does not already have.
//
// This is the ordinary path — creating containers, recreating them after a
// config change, recovering from a failed `compose start`. None of those is a
// reason to go and look for a newer image, and madock-pro's branch environments
// call it too, so the signature is left alone deliberately: the better default
// reaches every caller without a coordinated version bump across two
// repositories.
func UpProjectWithBuild(projectName string, withChown bool) {
	upProjectWithBuild(projectName, withChown, false, nil)
}

// UpProjectWithBuildRefresh is the same, and also looks for newer images.
//
// Only rebuild and clone want this. It is what the pull was added for in 2021,
// and separating it is what lets every other caller stop asking the registry
// about images it already has.
func UpProjectWithBuildRefresh(projectName string, withChown bool) {
	upProjectWithBuild(projectName, withChown, true, nil)
}

// upProjectWithBuild creates the stack, or — when services are named — only
// those, leaving every other container untouched (`--no-deps` is already
// there; the names narrow `up` to them). The stack record is written by the
// caller when services are named, because the caller still has work to do
// after this returns and a record written early would say "applied" about a
// change that then failed.
func upProjectWithBuild(projectName string, withChown bool, refresh bool, services []string) {
	// --force-recreate below stops whatever is running, and a database that is
	// still initialising must not be stopped: see dbinit.go.
	WaitForDatabaseInit(projectName)

	var err error
	globalComposer := paths.ComposerDir()
	if !paths.IsFileExist(globalComposer) {
		err = os.Chmod(paths.MakeDirsByPath(globalComposer), 0777)
		if err != nil {
			logger.Fatal(err)
		}
	}

	composerGlobalDir, err := prepareHomeDirs()
	if err != nil {
		logger.Fatal(err)
	}

	pp := paths.NewProjectPaths(projectName)

	// Whether this project shares the machine's composer home, or keeps one of
	// its own. Shared is the default and the behaviour madock has always had —
	// see composer_home.go for what each half of the sharing costs.
	//
	// MakeDirsByPath is deliberately NOT called here any more: it created a
	// real directory that the next few lines then deleted, which made the code
	// read as though it were removing something a user had put there.
	projectConf := configs2.GetProjectConfig(projectName)
	sharedHome := !strings.EqualFold(projectConf["php/composer/shared_home"], "false")
	sharedCache := !strings.EqualFold(projectConf["php/composer/shared_cache"], "false")

	notice, composerErr := prepareProjectComposerDir(
		pp.ComposerDir(), composerGlobalDir+"/.composer", sharedHome, sharedCache)
	if composerErr != nil {
		logger.Fatal(composerErr)
	}
	if notice != "" {
		fmt.Println(notice)
	}

	sshDir := pp.SSHDir()

	if fi, err := os.Lstat(sshDir); err == nil {
		if fi.Mode()&os.ModeSymlink != os.ModeSymlink {
			err = os.RemoveAll(sshDir)
			if err == nil {
				err = os.Symlink(composerGlobalDir+"/.ssh", sshDir)
				if err != nil {
					logger.Fatal(err)
				}
			} else {
				fmt.Println(err)
			}
		}
	} else {
		err = os.Symlink(composerGlobalDir+"/.ssh", sshDir)
		if err != nil {
			logger.Fatal(err)
		}
	}

	paths.MakeDirsByPath(pp.RuntimeDir())
	composeFile := pp.DockerCompose()
	composeFileOS := pp.DockerComposeOverride()
	ensureBindMountSources(composeFile)
	profilesOn := []string{
		"compose",
		"-f",
		composeFile,
		"-f",
		composeFileOS,
		"up",
		"--build",
		"--force-recreate",
		"--no-deps",
		"-d",
	}
	profilesOn = append(profilesOn, services...)
	dockerComposePull([]string{"compose", "-f", composeFile, "-f", composeFileOS}, refresh)
	if err = runCompose(profilesOn...); err != nil {
		logger.Fatal(err)
	}

	// The cron daemon lives in the application container and only madock
	// starts it, so a recreated main service comes back with its crontab and
	// no process to run it. Recreating anything else leaves the daemon alone.
	mainService := configs2.ResolveMainService(projectConf, "php")
	if services == nil || contains(services, mainService) {
		if val, ok := projectConf["cron/enabled"]; ok && val == "true" {
			CronExecute(projectName, true, false)
		} else {
			CronExecute(projectName, false, false)
		}
	}

	if withChown {
		usr, _ := user.Current()
		// The service running the application code, not "php" — a Node, Python
		// or Go project has no php container, and reaching for one turned
		// --with-chown into a fatal error on those platforms.
		chownCmd := ChownWorkdirSkippingMadock(usr.Uid, usr.Gid, projectConf["workdir"])
		if mainService == "php" {
			// Only the php image mounts the composer home.
			chownCmd += " && chown -R " + usr.Uid + ":" + usr.Gid + " /var/www/.composer"
		}
		/* for .npm for futures +" && chown -R "+usr.Uid+":"+usr.Gid+" /var/www/.npm" */
		err = ContainerExec(GetContainerName(projectConf, projectName, mainService), "root", true, "bash", "-c", chownCmd)
		if err != nil {
			logger.Fatal(err)
		}
	}

	// The containers now match the generated stack. Recorded last, so a failed
	// up leaves the old record and the next start retries instead of assuming
	// the change went in.
	if services == nil {
		project.RecordApplied(projectName)
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// dockerComposePull fetches the images a compose file names.
//
// `refresh` is the difference between the two reasons this is ever called, and
// it was one reason until 2026-08-29 because compose had no way to say the
// other. It was added in 2021 for exactly one of them — the commit says so:
// "add pulling images from docker hub with rebuild command run" — and a rebuild
// does mean go and see whether there is a newer image. Starting a project does
// not; there it only has to be present.
//
// Told apart, because `docker compose pull` asks the registry about every image
// whether or not the machine already has it. Measured in CI on 2026-08-29: the
// image had just been loaded from a cache, the log said `Loaded image:`, and
// compose reported `Pulling` and then failed on Docker Hub's rate limit. Every
// first start of every installation was paying for a question it knew the
// answer to.
//
// When compose is too old to be told, the old behaviour stands — see
// composeSupportsPullPolicy for why that direction and not the other.
func dockerComposePull(composeFiles []string, refresh bool) {
	err := pullWithFallback(composeFiles, refresh, composeSupportsPullPolicy(), attr.IsQuiet, func(args []string) error {
		cmd := exec.Command("docker", args...)
		return attr.Run(cmd)
	}, func(msg string) { fmtc.WarningLn(msg) })
	if err != nil {
		logger.Fatal(err)
	}
}

// pullWithFallback is dockerComposePull with the docker call passed in.
//
// A refresh that cannot reach the registry falls back to the images already on
// the machine. Before, the failure was fatal, and a rebuild reaches the pull
// after it has taken the containers down — and, when no other project was
// running, the shared proxy too. Seen 2026-11-01: Docker Hub timed out on
// axllent/mailpit during a rebuild, and every site on the machine stayed down
// until somebody ran proxy:start. A newer image is what a refresh is for, not
// what the stack needs to run; one that is missing still fails here.
func pullWithFallback(composeFiles []string, refresh, policySupported, quiet bool, run func([]string) error, warn func(string)) error {
	err := run(pullArgs(composeFiles, refresh, policySupported, quiet))
	if err == nil || !refresh || !policySupported {
		return err
	}
	if fallbackErr := run(pullArgs(composeFiles, false, policySupported, quiet)); fallbackErr != nil {
		return err
	}
	warn("Could not check the registry for newer images (" + err.Error() + "); continuing with the images already on this machine")
	return nil
}

// pullArgs builds the argument list, separated so it can be asserted.
//
// Worth its own function because the green run does not answer this: the e2e
// harness logs a madock command and its duration and keeps the output unless
// the command fails, so a suite that passes says nothing about whether the flag
// was on. Whether compose then honours it is compose's business and documented;
// whether madock asks for it is ours.
func pullArgs(composeFiles []string, refresh, policySupported, quiet bool) []string {
	args := append(append([]string{}, composeFiles...), "pull")
	if !refresh && policySupported {
		args = append(args, "--policy", "missing")
	}
	if quiet {
		args = append(args, "--quiet")
	}

	return args
}

// BuildWithoutCache builds every image of the project anew, its base images
// pulled again, without stopping or recreating anything.
//
// `up --build` reuses the layer cache, and an image installs its packages in a
// layer whose instruction never changes: `apt-get install php8.5-fpm` reads the
// same on the day a security release lands as the day before. Found on
// 2026-10-21, when PHP shipped fixes for two remote code execution bugs and the
// PPA had the packages within hours: a rebuild would have reused the cached
// layer and kept 8.5.11, and nothing in its output would have said so.
//
// Run while the old containers are still serving. The images it leaves are
// what the following `up --build` finds in the cache, so the outage of the
// rebuild stays the length of a recreate rather than of a build from scratch.
//
// It finds them only when both builds start from the same base image, so the
// bases are pulled first and the build goes without --pull. That flag takes the
// base from the registry and leaves the machine's own copy as it was; the
// `up --build` after it starts from that copy, and under an older base the cache
// still holds every old layer. On 2026-12-28 the first build installed PHP
// 8.5.14, and the containers ran 8.5.13 while the rebuild reported success.
func BuildWithoutCache(projectName string) error {
	pp := paths.NewProjectPaths(projectName)
	composeFiles := []string{"compose", "-f", pp.DockerCompose(), "-f", pp.DockerComposeOverride()}
	config, err := exec.Command("docker", append(append([]string{}, composeFiles...), "config", "--format", "json")...).Output()
	if err != nil {
		return fmt.Errorf("reading the compose config: %w", err)
	}

	return buildWithoutCache(composeFiles, config, attr.IsQuiet, func(args []string) error {
		return attr.Run(exec.Command("docker", args...))
	}, func(msg string) { fmtc.WarningLn(msg) })
}

// buildWithoutCache is BuildWithoutCache with the docker calls passed in.
func buildWithoutCache(composeFiles []string, config []byte, quiet bool, run func([]string) error, warn func(string)) error {
	images, complete, err := projectBaseImages(config)
	if err != nil {
		return err
	}
	for _, image := range images {
		args := []string{"pull"}
		if quiet {
			args = append(args, "--quiet")
		}
		if err := run(append(args, image)); err != nil {
			return fmt.Errorf("pulling the base image %s: %w", image, err)
		}
	}
	if !complete {
		warn("Not every base image could be read from the Dockerfiles, so the containers may still get old layers from the cache. " +
			"Check the versions inside them after the rebuild")
	}

	return run(buildWithoutCacheArgs(composeFiles, !complete, quiet))
}

// BuildImages builds the project's images with the cache, as `up --build`
// would, so that the `up --build` after it finds every layer built and only
// recreates the containers.
//
// It exists for the order of a rebuild. The containers used to be taken down
// first and the images built by `up --build` afterwards, so a project was down
// for the whole build: on 2026-11-17 a live Laravel project stopped answering
// for about eleven minutes while its php image was rebuilt from a slow PPA.
// Built while the old containers still run, the outage is the recreate; and a
// build that fails leaves them running.
func BuildImages(projectName string) error {
	pp := paths.NewProjectPaths(projectName)
	cmd := exec.Command("docker", buildImagesArgs([]string{"compose", "-f", pp.DockerCompose(), "-f", pp.DockerComposeOverride()}, attr.IsQuiet)...)
	return attr.Run(cmd)
}

// buildImagesArgs builds the argument list, separated so it can be asserted:
// no --no-cache and no --pull, which is what `up --build` does, or the build
// before the rebuild would differ from the one it is standing in for.
func buildImagesArgs(composeFiles []string, quiet bool) []string {
	args := append(append([]string{}, composeFiles...), "build")
	if quiet {
		args = append(args, "--quiet")
	}

	return args
}

// buildWithoutCacheArgs builds the argument list, separated so it can be
// asserted for the same reason as pullArgs. pull is for base images that could
// not be pulled by name beforehand.
func buildWithoutCacheArgs(composeFiles []string, pull, quiet bool) []string {
	args := append(append([]string{}, composeFiles...), "build", "--no-cache")
	if pull {
		args = append(args, "--pull")
	}
	if quiet {
		args = append(args, "--quiet")
	}

	return args
}

// UpSnapshot starts snapshot container
func UpSnapshot(projectName string) {
	if err := UpSnapshotErr(projectName); err != nil {
		logger.Fatal(err)
	}
}

// UpSnapshotErr starts the snapshot container and returns the failure with
// docker's own words in it, for a caller that has something to undo first.
func UpSnapshotErr(projectName string) error {
	pp := paths.NewProjectPaths(projectName)
	paths.MakeDirsByPath(pp.RuntimeDir())
	composerFile := pp.DockerComposeSnapshot()
	profilesOn := []string{
		"compose",
		"-f",
		composerFile,
		"up",
		"--build",
		"--force-recreate",
		"--no-deps",
		"-d",
	}
	// Under a name of madock's own, never the base's: see HelperImage. Not
	// pulled: no registry has it, and `up` still pulls what a project's own
	// copy of the compose file names instead.
	conf := configs2.GetProjectConfig(projectName)
	image, err := HelperImage(strings.TrimSpace(conf["os/name"]) + ":" + strings.TrimSpace(conf["os/version"]))
	if err != nil {
		return err
	}
	if err := os.Setenv(helperImageEnv, image); err != nil {
		return err
	}
	return runCompose(profilesOn...)
}

// StopSnapshot removes the snapshot container once its work is done.
//
// It used to only stop it. The helper is not a service of the project, so a
// stopped one is a container `start` reports as "Left over from a service this
// project no longer has: snapshot", it keeps the project's network alive on a
// clone whose own containers were never created, and every later snapshot
// recreates it anyway (`--force-recreate`). The volumes it mounted stay.
//
// The network goes with it when nothing else is on it: a clone made with
// --no-start otherwise holds an address pool for a stack that does not exist.
func StopSnapshot(projectName string) {
	pp := paths.NewProjectPaths(projectName)
	composerFile := pp.DockerComposeSnapshot()
	if paths.IsFileExist(composerFile) {
		for _, args := range snapshotHelperRemoval(composerFile) {
			cmd := exec.Command("docker", args...)
			if err := attr.Run(cmd); err != nil {
				fmt.Println(err)
			}
		}
	}
	removeProjectNetworksIfUnused(projectName)
}

// snapshotHelperRemoval kills the helper, then removes it.
//
// Killed, not stopped: its main process is an idle shell that ignores SIGTERM,
// so a stop waited docker's ten seconds and then killed it anyway — the
// `Exited (137)` it was left in. Measured on the test VM: 10.2 s of an 11.0 s
// `project:clone --no-start`, and the same on every snapshot. Its work is done
// by then — the tar processes run through exec and have exited — so there is
// nothing for a graceful stop to let finish.
func snapshotHelperRemoval(composeFile string) [][]string {
	return [][]string{
		{"compose", "-f", composeFile, "kill", "snapshot"},
		{"compose", "-f", composeFile, "rm", "--force", "snapshot"},
	}
}
