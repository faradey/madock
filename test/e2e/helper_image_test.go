//go:build e2e

package e2e

import (
	"os/exec"
	"testing"
	"time"
)

// TestASnapshotLeavesNoBaseImageBehind: the snapshot helper runs on the
// project's operating system, and must not bring that image onto the machine
// under its own name. In docker's classic image store that changed what every
// `FROM ubuntu:…` resolves to, and the next build of every PHP image ran all
// its steps again: 4m14s instead of 25 s for the first clone of a Magento
// project (2026-12-15, docker 29.10.1 on overlay2).
//
// The witness is the image's name and not the cache: on the containerd store
// the cache survives either way, and the test would pass with the fault in.
//
// A version of ubuntu no other test uses, so taking it away first costs nobody
// a build.
func TestASnapshotLeavesNoBaseImageBehind(t *testing.T) {
	const base, helper = "ubuntu:24.04", "madock/helper:ubuntu-24.04"
	has := func(image string) bool { return exec.Command("docker", "image", "inspect", image).Run() == nil }
	remove := func() {
		for _, image := range []string{base, helper} {
			_ = exec.Command("docker", "image", "rm", "-f", image).Run()
		}
	}
	remove()
	t.Cleanup(remove)

	p := newProject(t, "e2ehelper")
	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2ehelper.test",
	)
	p.run(time.Minute, "config:set", "--name", "os/version", "--value", "24.04")
	p.run(20*time.Minute, "start")
	p.freshTable("probe", "(note VARCHAR(32))")
	p.query("INSERT INTO probe VALUES ('before-snapshot')")
	if has(base) {
		t.Fatalf("%s is here before any snapshot, so this tests nothing", base)
	}

	p.run(10*time.Minute, "snapshot:create", "-n", "probe-point")
	if has(base) {
		t.Errorf("snapshot:create left %s on the machine: the next build of every image on it starts from nothing", base)
	}
	if !has(helper) {
		t.Errorf("the helper did not run on %s", helper)
	}

	// The same helper writes the data back.
	p.query("INSERT INTO probe VALUES ('after-snapshot')")
	p.run(20*time.Minute, "snapshot:restore", "--name", "probe-point")
	requireContains(t, p.query("SELECT note FROM probe"), "before-snapshot", "the row the snapshot contained")
	if has(base) {
		t.Errorf("snapshot:restore left %s on the machine", base)
	}
}
