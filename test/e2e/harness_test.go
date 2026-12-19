//go:build e2e

// Package e2e drives the real madock binary against a real Docker daemon.
//
// These are not unit tests and they are not fast. They exist to answer the one
// question the rest of the suite cannot: does the thing work at all. The golden
// tests prove that a config renders into the files we expect; only running it
// proves those files start a container, that the container is reachable, and
// that the command reports honestly about it.
//
// They never run on a developer's machine. See lima.yaml for why — in short,
// the proxy stack is named `aruntime` in the template rather than derived from
// anything, so a test would not conflict with your work, it would operate on
// the same containers.
//
//	./test/e2e/e2e.sh run
package e2e

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// project is one madock installation with one project in it, isolated from
// every other test by MADOCK_EXEC_DIR and MADOCK_RUN_DIR.
//
// Isolating the exec dir is what makes the tests independent: it holds the
// project registry, the generated runtime and the unpacked docker templates.
// Container names are not isolated by it, which is why each test picks its own
// project name — two tests sharing a name would share containers.
// setupTimeout is how long `madock setup` may take. Setup builds the
// project's images, and the first build in a fresh runner downloads its
// packages: on 2026-10-22 one apt step there took 338 s and another 293 s
// against Ubuntu's archive, and four tests failed on a five-minute limit while
// every other setup in the same run took ten seconds. A setup that really hangs
// still fails, later.
const setupTimeout = 15 * time.Minute

type project struct {
	t       *testing.T
	install *installation
	name    string
	// execDir is the madock installation: registry, runtime, templates.
	execDir string
	// runDir is the project source directory. madock takes the project name
	// from its last path segment.
	runDir string
}

// installation is a madock install directory that projects can share. Most
// tests want one project and do not care; the proxy is the exception, because
// it is shared by every project in an installation and that sharing is the
// thing being tested.
type installation struct {
	t        *testing.T
	root     string
	dir      string
	projects []*project

	proxyReset     bool
	proxyDestroyed bool
}

func newInstallation(t *testing.T) *installation {
	t.Helper()

	binary()

	root := t.TempDir()
	i := &installation{t: t, root: root, dir: filepath.Join(root, "install")}
	if err := os.MkdirAll(i.dir, 0o755); err != nil {
		t.Fatalf("creating %s: %v", i.dir, err)
	}
	if proxyInterface() != "" {
		writeString(t, filepath.Join(i.dir, "config.xml"),
			"<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<config>\n"+proxyInterface()+"</config>\n")
	}

	return i
}

// proxyInterface is the part of an installation's config.xml that publishes the
// shared proxy on one address, or "" where it is published on all of them.
//
// Set by e2e.sh on a machine that already listens on 127.0.0.2:443; see
// share_port_443 there. A test that writes the installation's config.xml itself
// has to carry this along, or the next start of the proxy wants every address.
func proxyInterface() string {
	ip := os.Getenv("MADOCK_E2E_PROXY_IP")
	if ip == "" {
		return ""
	}
	return "    <scopes><default><nginx><interface_ip>" + ip + ":</interface_ip></nginx></default></scopes>\n"
}

// resetProxy removes whatever proxy is running before this installation starts
// anything, once.
//
// The teardown at the end of a test is not enough on its own: a run that is
// interrupted, or that fails before its cleanup, leaves the container up. The
// next run then inherits its certificate and routing and reports on state
// nobody created — a two-project test once passed against a binary with a known
// defect for exactly this reason, and later failed while being served a
// certificate belonging to a project from a different test entirely.
//
// Called before the first `start`, when setup has already written the project
// config the command needs.
func (i *installation) resetProxy(from *project) {
	if i.proxyReset {
		return
	}
	i.proxyReset = true

	if out, err := from.tryRun(3*time.Minute, "proxy:prune", "--force"); err != nil {
		i.t.Logf("could not remove a leftover proxy: %v\n%s", err, out)
	}
}

