//go:build e2e

package e2e

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestProjectRemoveTakesTheImagesAnEarlierBuildLeftUntagged changes the
// database version of a built project, so the next start builds a new db image
// under the same tag and leaves the old one as <none>:<none>, and then removes
// the project.
//
// Reported 2026-11-30 on madock 4.6.3: after
// `db/version` 17 → 19 on PostgreSQL, project:remove left the PG17 db image,
// and project:orphans listed it as a project with no entry. `compose down
// --rmi all` takes only the images the compose file names, and the sweep by
// label behind it asked `docker images`, which leaves untagged images out
// without `-a` (measured on Docker 29.8.2). An image several hundred
// megabytes large per version change, found by nobody until the disk is full.
//
// Only an image store that keeps an untagged image can show it. With the
// containerd snapshotter (this suite's VM, Docker 29.10.1) the old image is
// deleted the moment its tag moves, so there is nothing left to remove and the
// test skips rather than pass on an empty question. The classic overlay2 store
// keeps it — a Docker installed before 29 and upgraded, as a server is.
func TestProjectRemoveTakesTheImagesAnEarlierBuildLeftUntagged(t *testing.T) {
	if out, err := exec.Command("docker", "info", "--format", "{{json .DriverStatus}}").Output(); err == nil && strings.Contains(string(out), "io.containerd.snapshotter") {
		t.Skip("this docker's image store (containerd snapshotter) deletes an image when its last tag moves, so no untagged image can be left to remove")
	}
	install := newInstallation(t)
	p := install.project("e2ermimg")
	label := "label=com.docker.compose.project=madock_e2ermimg"

	p.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2ermimg.test",
	)
	// Started once on the first version, so its db image exists before the
	// version changes: a first run here found only the 11.4 image afterwards.
	p.run(20*time.Minute, "start")
	firstDB := imageID(t, "madock_e2ermimg-db:latest")
	p.run(time.Minute, "config:set", "--name", "db/version", "--value", "11.4")
	// The newer server may refuse the older data and exit; what matters here is
	// the image it was built into, not whether it runs.
	if out, err := p.tryRun(20*time.Minute, "start"); err != nil {
		t.Logf("start after the version change: %v\n%s", err, out)
	}

	before := labelledImages(t, label)
	if !strings.Contains(before, firstDB+" <none>:<none>") {
		t.Fatalf("the version change did not leave the first db image %s untagged, so this run cannot show what project:remove does with one:\n%s", firstDB, before)
	}
	t.Logf("images of the project before project:remove:\n%s", before)

	p.run(5*time.Minute, "project:remove", "--force", "--name=e2ermimg")

	if after := labelledImages(t, label); after != "" {
		t.Errorf("project:remove left images of the project:\n%s", after)
	}
}

// imageID is the short ID of an image reference, as `docker image ls` prints it.
func imageID(t *testing.T, ref string) string {
	t.Helper()
	out, err := exec.Command("docker", "image", "inspect", "--format", "{{.Id}}", ref).CombinedOutput()
	if err != nil {
		t.Fatalf("docker image inspect %s: %v\n%s", ref, err, out)
	}
	id := strings.TrimPrefix(strings.TrimSpace(string(out)), "sha256:")
	if len(id) > 12 {
		id = id[:12]
	}
	return id
}

// labelledImages lists every image carrying the label, untagged ones included,
// as "<id> <repository>:<tag>" lines.
func labelledImages(t *testing.T, label string) string {
	t.Helper()
	out, err := exec.Command("docker", "image", "ls", "-a", "--filter", label,
		"--format", "{{.ID}} {{.Repository}}:{{.Tag}}").CombinedOutput()
	if err != nil {
		t.Fatalf("docker image ls: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}
