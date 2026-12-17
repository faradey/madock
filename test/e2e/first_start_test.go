//go:build e2e

package e2e

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestTheFirstStartAfterSetupRebuildsNothing — the first project of a new
// installation is set up before madock has a CA, and the CA goes into its app
// image. Nothing changed between setup and start, so start leaves the container
// alone, and the container trusts the CA from the beginning.
func TestTheFirstStartAfterSetupRebuildsNothing(t *testing.T) {
	p := newProject(t, "e2efirststart")
	p.run(setupTimeout, "setup", "-y", "--platform=custom", "--language=none", "--hosts=e2efirststart.test")

	docker := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("docker %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	app := "madock_e2efirststart-app-1"
	before := docker("inspect", "--format", "{{.Id}}", app)
	if got := docker("exec", app, "sh", "-c", "cat /usr/local/share/ca-certificates/madockCA.crt 2>/dev/null | grep -c BEGIN || true"); got != "1" {
		t.Errorf("after setup the app container holds %q CA certificates of madock, want 1", got)
	}
	out := p.run(20*time.Minute, "start")
	if after := docker("inspect", "--format", "{{.Id}}", app); after != before {
		t.Errorf("the first start made the app container again:\n%s", out)
	}
}