// destroyProxy removes the shared proxy container, once per installation.
//
// Everything else a test creates is isolated by MADOCK_EXEC_DIR, but the proxy
// is one container per Docker daemon and it outlives the installation that
// started it. Leaving it up lets a later test inherit an earlier one's
// certificate and routing — which is not a theory: a binary built before the
// certificate fix passed this suite once, on state a fixed binary had left
// behind a minute earlier. The test only started telling the two apart after
// this.
//
// It runs from a project that still exists, before any of them is removed:
// `project:remove` deletes the project directory, and madock has nowhere to be
// when its working directory is gone.
func (i *installation) destroyProxy(from *project) {
	if i.proxyDestroyed {
		return
	}
	i.proxyDestroyed = true

	if out, err := from.tryRun(3*time.Minute, "proxy:prune", "--force"); err != nil {
		i.t.Logf("could not remove the proxy: %v\n%s", err, out)
	}
}

// newProject prepares an empty project directory. Nothing is created inside
// madock yet — that is what `setup` does, and it is usually the first thing a
// test wants to assert about.
func newProject(t *testing.T, name string) *project {
	t.Helper()
	return newInstallation(t).project(name)
}

func (i *installation) project(name string) *project {
	t := i.t
	t.Helper()

	p := &project{
		t:       t,
		install: i,
		name:    name,
		execDir: i.dir,
		runDir:  filepath.Join(i.root, name),
	}
	if err := os.MkdirAll(p.runDir, 0o755); err != nil {
		t.Fatalf("creating %s: %v", p.runDir, err)
	}

	// Registered before setup runs, so a test that fails halfway still takes
	// its containers down. Without this a failing run leaves the daemon dirty
	// and the next run fails for a reason that has nothing to do with the code.
	t.Cleanup(p.destroy)

	i.projects = append(i.projects, p)

	return p
}

// projectAt registers a project madock itself put somewhere — a clone made with
// --path — for the same cleanup as every other project. Unlike project, it
// creates nothing: where the directory came from is what the test checks.
func (i *installation) projectAt(name, dir string) *project {
	i.t.Helper()

	p := &project{
		t:       i.t,
		install: i,
		name:    name,
		execDir: i.dir,
		runDir:  dir,
	}
	i.t.Cleanup(p.destroy)
	i.projects = append(i.projects, p)

	return p
}

