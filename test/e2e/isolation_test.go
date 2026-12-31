//go:build e2e

package e2e

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestAToolOfAnIsolatedProjectOpensAndHasNoWayOut — the two halves of what
// isolation does to a tool. Docker publishes no port of a container that sits
// on an internal network only, so a tool with no way out loses its page as
// well, unless something else holds the port for it.
//
// Until 4.8.6 the page opened because the tool kept an ordinary network, and
// with it a route to the internet.
//
// RabbitMQ, for its two ports: a page and a protocol that is not HTTP. And a
// service of the project's own, which madock knows only by what it declares.
func TestAToolOfAnIsolatedProjectOpensAndHasNoWayOut(t *testing.T) {
	p := newProject(t, "e2eisotool")
	p.run(setupTimeout, "setup", "-y", "--platform=custom", "--language=none", "--hosts=e2eisotool.test")
	for _, key := range []string{"isolation/enabled", "rabbitmq/enabled"} {
		p.run(2*time.Minute, "config:set", "-n", key, "-v", "true")
	}
	const ownPort = "18085"
	own := `services:
  own-page:
    image: nginx:alpine
    ports:
      - "127.0.0.1:` + ownPort + `:80"
    networks:
      - isolated
`
	file := filepath.Join(p.runDir, ".madock", "docker", "docker-compose."+runtime.GOOS+".yml")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}
	p.run(20*time.Minute, "start")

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
		t.Fatalf("info:ports --json: %v\n%s", err, out)
	}
	address := map[string]string{}
	for _, port := range reported.Data.Ports {
		address[port.Service] = fmt.Sprintf("127.0.0.1:%d", port.Port)
	}
	for _, service := range []string{"rabbitmq", "rabbitmq_management", "db"} {
		if address[service] == "" {
			t.Fatalf("info:ports names no port for %s:\n%s", service, out)
		}
	}

	// The broker takes a while to start, and the forwarder in front of it
	// accepts a connection either way, so what is waited for is the answer.
	answer := func(ask func() (string, error), want string) string {
		var got string
		for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
			body, err := ask()
			if err != nil {
				got = err.Error()
				continue
			}
			if got = body; strings.Contains(got, want) {
				return ""
			}
		}
		return got
	}

	client := &http.Client{Timeout: 10 * time.Second}
	for at, want := range map[string]string{
		address["rabbitmq_management"]: "RabbitMQ Management",
		"127.0.0.1:" + ownPort:         "Welcome to nginx",
	} {
		if got := answer(func() (string, error) {
			resp, err := client.Get("http://" + at + "/")
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			return string(body), err
		}, want); got != "" {
			logs, _ := p.tryRun(2*time.Minute, "logs", "-s", "tool-ports")
			t.Errorf("%q of an isolated project does not open: %s\n--- tool-ports ---\n%s", want, got, logs)
		}
	}

	// The broker greets an AMQP 0-9-1 client with a Start method that names it.
	if got := answer(func() (string, error) {
		conn, err := net.DialTimeout("tcp", address["rabbitmq"], 5*time.Second)
		if err != nil {
			return "", err
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err := conn.Write([]byte("AMQP\x00\x00\x09\x01")); err != nil {
			return "", err
		}
		buffer := make([]byte, 1024)
		n, err := conn.Read(buffer)
		return string(buffer[:n]), err
	}, "RabbitMQ"); got != "" {
		t.Errorf("the broker's own port does not answer: %q", got)
	}

	// Tools only. The database was not reachable from the host under isolation
	// before, and the forwarder must not have opened it.
	if conn, err := net.DialTimeout("tcp", address["db"], 3*time.Second); err == nil {
		_ = conn.Close()
		t.Errorf("the database of an isolated project answers on the host, at %s", address["db"])
	}

	// nginx has a route, which tells "no route" from a probe that never works.
	if out, ok := reachesOutside(p, "nginx"); !ok {
		t.Fatalf("nginx does not reach the internet, so the probe measures nothing:\n%s", out)
	}
	for _, service := range []string{"rabbitmq", "db", "app", "own-page"} {
		if _, ok := reachesOutside(p, service); ok {
			t.Errorf("%s has a way out of an isolated project", service)
		}
	}
}

// reachesOutside opens a connection to a public address from the service's own
// network namespace, joined by a helper: half the images have no tool for it.
func reachesOutside(p *project, service string) (string, bool) {
	out, err := exec.Command("docker", "run", "--rm", "--network", "container:madock_"+p.name+"-"+service+"-1",
		"alpine:3", "nc", "-z", "-w", "5", "1.1.1.1", "80").CombinedOutput()
	return string(out), err == nil
}

// TestAnIsolatedProjectBehindVarnishOpens — with varnish on, the shared proxy
// sends the site to varnish instead of nginx, so varnish needs what nginx needs:
// a network whose ports docker publishes, beside the one its backend is on.
func TestAnIsolatedProjectBehindVarnishOpens(t *testing.T) {
	const host = "e2eisovarnish.test"
	p := newProject(t, "e2eisovarnish")
	p.run(setupTimeout, "setup", "-y", "--platform=custom", "--language=none", "--hosts="+host)
	vcl := "vcl 4.1;\nbackend default { .host = \"nginx\"; .port = \"80\"; }\n"
	if err := os.WriteFile(filepath.Join(p.runDir, "default.vcl"), []byte(vcl), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"isolation/enabled", "varnish/enabled"} {
		p.run(2*time.Minute, "config:set", "-n", key, "-v", "true")
	}
	p.run(20*time.Minute, "start")

	// The bare stack has no application, so nginx answers 502. What proves the
	// route is varnish's header on an answer to a request nginx logged.
	client := &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, "127.0.0.1:443")
			},
			TLSClientConfig: &tls.Config{ServerName: host, InsecureSkipVerify: true},
		},
	}
	got := ""
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
		resp, err := client.Get("https://" + host + "/varnish-probe")
		if err != nil {
			got = err.Error()
			continue
		}
		_ = resp.Body.Close()
		got = fmt.Sprintf("%s, X-Varnish %q", resp.Status, resp.Header.Get("X-Varnish"))
		if resp.Header.Get("X-Varnish") != "" && strings.Contains(p.run(2*time.Minute, "logs", "-s", "nginx"), "/varnish-probe") {
			return
		}
	}
	logs, _ := p.tryRun(2*time.Minute, "logs", "-s", "varnish")
	t.Errorf("the site of an isolated project behind varnish does not open: %s\n--- varnish ---\n%s", got, logs)
}
