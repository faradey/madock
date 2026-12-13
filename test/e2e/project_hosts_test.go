//go:build e2e

package e2e

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestProjectHostsRenamesAndTheRunningProxyServesIt renames one project's host
// from another project's directory, by --name, with both running.
//
// A name another project routes is refused before anything is written: the
// proxy render refuses a duplicate on every start of every project, so a clash
// written first would stop them all. The accepted rename reaches the file, the
// certificate the running proxy offers, and the project's own restart.
func TestProjectHostsRenamesAndTheRunningProxyServesIt(t *testing.T) {
	install := newInstallation(t)
	keeps := install.project("e2ehostsa")
	renamed := install.project("e2ehostsb")
	for _, p := range []*project{keeps, renamed} {
		p.run(setupTimeout, "setup", "-y", "--platform=custom", "--language=none", "--hosts="+p.name+".test")
		p.run(20*time.Minute, "start")
	}
	proxyConf := filepath.Join(install.dir, "aruntime", "ctx", "proxy.conf")
	before := readFile(t, proxyConf)

	out, err := keeps.tryRun(time.Minute, "project:hosts", "--name=e2ehostsb", "--set=e2ehostsb.test=e2ehostsa.test")
	if err == nil {
		t.Fatalf("a name another project routes was accepted:\n%s", out)
	}
	requireContains(t, out, `Domain "e2ehostsa.test" is used in projects:`, "the refusal")
	if renamed.configValue("nginx/hosts/base/name") != "e2ehostsb.test" {
		t.Fatalf("the refused rename was written: %s", renamed.configValue("nginx/hosts/base/name"))
	}
	if readFile(t, proxyConf) != before {
		t.Error("the refused rename changed proxy.conf")
	}

	keeps.run(5*time.Minute, "project:hosts", "--name=e2ehostsb", "--set=e2ehostsb.test=e2ehostsnew.test")

	if got := renamed.configValue("nginx/hosts/base/name"); got != "e2ehostsnew.test" {
		t.Fatalf("the project's host reads %q", got)
	}
	after := readFile(t, proxyConf)
	requireContains(t, after, "e2ehostsnew.test", "the new name in proxy.conf")
	if strings.Contains(after, "e2ehostsb.test") {
		t.Errorf("the old name is still routed:\n%s", after)
	}
	requireContains(t, after, "e2ehostsa.test", "the neighbour's routing")
	requireCertificateFor(t, renamed, "e2ehostsnew.test")
	requireCertificateFor(t, keeps, "e2ehostsa.test")

	renamed.run(10*time.Minute, "restart")
	requireCertificateFor(t, renamed, "e2ehostsnew.test")
}
