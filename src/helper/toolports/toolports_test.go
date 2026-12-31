package toolports

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const compose = `services:
  nginx:
    ports:
      - "17000:80"
    networks:
      - opened
      - isolated
    restart: always
  db:
    ports:
      - "17012:3306"
    networks:
      - isolated
  grafana:
    build:
      context: ctx
    ports:
      - "17007:3000"
    networks:
      - isolated
    restart: always
  phpmyadmin:
    image: phpmyadmin
    ports:
      - "127.0.0.1:17002:80"
    networks:
      - isolated
    restart: always
  rabbitmq:
    image: rabbitmq
    ports:
      - "17010:5672"
      - "17011:15672"
    networks:
      # a comment
      - isolated
    restart: always
volumes:
  dbdata:
networks:
  opened:
  isolated:
    internal: true
`

func block(t *testing.T, content, name string) string {
	t.Helper()
	_, rest, ok := strings.Cut(content, "\n  "+name+":\n")
	if !ok {
		t.Fatalf("no service %s in:\n%s", name, content)
	}
	var out []string
	for _, l := range strings.Split(rest, "\n") {
		if l != "" && !strings.HasPrefix(l, "    ") {
			break
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n") + "\n"
}

// published is what docker would publish for a service, both files together.
func published(t *testing.T, name string, files ...string) []string {
	t.Helper()
	var out []string
	for _, content := range files {
		var doc struct {
			Services map[string]struct {
				Ports []yaml.Node `yaml:"ports"`
			} `yaml:"services"`
		}
		if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
			t.Fatalf("not a compose file any more: %v\n%s", err, content)
		}
		for _, p := range doc.Services[name].Ports {
			out = append(out, p.Value)
		}
	}
	return out
}

func forwards(conf, port, service, target string) bool {
	return strings.Contains(conf, "listen "+port+";\n        set $tool "+service+";\n        proxy_pass $tool:"+target+";")
}

// The forwarder is built, never named by image: project:remove takes the images
// a compose file names, and nginx is under every other project as well.
func TestToolPortsMoveToTheForwarder(t *testing.T) {
	got, _, conf := Inject(compose, "")

	forwarder := block(t, got, Service)
	want := `    init: true
    build:
      context: ctx
      dockerfile: tool-ports.Dockerfile
    ports:
      - "17007:17007"
      - "127.0.0.1:17002:17002"
      - "17010:17010"
      - "17011:17011"
    volumes:
      - ./ctx/tool-ports.conf:/etc/nginx/nginx.conf:ro
    networks:
      - opened
      - isolated
    restart: always
`
	if forwarder != want {
		t.Errorf("the forwarder is\n%s\nwant\n%s", forwarder, want)
	}
	for _, name := range []string{"grafana", "phpmyadmin", "rabbitmq"} {
		if s := block(t, got, name); strings.Contains(s, "ports:") || !strings.Contains(s, "- isolated") {
			t.Errorf("%s is not itself without its ports:\n%s", name, s)
		}
	}
	for _, f := range [][3]string{{"17007", "grafana", "3000"}, {"17002", "phpmyadmin", "80"}, {"17010", "rabbitmq", "5672"}, {"17011", "rabbitmq", "15672"}} {
		if !forwards(conf, f[0], f[1], f[2]) {
			t.Errorf("nothing forwards %s to %s:%s in\n%s", f[0], f[1], f[2], conf)
		}
	}
	if !strings.HasSuffix(got, compose[strings.Index(compose, "volumes:\n  dbdata"):]) {
		t.Errorf("what follows the services changed:\n%s", got)
	}
}

// madock's own database was not reachable from the host under isolation before
// and must not be now, and the site's own server keeps its port.
func TestTheDatabaseStaysClosed(t *testing.T) {
	got, _, conf := Inject(compose, "")
	if strings.Contains(conf, "$tool:3306") || strings.Contains(block(t, got, Service), "17012") {
		t.Errorf("the database is forwarded:\n%s", conf)
	}
	for _, name := range []string{"nginx", "db"} {
		if block(t, got, name) != block(t, compose, name) {
			t.Errorf("%s changed:\n%s", name, block(t, got, name))
		}
	}
}

// A service madock has never heard of, written by hand in the project's
// override file: declaring its port is all it takes.
func TestAServiceOfTheProjectsOwnIsForwarded(t *testing.T) {
	override := `# ours
services:
    search-ui:
        image: example/search-ui
        ports:
            - "8085:80"      # the page
            - target: 9000
              published: 8086
              host_ip: 127.0.0.1
        networks: [isolated]
    listed:
        image: example/listed
        ports: ["8087:80", "8088:81"]
        networks:
            isolated:
                aliases:
                    - other
    grafana:
        ports:
            - "8089:3000"
    dashboard:
        image: example/dashboard
        ports:
            - "8090:80"
        environment:
            A: b
        networks: [isolated]
`
	got, gotOverride, conf := Inject(compose, override)
	for _, f := range [][3]string{
		{"8085", "search-ui", "80"}, {"8086", "search-ui", "9000"}, {"8087", "listed", "80"}, {"8088", "listed", "81"},
		{"8089", "grafana", "3000"}, {"8090", "dashboard", "80"},
	} {
		if !forwards(conf, f[0], f[1], f[2]) {
			t.Errorf("nothing forwards %s to %s:%s in\n%s", f[0], f[1], f[2], conf)
		}
	}
	ports := strings.Join(published(t, Service, got, gotOverride), " ")
	for _, want := range []string{"8085:8085", "127.0.0.1:8086:8086", "8087:8087", "8090:8090"} {
		if !strings.Contains(ports, want) {
			t.Errorf("%s is not published; published: %s", want, ports)
		}
	}
	for _, name := range []string{"search-ui", "listed", "grafana", "dashboard"} {
		if left := published(t, name, got, gotOverride); len(left) != 0 {
			t.Errorf("%s still claims %v, which the forwarder has now:\n%s", name, left, gotOverride)
		}
	}
	// A service left with no keys at all is a file docker refuses.
	if !strings.Contains(gotOverride, "    grafana:\n        ports: []\n") {
		t.Errorf("grafana is left empty:\n%s", gotOverride)
	}
	for _, kept := range []string{"# ours\n", "image: example/search-ui", "networks: [isolated]", "- other", "A: b"} {
		if !strings.Contains(gotOverride, kept) {
			t.Errorf("%q is gone from the project's file:\n%s", kept, gotOverride)
		}
	}
}

func TestNothingToForwardChangesNothing(t *testing.T) {
	const grafana = "services:\n  grafana:\n    image: g\n    ports:\n      - \"17007:3000\"\n    networks:\n      - isolated\nvolumes:\n"
	for name, files := range map[string][2]string{
		// On an ordinary network docker publishes the port, and the forwarder
		// would only take it away.
		"on another network too":           {strings.Replace(grafana, "- isolated\n", "- isolated\n      - default\n", 1), ""},
		"put there by the override":        {grafana, "services:\n  grafana:\n    networks:\n      - default\n"},
		"on no named network":              {strings.Replace(grafana, "    networks:\n      - isolated\n", "", 1), ""},
		"no port":                          {strings.Replace(grafana, "    ports:\n      - \"17007:3000\"\n", "", 1), ""},
		"a range, UDP, any port, variable": {strings.Replace(grafana, "- \"17007:3000\"\n", "- \"17007-17009:3000-3002\"\n      - \"17010:3000/udp\"\n      - \"3000\"\n      - \"${PORT}:3000\"\n", 1), ""},
		"part of a list on one line":       {strings.Replace(grafana, "ports:\n      - \"17007:3000\"\n", "ports: [\"17007:3000\", \"3001\"]\n", 1), ""},
		"the name is the project's own":    {strings.Replace(grafana, "services:\n", "services:\n  tool-ports:\n    image: mine\n", 1), ""},
		"the same in the override":         {grafana, "services:\n  tool-ports:\n    image: mine\n"},
		"an override docker will refuse":   {grafana, "services:\n  grafana: [\n"},
		"a port added to the database":     {"services:\n  db:\n    image: d\n    networks:\n      - isolated\n", "services:\n  db:\n    ports:\n      - \"3307:3306\"\n"},
		"a bracket on its own line":        {strings.Replace(grafana, "ports:\n      - \"17007:3000\"\n", "ports: [\n      \"17007:3000\"\n      ]\n", 1), ""},
		"an anchor used elsewhere":         {strings.Replace(grafana, "ports:\n      - \"17007:3000\"\n", "ports: &p\n      - \"17007:3000\"\n", 1) + "x-copy: *p\n", ""},
		"no services":                      {"", ""},
	} {
		got, override, conf := Inject(files[0], files[1])
		if got != files[0] || override != files[1] || conf != "" {
			t.Errorf("%s: changed to\n%s\n%s\n%s", name, got, override, conf)
		}
	}
}

// What can be forwarded is, and the rest of the list stays with the service.
func TestAPortThatCannotBeForwardedStays(t *testing.T) {
	content := "services:\n  mine:\n    image: m\n    ports:\n      - \"8000:80\"\n      - \"8001:81/udp\"\n      - \"8002:82/tcp\"\n      - target: 83\n        published: 8003\n        protocol: udp\n    networks:\n      - isolated\n"
	got, _, conf := Inject(content, "")
	if left := published(t, "mine", got); len(left) != 2 || left[0] != "8001:81/udp" || strings.Contains(conf, "8003") {
		t.Errorf("mine is left with %v", left)
	}
	if !forwards(conf, "8000", "mine", "80") || !forwards(conf, "8002", "mine", "82") {
		t.Errorf("not forwarded:\n%s", conf)
	}
}

func TestASecondPassChangesNothing(t *testing.T) {
	once, override, _ := Inject(compose, "")
	if twice, _, _ := Inject(once, override); twice != once {
		t.Errorf("changed again:\n%s", twice)
	}
}
