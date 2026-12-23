//go:build e2e

package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestManticoreAnswersOnTheLoopbackAndTravels — Manticore Search asks for no
// password, so the first claim is where its ports are bound: on 127.0.0.1 and
// nowhere else. The second is that its tables are the project's data: a
// restore takes them back, and a clone has them and keeps its own copy.
//
// Readiness is asked of docker, not of the port, because the health check is
// part of the service: a command the image does not have would leave the
// container "unhealthy" with Manticore answering all along.
func TestManticoreAnswersOnTheLoopbackAndTravels(t *testing.T) {
	install := newInstallation(t)
	source := install.project("e2emanticore")

	source.run(setupTimeout, "setup", "-y",
		"--platform=custom",
		"--language=none",
		"--hosts=e2emanticore.test",
	)
	source.run(25*time.Minute, "service:enable", "manticore", "--service-version", "32.1.3")
	source.waitManticore()

	container := "madock_e2emanticore-manticore-1"
	published, err := exec.Command("docker", "port", container).CombinedOutput()
	if err != nil {
		t.Fatalf("docker port %s: %v\n%s", container, err, published)
	}
	bound := strings.Split(strings.TrimSpace(string(published)), "\n")
	if len(bound) != 2 {
		t.Errorf("Manticore has %d published addresses, want one for HTTP and one for the MySQL protocol:\n%s", len(bound), published)
	}
	for _, line := range bound {
		if !strings.Contains(line, "-> 127.0.0.1:") {
			t.Errorf("Manticore is published outside the loopback, and it has no password: %s", line)
		}
	}

	source.manticoreHTTP("CREATE TABLE products (title text)")
	source.manticoreHTTP("INSERT INTO products (title) VALUES ('red shirt')")
	if got := source.manticoreRows(); got != 1 {
		t.Fatalf("one product went in over HTTP and %d came back over the MySQL protocol", got)
	}
	t.Logf("%s", source.run(2*time.Minute, "memory", "manticore"))

	source.run(10*time.Minute, "snapshot:create", "-n", "tables")
	source.waitManticore()
	source.manticoreHTTP("INSERT INTO products (title) VALUES ('blue shirt')")
	if got := source.manticoreRows(); got != 2 {
		t.Fatalf("after a second insert there are %d products, want 2", got)
	}

	source.run(20*time.Minute, "snapshot:restore", "--name", "tables")
	source.waitManticore()
	if got := source.manticoreRows(); got != 1 {
		t.Errorf("after the restore there are %d products, want the 1 the snapshot held", got)
	}

	source.run(30*time.Minute, "project:clone", "-n", "e2emanticorecopy", "-s=-copy")
	clone := install.project("e2emanticorecopy")
	clone.run(20*time.Minute, "start")
	clone.waitManticore()
	if got := clone.manticoreRows(); got != 1 {
		t.Errorf("the clone has %d products, want the source's 1", got)
	}

	// Copied, not shared.
	clone.manticoreHTTP("INSERT INTO products (title) VALUES ('green shirt')")
	source.waitManticore()
	if got := source.manticoreRows(); got != 1 {
		t.Errorf("a product added in the clone reached the source: it has %d", got)
	}
}

// waitManticore waits for the container's own health check to pass.
func (p *project) waitManticore() {
	p.t.Helper()
	container := "madock_" + p.name + "-manticore-1"
	deadline := time.Now().Add(3 * time.Minute)
	for {
		out, err := exec.Command("docker", "inspect", "--format", "{{.State.Health.Status}}", container).CombinedOutput()
		if err == nil && strings.TrimSpace(string(out)) == "healthy" {
			return
		}
		if time.Now().After(deadline) {
			last, _ := exec.Command("docker", "inspect", "--format", "{{json .State}}", container).CombinedOutput()
			p.t.Fatalf("%s did not become healthy: %s\n%s", container, strings.TrimSpace(string(out)), last)
		}
		time.Sleep(2 * time.Second)
	}
}

// manticoreHTTP sends one statement to the port info:ports names, from the host.
func (p *project) manticoreHTTP(statement string) string {
	p.t.Helper()
	var reported struct {
		Data struct {
			Ports []struct {
				Service string `json:"service"`
				Port    int    `json:"port"`
			} `json:"ports"`
		} `json:"data"`
	}
	out := p.run(2*time.Minute, "info:ports", "--json")
	if err := json.Unmarshal([]byte(jsonPart(out)), &reported); err != nil {
		p.t.Fatalf("info:ports --json: %v\n%s", err, out)
	}
	port := 0
	for _, entry := range reported.Data.Ports {
		if entry.Service == "manticore" {
			port = entry.Port
		}
	}
	if port == 0 {
		p.t.Fatalf("info:ports does not list manticore:\n%s", out)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.PostForm("http://127.0.0.1:"+strconv.Itoa(port)+"/sql?mode=raw", url.Values{"query": {statement}})
	if err != nil {
		p.t.Fatalf("%s: %v", statement, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || !strings.Contains(string(body), `"error":""`) {
		p.t.Fatalf("%s: answered %d, %v\n%s", statement, response.StatusCode, err, body)
	}
	return string(body)
}

// manticoreRows counts the products over the MySQL protocol, in the container.
func (p *project) manticoreRows() int {
	p.t.Helper()
	out := p.run(2*time.Minute, "cli", "--service", "manticore", "mysql", "-h127.0.0.1", "-P9306", "-N", "-B", "-e", "SELECT COUNT(*) FROM products")
	for _, field := range strings.Fields(out) {
		if n, err := strconv.Atoi(strings.Trim(field, "|")); err == nil {
			return n
		}
	}
	p.t.Fatalf("no count in the answer:\n%s", out)
	return 0
}