// run executes a madock command and fails the test if it does not succeed.
func (p *project) run(timeout time.Duration, args ...string) string {
	p.t.Helper()

	if len(args) > 0 && args[0] == "start" {
		p.install.resetProxy(p)
	}

	out, err := p.tryRun(timeout, args...)
	if err != nil {
		p.t.Fatalf("madock %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}

	// Anything that regenerates the runtime is swept for template syntax that
	// was copied out instead of evaluated. It costs milliseconds and it is
	// checked here rather than in one test because the interesting renders
	// belong to the platform tests: Magento, Shopware and Medusa each pull in
	// snippets a `custom` project never touches. See placeholders_test.go.
	if len(args) > 0 {
		switch args[0] {
		case "start", "rebuild", "setup":
			p.requireRendered()
		}
	}

	return out
}

// runWithInput executes a madock command that asks a question, answering it
// from the string given. Commands that cannot be driven by flags — snapshot
// restore chooses from a numbered list and has none — can only be tested this
// way.
func (p *project) runWithInput(timeout time.Duration, input string, args ...string) string {
	p.t.Helper()

	out, err := p.tryRunWithInput(timeout, input, args...)
	if err != nil {
		p.t.Fatalf("madock %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// tryRun executes a madock command and hands back whatever happened. Use it
// when the failure is the thing being tested.
func (p *project) tryRun(timeout time.Duration, args ...string) (string, error) {
	return p.tryRunWithInput(timeout, "", args...)
}

func (p *project) tryRunWithInput(timeout time.Duration, input string, args ...string) (string, error) {
	p.t.Helper()
	return p.tryRunWith(timeout, input, nil, args...)
}

// tryRunWith is the full form: input on stdin and extra environment variables.
//
// The environment is not decoration for these tests — MADOCK_USER,
// MADOCK_SERVICE_NAME and MADOCK_WORKDIR are a documented way to redirect any
// exec-shaped command, and they are read in one helper that every one of those
// commands calls. Nothing can drive them except from outside the process.
func (p *project) tryRunWith(timeout time.Duration, input string, env []string, args ...string) (string, error) {
	p.t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, binary(), args...)
	cmd.Dir = p.runDir
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	cmd.Env = append(os.Environ(),
		"MADOCK_EXEC_DIR="+p.execDir,
		"MADOCK_RUN_DIR="+p.runDir,
	)
	cmd.Env = append(cmd.Env, env...)

	started := time.Now()
	out, err := cmd.CombinedOutput()
	p.t.Logf("madock %s (%s)", strings.Join(args, " "), time.Since(started).Round(time.Millisecond))

	if err != nil && strings.Contains(string(out), "address already in use") {
		describePortHolders(p.t)
	}

	if ctx.Err() == context.DeadlineExceeded {
		return string(out), context.DeadlineExceeded
	}
	return string(out), err
}

// destroy removes the project and everything Docker holds for it. Failures are
// reported rather than fatal: cleanup running after an already-failed test
// should not replace the real error with its own.
func (p *project) destroy() {
	if !p.configured() {
		// A test that removed its own project — because removal was the thing
		// it was testing — lands here, and it used to mean the proxy was never
		// taken down. That container is one per daemon and outlives the
		// installation that started it, so the next test inherited a proxy
		// serving somebody else's configuration and its site answered nothing.
		// A whole CI failure was spent finding that out. A test that removes its
		// project must take the proxy with it first, and this says so out loud
		// rather than leaving the next one to discover it.
		if !p.install.proxyDestroyed {
			p.t.Logf("%s was removed by the test itself, so the shared proxy was never taken down — "+
				"call install.destroyProxy(p) before project:remove", p.name)
		}
		return
	}
	p.captureDatabaseLogs()
	p.captureDeadServiceLogs()

	p.install.destroyProxy(p)
	if out, err := p.tryRun(5*time.Minute, "project:remove", "--force", "--name="+p.name); err != nil {
		p.t.Logf("cleanup of %s did not complete: %v\n%s", p.name, err, out)
	}

	// Containers write as root, and some of what they write outlives them: a
	// Medusa install leaves `.medusa/client/` owned by root inside the project.
	// Go's own TempDir cleanup then fails with "permission denied" and marks
	// the test failed after it has already passed — a red result whose cause is
	// housekeeping. Removing it as root is the only way, and it is confined to
	// a directory this test created.
	if out, err := exec.Command("sudo", "rm", "-rf", p.runDir).CombinedOutput(); err != nil {
		p.t.Logf("could not remove %s as root: %v\n%s", p.runDir, err, out)
	}
}

// databaseLogTail is how much of each database log a failure is worth. Enough to
// hold a crash, a recovery and the start-up banner around it; short enough that a
// failing run stays readable.
const databaseLogTail = 120

// captureDatabaseLogs puts the database containers' logs into the test output
// when the test has already failed.
//
// It runs from the teardown, before `project:remove`, because that is the only
// moment they still exist. A CI runner is discarded when the job ends, so a
// database that misbehaved takes the only account of why with it — and the
// failure this exists for is one nobody can reproduce on demand:
// `TestSecondDatabaseImportsIntoItself` failed once in three runs of a full
// suite, passed alone every time, and left nothing behind but the assertion that
// a row was missing. A second occurrence with no logs would be worth as little
// as the first.
//
// Both databases, not just the one a test names: the flake is in an import
// aimed at db2 while db is the one with everything to lose, so the interesting
// question is what each of them was doing. `logs` answers "no such container"
// for a project without db2, which is an expected answer here rather than a
// problem, so it is skipped quietly.
//
// Never on a passing test. Logs are only evidence when something needs
// explaining, and printing them otherwise buries the runs that do.
func (p *project) captureDatabaseLogs() {
	if !p.t.Failed() {
		return
	}

	for _, service := range []string{"db", "db2"} {
		out, err := p.tryRun(2*time.Minute, "logs", "-s", service)
		if err != nil {
			continue
		}
		if strings.TrimSpace(out) == "" {
			continue
		}
		p.t.Logf("--- %s %s: last %d lines of the container log ---\n%s",
			p.name, service, databaseLogTail, lastLines(out, databaseLogTail))
	}
}

// captureDeadServiceLogs does for any service that is not running what
// captureDatabaseLogs does for the databases. With `start` and `setup` exiting 1
// on a dead service, that service is the first thing a failure has to explain,
// and without its log it cannot: seven tests went red on an Elasticsearch that
// exited 1 and left only its name behind.
func (p *project) captureDeadServiceLogs() {
	if !p.t.Failed() {
		return
	}

	// docker, not `status`: that lists a stopped service only when it is a worker.
	out, err := exec.Command("docker", "ps", "-a",
		"--filter", "label=com.docker.compose.project=madock_"+p.name,
		"--format", `{{.Label "com.docker.compose.service"}} {{.State}}`).CombinedOutput()
	if err != nil {
		p.t.Logf("could not list %s's containers: %v\n%s", p.name, err, out)
		return
	}

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		service, state, found := strings.Cut(line, " ")
		// The databases have been printed already, whatever their state.
		if !found || state == "running" || service == "db" || service == "db2" {
			continue
		}
		logs, err := p.tryRun(2*time.Minute, "logs", "-s", service)
		if err != nil {
			p.t.Logf("--- %s %s: %s, and its log could not be read: %v ---\n%s",
				p.name, service, state, err, lastLines(logs, 20))
			continue
		}
		p.t.Logf("--- %s %s: %s, last %d lines of the container log ---\n%s",
			p.name, service, state, databaseLogTail, lastLines(logs, databaseLogTail))
	}
}

// describePortHolders prints who holds the host's listening ports when docker
// could not bind one.
//
// On 2026-12-14 two CI runs on two pull requests lost a whole shard each to
// "failed to bind host port 0.0.0.0:443/tcp: address already in use", raised by
// the shard's very first `madock setup` on a fresh runner — before any test had
// started a proxy. Other shards on the same runner image passed, and a re-run
// of the failed one passed. The log named the port and nothing else, so the
// holder stayed a guess. ss with -p names the process; docker ps names a
// container publishing the port, should one of ours have outlived its test.
//
// Evidence only, like describeProxy: it runs after the failure and asserts
// nothing.
func describePortHolders(t *testing.T) {
	t.Helper()

	for _, argv := range [][]string{
		{"sudo", "ss", "-ltnp"},
		{"docker", "ps", "-a", "--format", "{{.Names}}\t{{.State}}\t{{.Ports}}"},
	} {
		out, err := exec.Command(argv[0], argv[1:]...).CombinedOutput()
		label := strings.Join(argv, " ")
		if err != nil {
			t.Logf("%s could not be run: %v\n%s", label, err, out)
			continue
		}
		t.Logf("--- a port was taken; %s ---\n%s", label, strings.TrimSpace(string(out)))
	}
}

// configured reports whether setup ever got far enough to register the project.
func (p *project) configured() bool {
	_, err := os.Stat(filepath.Join(p.execDir, "projects", p.name, "config.xml"))
	return err == nil
}

// generated returns the path of a file in the project's generated runtime.
func (p *project) generated(relative string) string {
	return filepath.Join(p.execDir, "aruntime", "projects", p.name, relative)
}

// configValue reads one setting as the project actually resolves it, through
// `config:list --json` rather than by parsing config.xml.
//
// Which matters for the values worth reading this way: a password is generated
// at setup and encrypted at rest by the enterprise edition, so the file may hold
// ciphertext while every command sees the plaintext. Asking madock is the only
// way to get what the commands get. Returns "" when the setting is not there.
func (p *project) configValue(key string) string {
	p.t.Helper()

	var payload struct {
		Data struct {
			Config map[string]string `json:"config"`
		} `json:"data"`
	}

	out := p.run(2*time.Minute, "config:list", "--json")
	if err := json.Unmarshal([]byte(jsonPart(out)), &payload); err != nil {
		p.t.Fatalf("config:list --json did not decode: %v\n%s", err, out)
	}
	return payload.Data.Config[key]
}

// binary returns the madock under test, built for linux by e2e.sh.
func binary() string {
	path := os.Getenv("MADOCK_E2E_BIN")
	if path == "" {
		panic("MADOCK_E2E_BIN is not set — run these through ./test/e2e/e2e.sh run")
	}
	return path
}

// listingOnly reports whether this process was asked to print the names of the
// tests rather than run any of them.
//
// `go test -list` still goes through TestMain, so the guard below refused it
// for want of a binary that listing does not need. CI splits the suite across
// runners by asking for that list, and a question that starts no containers
// should not require the thing containers are started with.
func listingOnly() bool {
	for _, arg := range os.Args[1:] {
		if arg == "-test.list" || strings.HasPrefix(arg, "-test.list=") {
			return true
		}
	}

	return false
}

func TestMain(m *testing.M) {
	if os.Getenv("MADOCK_E2E_BIN") == "" && !listingOnly() {
		// A plain `go test -tags=e2e ./...` on a laptop would otherwise start
		// containers on the developer's own daemon, which is exactly what this
		// package exists to avoid.
		println("MADOCK_E2E_BIN is not set — these tests run inside the VM: ./test/e2e/e2e.sh run")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// query runs SQL and waits for the database to be ready to answer.
//
// A container that exists is not a database that accepts connections, and the
// wait is different on the first run of the day from every run after it — so a
// fixed sleep is either flaky or wasteful.
// dbReadyTimeout is how long a database is given to start accepting connections.
//
// Five minutes rather than three because a runner starting two databases at once
// missed the old deadline: the first database's very first query failed the whole
// test after three minutes of `ERROR 2002 (HY000): Can't connect to server`. On a
// laptop the same query answers in seconds, which is why the limit had never been
// reached before CI ran the second-database tests.
const dbReadyTimeout = 5 * time.Minute

func (p *project) query(sql string) string {
	p.t.Helper()
	return p.queryOn("db", sql)
}

// queryOn runs a query against one of the project's databases, waiting for it to
// come up. A container that exists is not a server accepting connections, and every
// caller here has just started or restarted one.
//
// The failure says how long it waited and how many attempts it made, because "never
// succeeded" alone leaves the reader unable to tell a database that never came up
// from a query that was wrong all along.
func (p *project) queryOn(service, sql string) string {
	p.t.Helper()

	command := []string{"db:execute", sql}
	if service != "db" {
		command = []string{"db:execute", "--service", service, sql}
	}

	var out string
	var err error
	attempts := 0
	started := time.Now()
	deadline := started.Add(dbReadyTimeout)
	// 1130 gets a budget rather than an instant verdict. See refusesTheHost.
	refusalDeadline := started.Add(refusalGrace)
	for {
		attempts++
		out, err = p.tryRun(time.Minute, command...)
		if err == nil || time.Now().After(deadline) {
			break
		}
		if refusesTheHost(out) && time.Now().After(refusalDeadline) {
			break
		}
		time.Sleep(5 * time.Second)
	}
	if err != nil {
		p.t.Fatalf("db:execute %q against %s never succeeded in %s over %d attempts: %v\n%s%s",
			sql, service, time.Since(started).Round(time.Second), attempts, err, out, p.databaseDiagnosis(service))
	}
	return out
}

// refusalGrace is how long 1130 is allowed to be wrong about itself.
//
// It used to be zero: the first 1130 ended the wait, which is why a failure
// reads "never succeeded in 0s over 1 attempts". The reasoning was sound as far
// as it went — the account is created once, while the data directory is
// initialised, so a server that is already answering has decided — and it saved
// five minutes and 61 identical attempts on a real grant defect, twice.
//
// What it did not allow for is a server that answers *before* it has finished
// deciding. That case has not been demonstrated: it does not reproduce on a
// developer machine, where the database is ready in a tenth of a second, and the
// three tests it hits are green on every pull-request run and red on the master
// run of the same tree, twice — a difference that is about the machine, not the
// code.
//
// So this is a trade, made deliberately and with the evidence stated: if 1130 is
// permanent the suite now spends this long instead of nothing, and if it is the
// initialisation window it survives. Being wrong costs a minute; the setting it
// replaces cost two red runs on master and an afternoon of guessing.
const refusalGrace = time.Minute

// refusesTheHost reports MariaDB answering 1130, which is the server running and
// refusing the client's address outright — no grant covers it.
func refusesTheHost(out string) bool {
	return strings.Contains(out, "ERROR 1130")
}

// databaseDiagnosis is what the runner is asked for before it is thrown away.
//
// A hosted runner is disposable, so the container that misbehaved is gone by the
// time anyone reads the failure — and the one thing that separates the two
// candidate causes is in its log: a data directory that was initialised prints
// the initialisation banner, one that was reused goes straight to "ready for
// connections" and creates no accounts. Twice now that log was the missing piece.
func (p *project) databaseDiagnosis(service string) string {
	report := p.datadirProvenance(service)

	logs, err := p.tryRun(time.Minute, "logs", "-s", service)
	if err != nil {
		return report + "\n(could not read the " + service + " log: " + err.Error() + ")"
	}

	lines := strings.Split(strings.TrimRight(logs, "\n"), "\n")

	// Both ends, and the first one is the point.
	//
	// This printed the last 40 lines only, which could never answer the
	// question the comment above says it exists for: whether the data
	// directory was initialised. That banner is written at the very start of
	// the log, so tailing it hid exactly the evidence it was meant to show —
	// and a reader then concludes "no banner, so the directory was reused",
	// which is a conclusion drawn from a window the banner cannot appear in.
	// That mistake was made on this suite, from these logs.
	const head, tail = 25, 25
	if len(lines) <= head+tail {
		return report + "\n--- the whole " + service + " log (" + strconv.Itoa(len(lines)) + " lines) ---\n" + strings.Join(lines, "\n")
	}

	return report + "\n--- first " + strconv.Itoa(head) + " lines of the " + service + " log (where initialisation is decided) ---\n" +
		strings.Join(lines[:head], "\n") +
		"\n--- " + strconv.Itoa(len(lines)-head-tail) + " lines omitted ---\n" +
		"--- last " + strconv.Itoa(tail) + " lines ---\n" +
		strings.Join(lines[len(lines)-tail:], "\n")
}

// datadirProvenance asks the database which version created the data directory
// it is running on.
//
// This exists for one failure that has resisted every other kind of evidence:
// `ERROR 1130 (HY000): Host '…' is not allowed to connect`, from the *first*
// database of a project that does not configure it, on runs where the container
// log carries
//
//	[Entrypoint]: MariaDB upgrade … required, but skipped due to $MARIADB_AUTO_UPGRADE
//
// and no "Initializing database files" above it. That reads as a data directory
// somebody else made: the entrypoint found one, skipped initialisation, and so
// never created the account the project connects with. It is permanent, not a
// race — the harness spends a minute of refusalGrace waiting for something that
// will not happen.
//
// **Where a fresh project would get one has not been established, and every
// theory so far has been wrong.** A leaked volume was ruled out by measurement
// (project:remove takes the volume with it), and a project-name collision by
// counting (51 tests, 51 distinct names). It does not reproduce in the Lima VM:
// two runs there, single test and whole shard in order, both green. So the next
// red run on a hosted runner is the only place the answer lives, and this is
// what it will be asked.
//
// **The first answer it gave refuted the theory it was built for**, which is why
// it now asks a different question. On the master run of 2026-08-28 it printed:
//
//	/var/lib/mysql/mysql_upgrade_info: 10.6.28-MariaDB
//	datadir entries: 12
//
// The same version the image runs — so the directory was not left by an older
// MariaDB, and "a data directory from another version" is dead. What survived
// the answer is narrower and stranger: the directory was there (no
// "Initializing database files" in the log), it was made by this same image,
// and the account the project connects with is not in it. A freshly initialised
// one has thirteen entries; this had twelve.
//
// So the count is replaced by names, and the accounts are listed. A schema that
// belongs to another project, or a user list from a database that is not this
// one, says where the directory came from — and the leading suspect is
// snapshot:restore, which copies a data directory wholesale and is exactly what
// the test that failed was doing.
//
// The healthy baseline, measured in the Lima VM on a project set up seconds
// earlier, so a reader has something to compare against:
//
//	schemas: db sys performance_schema mysql
//	accounts (mariadb): db@% healthcheck@127.0.0.1 healthcheck@::1
//	                    healthcheck@localhost mariadb.sys@localhost
//	                    root@localhost root@%
//
// `db` is the project's own schema and `db@%` its account. A schema named after
// another project, or that list without `db@%` in it, is the answer.
//
// Note what the version file cannot tell anybody: it is written on a fresh
// initialisation too, so its presence never meant reuse. That reading was in
// this comment for one run, and the probe took it out.
func (p *project) datadirProvenance(service string) string {
	const probe = "for f in /var/lib/mysql/mariadb_upgrade_info /var/lib/mysql/mysql_upgrade_info; do " +
		"[ -f \"$f\" ] && echo \"$f: $(cat \"$f\")\"; done; " +
		"echo \"schemas: $(find /var/lib/mysql -maxdepth 1 -mindepth 1 -type d -printf '%f ' 2>/dev/null)\"; " +
		// The client is mysql on one image and mariadb on the other, and the
		// password arrives under either name — asking for both costs nothing
		// and staying silent here would be silence in the one place that
		// matters. An empty answer is itself informative: it means the root
		// password this project was started with does not open this directory,
		// which is what a directory from somewhere else looks like.
		"pw=\"${MARIADB_ROOT_PASSWORD:-$MYSQL_ROOT_PASSWORD}\"; " +
		"for c in mariadb mysql; do command -v $c >/dev/null 2>&1 || continue; " +
		"echo \"accounts ($c): $($c -N -B -uroot -p\"$pw\" " +
		"-e \"SELECT CONCAT(user,'@',host) FROM mysql.user ORDER BY user\" 2>&1 | tr '\\n' ' ')\"; break; done"

	out, err := p.tryRun(time.Minute, "cli", "--service", service, "sh", "-c", probe)
	if err != nil {
		return "\n--- " + service + " data directory: could not be read (" + err.Error() + ") ---\n"
	}

	return "\n--- " + service + " data directory, and what wrote it ---\n" + strings.TrimRight(out, "\n") + "\n"
}

// freshTable creates a table, replacing one an earlier run may have left.
//
// Volumes are named after the project, so a run that was interrupted — killed
// mid-test, or measuring a deliberately broken binary — leaves its database
// behind under the name the next run will use. Without this the next run fails
// with "table already exists", which says nothing about the code and everything
// about last time.
func (p *project) freshTable(name, definition string) {
	p.t.Helper()
	p.query("DROP TABLE IF EXISTS " + name)
	p.query("CREATE TABLE " + name + " " + definition)
}

func requireContains(t *testing.T, haystack, needle, what string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("%s: expected to find %q in:\n%s", what, needle, haystack)
	}
}

func requireFile(t *testing.T, path, what string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("%s: %v", what, err)
	}
}

// describeProxy prints what the proxy was doing when a TLS handshake failed.
//
// The assertion in proxy_test and ssl_cache_test is the handshake, and a failed
// handshake says one thing: nothing answered on 443. That is three different
// situations — the proxy never started, it started and is not listening yet, or
// it is up and refusing — and the message cannot tell them apart. Both tests
// have failed that way on a runner, in different shards and on different
// branches, and each time the only honest reading was "we do not know".
//
// So the failure asks. `status` says whether the container exists and is
// running; `proxy:logs` is where nginx writes the reason it would not bind. It
// runs after the test has already failed, so nothing here can turn a pass into
// a failure — and it is deliberately not an assertion: what it prints is
// evidence for a person, not a verdict.
func describeProxy(t *testing.T, p *project) {
	t.Helper()

	for _, args := range [][]string{{"status"}, {"proxy:logs", "--tail=40"}} {
		out, err := p.tryRun(2*time.Minute, args...)
		label := strings.Join(args, " ")
		if err != nil {
			t.Logf("madock %s could not be asked: %v", label, err)
			continue
		}
		t.Logf("madock %s:\n%s", label, strings.TrimSpace(out))
	}
}
