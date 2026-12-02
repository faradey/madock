//go:build e2e

package e2e

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Quiet mode is for an agent reading madock's output, which pays for every
// line: Docker's progress lines are held back, and a failed step is one line
// that names a file with the rest. Asked for with -q, or made the default with
// output/quiet; --verbose asks for everything once. A command without a quiet
// mode takes -q and ignores it, as it always did.
func TestQuietModeHoldsDockerBackAndKeepsAFailureInAFile(t *testing.T) {
	p := newProject(t, "e2equiet")
	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2equiet.test",
	)

	// Docker names each container as it acts on it. Those are the lines quiet
	// mode exists to hold back.
	dockerLine := regexp.MustCompile(`Container \S*e2equiet`)

	out := p.run(20*time.Minute, "start")
	if !dockerLine.MatchString(out) {
		t.Fatalf("start without -q printed no Docker line, so nothing below can tell quiet from loud:\n%s", out)
	}

	if out := p.run(5*time.Minute, "stop", "-q"); dockerLine.MatchString(out) {
		t.Errorf("stop -q printed Docker's lines:\n%s", out)
	}
	p.run(5*time.Minute, "status", "-q") // no quiet mode: -q is accepted and dropped

	p.run(time.Minute, "config:set", "--name", "output/quiet", "--value", "true")
	if out := p.run(5*time.Minute, "start"); dockerLine.MatchString(out) {
		t.Errorf("with output/quiet true, start printed Docker's lines:\n%s", out)
	}
	if out := p.run(5*time.Minute, "stop", "--verbose"); !dockerLine.MatchString(out) {
		t.Errorf("--verbose printed no Docker line with output/quiet true:\n%s", out)
	}

	// A step that fails: an image built on a base that does not exist. (A
	// package the index lacks would not do: the extra-packages layer installs
	// one by one and reports a missing name instead of failing.)
	p.run(time.Minute, "config:set", "--name", "os/version", "--value", "99.04")
	out, err := p.tryRun(20*time.Minute, "rebuild")
	if err == nil {
		t.Fatalf("a build on ubuntu:99.04 succeeded:\n%s", out)
	}
	t.Logf("rebuild said:\n%s", out)

	failure := regexp.MustCompile(`madock: docker compose build .* failed \(exit status \d+\): (.*)\. Full output, (\d+) lines: (\S+\.log)`)
	m := failure.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no one-line report of the failed build in quiet mode:\n%s", out)
	}
	if strings.Count(out, "\n") > 40 {
		t.Errorf("quiet mode printed %d lines for one failed build", strings.Count(out, "\n"))
	}
	kept, rerr := os.ReadFile(m[3])
	if rerr != nil {
		t.Fatalf("the file the report names cannot be read: %v", rerr)
	}
	if !strings.Contains(string(kept), "99.04") {
		t.Errorf("the kept output does not mention the base image that failed; %d bytes in %s:\n%s", len(kept), m[3], kept)
	}
}
